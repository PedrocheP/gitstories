package main

import (
	"strings"
	"testing"

	"github.com/PedrocheP/gitstories/internal/tui"
)

func TestMotionFor(t *testing.T) {
	env := func(kv map[string]string) func(string) string {
		return func(k string) string { return kv[k] }
	}
	for _, tc := range []struct {
		flag bool
		env  map[string]string
		want tui.Motion
	}{
		{false, nil, tui.MotionFull},
		{true, nil, tui.MotionOff},
		{false, map[string]string{"GITSTORIES_NO_MOTION": "1"}, tui.MotionOff},
		{false, map[string]string{"NO_MOTION": "yes"}, tui.MotionOff},
		{false, map[string]string{"NO_MOTION": "0"}, tui.MotionOff}, // any non-empty value
		{false, map[string]string{"NO_MOTION": ""}, tui.MotionFull},
		{false, map[string]string{"NO_COLOR": "1"}, tui.MotionFull}, // colours, not motion: the TUI turns effects off itself
	} {
		if got := motionFor(tc.flag, env(tc.env)); got != tc.want {
			t.Errorf("flag=%v env=%v: %v, want %v", tc.flag, tc.env, got, tc.want)
		}
	}
}

func TestNoMotionFlag(t *testing.T) {
	code, _, errs := runArgs(t, "--help")
	if code != 0 || !strings.Contains(errs, "--no-motion") || !strings.Contains(errs, "NO_MOTION=1") {
		t.Fatalf("help lacks --no-motion:\n%s", errs)
	}
	// The flag is known, before or after the path.
	for _, args := range [][]string{{"--no-motion", "--version"}, {"--version", "--no-motion"}} {
		if code, out, errs := runArgs(t, args...); code != 0 || !strings.HasPrefix(out, "gitstories ") {
			t.Errorf("%v: exit %d, %q %q", args, code, out, errs)
		}
	}
}
