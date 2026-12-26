package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/factory"
)

func TestWatchStatusTwoRounds(t *testing.T) {
	reads, waits := 0, 0
	read := func() (statusView, error) {
		reads++
		return statusView{}, nil
	}
	wait := func(_ context.Context, d time.Duration) bool {
		waits++
		if d != 10*time.Second {
			t.Errorf("wait = %v, want 10s", d)
		}
		return waits < 2
	}
	var out, errb bytes.Buffer
	code := watchStatus(context.Background(), &out, &errb, read, false, wait)
	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	if reads != 2 {
		t.Errorf("reads = %d, want 2", reads)
	}
	if n := strings.Count(out.String(), "\033[H\033[2J"); n != 2 {
		t.Errorf("clears = %d, want 2", n)
	}
	if n := strings.Count(out.String(), "kobo status \u00b7 "); n != 2 {
		t.Errorf("titles = %d, want 2", n)
	}
	if strings.Contains(out.String(), " at ") {
		t.Errorf("title has at: %q", out.String())
	}
}

func TestWatchStatusStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	reads := 0
	read := func() (statusView, error) { reads++; return statusView{}, nil }
	wait := func(context.Context, time.Duration) bool {
		t.Error("waited after cancel")
		return true
	}
	var out, errb bytes.Buffer
	if code := watchStatus(ctx, &out, &errb, read, false, wait); code != 0 {
		t.Fatalf("code = %d", code)
	}
	if reads != 1 {
		t.Errorf("reads = %d, want 1", reads)
	}
}

func TestRunStatusUnknownArg(t *testing.T) {
	var out, errb bytes.Buffer
	if code := runStatus([]string{"--bogus"}, &out, &errb); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if !strings.Contains(errb.String(), "Usage: kobo status") {
		t.Errorf("stderr = %q", errb.String())
	}
	if code := runStatus([]string{"--watch", "x"}, &out, &errb); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
}

func testItem() factory.ItemStatus {
	return factory.ItemStatus{
		Branch: "feature/0052-x", Dir: "/w/0052-x", Phase: "building",
		PR: &factory.PR{URL: "https://example.com/pr/1", State: "OPEN"},
	}
}

func TestRenderStatusMainView(t *testing.T) {
	var out bytes.Buffer
	v := statusView{items: []factory.ItemStatus{testItem()}, board: "no card for 0052\n"}
	now := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)
	renderStatus(&out, v, now, false)
	lines := strings.Split(out.String(), "\n")
	if lines[0] != "kobo status \u00b7 15:04:05" {
		t.Errorf("title = %q", lines[0])
	}
	if !strings.Contains(lines[1], "BRANCH") || !strings.Contains(lines[1], "PULL REQUEST") {
		t.Errorf("header = %q", lines[1])
	}
	if !strings.HasSuffix(out.String(), "\nno card for 0052\n") {
		t.Errorf("board lines not last: %q", out.String())
	}
}

func TestRenderStatusWorktreeView(t *testing.T) {
	var out bytes.Buffer
	v := statusView{items: []factory.ItemStatus{testItem()}, branch: "feature/0052-x", worktree: true, board: "warning: board: x\n"}
	now := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)
	renderStatus(&out, v, now, false)
	lines := strings.Split(out.String(), "\n")
	if lines[0] != "kobo status \u00b7 0052-x \u00b7 15:04:05" {
		t.Errorf("title = %q", lines[0])
	}
	if strings.Contains(lines[1], "BRANCH") || strings.Contains(lines[1], "PULL REQUEST") || !strings.Contains(lines[1], "PHASE") {
		t.Errorf("header = %q", lines[1])
	}
	if !strings.HasSuffix(out.String(), "warning: board: x\n") {
		t.Errorf("board lines not last: %q", out.String())
	}
}

func TestRenderStatusNoItemUsesMainTitle(t *testing.T) {
	var out bytes.Buffer
	now := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)
	renderStatus(&out, statusView{}, now, false)
	if !strings.HasPrefix(out.String(), "kobo status \u00b7 15:04:05\n") {
		t.Errorf("out = %q", out.String())
	}
}

func TestWatchStatusKeepsBoardLinesNoFinalNewline(t *testing.T) {
	reads, waits := 0, 0
	read := func() (statusView, error) {
		reads++
		return statusView{items: []factory.ItemStatus{testItem()}, board: "board line\n"}, nil
	}
	wait := func(context.Context, time.Duration) bool { waits++; return waits < 2 }
	var out, errb bytes.Buffer
	watchStatus(context.Background(), &out, &errb, read, false, wait)
	rounds := strings.Split(out.String(), "\033[H\033[2J")[1:]
	if len(rounds) != 2 {
		t.Fatalf("rounds = %d", len(rounds))
	}
	for i, r := range rounds {
		if !strings.HasSuffix(r, "\nboard line") {
			t.Errorf("round %d does not end with the board line, no newline: %q", i, r)
		}
	}
}
