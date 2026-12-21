package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withRemote makes a bare origin and a clone of it on main, and
// returns the clone and the origin.
func withRemote(t *testing.T) (string, string) {
	t.Helper()
	work := mainRepo(t)
	origin := filepath.Join(t.TempDir(), "origin.git")
	git(t, work, "init", "-q", "--bare", "-b", "main", origin)
	git(t, work, "remote", "add", "origin", origin)
	git(t, work, "push", "-q", "-u", "origin", "main")
	return work, origin
}

// specOn commits specs/<folder>/spec.md on a new branch from main, and
// pushes it to origin when push is true. The clone goes back to main.
func specOn(t *testing.T, work, branch, folder string, push bool) {
	t.Helper()
	git(t, work, "checkout", "-q", "-b", branch, "main")
	p := filepath.Join(work, "specs", folder, "spec.md")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("# Spec\n"), 0o644)
	git(t, work, "add", "specs")
	git(t, work, "commit", "-q", "-m", "docs: add a spec")
	if push {
		git(t, work, "push", "-q", "origin", branch)
	}
	git(t, work, "checkout", "-q", "main")
}

// pushTo returns a PushFunc that pushes to the bare test remote by its
// path, as the app pushes to a URL. A push to the remote's name would
// update refs/remotes/origin itself and hide a missing fetch.
func pushTo(work, remote string) PushFunc {
	return func(args ...string) error {
		_, err := Git{work}.Run(append([]string{"push", remote}, args...)...)
		return err
	}
}

func TestNextNumber(t *testing.T) {
	work, _ := withRemote(t)
	if n, err := NextNumber(Git{work}); err != nil || n != 1 {
		t.Fatalf("NextNumber() with no specs = %d, %v, want 1", n, err)
	}
	// A spec folder on a local branch, one on a branch only origin has,
	// and a branch name with a number but no spec yet.
	specOn(t, work, "feature/local", "0003-local", false)
	specOn(t, work, "feature/remote", "0007-remote", true)
	git(t, work, "branch", "-q", "-D", "feature/remote")
	git(t, work, "branch", "-q", "fix/0005-named")
	if n, err := NextNumber(Git{work}); err != nil || n != 8 {
		t.Errorf("NextNumber() = %d, %v, want 8 from origin's 0007", n, err)
	}
	git(t, work, "branch", "-q", "feat/0012-named")
	if n, _ := NextNumber(Git{work}); n != 13 {
		t.Errorf("NextNumber() = %d, want 13 from a branch name", n)
	}
}

func TestReserve(t *testing.T) {
	work, origin := withRemote(t)
	specOn(t, work, "feature/other", "0004-other", true)
	git(t, work, "checkout", "-q", "-b", "feature/demo", "main")

	var out strings.Builder
	n, name, err := Reserve(Git{work}, "origin", pushTo(work, origin), &out)
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 || name != "feature/0005-demo" {
		t.Errorf("Reserve() = %d, %q, want 5, feature/0005-demo", n, name)
	}
	if got := git(t, work, "branch", "--show-current"); got != name {
		t.Errorf("branch is %q, want %q", got, name)
	}
	if git(t, origin, "rev-parse", "-q", "--verify", "refs/heads/"+name) == "" {
		t.Error("origin does not have the branch")
	}
	if got := git(t, work, "rev-parse", "--abbrev-ref", "@{upstream}"); got != "origin/"+name {
		t.Errorf("upstream = %q, want origin/%s", got, name)
	}

	// Once numbered, the branch keeps its number.
	n, again, err := Reserve(Git{work}, "origin", pushTo(work, origin), &out)
	if err != nil || n != 5 || again != name {
		t.Errorf("Reserve() again = %d, %q, %v, want 5, %q", n, again, err, name)
	}
}

// Another work item pushed the number after this clone fetched. The
// clone fetches only main here, so it cannot see that branch, as in
// that race.
func TestReserveTakenName(t *testing.T) {
	work, origin := withRemote(t)
	other := filepath.Join(t.TempDir(), "other")
	git(t, work, "clone", "-q", origin, other)
	git(t, other, "push", "-q", "origin", "main:refs/heads/feature/0001-demo")
	git(t, work, "config", "remote.origin.fetch", "+refs/heads/main:refs/remotes/origin/main")
	git(t, work, "checkout", "-q", "-b", "feature/demo", "main")

	var out strings.Builder
	n, name, err := Reserve(Git{work}, "origin", pushTo(work, origin), &out)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 || name != "feature/0002-demo" {
		t.Errorf("Reserve() = %d, %q, want 2, feature/0002-demo", n, name)
	}
	if !strings.Contains(out.String(), "feature/0001-demo is taken on origin") {
		t.Errorf("output %q, want it to say 0001 is taken", out.String())
	}
}

func TestReserveRefuses(t *testing.T) {
	work, origin := withRemote(t)
	if _, _, err := Reserve(Git{work}, "origin", pushTo(work, origin), &strings.Builder{}); err == nil || !strings.Contains(err.Error(), "want <type>/<slug>") {
		t.Errorf("Reserve() on main = %v, want an error", err)
	}
	git(t, work, "checkout", "-q", "-b", "feature/demo")
	if _, _, err := Reserve(Git{work}, "nowhere", pushTo(work, origin), &strings.Builder{}); err == nil {
		t.Error("Reserve() with no such remote succeeded")
	}
	if got := git(t, work, "branch", "--show-current"); got != "feature/demo" {
		t.Errorf("a failed fetch renamed the branch to %q", got)
	}
}

// A push that fails for a reason other than a taken name gives the
// branch its old name back, so the next kobo number tries again.
func TestReserveFailedPush(t *testing.T) {
	work, origin := withRemote(t)
	hook := filepath.Join(origin, "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho rejected >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, work, "checkout", "-q", "-b", "feature/hooked")
	var out strings.Builder
	if _, _, err := Reserve(Git{work}, "origin", pushTo(work, origin), &out); err == nil {
		t.Fatal("Reserve() succeeded against a remote that rejects pushes")
	}
	if got := git(t, work, "branch", "--show-current"); got != "feature/hooked" {
		t.Errorf("branch = %q after a failed push, want feature/hooked", got)
	}
}
