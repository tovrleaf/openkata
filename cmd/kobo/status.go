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

// boardInterval is the least wait between two board syncs of
// kobo status --watch.
const boardInterval = time.Minute

const statusUsage = "Usage: kobo status [--watch]\n\n" +
	"Lists a work item's phase, pull request, jobs, time and tokens.\n" +
	"In the main checkout it lists every work item. In a work item's\n" +
	"worktree it lists only that item. When factory.board is set, it\n" +
	"also syncs the cards of the board. --watch redraws the table\n" +
	"every 10 seconds until you stop it, and syncs once a minute."

// runStatus runs kobo status with args. It changes only the board.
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
	var last time.Time
	read := func() ([]factory.ItemStatus, error) {
		items, err := factory.Status(cwd, factory.GH{Dir: cwd})
		if err == nil && (!watch || time.Since(last) >= boardInterval) {
			last = time.Now()
			syncItems(cwd, items, stderr)
		}
		return items, err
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

// syncItems syncs the card of each numbered work item, then moves the
// cards of merged pull requests. It does nothing without a board.
func syncItems(cwd string, items []factory.ItemStatus, stderr io.Writer) {
	root, err := factory.Git{Dir: cwd}.Run("rev-parse", "--show-toplevel")
	if err != nil {
		return
	}
	b := boardClient(root, stderr)
	if b == nil {
		return
	}
	for _, it := range items {
		factory.SyncCard(it.Dir, b, factory.GH{Dir: it.Dir}, false, stderr)
	}
	factory.SyncMerged(b, func(url string) (*factory.PR, error) {
		return factory.ViewPR(cwd, url)
	}, stderr)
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
