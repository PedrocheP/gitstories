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

	"github.com/charmbracelet/x/term"

	"github.com/PedrocheP/gitstories/internal/collect"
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
	var emails emailList
	fs.Var(&emails, "email", "")

	// Allow flags after the path: `gitstories ~/Projects --json`.
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}
			return 2
		}
		if fs.NArg() == 0 {
			break
		}
		rest := fs.Args()
		if consumed := args[:len(args)-len(rest)]; len(consumed) > 0 && consumed[len(consumed)-1] == "--" {
			positional = append(positional, rest...) // everything after "--" is a path
			break
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
	if *showVersion {
		fmt.Fprintln(stdout, "gitstories", version)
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
	root := "."
	if len(positional) == 1 {
		root = positional[0]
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
	theme := tui.LoadTheme(os.Getenv)
	opt := tui.Options{Root: displayPath(root, os.Getenv("HOME")), Autoplay: *autoplay, Theme: &theme}
	if err := tui.Run(ctx, r, opt); err != nil {
		fmt.Fprintln(stderr, "gitstories:", safeErr(err))
		return 1
	}
	return 0
}

// isTerminal says whether the stories can be shown on w; piped output gets
// the plain-text summary instead.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(f.Fd())
}

// displayPath is root as a person reads it: absolute, with ~ for home.
func displayPath(root, home string) string {
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	if home != "" {
		if rel, err := filepath.Rel(home, root); err == nil && rel != ".." && !strings.HasPrefix(rel, "../") {
			if rel == "." {
				return "~"
			}
			return "~" + string(filepath.Separator) + rel
		}
	}
	return root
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
