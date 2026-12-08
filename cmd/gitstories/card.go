package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/PedrocheP/gitstories/internal/card"
	"github.com/PedrocheP/gitstories/internal/collect"
	"github.com/PedrocheP/gitstories/internal/gitlog"
	"github.com/PedrocheP/gitstories/internal/i18n"
	"github.com/PedrocheP/gitstories/internal/stats"
)

var cardTxt = i18n.CardEN

func runCard(ctx context.Context, args []string, stdout, stderr io.Writer, now time.Time) int {
	return runCardIO(ctx, args, os.Stdin, stdout, stderr, now)
}

func runCardIO(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, now time.Time) int {
	fs := flag.NewFlagSet("gitstories card", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, cardTxt.Usage) }
	year := fs.Int("year", now.Year(), "")
	outPath := fs.String("o", "", "")
	showRepos := fs.Bool("show-repos", false, "")
	inputPath := fs.String("input", "", "")
	var emails emailList
	fs.Var(&emails, "email", "")

	// Allow flags after the path: `gitstories card ~/Projects -o card.svg`.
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
			positional = append(positional, rest...)
			break
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}

	var r stats.Report
	if *inputPath != "" {
		if len(positional) > 0 {
			fmt.Fprintln(stderr, cardTxt.ErrInputWithPath)
			return 2
		}
		scanFlag := false
		fs.Visit(func(f *flag.Flag) { scanFlag = scanFlag || f.Name == "year" || f.Name == "email" })
		if scanFlag {
			fmt.Fprintln(stderr, cardTxt.ErrInputWithScan)
			return 2
		}
		rep, err := readReportInput(*inputPath, stdin)
		if err != nil {
			fmt.Fprintln(stderr, "gitstories:", safeErr(err))
			return 1
		}
		r = rep
	} else {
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
		r = res.Report
	}

	var buf bytes.Buffer
	if err := card.Render(&buf, r, card.Options{ShowRepos: *showRepos}); err != nil {
		fmt.Fprintln(stderr, "gitstories:", safeErr(err))
		return 1
	}

	if *outPath == "-" {
		if _, err := stdout.Write(buf.Bytes()); err != nil {
			fmt.Fprintln(stderr, "gitstories:", safeErr(err))
			return 1
		}
		return 0
	}

	target := *outPath
	if target == "" {
		target = fmt.Sprintf("gitstories-%d.svg", r.Year)
	}
	if err := os.WriteFile(target, buf.Bytes(), 0o644); err != nil {
		fmt.Fprintf(stderr, "gitstories: "+cardTxt.ErrWriteFile+"\n", safe(target), safeErr(err))
		return 1
	}
	fmt.Fprintf(stdout, cardTxt.WroteCard+"\n", safe(target))
	return 0
}

func readReportInput(path string, stdin io.Reader) (stats.Report, error) {
	var r stats.Report
	var src io.Reader
	if path == "-" {
		src = stdin
	} else {
		f, err := os.Open(path)
		if err != nil {
			return r, fmt.Errorf(cardTxt.ErrReadInput, err)
		}
		defer f.Close()
		src = f
	}
	data, err := io.ReadAll(src)
	if err != nil {
		return r, fmt.Errorf(cardTxt.ErrReadInput, err)
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return r, fmt.Errorf(cardTxt.ErrParseInput, err)
	}
	if r.SchemaVersion != stats.SchemaVersion {
		return r, fmt.Errorf(cardTxt.ErrBadSchema, r.SchemaVersion, stats.SchemaVersion)
	}
	return r, nil
}
