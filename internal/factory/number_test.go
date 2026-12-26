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
	if got := git(t, origin, "branch", "--list", name); got != "" {
		t.Errorf("origin has the work branch %q, want only specs-index", got)
	}
	if got := git(t, origin, "show", "specs-index:spec-numbers.txt"); !strings.Contains(got, "0004 ") {
		t.Errorf("spec-numbers.txt = %q, want the seeded 0004", got)
	} else if !strings.Contains(got, "0004 specs/0004-other -\n") {
		t.Errorf("spec-numbers.txt = %q, want the seeded 0004 dated -", got)
	} else if !strings.Contains(got, "0005 feature/0005-demo 20") {
		t.Errorf("spec-numbers.txt = %q, want the line for 0005", got)
	}

	// Once numbered, the branch keeps its number.
	n, again, err := Reserve(Git{work}, "origin", pushTo(work, origin), &out)
	if err != nil || n != 5 || again != name {
		t.Errorf("Reserve() again = %d, %q, %v, want 5, %q", n, again, err, name)
	}
}

// Two clones read the same highest number. The first pushes it, and
// the second one's push is refused, so it takes the next number.
func TestReserveRace(t *testing.T) {
	work, origin := withRemote(t)
	other := filepath.Join(t.TempDir(), "other")
	git(t, work, "clone", "-q", origin, other)
	git(t, other, "config", "user.email", "t@t")
	git(t, other, "config", "user.name", "t")
	git(t, work, "checkout", "-q", "-b", "feature/first", "main")
	git(t, other, "checkout", "-q", "-b", "feature/second", "main")

	var out strings.Builder
	if n, _, err := Reserve(Git{work}, "origin", pushTo(work, origin), &out); err != nil || n != 1 {
		t.Fatalf("first Reserve() = %d, %v, want 1", n, err)
	}
	// The second clone's view of specs-index is stale only if it read
	// it before the first push, so push the commit it would have built.
	g := Git{other}
	entries := []numberEntry{{1, "feature/0001-second", "-"}}
	commit, err := numbersCommit(g, entries, "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := pushTo(other, origin)("-q", commit+":refs/heads/specs-index"); err == nil {
		t.Fatal("a second creation of specs-index was accepted")
	}
	n, name, err := Reserve(g, "origin", pushTo(other, origin), &out)
	if err != nil || n != 2 || name != "feature/0002-second" {
		t.Errorf("second Reserve() = %d, %q, %v, want 2, feature/0002-second", n, name, err)
	}
}

// A push refused after the branch moved retries with the next number.
func TestReserveNumberRetries(t *testing.T) {
	work, origin := withRemote(t)
	tries := 0
	inner := pushTo(work, origin)
	racer := func(args ...string) error {
		tries++
		if tries == 1 {
			// Someone else takes the number first.
			other := filepath.Join(t.TempDir(), "other")
			git(t, work, "clone", "-q", origin, other)
			git(t, other, "config", "user.email", "t@t")
			git(t, other, "config", "user.name", "t")
			c, err := numbersCommit(Git{other}, []numberEntry{{1, "fix/0001-x", "-"}}, "", 1)
			if err != nil {
				t.Fatal(err)
			}
			git(t, other, "push", "-q", "origin", c+":refs/heads/specs-index")
		}
		return inner(args...)
	}
	var out strings.Builder
	n, err := ReserveNumber(Git{work}, "origin", racer, "feature/demo", &out)
	if err != nil || n != 2 || tries != 2 {
		t.Errorf("ReserveNumber() = %d, %v after %d pushes, want 2 after 2", n, err, tries)
	}
}

// A deleted branch's number stays taken, since its line stays.
func TestReserveDeletedBranch(t *testing.T) {
	work, origin := withRemote(t)
	git(t, work, "checkout", "-q", "-b", "feature/one", "main")
	if n, _, err := Reserve(Git{work}, "origin", pushTo(work, origin), &strings.Builder{}); err != nil || n != 1 {
		t.Fatalf("Reserve() = %d, %v, want 1", n, err)
	}
	git(t, work, "checkout", "-q", "main")
	git(t, work, "branch", "-q", "-D", "feature/0001-one")
	git(t, work, "checkout", "-q", "-b", "feature/two", "main")
	if n, _, err := Reserve(Git{work}, "origin", pushTo(work, origin), &strings.Builder{}); err != nil || n != 2 {
		t.Errorf("Reserve() after a delete = %d, %v, want 2", n, err)
	}
}

func TestParseNumbers(t *testing.T) {
	if _, err := parseNumbers("0001 feature/0001-x 2026-12-23\nnot a line\n"); err == nil || !strings.Contains(err.Error(), "not a line") {
		t.Errorf("parseNumbers() = %v, want an error naming the line", err)
	}
	e, err := parseNumbers("0001 feature/0001-x 2026-12-23\n")
	if err != nil || len(e) != 1 || e[0].N != 1 {
		t.Errorf("parseNumbers() = %v, %v", e, err)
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

// A push that fails for a reason other than a moved branch leaves the
// branch name as it was, so the next kobo number tries again.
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
