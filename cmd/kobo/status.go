package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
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
	"worktree it lists only that item, with no BRANCH or PULL REQUEST\n" +
	"column, and the title gives the item's branch. When factory.board\n" +
	"is set, it also syncs the cards of the board and prints its lines\n" +
	"after the table. --watch redraws the table every 10 seconds until\n" +
	"you stop it, and syncs once a minute."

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
	var cache boardCache
	read := func() (statusView, error) {
		items, err := factory.Status(cwd, factory.GH{Dir: cwd})
		if err != nil {
			return statusView{}, err
		}
		lines := cache.lines(watch, time.Now(), func(w io.Writer) {
			syncItems(cwd, items, w)
		})
		v := statusView{items: items, board: lines}
		if main, err := factory.MainCheckout(cwd); err == nil && !main && len(items) == 1 {
			v.branch = items[0].Branch
			v.worktree = true
		}
		return v, nil
	}
	if watch {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		return watchStatus(ctx, stdout, stderr, read, useColor(), waitFor)
	}
	v, err := read()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	renderStatus(stdout, v, time.Now(), useColor())
	return 0
}

// boardCache keeps the lines of the last board sync.
type boardCache struct {
	last  time.Time
	board string
}

// lines runs sync when watch is false or boardInterval has passed since
// the last sync, and keeps what it wrote. Other rounds return the kept
// lines.
func (c *boardCache) lines(watch bool, now time.Time, sync func(io.Writer)) string {
	if !watch || now.Sub(c.last) >= boardInterval {
		c.last = now
		var buf bytes.Buffer
		sync(&buf)
		c.board = buf.String()
	}
	return c.board
}

// statusView is what one round of kobo status prints.
type statusView struct {
	items []factory.ItemStatus
	// branch is the work item's branch in its worktree, else empty.
	branch string
	// worktree says the view is a work item's worktree, with one item.
	worktree bool
	// board holds the lines of the last board sync.
	board string
}

// renderStatus writes the title, the table of the view, then the board
// lines. Each line ends with a newline.
func renderStatus(w io.Writer, v statusView, now time.Time, color bool) {
	fmt.Fprintln(w, factory.StatusTitle(v.branch, now))
	if v.worktree && len(v.items) == 1 {
		factory.PrintItemStatus(w, v.items[0], color)
	} else {
		factory.PrintStatus(w, v.items, color)
	}
	fmt.Fprint(w, v.board)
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
// prints the error and the loop goes on. A round ends with no newline,
// so its last line fits a pane of that many rows.
func watchStatus(ctx context.Context, stdout, stderr io.Writer,
	read func() (statusView, error), color bool,
	wait func(context.Context, time.Duration) bool) int {
	for {
		v, err := read()
		fmt.Fprint(stdout, "\033[H\033[2J")
		if err != nil {
			fmt.Fprintln(stdout, factory.StatusTitle("", time.Now()))
			fmt.Fprintf(stderr, "error: %v\n", err)
		} else {
			var buf bytes.Buffer
			renderStatus(&buf, v, time.Now(), color)
			fmt.Fprint(stdout, strings.TrimRight(buf.String(), "\n"))
		}
		if ctx.Err() != nil || !wait(ctx, watchInterval) {
			return 0
		}
	}
}
