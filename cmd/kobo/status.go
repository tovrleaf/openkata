package main

import (
	"fmt"
	"io"
	"os"

	"github.com/tovrleaf/openkata/internal/factory"
)

// runStatus runs kobo status with args. It changes nothing.
func runStatus(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "Usage: kobo status\n\n"+
			"Lists every work item: its phase, pull request, jobs, time,\n"+
			"tokens and last commit. It changes nothing.")
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	items, err := factory.Status(cwd, factory.GH{Dir: cwd})
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	factory.PrintStatus(stdout, items)
	return 0
}
