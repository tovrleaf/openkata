package factory

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/measurements"
	"github.com/tovrleaf/openkata/internal/sandbox"
)

const (
	passReport  = "# Validation: Demo\n\n## Requirements Check\n\n- [x] Greets: verified by greet_test.go\n"
	failReport  = "# Validation: Demo\n\n## Requirements Check\n\n- [x] Greets\n- [ ] Shouts: FAILED: no code\n"
	cleanReview = "# Review\n\n## Findings\n\nNone.\n\n## Suggestions\n\n- greet.go: name the constant\n"
	badReview   = "# Review\n\n## Findings\n\n### Bug: empty name\n\n- **Where**: `greet.go:3`\n\n### Weak test: no table\n\n## Suggestions\n\n### Not a finding\n"
	ciFailed    = "subjects ok\ntests failed\n--- tests failed:\nFAIL greet_test.go:9\nFailed: tests. See web/docs/contributing/checks.md.\n"
)

// fakeVerifyVM plays the make ci, verifier and reviewer VMs.
type fakeVerifyVM struct {
	mu                 sync.Mutex
	ciExit             int
	verifier, reviewer string
	verifierJ, reviewJ *sandbox.Job
	ciJob              *sandbox.Job
	limit              bool
}

func (f *fakeVerifyVM) Run(ctx context.Context, job sandbox.Job) (sandbox.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if job.Bundle != "" {
		f.ciJob = &job
		out := "subjects ok\ntests ok\n"
		if f.ciExit != 0 {
			out = ciFailed
		}
		return sandbox.Result{Stdout: out, ExitCode: f.ciExit}, nil
	}
	prompt := string(job.Files[sandbox.PromptFile].Data)
	ws := map[string]sandbox.File{}
	stdout := resultJSON
	if f.limit {
		limit, _ := os.ReadFile("../sandbox/testdata/claude-p-limit.json")
		stdout = string(limit)
	}
	switch {
	case strings.Contains(prompt, "kobo-verify"):
		f.verifierJ = &job
		ws[outDir+"validation-report.md"] = sandbox.Text([]byte(f.verifier))
	case strings.Contains(prompt, "kobo-review"):
		f.reviewJ = &job
		ws[outDir+"review-report.md"] = sandbox.Text([]byte(f.reviewer))
	default:
		return sandbox.Result{}, errors.New("unknown job")
	}
	return sandbox.Result{Stdout: stdout, Workspace: ws}, nil
}

// verifyRepo makes a work item branch off main with a spec folder, a
// change and a skill with evals.
func verifyRepo(t *testing.T) string {
	t.Helper()
	dir, _ := applyRepo(t)
	write := func(p, data string) {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), []byte(data), 0o644)
	}
	write("skills/demo/SKILL.md", "---\nname: demo\n---\n")
	write("skills/demo/evals/scenario-1/task.md", "Do it.\n")
	write("skills/plain/SKILL.md", "---\nname: plain\n---\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "chore: skills")
	git(t, dir, "checkout", "-q", "-b", "feature/0007-demo")
	write("specs/0007-demo/spec.md", "---\nstatus: Implementing\n---\n# Demo\n")
	write("specs/0007-demo/design.md", "# Design\n")
	write("specs/0007-demo/grilling.md", "# Grilling\n\n## Spec\n\n- A question.\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "docs(specs): approve the plan of spec 0007")
	write("internal/greet.go", "package greet\n")
	write("skills/demo/SKILL.md", "---\nname: demo\n---\nChanged.\n")
	write("skills/plain/SKILL.md", "---\nname: plain\n---\nChanged.\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "feat: greet")
	return dir
}

func verifier(t *testing.T, dir string, vm sandbox.Sandbox) (*Verifier, *[]string) {
	t.Helper()
	h, err := sandbox.Lookup("claude-code")
	if err != nil {
		t.Fatal(err)
	}
	var evals []string
	return &Verifier{Dir: dir, SpecDir: "specs/0007-demo",
		Base: git(t, dir, "merge-base", "main", "HEAD"),
		VM: VM{Harness: h, Snapshot: "snap", Sandbox: vm, Domains: []string{"proxy.golang.org"}, Memory: "4G", CPUs: 4,
			State: t.TempDir(), Now: func() time.Time { return time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC) }},
		VerifierModel: "claude-opus-5-5", ReviewerModel: "claude-opus-5-5", Review: true,
		EvalModel: "claude-sonnet-5-5",
		Eval: func(ctx context.Context, skillDir string) (bool, error) {
			evals = append(evals, filepath.Base(skillDir))
			out := filepath.Join(skillDir, "evals", "results", "claude-sonnet-5-5", "2026-12-16.json")
			os.MkdirAll(filepath.Dir(out), 0o755)
			return false, os.WriteFile(out, []byte("{}\n"), 0o644)
		}}, &evals
}

func TestVerifyPasses(t *testing.T) {
	dir := verifyRepo(t)
	vm := &fakeVerifyVM{verifier: passReport, reviewer: cleanReview}
	v, evals := verifier(t, dir, vm)
	v.Eval = nil
	failures, err := v.Verify(context.Background(), 1)
	if err != nil || len(failures) != 0 {
		t.Fatalf("Verify() = %+v, %v", failures, err)
	}
	if got := git(t, dir, "log", "-1", "--format=%s"); got != "docs(specs): add the reports of round 1 of spec 0007" {
		t.Errorf("commit = %q", got)
	}
	files := git(t, dir, "show", "--name-only", "--format=", "HEAD")
	if files != "specs/0007-demo/review-report.md\nspecs/0007-demo/validation-report.md" {
		t.Errorf("committed %q", files)
	}
	clean(t, dir)
	_ = evals

	// make ci ran from a bundle, with no secrets.
	if vm.ciJob == nil || len(vm.ciJob.Secrets) != 0 || !strings.Contains(strings.Join(vm.ciJob.Command, " "), "make ci BASE="+v.Base) {
		t.Errorf("ci job = %+v", vm.ciJob)
	}
	log, _ := os.ReadFile(filepath.Join(v.State, "ci-round-1.log"))
	if !strings.Contains(string(log), "tests ok") {
		t.Errorf("ci log = %q", log)
	}

	// The verifier gets the spec, the diff, ci.md and the log, and never
	// the plan or the design.
	vf := vm.verifierJ.Files
	for _, want := range []string{"/work/specs/0007-demo/spec.md", "/work/internal/greet.go", "/job/diff.patch", "/job/ci.md", "/job/log.txt"} {
		if _, ok := vf[want]; !ok {
			t.Errorf("the verifier lacks %s", want)
		}
	}
	for _, not := range []string{"/work/specs/0007-demo/tasks.md", "/work/specs/0007-demo/design.md", "/work/specs/0007-demo/grilling.md"} {
		if _, ok := vf[not]; ok {
			t.Errorf("the verifier got %s", not)
		}
	}
	diff := string(vf["/job/diff.patch"].Data)
	if !strings.Contains(diff, "internal/greet.go") || strings.Contains(diff, "design.md") || strings.Contains(diff, "grilling.md") {
		t.Errorf("verifier diff:\n%s", diff)
	}
	if !strings.Contains(string(vf["/job/ci.md"].Data), "passed") || !strings.Contains(string(vf["/job/log.txt"].Data), "feat: greet") {
		t.Error("the verifier's ci.md or log.txt is wrong")
	}

	// The reviewer never gets the spec folder.
	for p := range vm.reviewJ.Files {
		if strings.Contains(p, "specs/0007-demo") {
			t.Errorf("the reviewer got %s", p)
		}
	}
	if d := string(vm.reviewJ.Files["/job/diff.patch"].Data); strings.Contains(d, "specs/0007-demo") || !strings.Contains(d, "greet.go") {
		t.Errorf("reviewer diff:\n%s", d)
	}
	jobs, _ := Jobs(v.State)
	if len(jobs) != 3 {
		t.Errorf("job log = %+v", jobs)
	}
}

func TestVerifyFails(t *testing.T) {
	dir := verifyRepo(t)
	vm := &fakeVerifyVM{ciExit: 1, verifier: failReport, reviewer: badReview}
	v, evals := verifier(t, dir, vm)
	failures, err := v.Verify(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	var sources []string
	for _, f := range failures {
		sources = append(sources, f.Source)
	}
	want := "make ci,the eval of skills/demo,the verifier,the reviewer"
	if strings.Join(sources, ",") != want {
		t.Errorf("failures = %q, want %q", sources, want)
	}
	// Only the changed skill with evals ran, and its report is committed.
	if strings.Join(*evals, ",") != "demo" {
		t.Errorf("evals ran for %q", *evals)
	}
	if git(t, dir, "log", "--format=%s", "-2") != "docs(specs): add the reports of round 2 of spec 0007\ndocs(skills): add the claude-sonnet-5-5 eval report of demo" {
		t.Errorf("commits:\n%s", git(t, dir, "log", "--format=%s", "-3"))
	}
	clean(t, dir)

	data, _ := os.ReadFile(filepath.Join(dir, "specs/0007-demo/tasks.md"))
	p, err := ParseTasks(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Tasks) != 6 {
		t.Fatalf("%d tasks, want the 2 of the plan and 4 fix tasks", len(p.Tasks))
	}
	for _, ft := range p.Tasks[2:] {
		if ft.Status != "Pending" || strings.Join(ft.Boundary, ",") != "*" || !ft.HasDepends || len(ft.Depends) != 0 {
			t.Errorf("fix task %+v", ft)
		}
	}
	if ci := p.Task("3"); !strings.Contains(ci.Title, "make ci found in round 2") || !strings.Contains(ci.Fields["Details"], "FAIL greet_test.go:9") {
		t.Errorf("ci fix task = %+v", ci)
	}
	if r := p.Task("6"); !strings.Contains(r.Fields["Goal"], "specs/0007-demo/review-report.md") {
		t.Errorf("review fix task = %+v", r)
	}
	if problems := p.Check(); len(problems) != 0 {
		t.Errorf("Check() = %q", problems)
	}
}

func TestVerifyReviewerOff(t *testing.T) {
	dir := verifyRepo(t)
	vm := &fakeVerifyVM{verifier: passReport}
	v, _ := verifier(t, dir, vm)
	v.Review, v.Eval = false, nil
	if failures, err := v.Verify(context.Background(), 1); err != nil || len(failures) != 0 {
		t.Fatalf("Verify() = %+v, %v", failures, err)
	}
	if vm.reviewJ != nil {
		t.Error("the reviewer ran while turned off")
	}
}

func TestVerifyUsageLimit(t *testing.T) {
	dir := verifyRepo(t)
	vm := &fakeVerifyVM{verifier: passReport, reviewer: cleanReview, limit: true}
	v, _ := verifier(t, dir, vm)
	v.Eval = nil
	if _, err := v.Verify(context.Background(), 1); !errors.Is(err, ErrLimit) {
		t.Errorf("Verify() = %v, want ErrLimit", err)
	}
}

func TestReportCounts(t *testing.T) {
	if n := FailedRequirements(failReport); n != 1 {
		t.Errorf("FailedRequirements() = %d", n)
	}
	if n := FailedRequirements(passReport); n != 0 {
		t.Errorf("FailedRequirements(pass) = %d", n)
	}
	if n := ReviewFindings(badReview); n != 2 {
		t.Errorf("ReviewFindings() = %d, want 2: suggestions do not count", n)
	}
	if n := ReviewFindings(cleanReview); n != 0 {
		t.Errorf("ReviewFindings(clean) = %d", n)
	}
}

func TestVerifyRounds(t *testing.T) {
	fail := []Failure{{Source: "the reviewer"}}
	for _, tt := range []struct {
		name    string
		results [][]Failure
		builds  int
		err     string
		stage   string
	}{
		{"passes at once", [][]Failure{nil}, 1, "", StageVerified},
		{"passes in round 2", [][]Failure{fail, nil}, 2, "", StageVerified},
		{"stops after 3 rounds", [][]Failure{fail, fail, fail}, 3, "round 3 failed: the reviewer", StageVerifying},
	} {
		t.Run(tt.name, func(t *testing.T) {
			run, state := &Run{}, t.TempDir()
			builds, rounds := 0, 0
			err := Rounds(context.Background(), run, state, 3,
				func(context.Context) error { builds++; return nil },
				func(_ context.Context, round int) ([]Failure, error) {
					rounds++
					if round != rounds {
						t.Errorf("round %d, want %d", round, rounds)
					}
					return tt.results[round-1], nil
				})
			if (err == nil) != (tt.err == "") || (err != nil && !strings.Contains(err.Error(), tt.err)) {
				t.Fatalf("Rounds() = %v, want %q", err, tt.err)
			}
			if builds != tt.builds || rounds != len(tt.results) || run.Stage != tt.stage {
				t.Errorf("builds %d, rounds %d, stage %s", builds, rounds, run.Stage)
			}
		})
	}
	// A resumed run keeps its rounds: one that used all three stops
	// before it builds, and says how to allow more.
	run, builds := &Run{Round: 3}, 0
	err := Rounds(context.Background(), run, t.TempDir(), 3,
		func(context.Context) error { builds++; return nil },
		func(context.Context, int) ([]Failure, error) { t.Error("a fourth round ran"); return nil, nil })
	if err == nil || builds != 0 || !strings.Contains(err.Error(), "--verification-rounds") {
		t.Errorf("Rounds() = %v after %d builds", err, builds)
	}
}

// A spec changed after its approval stops the round before any check
// runs: the checks would judge the code against a spec nobody approved.
func TestVerifyChangedSpec(t *testing.T) {
	dir := verifyRepo(t)
	os.WriteFile(filepath.Join(dir, "specs/0007-demo/spec.md"), []byte("---\nstatus: Implementing\n---\n# Easier\n"), 0o644)
	git(t, dir, "commit", "-q", "-am", "docs(specs): ask for less")
	vm := &fakeVerifyVM{}
	v, evals := verifier(t, dir, vm)
	_, err := v.Verify(context.Background(), 1)
	if !errors.Is(err, ErrNotApproved) || !strings.Contains(err.Error(), "kobo approve") {
		t.Fatalf("Verify() = %v, want ErrNotApproved", err)
	}
	if len(*evals) != 0 {
		t.Errorf("evals ran: %v", *evals)
	}
}

// A run that passed in its last round, and whose branch changed since,
// gets its rounds again: none of them failed.
func TestRoundsAfterPassStartAgain(t *testing.T) {
	run, builds := &Run{Round: 3, Verified: "abc123"}, 0
	err := Rounds(context.Background(), run, t.TempDir(), 3,
		func(context.Context) error { builds++; return nil },
		func(_ context.Context, round int) ([]Failure, error) {
			if round != 1 {
				t.Errorf("round %d, want 1", round)
			}
			return nil, nil
		})
	if err != nil || builds != 1 || run.Stage != StageVerified {
		t.Errorf("Rounds() = %v after %d builds, stage %s", err, builds, run.Stage)
	}

	// The fresh count is given once. Rounds that fail after it count,
	// and a later run that used them stops before it builds.
	run, builds = &Run{Round: 3, Verified: "abc123"}, 0
	fail := func(context.Context, int) ([]Failure, error) { return []Failure{{Source: "the reviewer"}}, nil }
	build := func(context.Context) error { builds++; return nil }
	if err := Rounds(context.Background(), run, t.TempDir(), 3, build, fail); err == nil || builds != 3 {
		t.Fatalf("Rounds() = %v after %d builds, want 3 failed rounds", err, builds)
	}
	if err := Rounds(context.Background(), run, t.TempDir(), 3, build, fail); err == nil || builds != 3 {
		t.Errorf("Rounds() again = %v after %d builds, want a stop before building", err, builds)
	}
}

// A round whose checks end in an error does not count, so a resumed
// run runs it again.
func TestRoundsErrorDoesNotCount(t *testing.T) {
	run, state := &Run{Round: 1}, t.TempDir()
	err := Rounds(context.Background(), run, state, 3,
		func(context.Context) error { return nil },
		func(context.Context, int) ([]Failure, error) { return nil, ErrLimit })
	if !errors.Is(err, ErrLimit) {
		t.Fatalf("Rounds() = %v", err)
	}
	saved, _ := LoadRun(state)
	if run.Round != 1 || saved == nil || saved.Round != 1 {
		t.Errorf("round %d, saved %+v, want 1", run.Round, saved)
	}
}

// bundleVM records the branch head in make ci's bundle.
type bundleVM struct {
	*fakeVerifyVM
	head string
}

func (b *bundleVM) Run(ctx context.Context, job sandbox.Job) (sandbox.Result, error) {
	if job.Bundle != "" {
		out, err := exec.Command("git", "bundle", "list-heads", job.Bundle, "refs/heads/feature/0007-demo").Output()
		if err == nil {
			b.head = strings.Fields(string(out) + " ")[0]
		}
	}
	return b.fakeVerifyVM.Run(ctx, job)
}

// make ci checks the eval reports the round committed.
func TestVerifyRunsCIAfterEvals(t *testing.T) {
	dir := verifyRepo(t)
	vm := &bundleVM{fakeVerifyVM: &fakeVerifyVM{verifier: passReport, reviewer: cleanReview}}
	v, _ := verifier(t, dir, vm)
	if _, err := v.Verify(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	evalCommit := git(t, dir, "log", "-1", "--format=%H", "--grep", "eval report")
	if evalCommit == "" || vm.head != evalCommit {
		t.Errorf("make ci checked %q, want the eval report commit %q", vm.head, evalCommit)
	}
}

// A report that matches the skill's files is not run again, but a
// failed one still fails the round. A fix task may leave the skill
// alone.
func TestVerifyCurrentFailedEval(t *testing.T) {
	dir := verifyRepo(t)
	skill := filepath.Join(dir, "skills", "demo")
	hash, err := measurements.EvalContentHash(skill)
	if err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(skill, "evals", "results", "claude-sonnet-5-5", "2026-12-15T000000.json")
	os.MkdirAll(filepath.Dir(report), 0o755)
	os.WriteFile(report, []byte(`{"content_sha256":"`+hash+`","pass":false}`+"\n"), 0o644)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "docs(skills): add a failed report")

	vm := &fakeVerifyVM{verifier: passReport, reviewer: cleanReview}
	v, evals := verifier(t, dir, vm)
	failures, err := v.Verify(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(*evals) != 0 {
		t.Errorf("the eval ran again for %q", *evals)
	}
	if len(failures) != 1 || failures[0].Source != "the eval of skills/demo" ||
		failures[0].Report != "skills/demo/evals/results/claude-sonnet-5-5/2026-12-15T000000.json" {
		t.Errorf("failures = %+v, want the failed eval report", failures)
	}
}

// syncBuffer is a run output that goroutines may write to together.
type syncBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) lines() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Split(strings.TrimSuffix(s.b.String(), "\n"), "\n")
}

// hasLines checks that each line is in the output, whole.
func hasLines(t *testing.T, got []string, want ...string) {
	t.Helper()
	for _, w := range want {
		found := false
		for _, g := range got {
			found = found || g == w
		}
		if !found {
			t.Errorf("no line %q in:\n%s", w, strings.Join(got, "\n"))
		}
	}
}

func TestVerifyRoundLinesPass(t *testing.T) {
	dir := verifyRepo(t)
	v, _ := verifier(t, dir, &fakeVerifyVM{verifier: passReport, reviewer: cleanReview})
	out := &syncBuffer{}
	v.Out, v.Eval = out, nil
	if _, err := v.Verify(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	hasLines(t, out.lines(), "● Round 1: make ci.", "✓ make ci passed.",
		"✓ The verifier found no problem.", "✓ The reviewer found no problem.")
}

func TestVerifyRoundLinesFail(t *testing.T) {
	dir := verifyRepo(t)
	v, _ := verifier(t, dir, &fakeVerifyVM{ciExit: 1, verifier: failReport, reviewer: badReview})
	out := &syncBuffer{}
	v.Out = out
	if _, err := v.Verify(context.Background(), 2); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(v.State, "ci-round-2.log")
	got := out.lines()
	hasLines(t, got, "● Round 2: make ci.", "✗ make ci failed. See "+log+".",
		"● Round 2: the eval of skills/demo.")
	for _, name := range []string{"verifier", "reviewer"} {
		ok := false
		for _, l := range got {
			ok = ok || (strings.HasPrefix(l, "✗ The "+name+" found ") && strings.Contains(l, " problems. See "))
		}
		if !ok {
			t.Errorf("no problems line for the %s in:\n%s", name, strings.Join(got, "\n"))
		}
	}
}

func TestVerifyReviewerOffLine(t *testing.T) {
	dir := verifyRepo(t)
	v, _ := verifier(t, dir, &fakeVerifyVM{verifier: passReport})
	out := &syncBuffer{}
	v.Out, v.Review, v.Eval = out, false, nil
	if _, err := v.Verify(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	hasLines(t, out.lines(), "⚠ The reviewer is turned off in openkata.yaml, so it does not run.")
}

func TestVerifyUsesTheBaseHash(t *testing.T) {
	dir := verifyRepo(t)
	base := git(t, dir, "merge-base", "main", "HEAD")
	// The local main lags behind the base.
	git(t, dir, "branch", "-f", "main", base+"~1")
	vm := &fakeVerifyVM{verifier: passReport, reviewer: cleanReview}
	v, _ := verifier(t, dir, vm)
	v.Eval = nil
	v.Base = base
	if _, err := v.Verify(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(vm.ciJob.Command, " "); !strings.Contains(got, "make ci BASE="+base+" ") {
		t.Errorf("ci command = %q", got)
	}
	for _, j := range []*sandbox.Job{vm.verifierJ, vm.reviewJ} {
		diff := string(j.Files["/job/diff.patch"].Data)
		if strings.Contains(diff, "Do it.") || !strings.Contains(diff, "greet") {
			t.Errorf("diff does not start at the base:\n%s", diff)
		}
	}
	if log := string(vm.verifierJ.Files["/job/log.txt"].Data); strings.Contains(log, "chore: skills") {
		t.Errorf("log = %q", log)
	}
}

func TestRoundsSyncedOrder(t *testing.T) {
	fail := []Failure{{Source: "make ci"}}
	var calls []string
	err := RoundsSynced(context.Background(), &Run{}, t.TempDir(), 3,
		func(context.Context) error { calls = append(calls, "sync"); return nil },
		func(context.Context) error { calls = append(calls, "build"); return nil },
		func(_ context.Context, round int) ([]Failure, error) {
			calls = append(calls, "verify")
			if round == 1 {
				return fail, nil
			}
			return nil, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(calls, " "), "sync build verify sync build verify"; got != want {
		t.Errorf("calls = %q, want %q", got, want)
	}
	// A sync error stops the run before the build.
	calls = nil
	boom := errors.New("boom")
	err = RoundsSynced(context.Background(), &Run{}, t.TempDir(), 3,
		func(context.Context) error { return boom },
		func(context.Context) error { calls = append(calls, "build"); return nil },
		func(context.Context, int) ([]Failure, error) { calls = append(calls, "verify"); return nil, nil })
	if !errors.Is(err, boom) || len(calls) != 0 {
		t.Errorf("err = %v, calls = %v", err, calls)
	}
}

func TestRoundsSyncedLateNoRound(t *testing.T) {
	run := &Run{Round: 2, Late: true}
	err := RoundsSynced(context.Background(), run, t.TempDir(), 2, nil,
		func(context.Context) error { t.Error("built"); return nil },
		func(context.Context, int) ([]Failure, error) { return nil, nil })
	if err == nil || !strings.Contains(err.Error(), "origin/main moved") ||
		strings.Contains(err.Error(), "verification failed") ||
		!strings.Contains(err.Error(), "--verification-rounds 3") {
		t.Errorf("err = %v", err)
	}
}

// A branch that changes only a report and a file the eval does not
// test picks no skill.
func TestVerifyEvalSkipsMeasurementFiles(t *testing.T) {
	dir := verifyRepo(t)
	git(t, dir, "checkout", "-q", "main", "--", "skills")
	os.WriteFile(filepath.Join(dir, "skills", "demo", "CHANGELOG.md"), []byte("# Changelog\n"), 0o644)
	report := filepath.Join(dir, "skills", "demo", "evals", "results", "claude-sonnet-5-5", "2026-12-10.json")
	os.MkdirAll(filepath.Dir(report), 0o755)
	os.WriteFile(report, []byte("{}\n"), 0o644)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "docs(skills): add a report")

	v, evals := verifier(t, dir, &fakeVerifyVM{verifier: passReport, reviewer: cleanReview})
	v.Base = git(t, dir, "rev-parse", "HEAD~2")
	if _, err := v.evals(context.Background(), Git{Dir: dir}, v.Base, 1); err != nil {
		t.Fatal(err)
	}
	if len(*evals) != 0 {
		t.Errorf("the eval ran for %q, want none", *evals)
	}
}

// After a second eval, the folder holds one report of the branch. The
// base's report stays.
func TestVerifyEvalKeepsOneReport(t *testing.T) {
	dir := verifyRepo(t)
	folder := filepath.Join(dir, "skills", "demo", "evals", "results", "claude-sonnet-5-5")
	os.MkdirAll(folder, 0o755)
	os.WriteFile(filepath.Join(folder, "2026-12-01.json"), []byte("{}\n"), 0o644)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "docs(skills): add the base report")
	base := git(t, dir, "rev-parse", "HEAD")
	os.WriteFile(filepath.Join(folder, "2026-12-10.json"), []byte("{}\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "skills", "demo", "SKILL.md"), []byte("---\nname: demo\n---\nAgain.\n"), 0o644)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "docs(skills): add a branch report")

	v, _ := verifier(t, dir, &fakeVerifyVM{verifier: passReport, reviewer: cleanReview})
	v.Base = base
	if _, err := v.evals(context.Background(), Git{Dir: dir}, base, 1); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"2026-12-01.json": true, "2026-12-10.json": false, "2026-12-16.json": true} {
		_, err := os.Stat(filepath.Join(folder, name))
		if (err == nil) != want {
			t.Errorf("%s present = %v, want %v", name, err == nil, want)
		}
	}
	if out := git(t, dir, "status", "--porcelain"); out != "" {
		t.Errorf("the tree is not clean:\n%s", out)
	}
}
