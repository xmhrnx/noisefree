package vmic

import (
	"os"
	"testing"
)

// NOISEFREE_TEST_PULSE=1: makes NoiseFree's virtual sink the default on a
// live PulseAudio server and checks GuardDefaults switches back.
func TestGuardDefaultsOnPulseAudio(t *testing.T) {
	if os.Getenv("NOISEFREE_TEST_PULSE") == "" {
		t.Skip("set NOISEFREE_TEST_PULSE=1 with a PulseAudio server running")
	}
	// GuardDefaults may change both defaults. Restore them even on failure,
	// after removing any modules created by this test.
	var before Endpoint
	for _, output := range []bool{true, false} {
		eps, err := endpoints(output)
		if err != nil {
			t.Fatal(err)
		}
		def, ok := defaultOf(eps)
		if !ok {
			t.Fatalf("missing default device (output=%v)", output)
		}
		if output {
			if def.virtual() || def.ID == "auto_null" {
				t.Skip("no persistent real sink to restore to")
			}
			before = def
		}
		t.Cleanup(func() {
			if err := setDefault(output, def); err != nil {
				t.Errorf("restore %q: %v", def.ID, err)
			}
		})
	}
	st := Setup(nil)
	t.Cleanup(Teardown)
	if !st.Ready {
		t.Fatal(st.Help)
	}
	if err := setDefault(true, Endpoint{ID: sinkName}); err != nil {
		t.Fatal(err)
	}
	r, err := GuardDefaults(before.Name, "")
	if err != nil {
		t.Fatal(err)
	}
	after, err := pactl("get-default-sink")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("repair %+v, default sink %q -> %q", r, sinkName, after)
	if after != before.ID || r.FixedOutput != before.Name {
		t.Fatalf("default sink is %q, want %q back", after, before.ID)
	}
}
