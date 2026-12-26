package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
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

func TestBoardCacheKeepsLinesBetweenWatchRounds(t *testing.T) {
	var c boardCache
	syncs := 0
	sync := func(w io.Writer) { syncs++; fmt.Fprintf(w, "sync %d\n", syncs) }
	t0 := time.Date(2026, 1, 2, 15, 0, 0, 0, time.UTC)
	if got := c.lines(true, t0, sync); got != "sync 1\n" {
		t.Errorf("round 1 = %q", got)
	}
	if got := c.lines(true, t0.Add(10*time.Second), sync); got != "sync 1\n" || syncs != 1 {
		t.Errorf("round 2 = %q, syncs = %d", got, syncs)
	}
	if got := c.lines(true, t0.Add(boardInterval), sync); got != "sync 2\n" {
		t.Errorf("round 3 = %q", got)
	}
	if got := c.lines(false, t0.Add(boardInterval), sync); got != "sync 3\n" {
		t.Errorf("no watch = %q", got)
	}
}

func TestWatchStatusWorktreeTitle(t *testing.T) {
	read := func() (statusView, error) {
		return statusView{items: []factory.ItemStatus{testItem()}, branch: "feature/0052-x", worktree: true}, nil
	}
	var out, errb bytes.Buffer
	watchStatus(context.Background(), &out, &errb, read, false,
		func(context.Context, time.Duration) bool { return false })
	rounds := strings.Split(out.String(), "\033[H\033[2J")
	if !strings.HasPrefix(rounds[1], "kobo status · 0052-x · ") {
		t.Errorf("title = %q", rounds[1])
	}
	if strings.Contains(rounds[1], "PULL REQUEST") {
		t.Errorf("worktree view has the main columns: %q", rounds[1])
	}
}

// statusRepo makes a repository with one commit and a work item's
// worktree on branch feat/0052-x. It returns both folders.
func statusRepo(t *testing.T) (main, tree string) {
	t.Helper()
	main = gitRepo(t)
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir,
			"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Skipf("git %v: %v: %s", args, err, out)
		}
	}
	run(main, "commit", "-q", "--allow-empty", "-m", "init")
	tree = filepath.Join(filepath.Dir(main), filepath.Base(main)+"-wt")
	run(main, "worktree", "add", "-q", "-b", "feat/0052-x", tree)
	real, err := filepath.EvalSymlinks(tree)
	if err != nil {
		t.Fatal(err)
	}
	return main, real
}

func statusFrom(t *testing.T, dir string) string {
	t.Helper()
	t.Chdir(dir)
	var out, errb bytes.Buffer
	if code := runStatus(nil, &out, &errb); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errb.String())
	}
	return out.String()
}

func TestRunStatusWorktreeView(t *testing.T) {
	main, tree := statusRepo(t)
	got := statusFrom(t, tree)
	lines := strings.Split(got, "\n")
	if !strings.HasPrefix(lines[0], "kobo status · 0052-x · ") {
		t.Errorf("title = %q", lines[0])
	}
	if strings.Contains(lines[1], "BRANCH") {
		t.Errorf("header has a BRANCH column: %q", lines[1])
	}
	full := statusFrom(t, main)
	first := strings.Split(full, "\n")[0]
	if strings.Contains(first, "0052-x") {
		t.Errorf("main title names a branch: %q", first)
	}
	if !strings.Contains(full, "BRANCH") {
		t.Errorf("main checkout lacks the BRANCH column:\n%s", full)
	}
}
