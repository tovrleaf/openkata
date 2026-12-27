package factory

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

const resolveTasksFile = "specs/0007-demo/tasks.md"

// conflicted makes a work item whose rebase conflicts in a.txt, and
// returns the clone and what Sync found.
func conflicted(t *testing.T) (string, SyncResult) {
	t.Helper()
	origin, clone := syncRepos(t)
	if err := os.MkdirAll(filepath.Join(clone, "specs/0007-demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, clone, resolveTasksFile, plan)
	git(t, clone, "add", ".")
	git(t, clone, "commit", "-q", "-m", "docs: plan")
	commitFile(t, clone, "a.txt", "1\nwork one\n3\n")
	commitFile(t, clone, "a.txt", "1\nwork two\n3\n")
	advance(t, origin, map[string]string{"a.txt": "1\nmain\n3\n"})
	res, err := Sync(Git{clone}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	return clone, res
}

func TestAddResolveTask(t *testing.T) {
	clone, res := conflicted(t)
	id, err := AddResolveTask(Git{clone}, resolveTasksFile, res)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(clone, resolveTasksFile))
	p, err := ParseTasks(data)
	if err != nil {
		t.Fatal(err)
	}
	task := p.Task(id)
	if task == nil {
		t.Fatalf("no task %s in:\n%s", id, data)
	}
	if want := "Resolve the conflicts of the rebase onto " + res.Base[:7]; task.Title != want {
		t.Errorf("title = %q, want %q", task.Title, want)
	}
	if task.Status != "Pending" || len(task.Depends) != 0 || !task.HasDepends {
		t.Errorf("task = %+v", task)
	}
	if len(task.Boundary) != 1 || task.Boundary[0] != "a.txt" {
		t.Errorf("boundary = %v", task.Boundary)
	}
	if !IsResolveTask(task) {
		t.Error("IsResolveTask() = false")
	}
	d := task.Fields["Details"]
	for _, want := range []string{"File a.txt:", "feat: on main", "+main", "stack"} {
		if !strings.Contains(d, want) {
			t.Errorf("Details lacks %q:\n%s", want, d)
		}
	}
	if st := git(t, clone, "status", "--porcelain"); st != "" {
		t.Errorf("status = %q", st)
	}
	if got := git(t, clone, "log", "-1", "--format=%s"); !strings.HasPrefix(got, "docs(specs): ") {
		t.Errorf("last commit = %q", got)
	}
}

func TestResolveDetailsCut(t *testing.T) {
	origin, clone := syncRepos(t)
	oldBase := git(t, clone, "rev-parse", "main")
	big := strings.Repeat("a long line of text in a big change\n", 400)
	advance(t, origin, map[string]string{"a.txt": big})
	git(t, clone, "fetch", "-q", "origin", "main")
	res := SyncResult{Base: git(t, clone, "rev-parse", "origin/main"), OldBase: oldBase, Conflicts: []string{"a.txt"}}
	d := resolveDetails(Git{clone}, res)
	if n := len([]rune(d)); n > 6000 {
		t.Errorf("Details has %d characters, want at most 6000", n)
	}
	if !strings.Contains(d, "[cut]") || !strings.HasSuffix(d, "```") {
		t.Errorf("Details is not cut cleanly: ...%q", d[len(d)-40:])
	}
}

func resolveWork(t *testing.T, dir, base, content string) Work {
	t.Helper()
	sent, err := FilesAt(Git{dir}, base)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]sandbox.File{}
	for k, v := range sent {
		got[k] = v
	}
	got["a.txt"] = sandbox.Text([]byte(content))
	data, _ := os.ReadFile(filepath.Join(dir, resolveTasksFile))
	p, _ := ParseTasks(data)
	return Work{Task: p.Task("3"), Base: base, Sent: sent, Got: got, Message: "fix(demo): resolve a.txt\n\nIt resolves the conflict."}
}

func TestApplyResolveTaskMarkers(t *testing.T) {
	clone, res := conflicted(t)
	if _, err := AddResolveTask(Git{clone}, resolveTasksFile, res); err != nil {
		t.Fatal(err)
	}
	head := git(t, clone, "rev-parse", "HEAD")
	a := applier(clone)
	a.TasksFile = resolveTasksFile

	bad := "1\n<<<<<<< x\nwork\n=======\nmain\n>>>>>>> y\n3\n"
	out := a.Apply(resolveWork(t, clone, head, bad))
	if out.Outcome != Failed || !strings.Contains(out.Feedback, "a.txt:2: <<<<<<< x") ||
		!strings.Contains(out.Feedback, "a.txt:6: >>>>>>> y") {
		t.Fatalf("Apply() = %+v", out)
	}
	if git(t, clone, "rev-parse", "HEAD") != head {
		t.Error("HEAD moved")
	}
	clean(t, clone)

	if out := a.Apply(resolveWork(t, clone, head, "1\nwork two and main\n3\n")); out.Outcome != Committed {
		t.Fatalf("Apply() = %+v", out)
	}
	clean(t, clone)
}

func TestAddRebaseFixTask(t *testing.T) {
	clone, res := conflicted(t)
	f := Failure{Source: "make ci", Detail: "FAIL: templates stale"}
	id, err := AddRebaseFixTask(Git{clone}, resolveTasksFile, f, res.Base)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(clone, resolveTasksFile))
	p, err := ParseTasks(data)
	if err != nil {
		t.Fatal(err)
	}
	task := p.Task(id)
	if task == nil {
		t.Fatalf("no task %s in:\n%s", id, data)
	}
	if want := "Fix what make ci found after the rebase onto " + res.Base[:7]; task.Title != want {
		t.Errorf("title = %q, want %q", task.Title, want)
	}
	if task.Status != "Pending" || !task.HasDepends || len(task.Depends) != 0 {
		t.Errorf("task = %+v", task)
	}
	if d := task.Fields["Details"]; !strings.Contains(d, "FAIL: templates stale") {
		t.Errorf("Details = %q", d)
	}
	if st := git(t, clone, "status", "--porcelain"); st != "" {
		t.Errorf("status = %q", st)
	}
	if got := git(t, clone, "log", "-1", "--format=%s"); !strings.HasPrefix(got, "docs(specs): ") {
		t.Errorf("last commit = %q", got)
	}
}
