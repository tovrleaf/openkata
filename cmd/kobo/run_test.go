package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/evals"
	"github.com/tovrleaf/openkata/internal/factory"
	hdr "github.com/tovrleaf/openkata/internal/herdr"
	"github.com/tovrleaf/openkata/internal/sandbox"
	"github.com/tovrleaf/openkata/internal/settings"
)

func TestRunFlags(t *testing.T) {
	f := settings.Factory{Concurrency: 2, TaskTries: 3, VerificationRounds: 3}
	runFlags{concurrency: 1, rounds: 5}.apply(&f)
	if f.Concurrency != 1 || f.TaskTries != 3 || f.VerificationRounds != 5 {
		t.Errorf("apply() = %+v", f)
	}

	tests := []struct {
		args []string
		want string
	}{
		{[]string{"--concurrency", "0"}, "error: --concurrency must be 1 or more"},
		{[]string{"--task-tries=-1"}, "error: --task-tries must be 1 or more"},
		{[]string{"extra"}, "Usage: kobo run"},
		{[]string{"--nope"}, "flag provided but not defined"},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		if code := runRun(tt.args, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), tt.want) {
			t.Errorf("runRun(%q) = %d, %q; want 2 and %q", tt.args, code, stderr.String(), tt.want)
		}
	}
}

func TestUnknownHarnessListsKnown(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, settings.File),
		[]byte("factory:\n  roles:\n    builder: { harness: nope, model: m }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := settings.Load(root, sandbox.Names())
	if err == nil || !strings.Contains(err.Error(), `"nope"`) || !strings.Contains(err.Error(), "known harnesses are: claude-code") {
		t.Errorf("settings.Load() = %v", err)
	}
}

func TestEvalLog(t *testing.T) {
	state := t.TempDir()
	log := evalLog(state, "create-rule", io.Discard)
	log(evals.JobLog{Role: "eval agent", Scenario: "scenario-1", Seconds: 12, Tokens: sandbox.Tokens{Output: 40}, Result: "done"})
	log(evals.JobLog{Role: "eval judge", Scenario: "scenario-1", Seconds: 3, Result: "usage limit"})
	jobs, err := factory.Jobs(state)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 || jobs[0].Role != "eval agent" || jobs[0].Task != "create-rule/scenario-1" ||
		jobs[0].Tokens.Output != 40 || jobs[1].Result != "usage limit" {
		t.Errorf("jobs = %+v", jobs)
	}
}

// testRepo makes a repository with one commit and returns it with that
// commit.
func testRepo(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "one"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	head, err := factory.Git{Dir: dir}.Run("rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return dir, head
}

// noRebase is a late sync that finds nothing new.
var noRebase = lateRebase{sync: func(context.Context) (factory.SyncResult, error) { return factory.SyncResult{}, nil }}

// fakeLate returns a late sync that answers with results in turn, a
// make ci that answers with fails in turn, and the calls they got.
func fakeLate(results []factory.SyncResult, fails []*factory.Failure, calls *[]string) lateRebase {
	return lateRebase{
		sync: func(context.Context) (factory.SyncResult, error) {
			*calls = append(*calls, "sync")
			r := results[0]
			results = results[1:]
			return r, nil
		},
		ci: func(context.Context) (*factory.Failure, error) {
			*calls = append(*calls, "ci")
			f := fails[0]
			fails = fails[1:]
			return f, nil
		},
		fix: func(factory.Failure, string) error { *calls = append(*calls, "fix"); return nil },
	}
}

func TestVerifyAndOpenLateRebase(t *testing.T) {
	root, head := testRepo(t)
	moved := factory.SyncResult{Base: "abcdef123", Moved: true, Count: 1}
	conflict := factory.SyncResult{Base: "abcdef123", Moved: true, Conflicts: []string{"a.txt"}}
	still := factory.SyncResult{Base: "abcdef123"}
	tests := []struct {
		name    string
		results []factory.SyncResult
		fails   []*factory.Failure
		want    string
		rounds  int
	}{
		{"not moved", []factory.SyncResult{still}, nil, "sync", 0},
		{"moved, make ci passes", []factory.SyncResult{moved}, []*factory.Failure{nil}, "sync ci", 0},
		{"make ci fails", []factory.SyncResult{moved, still}, []*factory.Failure{{Source: "make ci"}}, "sync ci fix sync", 1},
		{"conflict", []factory.SyncResult{conflict, still}, nil, "sync sync", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			run := &factory.Run{Verified: head}
			rounds := 0
			verify := func(context.Context) error { rounds++; return nil }
			var calls []string
			openPR := func(context.Context, func(string) error) (string, error) { return "url", nil }
			late := fakeLate(tt.results, tt.fails, &calls)
			if tt.name == "moved, make ci passes" {
				// The rebase gives the branch a new HEAD.
				inner := late.sync
				late.sync = func(ctx context.Context) (factory.SyncResult, error) {
					g := factory.Git{Dir: root}
					if _, err := g.Run("-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "moved"); err != nil {
						t.Fatal(err)
					}
					return inner(ctx)
				}
				defer (factory.Git{Dir: root}).Run("reset", "-q", "--hard", head)
			}
			if err := verifyAndOpen(context.Background(), run, t.TempDir(), root, "specs/0007-demo", verify, late, openPR, io.Discard); err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(calls, " "); got != tt.want || rounds != tt.rounds || run.Stage != factory.StageDone {
				t.Errorf("calls %q, rounds %d, stage %s; want %q and %d rounds", got, rounds, run.Stage, tt.want, tt.rounds)
			}
			if tt.name == "moved, make ci passes" {
				if now, _ := (factory.Git{Dir: root}).Run("rev-parse", "HEAD"); run.Verified != now || now == head {
					t.Errorf("Verified = %q, want the new HEAD %q", run.Verified, now)
				}
			}
		})
	}

	// A sync that fails stops the run before the pull request.
	run := &factory.Run{Verified: head}
	late := lateRebase{sync: func(context.Context) (factory.SyncResult, error) {
		return factory.SyncResult{}, errors.New("fetch failed")
	}}
	opened := false
	openPR := func(context.Context, func(string) error) (string, error) { opened = true; return "", nil }
	if err := verifyAndOpen(context.Background(), run, t.TempDir(), root, "specs/0007-demo", nil, late, openPR, io.Discard); err == nil || opened {
		t.Errorf("verifyAndOpen() = %v, opened %v; want the sync error and no pull request", err, opened)
	}
}

// A run verified at HEAD goes straight to the pull request, and the PR
// step's fragment commit is recorded as verified. Without the skip,
// every rerun would build VMs for a full round.
func TestVerifyAndOpenResumes(t *testing.T) {
	root, head := testRepo(t)
	state := t.TempDir()
	run := &factory.Run{Stage: factory.StageFailed, Verified: head}
	rounds := 0
	verify := func(context.Context) error { rounds++; return nil }
	opened := 0
	openPR := func(_ context.Context, committed func(string) error) (string, error) {
		opened++
		return "https://example.test/pull/1", committed("fragment-commit")
	}

	var out strings.Builder
	if err := verifyAndOpen(context.Background(), run, state, root, "specs/0007-demo", verify, noRebase, openPR, &out); err != nil {
		t.Fatal(err)
	}
	if rounds != 0 || opened != 1 || !strings.Contains(out.String(), "★ specs/0007-demo passed verification at this commit, so the pull request is next.") {
		t.Errorf("rounds %d, pull requests %d, output %q; want no round and one pull request", rounds, opened, out.String())
	}
	saved, err := factory.LoadRun(state)
	if err != nil || saved.Stage != factory.StageDone || saved.Verified != "fragment-commit" || saved.PullRequest != "https://example.test/pull/1" {
		t.Errorf("run.json = %+v, %v; want done, verified at the fragment commit", saved, err)
	}

	// A run verified at another commit runs the rounds first.
	run = &factory.Run{Verified: "older"}
	out.Reset()
	if err := verifyAndOpen(context.Background(), run, state, root, "specs/0007-demo", verify, noRebase, openPR, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "★ specs/0007-demo is built and verified, in round 0.\n") {
		t.Errorf("output = %q, want the built and verified line", out.String())
	}
	if rounds != 1 || opened != 2 {
		t.Errorf("rounds %d, pull requests %d; want one more of each", rounds, opened)
	}

	// A failed round opens no pull request.
	run = &factory.Run{}
	failed := func(context.Context) error { return factory.ErrLimit }
	if err := verifyAndOpen(context.Background(), run, state, root, "specs/0007-demo", failed, noRebase, openPR, io.Discard); !errors.Is(err, factory.ErrLimit) || opened != 2 {
		t.Errorf("verifyAndOpen() = %v after %d pull requests, want ErrLimit and none more", err, opened)
	}
}

// fakePlannerHerdr answers hc ls with one planner terminal, and
// records the text of hc send.
func fakePlannerHerdr(sent *[]string, sendErr error, noPlanner ...bool) hdr.Herdr {
	noPlanner0 := len(noPlanner) > 0 && noPlanner[0]
	return hdr.Herdr{Run: func(name string, args ...string) ([]byte, error) {
		switch {
		case len(args) > 0 && args[0] == "ls":
			if noPlanner0 {
				return []byte(`{"terminals":[]}`), nil
			}
			return []byte(`{"terminals":[{"address":"t1","state":"live"}]}`), nil
		case len(args) > 0 && args[0] == "send":
			*sent = append(*sent, args[len(args)-1])
			return nil, sendErr
		}
		return nil, nil
	}}
}

func TestNotifyPlanner(t *testing.T) {
	herdrAvailable = func() bool { return true }
	t.Cleanup(func() { herdrAvailable = hdr.Available })

	state := t.TempDir()
	log := filepath.Join(state, "run.log")
	tests := []struct {
		name string
		run  factory.Run
		want string
	}{
		{"done", factory.Run{Stage: factory.StageDone, PullRequest: "https://example.test/pull/9"},
			"kobo run of specs/0007-demo ended: the pull request is open: https://example.test/pull/9. Log: " + log},
		{"failed", factory.Run{Stage: factory.StageFailed, Stopped: "task 3 failed its last try"},
			"kobo run of specs/0007-demo ended: it failed: task 3 failed its last try. Log: " + log},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			run := tt.run
			if err := run.Save(state); err != nil {
				t.Fatal(err)
			}
			var sent []string
			var out strings.Builder
			notifyPlanner(fakePlannerHerdr(&sent, nil), "/wt", "specs/0007-demo", state, &out)
			syms := factory.SymStart + factory.SymRetry + factory.SymOK + factory.SymFail + factory.SymPause + factory.SymError + factory.SymRound + factory.SymDone + factory.SymNext + factory.SymWarn
			if len(sent) == 1 && strings.ContainsAny(sent[0], syms) {
				t.Errorf("planner message %q has a symbol", sent[0])
			}
			if len(sent) != 1 || sent[0] != tt.want || out.Len() != 0 {
				t.Errorf("sent %q, output %q; want %q and no output", sent, out.String(), tt.want)
			}
		})
	}

	t.Run("failed send", func(t *testing.T) {
		var sent []string
		var out strings.Builder
		notifyPlanner(fakePlannerHerdr(&sent, errors.New("boom")), "/wt", "specs/0007-demo", state, &out)
		if !strings.Contains(out.String(), "⚠ sending the result to the planner:") || !strings.Contains(out.String(), "boom") {
			t.Errorf("output %q, want a warning with the error", out.String())
		}
	})

	t.Run("no planner pane", func(t *testing.T) {
		var sent []string
		var out strings.Builder
		notifyPlanner(fakePlannerHerdr(&sent, nil, true), "/wt", "specs/0007-demo", state, &out)
		want := "⚠ sending the result to the planner: no planner pane for /wt\n"
		if len(sent) != 0 || out.String() != want {
			t.Errorf("sent %q, output %q; want %q", sent, out.String(), want)
		}
	})

	t.Run("outside Herdr", func(t *testing.T) {
		herdrAvailable = func() bool { return false }
		var sent []string
		var out strings.Builder
		notifyPlanner(fakePlannerHerdr(&sent, nil), "/wt", "specs/0007-demo", state, &out)
		if len(sent) != 0 || out.Len() != 0 {
			t.Errorf("sent %q, output %q; want neither", sent, out.String())
		}
	})
}

// A failed run commits usage.json when it has jobs, and a run without
// jobs commits nothing.
func TestCommitUsageOnFailure(t *testing.T) {
	root, _ := testRepo(t)
	for _, kv := range [][]string{{"user.name", "t"}, {"user.email", "t@t"}, {"commit.gpgsign", "false"}} {
		if out, err := exec.Command("git", "-C", root, "config", kv[0], kv[1]).CombinedOutput(); err != nil {
			t.Fatalf("git config: %v\n%s", err, out)
		}
	}
	spec := "specs/0007-demo"
	if err := os.MkdirAll(filepath.Join(root, spec), 0o755); err != nil {
		t.Fatal(err)
	}
	state := t.TempDir()
	var warn strings.Builder
	commitUsage(root, spec, state, &warn)
	if _, err := os.Stat(filepath.Join(root, spec, factory.UsageFile)); err == nil {
		t.Error("usage.json written for a run without jobs")
	}

	if err := factory.AddJob(state, factory.Job{Role: "pr writer", Seconds: 3, Cost: 1}); err != nil {
		t.Fatal(err)
	}
	commitUsage(root, spec, state, &warn)
	subject, err := factory.Git{Dir: root}.Run("log", "-1", "--format=%s")
	if err != nil || subject != "chore(specs): record the usage of 0007" || warn.Len() > 0 {
		t.Errorf("last commit = %q, %v, warnings %q", subject, err, warn.String())
	}
	data, err := os.ReadFile(filepath.Join(root, spec, factory.UsageFile))
	if err != nil || !strings.Contains(string(data), "pr writer") {
		t.Errorf("usage.json = %q, %v", data, err)
	}
}

func TestFailRunKeepsVerified(t *testing.T) {
	root, head := testRepo(t)
	for _, kv := range [][]string{{"user.name", "t"}, {"user.email", "t@t"}, {"commit.gpgsign", "false"}} {
		if out, err := exec.Command("git", "-C", root, "config", kv[0], kv[1]).CombinedOutput(); err != nil {
			t.Fatalf("git config: %v\n%s", err, out)
		}
	}
	spec := "specs/0007-demo"
	if err := os.MkdirAll(filepath.Join(root, spec), 0o755); err != nil {
		t.Fatal(err)
	}
	state := t.TempDir()
	if err := factory.AddJob(state, factory.Job{Role: "pr writer", Seconds: 3, Cost: 1}); err != nil {
		t.Fatal(err)
	}
	run := &factory.Run{Verified: head}
	var warn strings.Builder
	failRun(run, root, spec, state, errors.New("push failed"), &warn)
	now, err := factory.Git{Dir: root}.Run("rev-parse", "HEAD")
	if err != nil || now == head {
		t.Fatalf("HEAD = %q, %v: the usage commit was not made", now, err)
	}
	if run.Verified != now {
		t.Errorf("Verified = %q, want the new HEAD %q", run.Verified, now)
	}
	saved, err := factory.LoadRun(state)
	if err != nil || saved.Verified != now || saved.Stage != factory.StageFailed {
		t.Errorf("saved run = %+v, %v", saved, err)
	}
}

// A run that stops writes its error with the ✗ symbol.
func TestRunStopLine(t *testing.T) {
	t.Chdir(t.TempDir())
	var stdout, stderr strings.Builder
	if code := runRun(nil, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "✗ ") {
		t.Errorf("runRun() = %d, %q; want 1 and a ✗ line", code, stderr.String())
	}
}

// The line about stale VMs starts with the ⚠ symbol.
func TestRemovedLine(t *testing.T) {
	want := "⚠ Removed 2 VMs a stopped run left.\n"
	if got := removedLine(2); got != want {
		t.Errorf("removedLine(2) = %q, want %q", got, want)
	}
}

type openPRGitHub struct{ pr *factory.PR }

func (g openPRGitHub) PRFor(string) (*factory.PR, error) { return g.pr, nil }

func TestHasOpenPR(t *testing.T) {
	root := t.TempDir()
	g := factory.Git{Dir: root}
	if _, err := g.Run("init", "-q", "-b", "feat"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		pr   *factory.PR
		want bool
	}{{&factory.PR{State: "OPEN", URL: "https://x/1"}, true}, {nil, false}, {&factory.PR{State: "MERGED"}, false}} {
		if got, err := hasOpenPR(openPRGitHub{c.pr}, g); err != nil || got != c.want {
			t.Errorf("%+v: %v, %v; want %v", c.pr, got, err, c.want)
		}
	}
}

func TestKeepBase(t *testing.T) {
	root := t.TempDir()
	g := factory.Git{Dir: root}
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "a"},
		{"update-ref", "refs/remotes/origin/main", "HEAD"},
		{"checkout", "-q", "-b", "feat"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "b"},
	} {
		if _, err := g.Run(args...); err != nil {
			t.Fatal(err)
		}
	}
	before, _ := g.Run("rev-parse", "HEAD")
	base, _ := g.Run("rev-parse", "origin/main")
	run, v := &factory.Run{}, &factory.Verifier{}
	res, err := keepBase(g, run, t.TempDir(), v)
	if err != nil || res.Moved || res.Base != base || run.Base != base || v.Base != base {
		t.Errorf("keepBase() = %+v, %v; run %q, verifier %q; want base %q", res, err, run.Base, v.Base, base)
	}
	if after, _ := g.Run("rev-parse", "HEAD"); after != before {
		t.Errorf("HEAD moved from %s to %s", before, after)
	}
}

// On a branch with an open pull request the sync does not fetch or
// rebase: the repository has no origin, so a real sync would fail.
func TestBranchSyncOpenPR(t *testing.T) {
	root := t.TempDir()
	g := factory.Git{Dir: root}
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "a"},
		{"update-ref", "refs/remotes/origin/main", "HEAD"},
		{"checkout", "-q", "-b", "feat"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "b"},
	} {
		if _, err := g.Run(args...); err != nil {
			t.Fatal(err)
		}
	}
	before, _ := g.Run("rev-parse", "HEAD")
	base, _ := g.Run("rev-parse", "origin/main")
	var out bytes.Buffer
	run, v := &factory.Run{}, &factory.Verifier{}
	sync := branchSync(true, g, "tasks.md", &out, run, t.TempDir(), v)
	for i := 0; i < 2; i++ {
		res, err := sync(context.Background())
		if err != nil || res.Moved || res.Base != base || run.Base != base {
			t.Fatalf("sync() = %+v, %v; run base %q; want base %q", res, err, run.Base, base)
		}
	}
	if after, _ := g.Run("rev-parse", "HEAD"); after != before {
		t.Errorf("HEAD moved from %s to %s", before, after)
	}
	if n := strings.Count(out.String(), "open pull request"); n != 1 {
		t.Errorf("the note was printed %d times, want 1: %q", n, out.String())
	}
}
