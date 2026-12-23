package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/factory"
	hd "github.com/tovrleaf/openkata/internal/herdr"
)

func gitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Skipf("git init: %v: %s", err, out)
	}
	// git reports the real path, such as /private/var on macOS where
	// the temp folder is under the /var link. kobo approve looks up
	// panes by that path.
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

func fakeApprover() (*approver, *[]string) {
	var started []string
	a := &approver{
		build: func(string) ([]byte, error) { return nil, nil },
		start: func(d, bin string) (string, error) {
			started = append(started, bin)
			return "", nil
		},
		running:   func(string) bool { return true },
		available: func() bool { return false },
		wait:      time.Millisecond,
		poll:      time.Millisecond,
	}
	return a, &started
}

func TestFollowBuildFails(t *testing.T) {
	dir := gitRepo(t)
	a, started := fakeApprover()
	a.build = func(string) ([]byte, error) { return []byte("syntax error"), errors.New("exit 1") }
	var out, errOut bytes.Buffer
	if code := a.follow(dir, &out, &errOut); code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if len(*started) != 0 {
		t.Errorf("started %v after a failed build", *started)
	}
	for _, want := range []string{"syntax error", "The plan is approved and committed. Start the build with: kobo run"} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("stderr lacks %q: %s", want, errOut.String())
		}
	}
}

func TestFollowStartsMainBinary(t *testing.T) {
	dir := gitRepo(t)
	a, started := fakeApprover()
	var out, errOut bytes.Buffer
	if code := a.follow(dir, &out, &errOut); code != 0 {
		t.Fatalf("code = %d: %s", code, errOut.String())
	}
	if len(*started) != 1 {
		t.Fatalf("started %v", *started)
	}
	want, _ := filepath.EvalSymlinks(dir)
	got, _ := filepath.EvalSymlinks(filepath.Dir(filepath.Dir((*started)[0])))
	if got != want || filepath.Base((*started)[0]) != "kobo" {
		t.Errorf("started %v, want %s/bin/kobo", *started, want)
	}
	if !strings.Contains(out.String(), "Follow it with: kobo watch") || strings.Contains(out.String(), "tail -f") {
		t.Errorf("stdout = %q", out.String())
	}
}

func TestFollowFailsWhenLockNotTaken(t *testing.T) {
	dir := gitRepo(t)
	a, _ := fakeApprover()
	a.running = func(string) bool { return false }
	var out, errOut bytes.Buffer
	if code := a.follow(dir, &out, &errOut); code != 1 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(errOut.String(), "did not start") || strings.Contains(out.String(), "watch") {
		t.Errorf("stdout = %q, stderr = %q", out.String(), errOut.String())
	}
}

func TestFollowRunEndedBetweenChecks(t *testing.T) {
	dir := gitRepo(t)
	state, err := factory.StateDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	(&factory.Run{Stage: factory.StageDone, PID: 111}).Save(state)
	a, _ := fakeApprover()
	a.running = func(string) bool { return false }
	a.start = func(d, bin string) (string, error) {
		return "", (&factory.Run{Stage: factory.StageFailed, PID: 222, Stopped: "no config"}).Save(state)
	}
	var out, errOut bytes.Buffer
	if code := a.follow(dir, &out, &errOut); code != 1 {
		t.Fatalf("code = %d", code)
	}
	if strings.Contains(errOut.String(), "did not start") ||
		!strings.Contains(out.String(), "process 222") ||
		!strings.Contains(errOut.String(), "no config") {
		t.Errorf("stdout = %q, stderr = %q", out.String(), errOut.String())
	}
}

// fakeHerdr answers hc ls with one terminal t1 when the pane filter is
// pane and the worktree is worktree, in the shape of hc ls --json: a
// list of objects with address, state and labels. It
// records the other calls.
func fakeHerdr(worktree, pane string, calls *[]string) hd.Herdr {
	return hd.Herdr{Run: func(name string, args ...string) ([]byte, error) {
		line := name + " " + strings.Join(args, " ")
		if name == "hc" && len(args) > 0 && args[0] == "ls" {
			want := "hc ls --json --label openkata.pane=" + pane +
				" --label openkata.worktree=" + worktree
			if line == want {
				return []byte(`{"terminals":[{"address":"t1","state":"live"}]}`), nil
			}
			return []byte(`{"terminals":[]}`), nil
		}
		*calls = append(*calls, line)
		return nil, nil
	}}
}

func TestFollowSwitchesPane(t *testing.T) {
	dir := gitRepo(t)
	a, _ := fakeApprover()
	var calls []string
	a.herdr = fakeHerdr(dir, hd.PaneWatch, &calls)
	a.available = func() bool { return true }
	var out, errOut bytes.Buffer
	if code := a.follow(dir, &out, &errOut); code != 0 {
		t.Fatalf("code = %d: %s", code, errOut.String())
	}
	if len(calls) != 2 || calls[0] != "hc interrupt t1" ||
		!strings.HasPrefix(calls[1], "hc send t1 ") || !strings.HasSuffix(calls[1], "/bin/kobo watch") {
		t.Errorf("calls = %q", calls)
	}
	if !strings.Contains(out.String(), "Following the run in the kobo watch pane.") {
		t.Errorf("stdout = %q", out.String())
	}
}

func TestFollowFromSubfolder(t *testing.T) {
	dir := gitRepo(t)
	top, err := factory.Git{Dir: dir}.Run("rev-parse", "--show-toplevel")
	if err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "specs", "0044-x")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	a, _ := fakeApprover()
	var calls []string
	a.herdr = fakeHerdr(top, hd.PaneWatch, &calls)
	a.available = func() bool { return true }
	var out, errOut bytes.Buffer
	if code := a.follow(sub, &out, &errOut); code != 0 {
		t.Fatalf("code = %d: %s", code, errOut.String())
	}
	if len(calls) != 2 || calls[0] != "hc interrupt t1" {
		t.Errorf("calls = %q", calls)
	}
}

func TestFollowWithoutTerminal(t *testing.T) {
	dir := gitRepo(t)
	a, _ := fakeApprover()
	var calls []string
	a.herdr = fakeHerdr(dir, "none", &calls)
	a.available = func() bool { return true }
	var out, errOut bytes.Buffer
	if code := a.follow(dir, &out, &errOut); code != 0 {
		t.Fatalf("code = %d", code)
	}
	if len(calls) != 0 || !strings.Contains(out.String(), "Follow it with: kobo watch") ||
		!strings.Contains(errOut.String(), "warning: no kobo watch pane for "+dir) {
		t.Errorf("calls = %q, stdout = %q, stderr = %q", calls, out.String(), errOut.String())
	}
}

func TestFollowOutsideHerdr(t *testing.T) {
	dir := gitRepo(t)
	a, _ := fakeApprover()
	a.available = func() bool { return false }
	var out, errOut bytes.Buffer
	if code := a.follow(dir, &out, &errOut); code != 0 {
		t.Fatalf("code = %d", code)
	}
	if errOut.Len() != 0 || !strings.Contains(out.String(), "Follow it with: kobo watch") {
		t.Errorf("stdout = %q, stderr = %q", out.String(), errOut.String())
	}
}

func TestFollowFallsBackToRunPane(t *testing.T) {
	dir := gitRepo(t)
	a, _ := fakeApprover()
	var calls []string
	a.herdr = fakeHerdr(dir, hd.PaneRun, &calls)
	a.available = func() bool { return true }
	var out, errOut bytes.Buffer
	if code := a.follow(dir, &out, &errOut); code != 0 {
		t.Fatalf("code = %d: %s", code, errOut.String())
	}
	if len(calls) != 2 || calls[0] != "hc interrupt t1" || errOut.Len() != 0 {
		t.Errorf("calls = %q, stderr = %q", calls, errOut.String())
	}
}
