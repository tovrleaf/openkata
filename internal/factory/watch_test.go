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
		{"✗ 3  failed its last try", "31"},
		{"! 3  boom", "31"},
		{"✓ 3  committed", "32"},
		{"★ specs/0001-x is built and verified, in round 1.", "32"},
		{"→ Opened https://example.com/pr/1. Approve it.", "32"},
		{"↻ 3  a check failed", "33"},
		{"⏸ 3  usage limit", "33"},
		{"⚠ removing old VMs: x", "33"},
		{"● Round 2: make ci.", "1"},
		{"▶ 3  try 1/3  Title", ""},
		{"task 3 failed twice", ""},
		{"error: no spec", "31"},
		{"warning: removing old VMs: x", "33"},
		{"Waiting for the usage limit to reset at 10:00.", ""},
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
