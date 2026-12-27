package factory

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// syncRepos makes a bare origin with main, and a clone on branch work.
func syncRepos(t *testing.T) (origin, clone string) {
	t.Helper()
	origin = filepath.Join(t.TempDir(), "origin.git")
	git(t, filepath.Dir(origin), "init", "-q", "--bare", "-b", "main", origin)
	clone = mainRepo(t)
	git(t, clone, "config", "user.name", "t")
	git(t, clone, "config", "user.email", "t@t")
	git(t, clone, "config", "commit.gpgsign", "false")
	write(t, clone, "a.txt", "1\n2\n3\n")
	write(t, clone, "gone.txt", "x\n")
	git(t, clone, "add", ".")
	git(t, clone, "commit", "-q", "-m", "chore: files")
	git(t, clone, "remote", "add", "origin", origin)
	git(t, clone, "push", "-q", "origin", "main")
	git(t, clone, "checkout", "-q", "-b", "work")
	return origin, clone
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// advance commits a change on origin's main through a second clone.
func advance(t *testing.T, origin string, files map[string]string, remove ...string) {
	t.Helper()
	other := filepath.Join(t.TempDir(), "other")
	git(t, filepath.Dir(other), "clone", "-q", origin, other)
	git(t, other, "config", "user.name", "t")
	git(t, other, "config", "user.email", "t@t")
	git(t, other, "config", "commit.gpgsign", "false")
	for n, c := range files {
		write(t, other, n, c)
	}
	for _, r := range remove {
		git(t, other, "rm", "-q", r)
	}
	git(t, other, "add", "-A")
	git(t, other, "commit", "-q", "-m", "feat: on main")
	git(t, other, "push", "-q", "origin", "main")
}

func commitFile(t *testing.T, dir, name, text string) {
	t.Helper()
	write(t, dir, name, text)
	git(t, dir, "add", name)
	git(t, dir, "commit", "-q", "-m", "feat: change "+name)
}

func TestSyncNoMove(t *testing.T) {
	_, clone := syncRepos(t)
	commitFile(t, clone, "b.txt", "b\n")
	head := git(t, clone, "rev-parse", "HEAD")
	var out bytes.Buffer
	res, err := Sync(Git{clone}, &out)
	if err != nil {
		t.Fatal(err)
	}
	if res.Moved || res.Count != 0 || res.Base != git(t, clone, "rev-parse", "origin/main") {
		t.Errorf("result = %+v", res)
	}
	if got := git(t, clone, "rev-parse", "HEAD"); got != head {
		t.Errorf("HEAD moved")
	}
	if out.String() != "origin/main has not moved.\n" {
		t.Errorf("out = %q", out.String())
	}
}

func TestSyncCleanRebase(t *testing.T) {
	origin, clone := syncRepos(t)
	commitFile(t, clone, "b.txt", "b\n")
	commitFile(t, clone, "c.txt", "c\n")
	old := git(t, clone, "rev-parse", "main")
	advance(t, origin, map[string]string{"d.txt": "d\n"})
	var out bytes.Buffer
	res, err := Sync(Git{clone}, &out)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Moved || res.Count != 2 || len(res.Conflicts) != 0 || res.OldBase != old {
		t.Errorf("result = %+v", res)
	}
	if res.Base != git(t, clone, "rev-parse", "origin/main") || git(t, clone, "rev-parse", "HEAD~2") != res.Base {
		t.Errorf("branch is not on origin/main")
	}
	if want := "Rebased onto origin/main at " + res.Base[:7]; !strings.Contains(out.String(), want) || !strings.Contains(out.String(), "2 commits") {
		t.Errorf("out = %q", out.String())
	}
}

func TestSyncDirtyWorktree(t *testing.T) {
	origin, clone := syncRepos(t)
	advance(t, origin, map[string]string{"d.txt": "d\n"})
	write(t, clone, "a.txt", "changed\n")
	_, err := Sync(Git{clone}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "a.txt") {
		t.Fatalf("err = %v", err)
	}
}

func TestSyncUntrackedClash(t *testing.T) {
	origin, clone := syncRepos(t)
	head := git(t, clone, "rev-parse", "HEAD")
	advance(t, origin, map[string]string{"new.txt": "origin\n"})
	write(t, clone, "new.txt", "local\n")
	_, err := Sync(Git{clone}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "new.txt") {
		t.Fatalf("err = %v", err)
	}
	if got := git(t, clone, "rev-parse", "HEAD"); got != head {
		t.Errorf("HEAD moved")
	}
}

func TestSyncFetchFails(t *testing.T) {
	_, clone := syncRepos(t)
	commitFile(t, clone, "b.txt", "b\n")
	head := git(t, clone, "rev-parse", "HEAD")
	git(t, clone, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "missing.git"))
	_, err := Sync(Git{clone}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "fetch") {
		t.Fatalf("err = %v", err)
	}
	if git(t, clone, "rev-parse", "HEAD") != head {
		t.Errorf("HEAD moved")
	}
}

func TestSyncMarkedConflict(t *testing.T) {
	origin, clone := syncRepos(t)
	commitFile(t, clone, "a.txt", "1\nwork one\n3\n")
	commitFile(t, clone, "a.txt", "1\nwork two\n3\n")
	oldBase := git(t, clone, "rev-parse", "main")
	advance(t, origin, map[string]string{"a.txt": "1\nmain\n3\n"})
	res, err := Sync(Git{clone}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Conflicts) != 1 || res.Conflicts[0] != "a.txt" || res.OldBase != oldBase {
		t.Errorf("result = %+v", res)
	}
	if res.Base != git(t, clone, "rev-parse", "origin/main") {
		t.Errorf("base = %s", res.Base)
	}
	got, _ := os.ReadFile(filepath.Join(clone, "a.txt"))
	if !strings.Contains(string(got), "<<<<<<< ") || !strings.Contains(string(got), "|||||||") {
		t.Errorf("a.txt has no markers:\n%s", got)
	}
	if st := git(t, clone, "status", "--porcelain"); st != "" {
		t.Errorf("status = %q", st)
	}
	if _, err := os.Stat(filepath.Join(clone, ".git", "rebase-merge")); err == nil {
		t.Errorf("rebase still running")
	}
}

func TestSyncAbortsOnUnmarkedConflict(t *testing.T) {
	for name, tc := range map[string]struct {
		setup func(t *testing.T, origin, clone string)
		file  string
	}{
		"delete": {
			func(t *testing.T, origin, clone string) {
				commitFile(t, clone, "gone.txt", "changed\n")
				advance(t, origin, nil, "gone.txt")
			},
			"gone.txt",
		},
		"binary": {
			func(t *testing.T, origin, clone string) {
				write(t, clone, "b.bin", "a\x00b\n")
				git(t, clone, "add", "b.bin")
				git(t, clone, "commit", "-q", "-m", "feat: bin")
				git(t, clone, "push", "-q", "origin", "HEAD:main")
				git(t, clone, "reset", "-q", "--hard", "HEAD")
				git(t, clone, "checkout", "-q", "-B", "work", "HEAD")
				commitFile(t, clone, "b.bin", "w\x00one\n")
				advance(t, origin, map[string]string{"b.bin": "m\x00two\n"})
			},
			"b.bin",
		},
	} {
		t.Run(name, func(t *testing.T) {
			origin, clone := syncRepos(t)
			tc.setup(t, origin, clone)
			head := git(t, clone, "rev-parse", "HEAD")
			_, err := Sync(Git{clone}, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), tc.file) || !strings.Contains(err.Error(), "by hand") {
				t.Fatalf("err = %v", err)
			}
			if git(t, clone, "rev-parse", "HEAD") != head || git(t, clone, "status", "--porcelain") != "" {
				t.Errorf("branch was not left as it was")
			}
		})
	}
}

func TestSyncBranch(t *testing.T) {
	t.Run("sets the base in the run and the verifier", func(t *testing.T) {
		origin, clone := syncRepos(t)
		commitFile(t, clone, "b.txt", "b\n")
		advance(t, origin, map[string]string{"c.txt": "c\n"})
		run, v, state := &Run{}, &Verifier{}, t.TempDir()
		res, err := SyncBranch(Git{clone}, resolveTasksFile, &bytes.Buffer{}, run, state, v)
		if err != nil {
			t.Fatal(err)
		}
		want := git(t, clone, "rev-parse", "origin/main")
		if res.Base != want || run.Base != want || v.Base != want {
			t.Errorf("base %q, run %q, verifier %q, want %q", res.Base, run.Base, v.Base, want)
		}
		saved, err := LoadRun(state)
		if err != nil || saved.Base != want {
			t.Errorf("saved run = %+v, %v", saved, err)
		}
	})
	t.Run("adds the resolve task on a conflict", func(t *testing.T) {
		origin, clone := syncRepos(t)
		os.MkdirAll(filepath.Join(clone, "specs/0007-demo"), 0o755)
		write(t, clone, resolveTasksFile, plan)
		git(t, clone, "add", ".")
		git(t, clone, "commit", "-q", "-m", "docs: plan")
		commitFile(t, clone, "a.txt", "1\nwork\n3\n")
		advance(t, origin, map[string]string{"a.txt": "1\nmain\n3\n"})
		res, err := SyncBranch(Git{clone}, resolveTasksFile, &bytes.Buffer{}, &Run{}, t.TempDir(), &Verifier{})
		if err != nil || len(res.Conflicts) == 0 {
			t.Fatalf("SyncBranch() = %+v, %v", res, err)
		}
		data, _ := os.ReadFile(filepath.Join(clone, resolveTasksFile))
		p, err := ParseTasks(data)
		if err != nil || len(p.Tasks) != 3 {
			t.Errorf("plan has %d tasks, %v", len(p.Tasks), err)
		}
	})
	t.Run("returns a sync error and leaves the base", func(t *testing.T) {
		_, clone := syncRepos(t)
		write(t, clone, "a.txt", "dirty\n")
		run, v := &Run{}, &Verifier{}
		if _, err := SyncBranch(Git{clone}, resolveTasksFile, &bytes.Buffer{}, run, t.TempDir(), v); err == nil {
			t.Fatal("SyncBranch() succeeded on a dirty worktree")
		}
		if run.Base != "" || v.Base != "" {
			t.Errorf("base set: %q %q", run.Base, v.Base)
		}
	})
}
