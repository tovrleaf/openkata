package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/tovrleaf/openkata/internal/factory"
)

// runNumber runs kobo number with args. It prints the number alone on
// its last line, so a skill can read it.
func runNumber(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("kobo number", flag.ContinueOnError)
	fs.SetOutput(stderr)
	remote := fs.String("remote", "origin", "the remote that holds the reservation")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: kobo number [--remote origin]\n\n"+
			"Gives the current work item the next spec number: renames its\n"+
			"branch to <type>/NNNN-<slug> and pushes it. Prints the number.")
		fs.PrintDefaults()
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
	n, _, err := factory.Reserve(factory.Git{Dir: cwd}, *remote, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "%04d\n", n)
	return 0
}
