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

const watchUsage = "Usage: kobo watch\n\n" +
	"In a work item's worktree, follows the current run of that item\n" +
	"in color, and exits with its result: 0 when the pull request is\n" +
	"open, 1 otherwise. In the main checkout, follows the run of every\n" +
	"work item, with each line after its branch, until you press ctrl+c."

// runWatch runs kobo watch. In a work item's worktree it follows the
// current run and exits with its result. In the main checkout it
// follows every run until ctrl+c. Ctrl+c stops the watch, never a run.
func runWatch(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, watchUsage)
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	main, err := factory.MainCheckout(cwd)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if main {
		code, err := factory.WatchAll(ctx, cwd, stdout, useColor(), 500*time.Millisecond)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
		}
		return code
	}
	state, err := factory.StateDir(cwd)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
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
