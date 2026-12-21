package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/tovrleaf/openkata/internal/factory"
)

// runWatch runs kobo watch: it follows the current run of the work item
// in the working directory and exits with its result. Ctrl+c stops the
// watch, never the run.
func runWatch(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "Usage: kobo watch\n\n"+
			"Follows the current run of this work item in color, and exits\n"+
			"with its result: 0 when the pull request is open, 1 otherwise.")
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	state, err := factory.StateDir(cwd)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	code, err := factory.Watch(ctx, state, stdout, useColor(), 500*time.Millisecond)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
	}
	return code
}

// useColor reports whether stdout is a terminal and NO_COLOR is empty.
func useColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	info, err := os.Stdout.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
