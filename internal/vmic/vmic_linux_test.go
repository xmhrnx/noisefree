package vmic

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupSourceFailure(t *testing.T) {
	for _, tt := range []struct {
		name     string
		existing string
		want     string
	}{
		{"new sink", "noisefree_sink_backup", "create sink\ncreate source\nunload 42\n"},
		{"existing sink", sinkName, "create source\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			const script = `#!/bin/sh
case "$1 $2" in
  'list short')
    if [ "$3" = sinks ]; then printf '1\t%s\tmodule-null-sink\n' "$SINK"; fi ;;
  'load-module module-null-sink') echo create sink >> "$LOG"; echo 42; echo warning >&2 ;;
  'load-module module-remap-source') echo create source >> "$LOG"; echo 'remap failed' >&2; exit 1 ;;
  'unload-module '*) echo "unload $2" >> "$LOG" ;;
  *) exit 1 ;;
esac
`
			if err := os.WriteFile(filepath.Join(dir, "pactl"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			log := filepath.Join(dir, "calls")
			t.Setenv("LOG", log)
			t.Setenv("PATH", dir)
			t.Setenv("SINK", tt.existing)
			t.Cleanup(Teardown)
			st := Setup(nil)
			if st.Ready || !strings.Contains(st.Help, "remap failed") {
				t.Errorf("source failure should be reported, got %+v", st)
			}
			calls, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			if string(calls) != tt.want {
				t.Errorf("module operations = %q, want %q", calls, tt.want)
			}
		})
	}
}
