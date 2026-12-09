// Command gitstories shows your year in git.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"

	"github.com/PedrocheP/gitstories/internal/collect"
	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/gitlog"
	"github.com/PedrocheP/gitstories/internal/i18n"
	"github.com/PedrocheP/gitstories/internal/stats"
	"github.com/PedrocheP/gitstories/internal/tui"
)

// version is set by the release build (-ldflags "-X main.version=…").
var version = "dev"

var txt = i18n.EN

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr, time.Now()))
}

type emailList []string

func (e *emailList) String() string     { return strings.Join(*e, ",") }
func (e *emailList) Set(v string) error { *e = append(*e, v); return nil }

func run(ctx context.Context, args []string, stdout, stderr io.Writer, now time.Time) int {
	if len(args) > 0 && args[0] == "card" {
		return runCard(ctx, args[1:], stdout, stderr, now)
	}
	fs := flag.NewFlagSet("gitstories", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, txt.Usage) }
	year := fs.Int("year", now.Year(), "")
	asJSON := fs.Bool("json", false, "")
	showVersion := fs.Bool("version", false, "")
	autoplay := fs.Bool("autoplay", false, "")
	noMotion := fs.Bool("no-motion", false, "")
	themeFlag := fs.String("theme", "", "")
	var emails emailList
	fs.Var(&emails, "email", "")

	// Allow flags after the path: `gitstories ~/Projects --json`.
	positional, err := parseArgs(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, "gitstories", buildVersion())
		return 0
	}
	if len(positional) > 1 {
		fs.Usage()
		return 2
	}
	if *year < 1970 || *year > 9999 {
		fmt.Fprintln(stderr, txt.ErrBadYear)
		return 2
	}
	themeChoice, msg := chooseTheme(*themeFlag, os.Getenv)
	if msg != "" {
		fmt.Fprintln(stderr, msg)
		return 2
	}
	root := "."
	if len(positional) == 1 {
		root = expandArg(positional[0])
	}
	if msg := checkRoot(root); msg != "" {
		fmt.Fprintln(stderr, msg)
		return 1
	}

	res, err := collect.Run(ctx, collect.Options{Root: root, Year: *year, Emails: emails})
	for _, w := range res.Warnings {
		fmt.Fprintf(stderr, txt.Warning+"\n", safe(w))
	}
	switch {
	case errors.Is(err, gitlog.ErrNoGit):
		fmt.Fprintln(stderr, txt.ErrNoGit)
		return 1
	case errors.Is(err, collect.ErrNoIdentity):
		fmt.Fprintln(stderr, txt.ErrNoIdent)
		return 1
	case err != nil:
		fmt.Fprintln(stderr, "gitstories:", safeErr(err))
		return 1
	}

	r := res.Report
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(r); err != nil {
			fmt.Fprintln(stderr, "gitstories:", safeErr(err))
			return 1
		}
		return 0
	}
	if r.Totals.Commits == 0 || !isTerminal(stdout) {
		printSummary(stdout, r, root)
		return 0
	}
	motion := motionFor(*noMotion, os.Getenv)
	// The same detection Bubble Tea makes for the stories' output.
	rich := fx.FromColorProfile(colorprofile.Detect(stdout, os.Environ())).Rich()
	theme, light := tui.PickTheme(themeChoice, os.Getenv, motion, rich)
	home, _ := userHomeDir() // USERPROFILE on Windows, where $HOME is usually unset
	opt := tui.Options{Root: displayPath(root, home), Autoplay: *autoplay, Theme: &theme,
		LightTheme: light, Motion: motion}
	if err := tui.Run(ctx, r, opt); err != nil {
		fmt.Fprintln(stderr, "gitstories:", safeErr(err))
		return 1
	}
	return 0
}

// motionFor is how much moves on screen: nothing with --no-motion or when
// GITSTORIES_NO_MOTION or NO_MOTION is set to anything; everything else.
func motionFor(noMotion bool, getenv func(string) string) tui.Motion {
	if noMotion || getenv("GITSTORIES_NO_MOTION") != "" || getenv("NO_MOTION") != "" {
		return tui.MotionOff
	}
	return tui.MotionFull
}

// chooseTheme is the theme asked for: --theme when given, else
// GITSTORIES_THEME, else auto. msg says what is wrong with a bad value.
func chooseTheme(flagValue string, getenv func(string) string) (choice, msg string) {
	name, value := "--theme", flagValue
	if strings.TrimSpace(value) == "" {
		name, value = "GITSTORIES_THEME", getenv("GITSTORIES_THEME")
	}
	choice, ok := tui.ParseThemeChoice(value)
	if !ok {
		return "", fmt.Sprintf(txt.ErrBadTheme, name, value)
	}
	return choice, ""
}

// isTerminal says whether the stories can be shown on w; piped output gets
// the plain-text summary instead.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(f.Fd())
}

// displayPath is root as a person reads it: absolute, with ~ for home
// ("~/Projects", or `~\Projects` on Windows). Outside home it stays absolute.
func displayPath(root, home string) string {
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	if home == "" {
		return root
	}
	if abs, err := filepath.Abs(home); err == nil {
		home = abs
	}
	rel, err := filepath.Rel(home, root) // case-insensitive on Windows
	if err != nil || isOutside(rel, filepath.Separator) {
		return root // another drive on Windows, or above/beside home
	}
	if rel == "." {
		return "~"
	}
	return "~" + string(filepath.Separator) + rel
}

// isOutside says whether rel, a filepath.Rel result that uses sep, climbs
// out of its base: ".." or "../x" (`..\x` on Windows). A folder whose name
// merely starts with two dots ("..config") is inside.
func isOutside(rel string, sep byte) bool {
	return rel == ".." || strings.HasPrefix(rel, ".."+string(sep))
}

// printSummary is the plain-text output when stdout is not a terminal.
func printSummary(w io.Writer, r stats.Report, root string) {
	if r.Totals.Commits == 0 {
		printNothingFound(w, r, root)
		return
	}
	fmt.Fprintf(w, txt.SummaryTitle+"\n", r.Year)
	l := txt.SummaryLines
	// "across N projects" are the ones with commits this year (r.Projects);
	// r.Scan.Projects also counts the inactive ones found on disk.
	fmt.Fprintf(w, l[0]+"\n", r.Totals.Commits, r.Totals.ActiveDays, len(r.Projects), r.Scan.Repos)
	fmt.Fprintf(w, l[1]+"\n", r.LongestStreak.Days)
	fmt.Fprintf(w, l[2]+"\n", r.Totals.LinesAdded, r.Totals.LinesDeleted)
	fmt.Fprintf(w, l[3]+"\n", txt.Personas[r.Persona.ID])
}
