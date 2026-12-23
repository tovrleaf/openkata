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

// watchInterval is the wait between two rounds of kobo status --watch.
const watchInterval = 10 * time.Second

const statusUsage = "Usage: kobo status [--watch]\n\n" +
	"Lists a work item's phase, pull request, jobs, time and tokens.\n" +
	"In the main checkout it lists every work item. In a work item's\n" +
	"worktree it lists only that item. It changes nothing. --watch\n" +
	"redraws the table every 10 seconds until you stop it."

// runStatus runs kobo status with args. It changes nothing.
func runStatus(args []string, stdout, stderr io.Writer) int {
	watch := false
	switch {
	case len(args) == 0:
	case len(args) == 1 && args[0] == "--watch":
		watch = true
	default:
		fmt.Fprintln(stderr, statusUsage)
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	read := func() ([]factory.ItemStatus, error) {
		return factory.Status(cwd, factory.GH{Dir: cwd})
	}
	if watch {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		return watchStatus(ctx, stdout, stderr, read, useColor(), waitFor)
	}
	items, err := read()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	factory.PrintStatus(stdout, items, useColor())
	return 0
}

// waitFor waits d or until ctx ends. It reports whether ctx is still live.
func waitFor(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// watchStatus draws the status each round until ctx ends. A failed read
// prints the error and the loop goes on.
func watchStatus(ctx context.Context, stdout, stderr io.Writer,
	read func() ([]factory.ItemStatus, error), color bool,
	wait func(context.Context, time.Duration) bool) int {
	for {
		items, err := read()
		fmt.Fprint(stdout, "\033[H\033[2J")
		fmt.Fprintf(stdout, "kobo status at %s\n", time.Now().Format("15:04:05"))
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
		} else {
			factory.PrintStatus(stdout, items, color)
		}
		if ctx.Err() != nil || !wait(ctx, watchInterval) {
			return 0
		}
	}
}
