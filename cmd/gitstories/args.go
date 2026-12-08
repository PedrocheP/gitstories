package main

import (
	"flag"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
)

// parseArgs parses args with fs, allowing flags after the path
// (`gitstories ~/Projects --json`), and returns the positional arguments.
//
// A "--" in a flag position ends the flags: everything after it is a path.
// A "--" right after a flag that takes a value (`--email --`, `-o --`) is
// that flag's value, exactly as the flag package reads it, and does not end
// the flags.
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return positional, nil
		}
		rest := fs.Args()
		if endedWithTerminator(fs, args[:len(args)-len(rest)]) {
			return append(positional, rest...), nil // everything after "--" is a path
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
}

// endedWithTerminator says whether a successful fs.Parse that used up
// consumed stopped at a "--" end-of-flags marker. Comparing the last consumed
// argument with "--" is not enough: in `--email -- dir`, "--" is the value of
// --email. So consumed is walked the way the flag package reads it: each
// argument is a flag, the value of the flag before it, or the final "--".
func endedWithTerminator(fs *flag.FlagSet, consumed []string) bool {
	for i := 0; i < len(consumed); i++ {
		s := consumed[i]
		if s == "--" {
			return true // only ever the last one: Parse stops right after it
		}
		name := strings.TrimLeft(s, "-")
		if strings.Contains(name, "=") {
			continue // -flag=value
		}
		if f := fs.Lookup(name); f != nil && !isBoolFlag(f) {
			i++ // the next argument is this flag's value, even if it is "--"
		}
	}
	return false
}

func isBoolFlag(f *flag.Flag) bool {
	b, ok := f.Value.(interface{ IsBoolFlag() bool })
	return ok && b.IsBoolFlag()
}

// expandHome replaces a leading "~" in a path argument with home, because
// not every shell does it: PowerShell and cmd.exe pass `~\Projects` to
// native programs as typed, and a quoted '~/Projects' reaches us unexpanded
// everywhere. "~", "~/…" and, on Windows, "~\…" are expanded; "~user/…", a
// folder literally called "~x" and every other path are returned as given.
// On other systems a backslash is an ordinary file name character, so "~\x"
// is left alone there. An empty home (unknown) changes nothing.
func expandHome(p, home string, windows bool) string {
	if home == "" || p == "" || p[0] != '~' {
		return p
	}
	if p == "~" {
		return home
	}
	if p[1] == '/' || (windows && p[1] == '\\') {
		return filepath.Join(home, p[2:])
	}
	return p
}

// expandArg is expandHome with the real home folder; it only asks for it
// when p starts with "~".
func expandArg(p string) string {
	if !strings.HasPrefix(p, "~") {
		return p
	}
	home, err := userHomeDir()
	if err != nil {
		return p
	}
	return expandHome(p, home, runtime.GOOS == "windows")
}

// buildVersion is the version to print: the one set by the release build,
// else the module version Go records for `go install …@v1.2.3`, else "dev".
func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	return pickVersion(version, info, ok)
}

// pickVersion keeps v unless it is the "dev" default and info carries a real
// module version ("(devel)" is what a plain `go build` of a checkout says).
func pickVersion(v string, info *debug.BuildInfo, ok bool) string {
	if v != "dev" || !ok || info == nil {
		return v
	}
	if mv := info.Main.Version; mv != "" && mv != "(devel)" {
		return mv
	}
	return v
}
