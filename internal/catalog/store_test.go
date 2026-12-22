package catalog

import "testing"

func TestAddManifestValidation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, fields string }{
		{"nonlocal plugin", `"plugin":{"file":"../file"}`},
		{"invalid delay", `"plugin":{"file":"plugin","latencySamples":-1}`},
		{"nonlocal output", `"plugin":{"file":"plugin"},"downloads":{"*":[{"pick":[{"as":"../file"}]}]}`},
		{"reserved output", `"plugin":{"file":"plugin"},"downloads":{"*":[{"pick":[{"as":"receipt.json"}]}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewStore(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.AddManifest([]byte(`{"id":"test","name":"Test","kind":"ladspa",` + tc.fields + `}`)); err == nil {
				t.Fatal("invalid manifest accepted")
			}
			if _, ok := s.Get("test"); ok {
				t.Error("invalid engine added to catalog")
			}
		})
	}
}

func TestAddManifestNormalizesFlags(t *testing.T) {
	t.Parallel()
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e, err := s.AddManifest([]byte(`{"id":"test","name":"Test","kind":"dtln","builtin":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if !e.User || e.Builtin || s.Installed(e) {
		t.Fatalf("manifest treated as built in: %+v", e)
	}
}
