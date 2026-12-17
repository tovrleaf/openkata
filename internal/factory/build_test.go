package factory

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

const resultJSON = `{"type":"result","subtype":"success","is_error":false,"result":"Done.",` +
	`"num_turns":3,"usage":{"input_tokens":120,"output_tokens":45,"cache_creation_input_tokens":10,"cache_read_input_tokens":900}}`

// fakeVM is a sandbox that returns the files it got under /work, edited.
type fakeVM struct {
	edit   func(ws map[string]sandbox.File)
	stdout string
	err    error
	jobs   []sandbox.Job
}

func (f *fakeVM) Run(ctx context.Context, job sandbox.Job) (sandbox.Result, error) {
	f.jobs = append(f.jobs, job)
	if f.err != nil {
		return sandbox.Result{}, f.err
	}
	ws := map[string]sandbox.File{}
	for p, file := range job.Files {
		if rel, ok := strings.CutPrefix(p, sandbox.WorkDir+"/"); ok {
			ws[rel] = file
		}
	}
	f.edit(ws)
	return sandbox.Result{Stdout: f.stdout, Workspace: ws}, nil
}

func builder(t *testing.T, dir string, vm sandbox.Sandbox) *Builder {
	t.Helper()
	h, err := sandbox.Lookup("claude-code")
	if err != nil {
		t.Fatal(err)
	}
	return &Builder{Dir: dir, TasksFile: tasksFile, Model: "claude-sonnet-5-5", Applier: applier(dir),
		VM: VM{Harness: h, Snapshot: "snap", Sandbox: vm, Domains: []string{"proxy.golang.org"}, Memory: "4G", CPUs: 4,
			State: filepath.Join(t.TempDir(), "kobo"),
			Now:   func() time.Time { return time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC) }}}
}

func task1(t *testing.T) Attempt {
	p, _ := ParseTasks([]byte(plan))
	return Attempt{Task: p.Task("1"), Try: 1}
}

func TestBuilderAttempt(t *testing.T) {
	dir, base := applyRepo(t)
	vm := &fakeVM{stdout: resultJSON, edit: func(ws map[string]sandbox.File) {
		ws["docs/b.md"] = sandbox.Text([]byte("# B\n"))
		ws[outDir+"commit-msg"] = sandbox.Text([]byte("feat(docs): add b\n"))
		ws[outDir+"notes.txt"] = sandbox.Text([]byte("scratch\n"))
	}}
	b := builder(t, dir, vm)
	if res := b.Attempt(context.Background(), task1(t)); res.Outcome != Committed {
		t.Fatalf("Attempt() = %+v", res)
	}
	if got := git(t, dir, "log", "-1", "--format=%s"); got != "feat(docs): add b" {
		t.Errorf("commit subject = %q", got)
	}
	tree := git(t, dir, "ls-tree", "-r", "--name-only", "HEAD")
	if strings.Contains(tree, outDir) || git(t, dir, "rev-parse", "HEAD^") != base {
		t.Errorf("tree:\n%s", tree)
	}
	jobs, _ := Jobs(b.State)
	if len(jobs) != 1 || jobs[0].Role != "builder" || jobs[0].Task != "1" || jobs[0].Result != "committed" ||
		jobs[0].Tokens.Input != 120 || jobs[0].Tokens.Output != 45 {
		t.Errorf("job log = %+v", jobs)
	}
}

func TestBuilderJob(t *testing.T) {
	dir, base := applyRepo(t)
	// A local skill as a folder, and one as a link into skills/.
	for p, data := range map[string]string{
		".agents/skills/kobo-build/SKILL.md":     "---\nname: kobo-build\n---\n",
		".agents/skills/kobo-build/CHANGELOG.md": "# Changelog\n",
		"skills/demo/SKILL.md":                   "---\nname: demo\n---\n",
		"skills/demo/references/a.md":            "a\n",
		"skills/demo/evals/scenario-1/task.md":   "eval\n",
	} {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), []byte(data), 0o644)
	}
	os.Symlink("../../skills/demo", filepath.Join(dir, ".agents/skills/demo"))
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "chore: skills")
	sent, err := FilesAt(Git{dir}, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	b := builder(t, dir, nil)
	a := task1(t)
	a.Try, a.Feedback = 2, "docs/b.md:1: long (30 words)"
	job := b.Job(sent, a)

	home := b.Harness.SkillDir("demo")
	for _, want := range []string{"/work/docs/a.md", "/work/run.sh", sandbox.PromptFile,
		b.Harness.SkillDir("kobo-build") + "/SKILL.md", home + "/SKILL.md", home + "/references/a.md"} {
		if _, ok := job.Files[want]; !ok {
			t.Errorf("the job lacks %s", want)
		}
	}
	for _, not := range []string{b.Harness.SkillDir("kobo-build") + "/CHANGELOG.md", home + "/evals/scenario-1/task.md"} {
		if _, ok := job.Files[not]; ok {
			t.Errorf("the job has %s, which installs leave out", not)
		}
	}
	for p := range job.Files {
		if strings.Contains(p, "/.git/") {
			t.Errorf("the job has %s", p)
		}
	}
	if f := job.Files["/work/run.sh"]; f.Mode != 0o755 {
		t.Errorf("run.sh mode = %o", f.Mode)
	}
	prompt := string(job.Files[sandbox.PromptFile].Data)
	for _, want := range []string{"kobo-build skill", "task 1 of " + tasksFile + ": First", "try 2", "long (30 words)"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt lacks %q:\n%s", want, prompt)
		}
	}
	cmd := strings.Join(job.Command, " ")
	if !strings.Contains(cmd, "cp -a /job/out/. /work/"+outDir) || !strings.Contains(cmd, "exit $status") {
		t.Errorf("command = %s", cmd)
	}
	if !job.CopyWorkspace || job.Memory != "4G" || job.CPUs != 4 || job.Domains[len(job.Domains)-1] != "proxy.golang.org" {
		t.Errorf("job = %+v", job)
	}
	_ = base
}

func TestBuilderUsageLimitAndTimeout(t *testing.T) {
	limit, err := os.ReadFile("../sandbox/testdata/claude-p-limit.json")
	if err != nil {
		t.Fatal(err)
	}
	dir, base := applyRepo(t)
	b := builder(t, dir, &fakeVM{stdout: string(limit), edit: func(map[string]sandbox.File) {}})
	if res := b.Attempt(context.Background(), task1(t)); res.Outcome != Limited {
		t.Errorf("Attempt() at the limit = %+v", res)
	}
	b.Sandbox = &fakeVM{err: sandbox.ErrTimeout}
	if res := b.Attempt(context.Background(), task1(t)); res.Outcome != Failed || !strings.Contains(res.Feedback, "out of time") {
		t.Errorf("Attempt() after a timeout = %+v", res)
	}
	jobs, _ := Jobs(b.State)
	if len(jobs) != 2 || jobs[0].Result != "usage limit" || jobs[1].Result != "timed out" {
		t.Errorf("job log = %+v", jobs)
	}
	if git(t, dir, "rev-parse", "HEAD") != base {
		t.Error("HEAD moved")
	}
}

// A job ended by Ctrl-C is stopped, not a failed try.
func TestBuilderCancelled(t *testing.T) {
	dir, _ := applyRepo(t)
	b := builder(t, dir, &fakeVM{err: fmt.Errorf("%w after 30m0s", sandbox.ErrTimeout)})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if res := b.Attempt(ctx, task1(t)); res.Outcome != Stopped || !errors.Is(res.Err, context.Canceled) {
		t.Errorf("Attempt() after a cancel = %+v", res)
	}
	jobs, _ := Jobs(b.State)
	if len(jobs) != 1 || jobs[0].Result != "stopped" {
		t.Errorf("job log = %+v", jobs)
	}
}

// A job log that cannot be written is reported on the run's output.
func TestBuilderJobLogErrorGoesToOut(t *testing.T) {
	dir, _ := applyRepo(t)
	b := builder(t, dir, &fakeVM{err: sandbox.ErrTimeout})
	file := filepath.Join(t.TempDir(), "file")
	os.WriteFile(file, nil, 0o644)
	b.State = filepath.Join(file, "kobo")
	var out strings.Builder
	b.Out = &out
	b.Attempt(context.Background(), task1(t))
	if !strings.Contains(out.String(), "writing the job log") {
		t.Errorf("output = %q", out.String())
	}
}
