package factory

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPaint(t *testing.T) {
	tests := []struct {
		line, code string
	}{
		{"error: no spec", "31"},
		{"task 3: failed its last try", "31"},
		{"task 3: a check failed; it runs again", "31"},
		{"task 3: stopped by the usage limit until 10:00 Mon", "31"},
		{"The verifier found 2 problems. See x.", "31"},
		{"make ci failed. See x.", "31"},
		{"task 3: committed", "32"},
		{"specs/0001-x passed verification at this commit, so the pull request is next.", "32"},
		{"The reviewer found no problem.", "32"},
		{"specs/0001-x is built and verified, in round 1.", "32"},
		{"Opened https://example.com/pr/1. Approve it.", "32"},
		{"warning: removing old VMs: x", "33"},
		{"Waiting for the usage limit to reset at 10:00.", "33"},
		{"The builder hit a rate limit. Trying again in 1m.", "33"},
		{"task 3: did not apply to the new HEAD; it runs again on it", "33"},
		{"Building specs/0001-x: 3 tasks, 2 at a time, with a b.", "1"},
		{"Round 2: make ci.", "1"},
		{"task 3: try 1 of 3: Title", ""},
	}
	for _, tt := range tests {
		want := tt.line
		if tt.code != "" {
			want = "\x1b[" + tt.code + "m" + tt.line + "\x1b[0m"
		}
		if got := Paint(tt.line, true); got != want {
			t.Errorf("Paint(%q) = %q, want %q", tt.line, got, want)
		}
		if got := Paint(tt.line, false); got != tt.line {
			t.Errorf("Paint(%q, false) = %q", tt.line, got)
		}
	}
}

func TestResult(t *testing.T) {
	tests := []struct {
		run  Run
		text string
		code int
	}{
		{Run{Stage: StageDone, PullRequest: "https://x/1"}, "the pull request is open: https://x/1", 0},
		{Run{Stage: StageFailed, Stopped: "task 1 failed"}, "it failed: task 1 failed", 1},
		{Run{Stage: StageBuilding}, "it stopped without a result (stage building)", 1},
	}
	for _, tt := range tests {
		text, code := Result(&tt.run)
		if text != tt.text || code != tt.code {
			t.Errorf("Result(%v) = %q, %d", tt.run.Stage, text, code)
		}
	}
}

func TestWatchNeverRan(t *testing.T) {
	var out bytes.Buffer
	code, err := Watch(context.Background(), t.TempDir(), &out, false, time.Millisecond)
	if err != nil || code != 1 || out.String() != "This work item has not run yet.\n" {
		t.Errorf("got %d, %v, %q", code, err, out.String())
	}
}

// lockedBuffer is safe for the writer and the test to share.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func TestWatch(t *testing.T) {
	state := t.TempDir()
	logPath := filepath.Join(state, RunLog)
	old := "old run line\n"
	if err := os.WriteFile(logPath, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	run := &Run{Stage: StageBuilding, LogOffset: int64(len(old))}
	if err := run.Save(state); err != nil {
		t.Fatal(err)
	}
	// Hold the lock from this process, as a running kobo run would.
	ok, err := lockRun(state)
	if err != nil || !ok {
		t.Fatalf("lockRun: %v, %v", ok, err)
	}
	appendLog := func(s string) {
		f, err := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Error(err)
			return
		}
		defer f.Close()
		f.WriteString(s)
	}
	appendLog("first line\npart")

	out := &lockedBuffer{}
	type res struct {
		code int
		err  error
	}
	done := make(chan res, 1)
	go func() {
		code, err := Watch(context.Background(), state, out, false, 5*time.Millisecond)
		done <- res{code, err}
	}()

	waitFor := func(want string) {
		t.Helper()
		for i := 0; i < 400; i++ {
			if strings.Contains(out.String(), want) {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("output %q lacks %q", out.String(), want)
	}
	waitFor("first line\n")
	if strings.Contains(out.String(), "part") {
		t.Errorf("printed a part line: %q", out.String())
	}
	appendLog(" line\n")
	waitFor("part line\n")

	run.Stage, run.PullRequest = StageDone, "https://x/1"
	if err := run.Save(state); err != nil {
		t.Fatal(err)
	}
	appendLog("last line\n")
	heldMu.Lock()
	f := held[state]
	delete(held, state)
	heldMu.Unlock()
	f.Close() // frees the lock

	r := <-done
	want := "first line\npart line\nlast line\nThe run ended: the pull request is open: https://x/1\n"
	if r.err != nil || r.code != 0 || out.String() != want {
		t.Errorf("got %d, %v, %q; want %q", r.code, r.err, out.String(), want)
	}
}

func TestWatchFailedAfterEnd(t *testing.T) {
	state := t.TempDir()
	run := &Run{Stage: StageFailed, Stopped: "task 2 failed"}
	if err := run.Save(state); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code, err := Watch(context.Background(), state, &out, true, time.Millisecond)
	if err != nil || code != 1 || !strings.Contains(out.String(), "\x1b[31mThe run ended: it failed: task 2 failed") {
		t.Errorf("got %d, %v, %q", code, err, out.String())
	}
}

// startRun saves a run in state with its log offset after the old log,
// and holds the run's lock, as a running kobo run would.
func startRun(t *testing.T, state, old string) {
	t.Helper()
	if err := os.MkdirAll(state, 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(state, RunLog)
	if err := os.WriteFile(logPath, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	run := &Run{Stage: StageBuilding, LogOffset: int64(len(old))}
	if err := run.Save(state); err != nil {
		t.Fatal(err)
	}
	if ok, err := lockRun(state); err != nil || !ok {
		t.Fatalf("lockRun: %v, %v", ok, err)
	}
}

// endRun frees the run's lock and saves its end stage.
func endRun(t *testing.T, state, stage string) {
	t.Helper()
	run, err := LoadRun(state)
	if err != nil || run == nil {
		t.Fatalf("LoadRun: %v, %v", run, err)
	}
	run.Stage, run.PullRequest = stage, "https://x/1"
	if stage == StageFailed {
		run.Stopped = "task 1 failed"
	}
	if err := run.Save(state); err != nil {
		t.Fatal(err)
	}
	heldMu.Lock()
	f := held[state]
	delete(held, state)
	heldMu.Unlock()
	f.Close()
}

func appendTo(t *testing.T, state, s string) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(state, RunLog), os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	f.WriteString(s)
}

func TestWatchAll(t *testing.T) {
	root := mainRepo(t)
	a, err := New(root, "Item a", "a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(root, "Item b", "b")
	if err != nil {
		t.Fatal(err)
	}
	stateA, _ := StateDir(a.Dir)
	stateB, _ := StateDir(b.Dir)

	out := &lockedBuffer{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan int, 1)
	go func() {
		code, err := WatchAll(ctx, root, out, true, 5*time.Millisecond)
		if err != nil {
			t.Error(err)
		}
		done <- code
	}()
	waitFor := func(want string) {
		t.Helper()
		for i := 0; i < 400; i++ {
			if strings.Contains(out.String(), want) {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("output %q lacks %q", out.String(), want)
	}
	count := func(want string) int { return strings.Count(out.String(), want) }

	waitFor("\x1b[33mWaiting for a work item to run.\x1b[0m\n")

	// Two runs at once, and the second starts after the watch did.
	startRun(t, stateA, "old a\n")
	appendTo(t, stateA, "hello from a\n")
	waitFor("feature/a: hello from a\n")
	startRun(t, stateB, "old b\n")
	appendTo(t, stateB, "task 1: committed\n")
	waitFor("feature/b: \x1b[32mtask 1: committed\x1b[0m\n")
	if strings.Contains(out.String(), "old") {
		t.Errorf("printed an old line: %q", out.String())
	}
	if count("Waiting") != 1 {
		t.Errorf("waiting lines = %d, want 1", count("Waiting"))
	}

	// A ends while B runs: no waiting line yet.
	appendTo(t, stateA, "last a\n")
	endRun(t, stateA, StageDone)
	waitFor("feature/a: \x1b[32mThe run ended: the pull request is open: https://x/1\x1b[0m\n")
	if !strings.Contains(out.String(), "feature/a: last a\n") {
		t.Errorf("lacks the last line of a: %q", out.String())
	}
	if count("Waiting") != 1 {
		t.Errorf("waiting lines = %d, want 1", count("Waiting"))
	}

	// B ends: nothing runs, so it waits again.
	endRun(t, stateB, StageFailed)
	waitFor("feature/b: \x1b[31mThe run ended: it failed: task 1 failed\x1b[0m\n")
	for i := 0; count("Waiting") < 2 && i < 400; i++ {
		time.Sleep(5 * time.Millisecond)
	}
	if count("Waiting") != 2 {
		t.Errorf("waiting lines = %d, want 2", count("Waiting"))
	}

	// A runs again: the new run is followed.
	startRun(t, stateA, "old a\nnew\n")
	appendTo(t, stateA, "again a\n")
	waitFor("feature/a: again a\n")
	if strings.Contains(out.String(), "feature/a: new") {
		t.Errorf("printed a line of the earlier run: %q", out.String())
	}

	cancel()
	select {
	case code := <-done:
		if code != 130 {
			t.Errorf("code = %d, want 130", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("WatchAll did not return")
	}
	endRun(t, stateA, StageDone)
}
