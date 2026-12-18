package factory

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

const tasksFile = "specs/0007-demo/tasks.md"

// applyRepo makes a repository with a plan, a doc, a script and a link,
// and returns it with its first commit.
func applyRepo(t *testing.T) (string, string) {
	t.Helper()
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@t")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@t")
	dir := mainRepo(t)
	write := func(p, data string, mode os.FileMode) {
		full := filepath.Join(dir, p)
		os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(data), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(tasksFile, plan, 0o644)
	write("docs/a.md", "# A\n\nOne.\n\nTwo.\n", 0o644)
	write("docs/old.md", "old\n", 0o644)
	write("run.sh", "#!/bin/sh\necho hi\n", 0o755)
	if err := os.Symlink("docs/a.md", filepath.Join(dir, "link.md")); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "chore: base")
	return dir, git(t, dir, "rev-parse", "HEAD")
}

func applier(dir string) *Applier {
	return &Applier{Dir: dir, TasksFile: tasksFile, Trailer: "Assisted-by: Claude Code:test",
		Now: func() time.Time { return time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC) }}
}

// work returns the work of task 1 from base, with the edits applied to
// the files sent.
func work(t *testing.T, dir, base string, edit func(got map[string]sandbox.File)) Work {
	t.Helper()
	sent, err := FilesAt(Git{dir}, base)
	if err != nil {
		t.Fatal(err)
	}
	got := maps.Clone(sent)
	edit(got)
	p, _ := ParseTasks([]byte(plan))
	return Work{Task: p.Task("1"), Base: base, Sent: sent, Got: got, Message: "feat(docs): add b\n\nIt adds b."}
}

func clean(t *testing.T, dir string) {
	t.Helper()
	if out := git(t, dir, "status", "--porcelain"); out != "" {
		t.Errorf("the worktree is not clean:\n%s", out)
	}
}

func TestFilesAt(t *testing.T) {
	dir, base := applyRepo(t)
	files, err := FilesAt(Git{dir}, base)
	if err != nil {
		t.Fatal(err)
	}
	if f := files["run.sh"]; f.Mode != 0o755 || string(f.Data) != "#!/bin/sh\necho hi\n" {
		t.Errorf("run.sh = %+v", f)
	}
	if f := files["link.md"]; f.Link != "docs/a.md" {
		t.Errorf("link.md = %+v", f)
	}
	if len(files) != 5 {
		t.Errorf("FilesAt() found %d files, want 5", len(files))
	}
}

func TestApply(t *testing.T) {
	dir, base := applyRepo(t)
	w := work(t, dir, base, func(got map[string]sandbox.File) {
		got["docs/b.md"] = sandbox.Text([]byte("# B\n"))
		got["docs/a.md"] = sandbox.Text([]byte("# A\n\nOne.\n\nTwo, changed.\n"))
		delete(got, "docs/old.md")
		got["tool.sh"] = sandbox.File{Data: []byte("#!/bin/sh\n"), Mode: 0o755}
		got["run.sh"] = sandbox.File{Data: got["run.sh"].Data, Mode: 0o644} // no longer executable
		// The builder's change to the plan is dropped.
		got[tasksFile] = sandbox.Text([]byte("# rewritten by the builder\n"))
	})
	var checked []string
	a := applier(dir)
	a.Check = func(d, msgFile string, text []string) (string, error) {
		checked = text
		msg, _ := os.ReadFile(msgFile)
		if !strings.HasSuffix(string(msg), "Assisted-by: Claude Code:test\n") {
			t.Errorf("message = %q", msg)
		}
		return "", nil
	}
	if res := a.Apply(w); res.Outcome != Committed {
		t.Fatalf("Apply() = %+v", res)
	}
	if strings.Join(checked, ",") != "docs/a.md,docs/b.md" {
		t.Errorf("checked text files %q", checked)
	}
	clean(t, dir)
	if got := git(t, dir, "log", "-1", "--format=%s%n%b"); !strings.HasPrefix(got, "feat(docs): add b\nIt adds b.") {
		t.Errorf("commit = %q", got)
	}
	if git(t, dir, "rev-parse", "HEAD^") != base {
		t.Error("the commit's parent is not the base")
	}
	tree := git(t, dir, "ls-tree", "-r", "HEAD")
	for _, want := range []string{"100755 blob", "\ttool.sh", "\tdocs/b.md", "120000 blob"} {
		if !strings.Contains(tree, want) {
			t.Errorf("tree lacks %q:\n%s", want, tree)
		}
	}
	if strings.Contains(tree, "docs/old.md") || strings.Contains(tree, "100755 blob "+git(t, dir, "rev-parse", "HEAD:run.sh")) {
		t.Errorf("old.md is still there, or run.sh is still executable:\n%s", tree)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "docs", "b.md"))
	if string(data) != "# B\n" {
		t.Errorf("docs/b.md in the worktree = %q", data)
	}
	planNow, _ := os.ReadFile(filepath.Join(dir, tasksFile))
	want := strings.Replace(plan, "### 1. First\n- **Status**: Pending", "### 1. First\n- **Status**: Done", 1) +
		"\n- 2026-12-16, task 1: feat(docs): add b\n"
	if string(planNow) != want {
		t.Errorf("tasks.md =\n%s\nwant\n%s", planNow, want)
	}
}

func TestApplyLinkStops(t *testing.T) {
	for name, edit := range map[string]func(map[string]sandbox.File){
		"changed": func(got map[string]sandbox.File) { got["link.md"] = sandbox.File{Link: "/etc/passwd"} },
		"added":   func(got map[string]sandbox.File) { got["new.md"] = sandbox.File{Link: "../outside"} },
		"removed": func(got map[string]sandbox.File) { delete(got, "link.md") },
	} {
		t.Run(name, func(t *testing.T) {
			dir, base := applyRepo(t)
			w := work(t, dir, base, func(got map[string]sandbox.File) {
				got["docs/b.md"] = sandbox.Text([]byte("b\n"))
				edit(got)
			})
			res := applier(dir).Apply(w)
			if res.Outcome != Stopped || !strings.Contains(res.Err.Error(), "links") {
				t.Fatalf("Apply() = %+v", res)
			}
			if git(t, dir, "rev-parse", "HEAD") != base {
				t.Error("HEAD moved")
			}
			clean(t, dir)
		})
	}
}

// The builder may not change the spec folder: the verifier checks its
// work against the spec. Its change to the plan alone is dropped.
func TestApplyRefusesSpecChange(t *testing.T) {
	dir, base := applyRepo(t)
	w := work(t, dir, base, func(got map[string]sandbox.File) {
		got["docs/b.md"] = sandbox.Text([]byte("b\n"))
		got["specs/0007-demo/spec.md"] = sandbox.Text([]byte("# Easier\n"))
	})
	res := applier(dir).Apply(w)
	if res.Outcome != Failed || !strings.Contains(res.Feedback, "specs/0007-demo/spec.md") {
		t.Fatalf("Apply() = %+v", res)
	}
	if git(t, dir, "rev-parse", "HEAD") != base {
		t.Error("HEAD moved")
	}
	clean(t, dir)
}

// A fix task may explain in a report why a finding is not a problem.
func TestApplyAllowsReportChange(t *testing.T) {
	dir, base := applyRepo(t)
	w := work(t, dir, base, func(got map[string]sandbox.File) {
		got["specs/0007-demo/review-report.md"] = sandbox.Text([]byte("# Review\n\nThe finding is not a bug.\n"))
	})
	if res := applier(dir).Apply(w); res.Outcome != Committed {
		t.Fatalf("Apply() = %+v", res)
	}
	if got := git(t, dir, "show", "--name-only", "--format=", "HEAD"); !strings.Contains(got, "specs/0007-demo/review-report.md") {
		t.Errorf("the commit has %q", got)
	}
}

func TestApplyMovedHead(t *testing.T) {
	t.Run("merges", func(t *testing.T) {
		dir, base := applyRepo(t)
		// Another task committed after this one's VM started.
		os.WriteFile(filepath.Join(dir, "docs", "c.md"), []byte("c\n"), 0o644)
		git(t, dir, "add", ".")
		git(t, dir, "commit", "-q", "-m", "feat: c")
		w := work(t, dir, base, func(got map[string]sandbox.File) { got["docs/b.md"] = sandbox.Text([]byte("b\n")) })
		if res := applier(dir).Apply(w); res.Outcome != Committed {
			t.Fatalf("Apply() = %+v", res)
		}
		tree := git(t, dir, "ls-tree", "-r", "--name-only", "HEAD")
		if !strings.Contains(tree, "docs/b.md") || !strings.Contains(tree, "docs/c.md") {
			t.Errorf("tree lacks b.md or c.md:\n%s", tree)
		}
		clean(t, dir)
	})
	t.Run("conflicts", func(t *testing.T) {
		dir, base := applyRepo(t)
		os.WriteFile(filepath.Join(dir, "docs", "a.md"), []byte("# A\n\nOne.\n\nTwo, theirs.\n"), 0o644)
		git(t, dir, "commit", "-q", "-am", "feat: theirs")
		head := git(t, dir, "rev-parse", "HEAD")
		w := work(t, dir, base, func(got map[string]sandbox.File) {
			got["docs/a.md"] = sandbox.Text([]byte("# A\n\nOne.\n\nTwo, ours.\n"))
		})
		if res := applier(dir).Apply(w); res.Outcome != Conflict {
			t.Fatalf("Apply() = %+v, want Conflict", res)
		}
		if git(t, dir, "rev-parse", "HEAD") != head {
			t.Error("HEAD moved")
		}
		clean(t, dir)
	})
}

func TestApplyFailedCheck(t *testing.T) {
	dir, base := applyRepo(t)
	w := work(t, dir, base, func(got map[string]sandbox.File) { got["docs/b.md"] = sandbox.Text([]byte("b\n")) })
	a := applier(dir)
	a.Check = func(string, string, []string) (string, error) {
		// The work is in place while the check runs.
		if _, err := os.Stat(filepath.Join(dir, "docs", "b.md")); err != nil {
			t.Error("docs/b.md is not in the worktree during the check")
		}
		return "docs/b.md:1: long (30 words)\n", errors.New("exit status 1")
	}
	res := a.Apply(w)
	if res.Outcome != Failed || !strings.Contains(res.Feedback, "long (30 words)") {
		t.Fatalf("Apply() = %+v", res)
	}
	if git(t, dir, "rev-parse", "HEAD") != base {
		t.Error("HEAD moved")
	}
	clean(t, dir)
	if _, err := os.Stat(filepath.Join(dir, "docs", "b.md")); err == nil {
		t.Error("docs/b.md is still in the worktree")
	}
}

func TestApplyKeepsHandEdits(t *testing.T) {
	dir, base := applyRepo(t)
	edit := "# A\n\nEdited by hand.\n"
	os.WriteFile(filepath.Join(dir, "docs", "a.md"), []byte(edit), 0o644)
	w := work(t, dir, base, func(got map[string]sandbox.File) {
		got["docs/a.md"] = sandbox.Text([]byte("# A\n\nBy the builder.\n"))
	})
	res := applier(dir).Apply(w)
	if res.Outcome != Stopped || !errors.Is(res.Err, ErrHandEdit) {
		t.Fatalf("Apply() = %+v, want ErrHandEdit", res)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "docs", "a.md"))
	if string(data) != edit {
		t.Errorf("the hand edit was overwritten: %q", data)
	}
	if git(t, dir, "rev-parse", "HEAD") != base {
		t.Error("HEAD moved")
	}

	// A hand edit in a file the task does not touch stays, and is not
	// committed with the task.
	git(t, dir, "checkout", "--", "docs/a.md")
	os.WriteFile(filepath.Join(dir, "docs", "old.md"), []byte("hand\n"), 0o644)
	git(t, dir, "add", "docs/old.md")
	w = work(t, dir, base, func(got map[string]sandbox.File) { got["docs/b.md"] = sandbox.Text([]byte("b\n")) })
	if res := applier(dir).Apply(w); res.Outcome != Committed {
		t.Fatalf("Apply() = %+v", res)
	}
	if got := git(t, dir, "show", "HEAD:docs/old.md"); got != "old" {
		t.Errorf("the staged hand edit was committed: %q", got)
	}
	if got := git(t, dir, "status", "--porcelain"); got != "M  docs/old.md" {
		t.Errorf("status = %q, want the hand edit still staged", got)
	}
}

func TestApplyNeedsWorkAndMessage(t *testing.T) {
	dir, base := applyRepo(t)
	if res := applier(dir).Apply(work(t, dir, base, func(map[string]sandbox.File) {})); res.Outcome != Failed {
		t.Errorf("Apply() with no change = %+v", res)
	}
	w := work(t, dir, base, func(got map[string]sandbox.File) { got["docs/b.md"] = sandbox.Text([]byte("b\n")) })
	w.Message = "  "
	if res := applier(dir).Apply(w); res.Outcome != Failed || !strings.Contains(res.Feedback, "commit-msg") {
		t.Errorf("Apply() with no message = %+v", res)
	}
	clean(t, dir)
}

// MakeChecker runs this repository's checks.
func TestMakeChecker(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	msg := filepath.Join(t.TempDir(), "msg")
	os.WriteFile(msg, []byte("fix(kobo): keep hand edits\n\nIt stops before it writes.\n"), 0o644)
	if out, err := MakeChecker(root, msg, nil); err != nil {
		t.Errorf("MakeChecker() on a good message = %v\n%s", err, out)
	}
	os.WriteFile(msg, []byte("fixed stuff\n"), 0o644)
	if out, err := MakeChecker(root, msg, nil); err == nil || !strings.Contains(out, "Conventional Commits") {
		t.Errorf("MakeChecker() on a bad subject = %v\n%s", err, out)
	}
}

// Files .gitignore ignores, and links among them, are not committed.
func TestApplyDropsIgnored(t *testing.T) {
	dir, base := applyRepo(t)
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("bin/\n__pycache__/\nnode_modules/\n"), 0o644)
	git(t, dir, "add", ".gitignore")
	git(t, dir, "commit", "-q", "-m", "chore: ignore")
	base = git(t, dir, "rev-parse", "HEAD")
	w := work(t, dir, base, func(got map[string]sandbox.File) {
		got["docs/b.md"] = sandbox.Text([]byte("b\n"))
		got["bin/kobo"] = sandbox.File{Data: []byte("ELF"), Mode: 0o755}
		got["scripts/__pycache__/x.pyc"] = sandbox.Text([]byte("pyc"))
		got["node_modules/.bin/tool"] = sandbox.File{Link: "../tool/cli.js"}
	})
	if res := applier(dir).Apply(w); res.Outcome != Committed {
		t.Fatalf("Apply() = %+v", res)
	}
	tree := git(t, dir, "ls-tree", "-r", "--name-only", "HEAD")
	if !strings.Contains(tree, "docs/b.md") || strings.Contains(tree, "bin/") || strings.Contains(tree, "pycache") || strings.Contains(tree, "node_modules") {
		t.Errorf("tree:\n%s", tree)
	}
	clean(t, dir)
}
