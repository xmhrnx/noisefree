package catalog

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestInstallSharedTransitiveDependency(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Write([]byte("runtime"))
	}))
	defer srv.Close()
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	add := func(id string, requires ...string) Entry {
		t.Helper()
		e, err := s.AddManifest(mustJSON(Entry{
			ID: id, Name: id, Kind: KindRuntime, Requires: requires,
			Downloads: map[string][]Download{"*": {{URL: srv.URL, SizeMB: 1, Pick: []Pick{{As: "lib"}}}}},
		}))
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	add("shared")
	add("first", "shared")
	add("second", "shared")
	root := add("root", "first", "second")
	if got := s.DownloadSizeMB(root); got != 4 {
		t.Fatalf("download size = %d MB, want 4 MB", got)
	}
	if err := s.Install(t.Context(), root.ID, func(float64, string) {}); err != nil {
		t.Fatal(err)
	}
	if !s.Installed(root) || calls.Load() != 4 {
		t.Fatalf("installed = %t after %d downloads, want true after 4", s.Installed(root), calls.Load())
	}
	if got := s.DownloadSizeMB(root); got != 1 {
		t.Errorf("reinstall size = %d MB, want 1 MB", got)
	}
}

func TestInstallRejectsCircularRequirements(t *testing.T) {
	t.Parallel()
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e, err := s.AddManifest([]byte(`{"id":"loop","name":"Loop","kind":"runtime","requires":["loop"],"downloads":{"*":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Install(t.Context(), e.ID, func(float64, string) {}); err == nil {
		t.Fatal("installed a circular dependency")
	}
	if s.Installed(e) || s.DownloadSizeMB(e) != 0 {
		t.Error("cyclic engine reported as installed or downloadable")
	}
}
