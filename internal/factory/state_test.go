package factory

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// holdLock holds the run lock of state on a file of its own, as another
// kobo process would. The returned function lets it go.
func holdLock(t *testing.T, state string) func() {
	t.Helper()
	os.MkdirAll(state, 0o755)
	f, err := os.OpenFile(filepath.Join(state, lockFile), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	return func() { f.Close() }
}

var at = time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)

func TestStartRun(t *testing.T) {
	state := filepath.Join(t.TempDir(), "kobo")
	if r, err := LoadRun(state); r != nil || err != nil {
		t.Fatalf("LoadRun() with no file = %v, %v", r, err)
	}
	// Another process holds the run, with tries and a round used. The
	// process ID in run.json is that of a live process that is not kobo,
	// as when the system gave a dead kobo's ID to another program.
	(&Run{Stage: StageBuilding, PID: os.Getppid(), Tries: map[string]int{"3": 2}, Round: 1, Verified: "abc123"}).Save(state)
	release := holdLock(t, state)
	if _, err := Start(state); err == nil || !strings.Contains(err.Error(), "a run is in progress") {
		t.Errorf("Start() while another run holds the lock = %v", err)
	}
	if !Running(state) {
		t.Error("Running() = false while another run holds the lock")
	}

	// That process ended, whatever its ID names now: the run is taken
	// over, with its tries.
	release()
	if Running(state) {
		t.Error("Running() = true after the lock was let go")
	}
	r2, err := Start(state)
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
	j := Job{Role: "builder", Task: "3", Start: at, Seconds: 90, Tokens: sandbox.Tokens{Input: 10, Output: 5}, Result: "done",
		Cost: 0.5, Models: map[string]sandbox.ModelUsage{"claude-opus-5-5": {Tokens: sandbox.Tokens{Input: 10}, Cost: 0.5}}}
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
	if len(jobs) != 2 || !reflect.DeepEqual(jobs[0], j) || jobs[1].Role != "verifier" {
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
	for _, slug := range []string{"plan", "approved", "build", "failed", "verified", "open", "merged", "broken", "stale"} {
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

	run := func(slug, stage string) string {
		state, _ := StateDir(items[slug].Dir)
		(&Run{Stage: stage, PID: os.Getppid(), Stopped: "task 2 failed 3 times"}).Save(state)
		return state
	}
	defer holdLock(t, run("build", StageBuilding))()
	run("failed", StageFailed)
	run("verified", StageVerified)
	// A building run whose process ended does not show as building,
	// even though its process ID is in use.
	run("stale", StageBuilding)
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
	if running, err := RunningItems(root); err != nil || len(running) != 1 || running[0] != items["build"].Dir {
		t.Errorf("RunningItems() = %v, %v, want only %s", running, err, items["build"].Dir)
	}
	want := map[string]string{
		"feature/plan": PhasePlanning, "feature/0003-approved": PhaseApproved, "feature/build": PhaseBuilding,
		"feature/failed": PhaseFailed, "feature/open": PhasePROpen, "feature/merged": PhaseMerged,
		"feature/broken": PhasePlanning, "feature/verified": PhaseVerified, "feature/stale": PhasePlanning,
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
	}

	var out strings.Builder
	PrintStatus(&out, got, false)
	for _, w := range []string{"feature/build", "building", "#12 open", "2.5k/500", "1m30s", "broken: gh: not logged in", "failed stopped: task 2 failed 3 times"} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("PrintStatus() lacks %q:\n%s", w, out.String())
		}
	}
	// Only a failed run says why it stopped.
	if strings.Count(out.String(), " stopped: ") != 1 {
		t.Errorf("PrintStatus() shows more than the failed run's reason:\n%s", out.String())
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

func TestStartLogOffset(t *testing.T) {
	state := filepath.Join(t.TempDir(), "kobo")
	r, err := Start(state)
	if err != nil {
		t.Fatal(err)
	}
	if r.LogOffset != 0 {
		t.Errorf("LogOffset = %d with no run.log, want 0", r.LogOffset)
	}

	state2 := filepath.Join(t.TempDir(), "kobo")
	os.MkdirAll(state2, 0o755)
	os.WriteFile(filepath.Join(state2, RunLog), []byte("older run\n"), 0o644)
	r2, err := Start(state2)
	if err != nil {
		t.Fatal(err)
	}
	if r2.LogOffset != 10 {
		t.Errorf("LogOffset = %d, want 10", r2.LogOffset)
	}
	back, _ := LoadRun(state2)
	if back.LogOffset != 10 {
		t.Errorf("run.json log_offset = %d, want 10", back.LogOffset)
	}
}

func TestRunPullRequestOmittedWhenEmpty(t *testing.T) {
	state := t.TempDir()
	(&Run{Stage: StageDone}).Save(state)
	data, _ := os.ReadFile(filepath.Join(state, runFile))
	if strings.Contains(string(data), "pull_request") || !strings.Contains(string(data), `"log_offset": 0`) {
		t.Errorf("run.json = %s", data)
	}
	(&Run{Stage: StageDone, PullRequest: "https://x/pull/1"}).Save(state)
	back, _ := LoadRun(state)
	if back.PullRequest != "https://x/pull/1" {
		t.Errorf("PullRequest = %q", back.PullRequest)
	}
}

func TestStartLockRetry(t *testing.T) {
	old := lockWait
	lockWait = 300 * time.Millisecond
	defer func() { lockWait = old }()

	share := func(state string) *os.File {
		os.MkdirAll(state, 0o755)
		f, err := os.OpenFile(filepath.Join(state, lockFile), os.O_CREATE|os.O_RDWR, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB); err != nil {
			t.Fatal(err)
		}
		return f
	}

	freed := filepath.Join(t.TempDir(), "kobo")
	f := share(freed)
	go func() {
		time.Sleep(50 * time.Millisecond)
		f.Close()
	}()
	if _, err := Start(freed); err != nil {
		t.Errorf("Start() with a lock freed within lockWait = %v", err)
	}

	kept := filepath.Join(t.TempDir(), "kobo")
	g := share(kept)
	defer g.Close()
	if _, err := Start(kept); err == nil || !strings.Contains(err.Error(), "in progress") {
		t.Errorf("Start() with a lock held past lockWait = %v", err)
	}
}

func TestJobOmitsEmptyCostAndModels(t *testing.T) {
	data, err := json.Marshal(Job{Role: "builder"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "cost_usd") || strings.Contains(string(data), "models") {
		t.Errorf("Job without figures = %s, want no cost_usd or models", data)
	}
	state := t.TempDir()
	os.WriteFile(filepath.Join(state, jobsFile), []byte(`{"role":"builder","start":"2026-01-02T03:04:05Z","seconds":1,"tokens":{"Input":1,"Output":2,"CacheWrite":3,"CacheRead":4},"result":"done"}`+"\n"), 0o644)
	jobs, err := Jobs(state)
	if err != nil || len(jobs) != 1 || jobs[0].Cost != 0 || jobs[0].Models != nil {
		t.Errorf("Jobs(old line) = %+v, %v", jobs, err)
	}
}

func TestSaveCallsOnSave(t *testing.T) {
	state := filepath.Join(t.TempDir(), "kobo")
	var saw string
	r := &Run{Stage: StageBuilding, OnSave: func(r *Run) {
		data, _ := os.ReadFile(filepath.Join(state, runFile))
		saw = string(data)
	}}
	if err := r.Save(state); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(saw, `"building"`) || strings.Contains(saw, "OnSave") {
		t.Errorf("OnSave saw %q", saw)
	}
}

func TestStatusFromWorktrees(t *testing.T) {
	root := mainRepo(t)
	var items []WorkItem
	for _, slug := range []string{"one", "two"} {
		w, err := New(root, "idea "+slug, slug)
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, w)
	}
	for _, dir := range []string{root, items[0].Dir, items[1].Dir} {
		if main, err := MainCheckout(dir); err != nil || main != (dir == root) {
			t.Errorf("MainCheckout(%s) = %v, %v", dir, main, err)
		}
	}
	got, err := Status(root, fakeGH{})
	if err != nil || len(got) != 2 {
		t.Fatalf("Status(main) = %+v, %v, want 2 items", got, err)
	}
	for _, w := range items {
		got, err := Status(w.Dir, fakeGH{})
		if err != nil || len(got) != 1 || got[0].Branch != w.Branch {
			t.Errorf("Status(%s) = %+v, %v, want only %s", w.Dir, got, err, w.Branch)
		}
	}
}

func TestRunKeepsBase(t *testing.T) {
	state := t.TempDir()
	r := &Run{Stage: StageBuilding, Base: "abc123"}
	if err := r.Save(state); err != nil {
		t.Fatal(err)
	}
	got, err := LoadRun(state)
	if err != nil || got.Base != "abc123" {
		t.Errorf("LoadRun() = %+v, %v; want base abc123", got, err)
	}
}
