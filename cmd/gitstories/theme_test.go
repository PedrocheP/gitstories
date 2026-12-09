package main

import (
	"strings"
	"testing"

	"github.com/PedrocheP/gitstories/internal/tui"
)

// TestChooseTheme: --theme wins over GITSTORIES_THEME, which wins over
// auto; a bad value says where it came from and lists the valid ones.
func TestChooseTheme(t *testing.T) {
	env := func(v string) func(string) string {
		return func(k string) string {
			if k == "GITSTORIES_THEME" {
				return v
			}
			return ""
		}
	}
	for _, tc := range []struct {
		flag, env, want, errHas string
	}{
		{"", "", tui.ThemeAuto, ""},
		{"", "light", tui.ThemeLight, ""},
		{"", " ANSI ", tui.ThemeANSI, ""},
		{"dark", "light", tui.ThemeDark, ""},
		{"auto", "ansi", tui.ThemeAuto, ""}, // an explicit auto beats the variable
		{"Light", "", tui.ThemeLight, ""},
		{"ansi", "bogus", tui.ThemeANSI, ""}, // the flag wins: the variable is not read
		{"bogus", "", "", "--theme"},
		{"bogus", "dark", "", "--theme"},
		{"", "solarized", "", "GITSTORIES_THEME"},
	} {
		got, msg := chooseTheme(tc.flag, env(tc.env))
		if tc.errHas == "" {
			if got != tc.want || msg != "" {
				t.Errorf("flag %q env %q: %q %q, want %q", tc.flag, tc.env, got, msg, tc.want)
			}
			continue
		}
		if got != "" || !strings.HasPrefix(msg, tc.errHas+" must be") {
			t.Errorf("flag %q env %q: %q %q, want an error about %s", tc.flag, tc.env, got, msg, tc.errHas)
		}
		for _, v := range tui.ThemeChoices {
			if !strings.Contains(msg, v) {
				t.Errorf("error %q does not list %q", msg, v)
			}
		}
	}
}

func TestThemeFlag(t *testing.T) {
	code, _, errs := runArgs(t, "--help")
	if code != 0 || !strings.Contains(errs, "--theme NAME") || !strings.Contains(errs, "GITSTORIES_THEME") {
		t.Fatalf("help lacks --theme:\n%s", errs)
	}
	for _, v := range tui.ThemeChoices {
		if !strings.Contains(errs, v) {
			t.Errorf("help does not name %q", v)
		}
	}
	code, out, errs := runArgs(t, "--theme", "neon", t.TempDir())
	if code != 2 || out != "" || errs != "--theme must be auto, ansi, dark or light (got \"neon\").\n" {
		t.Fatalf("bad --theme: exit %d, %q %q", code, out, errs)
	}
	t.Setenv("GITSTORIES_THEME", "neon")
	code, _, errs = runArgs(t, t.TempDir())
	if code != 2 || !strings.HasPrefix(errs, "GITSTORIES_THEME must be auto, ansi, dark or light") {
		t.Fatalf("bad GITSTORIES_THEME: exit %d, %q", code, errs)
	}
	// Valid values, before or after the path, in any case.
	t.Setenv("GITSTORIES_THEME", "")
	for _, args := range [][]string{{"--theme", "dark", "--version"}, {"--version", "--theme=LIGHT"}, {"-theme", "ansi", "--version"}} {
		if code, out, errs := runArgs(t, args...); code != 0 || !strings.HasPrefix(out, "gitstories ") {
			t.Errorf("%v: exit %d, %q %q", args, code, out, errs)
		}
	}
}
