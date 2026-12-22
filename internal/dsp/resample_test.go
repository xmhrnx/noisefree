package dsp

import (
	"slices"
	"testing"
)

func TestResamplerRoundTripLatency(t *testing.T) {
	t.Parallel()
	// Check every decimation phase so blended dry and wet audio stay in sync.
	for offset := range 3 {
		r := NewResampler3()
		in, mid, out := make([]float32, 120), make([]float32, 40), make([]float32, 120)
		in[offset] = 1
		r.Down(in, mid)
		r.Up(mid, out)
		peak := slices.Index(out, slices.Max(out))
		if delay, want := peak-offset, r.RoundTripLatency(); delay != want {
			t.Errorf("offset %d: impulse delayed %d samples, reported %d", offset, delay, want)
		}
	}
}
