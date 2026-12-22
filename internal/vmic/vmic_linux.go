package vmic

import (
	"fmt"
	"os/exec"
	"strings"
	"sync"
)

// On Linux, NoiseFree creates the virtual microphone itself through the
// PulseAudio API (also served by PipeWire): a null sink to play into, and a
// remapped source over its monitor that apps see as a microphone.
const (
	sinkName   = "noisefree_sink"
	sourceName = "noisefree_mic"
	outputDesc = "NoiseFree Virtual Output"
	micDesc    = "NoiseFree Microphone"
)

var (
	mu      sync.Mutex
	modules []string
)

func setup(_ []string) Status {
	st := Status{OutputMatch: outputDesc, MicName: micDesc, Managed: true}
	if _, err := exec.LookPath("pactl"); err != nil {
		st.Help = "Install pactl (pulseaudio-utils or pipewire-pulse) so NoiseFree can create its virtual microphone."
		return st
	}
	mu.Lock()
	defer mu.Unlock()
	// A sink alone is only a playback device. If an earlier run left
	// one behind, reuse it and restore its missing microphone.
	var sink string
	if loaded("sinks", sinkName) {
		if loaded("sources", sourceName) {
			st.Ready = true
			return st
		}
	} else {
		var err error
		sink, err = pactl("load-module", "module-null-sink", "sink_name="+sinkName, "rate=48000", "channels=1",
			`sink_properties='device.description="`+outputDesc+`"'`)
		if err != nil {
			st.Help = "Couldn't create the virtual output: " + err.Error()
			return st
		}
	}
	src, err := pactl("load-module", "module-remap-source", "master="+sinkName+".monitor", "source_name="+sourceName,
		`source_properties='device.description="`+micDesc+`"'`)
	if err != nil {
		if sink != "" {
			_, _ = pactl("unload-module", sink)
		}
		st.Help = "Couldn't create the virtual microphone: " + err.Error()
		return st
	}
	if sink != "" {
		modules = append(modules, sink)
	}
	modules = append(modules, src)
	st.Ready = true
	return st
}

func teardown() {
	mu.Lock()
	defer mu.Unlock()
	for i := len(modules) - 1; i >= 0; i-- {
		_, _ = pactl("unload-module", modules[i])
	}
	modules = nil
}

func loaded(kind, name string) bool {
	out, err := pactl("list", "short", kind)
	if err != nil {
		return false
	}
	for line := range strings.SplitSeq(out, "\n") {
		if fields := strings.Fields(line); len(fields) >= 2 && fields[1] == name {
			return true
		}
	}
	return false
}

func pactl(args ...string) (string, error) {
	cmd := exec.Command("pactl", args...)
	// endpoints parses the English field names. Keep diagnostics out of
	// stdout so a warning cannot become part of a module ID.
	cmd.Env = append(cmd.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
			return "", fmt.Errorf("%s: %w", strings.TrimSpace(string(exit.Stderr)), err)
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
