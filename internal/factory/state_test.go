package factory

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// deadPID returns the process ID of a process that has ended.
func deadPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	return cmd.Process.Pid
}

var at = time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)

func TestStartRun(t *testing.T) {
	state := filepath.Join(t.TempDir(), "kobo")
	if r, err := LoadRun(state); r != nil || err != nil {
		t.Fatalf("LoadRun() with no file = %v, %v", r, err)
	}
	r, err := Start(state, at)
	if err != nil {
		t.Fatal(err)
	}
	if r.PID != os.Getpid() || r.Stage != StageBuilding {
		t.Errorf("Start() = %+v", r)
	}

	// Another live process owns the run: the parent of this test.
	r.PID = os.Getppid()
	r.Tries["3"] = 2
	r.Round = 1
	r.Verified = "abc123"
	if err := r.Save(state); err != nil {
		t.Fatal(err)
	}
	if _, err := Start(state, at); err == nil || !strings.Contains(err.Error(), "a run is in progress") {
		t.Errorf("Start() while another run lives = %v", err)
	}

	// That process ended: the run is taken over, with its tries.
	r.PID = deadPID(t)
	r.Save(state)
	r2, err := Start(state, at)
	if err != nil {
		t.Fatal(err)
	}
	if r2.Tries["3"] != 2 || r2.Round != 1 || r2.Verified != "abc123" || r2.PID != os.Getpid() {
		t.Errorf("Start() after a stopped run = %+v, want its tries, round and verified commit", r2)
	}
	back, _ := LoadRun(state)
	if back.PID != os.Getpid() {
		t.Errorf("run.json has pid %d, want this process", back.PID)
	}
}

func TestJobs(t *testing.T) {
	state := filepath.Join(t.TempDir(), "kobo")
	if jobs, err := Jobs(state); jobs != nil || err != nil {
		t.Fatalf("Jobs() with no file = %v, %v", jobs, err)
	}
	j := Job{Role: "builder", Task: "3", Start: at, Seconds: 90, Tokens: sandbox.Tokens{Input: 10, Output: 5}, Result: "done"}
	if err := AddJob(state, j); err != nil {
		t.Fatal(err)
	}
	// A line cut off by a crash.
	f, _ := os.OpenFile(filepath.Join(state, jobsFile), os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(`{"role":"verif`)
	f.Close()
	AddJob(state, Job{Role: "verifier", Start: at, Seconds: 30, Result: "pass"})

	jobs, err := Jobs(state)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 || jobs[0] != j || jobs[1].Role != "verifier" {
		t.Errorf("Jobs() = %+v", jobs)
	}
}

type fakeGH map[string]*PR

func (f fakeGH) PRFor(branch string) (*PR, error) {
	if branch == "feature/broken" {
		return nil, errors.New("gh: not logged in")
	}
	return f[branch], nil
}

func TestStatus(t *testing.T) {
	root := mainRepo(t)
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@t")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@t")
	items := map[string]WorkItem{}
	for _, slug := range []string{"plan", "approved", "build", "failed", "verified", "open", "merged", "broken"} {
		w, err := New(root, "idea "+slug, slug)
		if err != nil {
			t.Fatal(err)
		}
		items[slug] = w
	}
	// An approved spec: the branch has a number and an Implementing spec.
	w := items["approved"]
	git(t, w.Dir, "branch", "-m", "feature/0003-approved")
	os.MkdirAll(filepath.Join(w.Dir, "specs", "0003-approved"), 0o755)
	os.WriteFile(filepath.Join(w.Dir, "specs", "0003-approved", "spec.md"), []byte("---\nstatus: Implementing\ndepth: Quick\n---\n"), 0o644)
	git(t, w.Dir, "add", "specs")
	git(t, w.Dir, "commit", "-q", "-m", "docs(specs): approve the plan of spec 0003")

	run := func(slug, stage string, pid int) {
		state, _ := StateDir(items[slug].Dir)
		(&Run{Stage: stage, PID: pid, Started: at}).Save(state)
	}
	run("build", StageBuilding, os.Getppid())
	run("failed", StageFailed, deadPID(t))
	run("verified", StageVerified, deadPID(t))
	state, _ := StateDir(items["build"].Dir)
	AddJob(state, Job{Role: "builder", Seconds: 60, Tokens: sandbox.Tokens{Input: 1000, CacheRead: 500, Output: 200}})
	AddJob(state, Job{Role: "builder", Seconds: 30, Tokens: sandbox.Tokens{Input: 1000, Output: 300}})

	gh := fakeGH{
		"feature/open":   {Number: 12, State: "OPEN"},
		"feature/merged": {Number: 9, State: "MERGED"},
	}
	before := git(t, root, "worktree", "list", "--porcelain")

	got, err := Status(root, gh)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"feature/plan": PhasePlanning, "feature/0003-approved": PhaseApproved, "feature/build": PhaseBuilding,
		"feature/failed": PhaseFailed, "feature/open": PhasePROpen, "feature/merged": PhaseMerged,
		"feature/broken": PhasePlanning, "feature/verified": PhaseVerified,
	}
	if len(got) != len(want) {
		t.Fatalf("Status() found %d work items, want %d: %+v", len(got), len(want), got)
	}
	for _, s := range got {
		if s.Phase != want[s.Branch] {
			t.Errorf("%s: phase %q, want %q", s.Branch, s.Phase, want[s.Branch])
		}
		if s.Branch == "feature/build" && (s.Jobs != 2 || s.Time != 90*time.Second || s.Tokens.Input != 2000 || s.Tokens.Output != 500) {
			t.Errorf("feature/build totals = %+v", s)
		}
		if s.Branch == "feature/broken" && !strings.Contains(s.Problem, "not logged in") {
			t.Errorf("feature/broken problem = %q", s.Problem)
		}
		if s.LastCommit == "" {
			t.Errorf("%s has no last commit", s.Branch)
		}
	}

	var out strings.Builder
	PrintStatus(&out, got)
	for _, w := range []string{"feature/build", "building", "#12 open", "2.5k/500", "1m30s", "broken: gh: not logged in"} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("PrintStatus() lacks %q:\n%s", w, out.String())
		}
	}

	// Status changes nothing.
	if after := git(t, root, "worktree", "list", "--porcelain"); after != before {
		t.Error("Status() changed the worktrees")
	}
	for _, w := range items {
		if out := git(t, w.Dir, "status", "--porcelain"); out != "" {
			t.Errorf("%s is not clean after Status():\n%s", w.Dir, out)
		}
	}
}
