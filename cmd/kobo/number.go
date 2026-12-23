package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/tovrleaf/openkata/internal/factory"
	hdr "github.com/tovrleaf/openkata/internal/herdr"
)

// runNumber runs kobo number with args. It prints the number alone on
// its last line, so a skill can read it.
func runNumber(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("kobo number", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: kobo number\n\n"+
			"Gives the current work item the next spec number: adds a line to\n"+
			"spec-numbers.txt on specs-index and pushes that branch as the\n"+
			"GitHub App, then renames the work branch to\n"+
			"<type>/NNNN-<slug>. Pushes nothing else. Prints the number.")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fs.Usage()
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	app, root, err := loadApp(cwd, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	g := factory.Git{Dir: root}
	push := func(args ...string) error {
		token, err := app.Token(context.Background())
		if err != nil {
			return err
		}
		return app.Push(g, token, args...)
	}
	n, branch, err := factory.Reserve(factory.Git{Dir: cwd}, "origin", push, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	worktree := cwd
	if top, err := (factory.Git{Dir: cwd}).Run("rev-parse", "--show-toplevel"); err == nil && top != "" {
		worktree = top
	}
	renameSpace(hdr.Herdr{}, worktree, branch, stderr)
	syncBoard(cwd, false, stderr)
	fmt.Fprintf(stdout, "%04d\n", n)
	return 0
}

// renameSpace renames the work item's Herdr space to the numbered
// branch, when kobo runs in Herdr. A failed rename is a warning: the
// number is reserved either way.
func renameSpace(hd hdr.Herdr, worktree, branch string, stderr io.Writer) {
	if !herdrAvailable() {
		return
	}
	if err := hd.RenameSpace(worktree, branch); err != nil {
		fmt.Fprintf(stderr, "warning: renaming the Herdr space: %v\n", err)
	}
}
