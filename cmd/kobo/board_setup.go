package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/tovrleaf/openkata/internal/board"
	"github.com/tovrleaf/openkata/internal/factory"
)

// runBoardSetup runs kobo board setup.
func runBoardSetup(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("kobo board setup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dry := fs.Bool("dry-run", false, "print the plan and change nothing")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: kobo board setup [--dry-run]\n\n"+
			"Makes the project's fields and views match kobo's layout.\n"+
			"It asks before each delete.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fs.Usage()
		return 2
	}
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "kobo board: %v\n", err)
		return 1
	}
	g := factory.Git{Dir: wd}
	root, err := g.Run("rev-parse", "--show-toplevel")
	if err != nil {
		fmt.Fprintf(stderr, "kobo board: %v\n", err)
		return 1
	}
	b := boardClient(root, stderr)
	if b == nil {
		fmt.Fprintln(stderr, "kobo board: factory.board is not set in openkata.yaml, or gh is missing")
		return 1
	}
	layout := factory.BoardLayout
	layout.Repo = ""
	if url, err := g.Run("remote", "get-url", "origin"); err == nil {
		layout.Repo = repoOf(url)
	}
	var in *bufio.Reader
	if info, err := os.Stdin.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
		in = bufio.NewReader(os.Stdin)
	}
	if err := boardSetup(b, layout, *dry, in, stdout); err != nil {
		fmt.Fprintf(stderr, "kobo board: %v\n", err)
		return 1
	}
	return 0
}

var repoURL = regexp.MustCompile(`github\.com[:/]([^/\s]+)/([^/\s]+?)(?:\.git)?/?$`)

// repoOf returns owner/name from a GitHub remote URL, or "".
func repoOf(url string) string {
	m := repoURL.FindStringSubmatch(strings.TrimSpace(url))
	if m == nil {
		return ""
	}
	return m[1] + "/" + m[2]
}

// boardSetup makes the project match the layout. in is the terminal,
// or nil when there is none: then it deletes nothing.
func boardSetup(s board.Setup, l board.Layout, dry bool, in *bufio.Reader, out io.Writer) error {
	ctx := context.Background()
	p, err := s.Project(ctx)
	if err != nil {
		return fmt.Errorf("cannot read the project: %w", err)
	}
	plan, err := board.PlanSetup(p, l)
	if err != nil {
		return err
	}
	if dry {
		for _, c := range plan.Changes {
			fmt.Fprintf(out, "Would %s\n", c.Desc)
		}
		for _, c := range plan.Deletes {
			fmt.Fprintf(out, "Would ask to %s\n", c.Desc)
		}
		printWeb(out, plan.Web)
		if plan.Empty() && len(plan.Web) == 0 {
			fmt.Fprintln(out, "The board matches the layout.")
		}
		return nil
	}
	for _, c := range plan.Changes {
		if err := c.Do(ctx, s); err != nil {
			return fmt.Errorf("%s: %w", c.Desc, err)
		}
		fmt.Fprintf(out, "Did: %s\n", c.Desc)
	}
	for _, c := range plan.Deletes {
		if in == nil {
			fmt.Fprintf(out, "Not deleted, no terminal to ask on: %s\n", c.Desc)
			continue
		}
		fmt.Fprintf(out, "%s? [y/N] ", c.Desc)
		line, _ := in.ReadString('\n')
		if strings.TrimSpace(line) != "y" {
			fmt.Fprintln(out, "Kept.")
			continue
		}
		if err := c.Do(ctx, s); err != nil {
			return fmt.Errorf("%s: %w", c.Desc, err)
		}
		fmt.Fprintf(out, "Did: %s\n", c.Desc)
	}
	// Read the project again, so the web steps match what it is now.
	if len(plan.Changes) > 0 || len(plan.Deletes) > 0 {
		if p, err = s.Project(ctx); err != nil {
			return err
		}
		if plan, err = board.PlanSetup(p, l); err != nil {
			return err
		}
	}
	printWeb(out, plan.Web)
	if plan.Empty() && len(plan.Web) == 0 {
		fmt.Fprintln(out, "The board matches the layout.")
	}
	return nil
}

func printWeb(out io.Writer, steps []string) {
	if len(steps) == 0 {
		return
	}
	fmt.Fprintln(out, "Steps left for the web page:")
	for _, st := range steps {
		fmt.Fprintf(out, "- %s\n", st)
	}
}
