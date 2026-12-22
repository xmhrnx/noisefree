package core

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/xmhrnx/noisefree/internal/audio"
	"github.com/xmhrnx/noisefree/internal/settings"
)

func TestShutdownRetriesFailedSave(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, nil, 0600); err != nil {
		t.Fatal(err)
	}
	s := &Service{Dir: blocked, Pipe: &audio.Pipeline{}, done: make(chan struct{})}
	s.Update(func(st *settings.Settings) { st.GainDB = 3 })
	s.flush()
	if s.SaveError() == nil {
		t.Fatal("expected a save error while the settings directory was blocked")
	}
	if err := os.Remove(blocked); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if err := s.SaveError(); err != nil {
		t.Fatal(err)
	}
	got, err := settings.Load(blocked)
	if err != nil || got.GainDB != 3 {
		t.Fatalf("saved gain = %v, err = %v, want 3 dB", got.GainDB, err)
	}
}

func TestShutdownRejectsQueuedAudioOperations(t *testing.T) {
	s := &Service{Pipe: &audio.Pipeline{}, done: make(chan struct{})}
	s.Close()
	select {
	case <-s.Done():
	default:
		t.Fatal("shutdown signal missing")
	}
	if err := s.Restart(); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("Restart after close: %v", err)
	}
	if _, err := s.LoadEngine(); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("LoadEngine after close: %v", err)
	}
}
