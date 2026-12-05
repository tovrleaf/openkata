// Package scripts tests the shell scripts by running them against
// throwaway git repositories.
package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/gittest"
)

func TestMain(m *testing.M) {
	gittest.Isolate()
	os.Exit(m.Run())
}

var gitEnv = []string{
	"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
	"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
	"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), gitEnv...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// run runs a script from this folder in dir and returns its output and
// exit code.
func run(t *testing.T, dir, script string, args ...string) (string, int) {
	t.Helper()
	abs, err := filepath.Abs(script)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", append([]string{abs}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), gitEnv...)
	cmd.Env = append(cmd.Env, "OPENKATA_SITE=http://127.0.0.1:1")
	out, err := cmd.CombinedOutput()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return string(out), code
}

// clone makes a bare origin with v0.1.0 pushed and a clone of it on main
// with v0.2.0 tagged only locally. It returns the clone and the origin.
func clone(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	origin := filepath.Join(root, "origin.git")
	work := filepath.Join(root, "work")
	git(t, root, "init", "-q", "--bare", "-b", "main", origin)
	git(t, root, "clone", "-q", origin, work)
	git(t, work, "checkout", "-q", "-b", "main")
	git(t, work, "commit", "-q", "--allow-empty", "-m", "one")
	git(t, work, "tag", "v0.1.0")
	git(t, work, "push", "-q", "origin", "main", "v0.1.0")
	git(t, work, "tag", "v0.2.0")
	return work, origin
}

func TestCheckPublished(t *testing.T) {
	work, origin := clone(t)

	out, code := run(t, work, "check-published.sh")
	if code != 1 || !strings.Contains(out, "v0.2.0") || strings.Contains(out, "v0.1.0") {
		t.Errorf("one tag unpushed: exit %d, output:\n%s", code, out)
	}

	git(t, work, "push", "-q", "origin", "v0.2.0")
	if out, code := run(t, work, "check-published.sh"); code != 0 {
		t.Errorf("all pushed: exit %d, output:\n%s", code, out)
	}

	// An unreachable remote is not "every tag is unpushed".
	os.Rename(origin, origin+".gone")
	if out, code := run(t, work, "check-published.sh"); code != 2 || strings.Contains(out, "never pushed") {
		t.Errorf("remote unreachable: exit %d, want 2, output:\n%s", code, out)
	}
}

func TestPush(t *testing.T) {
	work, origin := clone(t)
	git(t, work, "commit", "-q", "--allow-empty", "-m", "two")

	out, code := run(t, work, "push.sh")
	if code != 0 || !strings.Contains(out, "v0.2.0") || !strings.Contains(out, "Nothing was pushed") {
		t.Errorf("without an answer: exit %d, output:\n%s", code, out)
	}

	out, code = run(t, work, "push.sh", "--yes")
	if code != 0 {
		t.Fatalf("--yes: exit %d, output:\n%s", code, out)
	}
	if got := git(t, origin, "tag", "-l"); got != "v0.1.0\nv0.2.0" {
		t.Errorf("origin tags = %q, want both", got)
	}
	if git(t, origin, "rev-parse", "main") != git(t, work, "rev-parse", "HEAD") {
		t.Error("origin main is not the pushed commit")
	}

	// With the remote unreachable, push.sh must not offer to push every
	// local tag.
	git(t, work, "tag", "v0.3.0")
	os.Rename(origin, origin+".gone")
	out, code = run(t, work, "push.sh", "--yes")
	if code == 0 || strings.Contains(out, "Tags to push") {
		t.Errorf("remote unreachable: exit %d, output:\n%s", code, out)
	}
}

// runIsolated runs a script with a fake herdr-app first on PATH and an
// empty Claude config folder, so nothing outside the test is touched.
func runIsolated(t *testing.T, dir, script string, args ...string) (string, int) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "herdr-app"), []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	return run(t, dir, script, args...)
}

func TestWorktreeRemove(t *testing.T) {
	for _, onMain := range []bool{true, false} {
		root := t.TempDir()
		git(t, root, "init", "-q", "-b", "main")
		git(t, root, "commit", "-q", "--allow-empty", "-m", "one")
		git(t, root, "branch", "other")
		wt := filepath.Join(root, ".worktrees", "x")
		git(t, root, "worktree", "add", "-q", "-b", "feature/x", wt, "main")
		git(t, wt, "commit", "-q", "--allow-empty", "-m", "feature")
		git(t, root, "merge", "-q", "--no-ff", "-m", "merge", "feature/x")
		if !onMain {
			// -d would compare with this branch, which lacks the feature.
			git(t, root, "checkout", "-q", "other")
		}

		out, code := runIsolated(t, root, "worktree.sh", "remove", "feature/x")
		if code != 0 {
			t.Errorf("onMain=%v: exit %d, output:\n%s", onMain, code, out)
		}
		if _, err := os.Stat(wt); !os.IsNotExist(err) {
			t.Errorf("onMain=%v: worktree still there", onMain)
		}
		if got := git(t, root, "branch", "--list", "feature/x"); got != "" {
			t.Errorf("onMain=%v: branch still there: %q", onMain, got)
		}
	}
}

// With branch -D, the merge check is the only guard for unmerged work.
func TestWorktreeRemoveKeepsUnmerged(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "commit", "-q", "--allow-empty", "-m", "one")
	wt := filepath.Join(root, ".worktrees", "x")
	git(t, root, "worktree", "add", "-q", "-b", "feature/x", wt, "main")
	git(t, wt, "commit", "-q", "--allow-empty", "-m", "not merged")

	if out, code := runIsolated(t, root, "worktree.sh", "remove", "feature/x"); code == 0 {
		t.Errorf("unmerged branch removed, output:\n%s", out)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Errorf("worktree gone: %v", err)
	}
	if git(t, root, "branch", "--list", "feature/x") == "" {
		t.Error("branch gone")
	}
}
