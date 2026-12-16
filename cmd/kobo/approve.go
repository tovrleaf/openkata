package main

import (
	"fmt"
	"io"
	"os"

	"github.com/tovrleaf/openkata/internal/factory"
)

// runApprove runs kobo approve with args.
func runApprove(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "Usage: kobo approve\n\n"+
			"Records that you approved the work item's plan: checks it, sets\n"+
			"the spec's status to Implementing and commits the spec folder.")
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if _, err := factory.Approve(cwd, stdout); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}
