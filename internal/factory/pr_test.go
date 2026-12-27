package factory

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

const goodPR = "# Greet people by name\n\nThe greeter now uses the name it gets.\n\n" +
	"- Greets by name\n\n## Review notes\n\n- greet.go: name the constant\n"

// fakePRVM plays the PR writer: each try returns the next of its
// outputs.
type fakePRVM struct {
	tries []map[string]sandbox.File // workspace changes, by try
	jobs  []sandbox.Job
	limit bool
}

func (f *fakePRVM) Run(ctx context.Context, job sandbox.Job) (sandbox.Result, error) {
	f.jobs = append(f.jobs, job)
	ws := map[string]sandbox.File{}
	for p, file := range job.Files {
		if rel, ok := strings.CutPrefix(p, sandbox.WorkDir+"/"); ok {
			ws[rel] = file
		}
	}
	for p, file := range f.tries[min(len(f.jobs), len(f.tries))-1] {
		if file.Data == nil && file.Link == "" {
			delete(ws, p)
			continue
		}
		ws[p] = file
	}
	stdout := resultJSON
	if f.limit {
		limit, _ := os.ReadFile("../sandbox/testdata/claude-p-limit.json")
		stdout = string(limit)
	}
	return sandbox.Result{Stdout: stdout, Workspace: ws}, nil
}

// fakeGitHub records pushes and pull requests.
type fakeGitHub struct {
	open        *PR
	pushes      int
	title, body string
	branch      string
	pushErr     error
	headAtPush  string
	dir         string
}

func (g *fakeGitHub) PRFor(branch string) (*PR, error) { return g.open, nil }
func (g *fakeGitHub) Push(branch string) error {
	g.pushes++
	g.headAtPush, _ = Git{g.dir}.Run("rev-parse", "HEAD")
	return g.pushErr
}
func (g *fakeGitHub) Create(branch, title, bodyFile string) (string, error) {
	data, err := os.ReadFile(bodyFile)
	g.branch, g.title, g.body = branch, title, string(data)
	return "https://github.com/o/r/pull/7", err
}

// prRepo is a verified work item with a review report that has a
// suggestion.
func prRepo(t *testing.T) string {
	t.Helper()
	dir := verifyRepo(t)
	report := filepath.Join(dir, "specs/0007-demo/review-report.md")
	if err := os.WriteFile(report, []byte(cleanReview), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "docs(specs): add the reports")
	return dir
}

func pullRequest(t *testing.T, dir string, vm sandbox.Sandbox, gh Publisher) *PullRequest {
	t.Helper()
	h, err := sandbox.Lookup("claude-code")
	if err != nil {
		t.Fatal(err)
	}
	a := applier(dir)
	return &PullRequest{Dir: dir, Base: git(t, dir, "merge-base", "main", "HEAD"), SpecDir: "specs/0007-demo", Model: "claude-sonnet-5-5",
		Applier: a, GitHub: gh, Tries: 3,
		VM: VM{Harness: h, Snapshot: "snap", Sandbox: vm, Domains: []string{"proxy.golang.org"}, Memory: "4G", CPUs: 4,
			State: t.TempDir(),
			Now:   func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }}}
}

func out(files map[string]string) map[string]sandbox.File {
	m := map[string]sandbox.File{}
	for p, data := range files {
		m[p] = sandbox.Text([]byte(data))
	}
	return m
}

func TestPROpens(t *testing.T) {
	dir := prRepo(t)
	before := git(t, dir, "rev-parse", "HEAD")
	vm := &fakePRVM{tries: []map[string]sandbox.File{out(map[string]string{
		outDir + "pr.md":        goodPR,
		outDir + "commit-msg":   "docs(changes): add the fragment of the demo\n\nIt notes the greeter.",
		".changes/0007-demo.md": "### Added\n- Greets by name\n",
	})}}
	gh := &fakeGitHub{dir: dir}
	p := pullRequest(t, dir, vm, gh)
	url, err := p.Open(context.Background())
	if err != nil || url != "https://github.com/o/r/pull/7" {
		t.Fatalf("Open() = %q, %v", url, err)
	}

	// The fragment is committed before the push, with the trailer.
	if got := git(t, dir, "log", "-1", "--format=%s%n%b"); !strings.Contains(got, "docs(changes): add the fragment") ||
		!strings.Contains(got, "Assisted-by: Claude Code:test") {
		t.Errorf("commit = %q", got)
	}
	if files := git(t, dir, "show", "--name-only", "--format=", "HEAD"); files != ".changes/0007-demo.md" {
		t.Errorf("committed %q", files)
	}
	if git(t, dir, "rev-parse", "HEAD^") != before || gh.headAtPush != git(t, dir, "rev-parse", "HEAD") {
		t.Errorf("the fragment commit is not what was pushed")
	}
	clean(t, dir)

	if gh.pushes != 1 || gh.branch != "feature/0007-demo" || gh.title != "Greet people by name" {
		t.Errorf("gh = %+v", gh)
	}
	if strings.HasPrefix(gh.body, "#") || !strings.Contains(gh.body, "## Review notes") {
		t.Errorf("body = %q", gh.body)
	}

	// The writer gets the repository, the diff and the log.
	job := vm.jobs[0]
	for _, p := range []string{"/job/diff.patch", "/job/log.txt", "/work/specs/0007-demo/review-report.md",
		"/work/specs/0007-demo/spec.md"} {
		if _, ok := job.Files[p]; !ok {
			t.Errorf("the job has no %s", p)
		}
	}
	prompt := string(job.Files[sandbox.PromptFile].Data)
	if !strings.Contains(prompt, "kobo-pr") || !strings.Contains(prompt, ".changes/0007-demo.md") {
		t.Errorf("prompt = %q", prompt)
	}
	if !strings.Contains(strings.Join(job.Domains, " "), "proxy.golang.org") || job.Memory != "4G" {
		t.Errorf("job = %+v", job)
	}
	jobs, _ := Jobs(p.State)
	if len(jobs) != 1 || jobs[0].Role != "pr writer" || jobs[0].Result != "written" {
		t.Errorf("jobs = %+v", jobs)
	}
}

func TestPRWithoutFragment(t *testing.T) {
	dir := prRepo(t)
	head := git(t, dir, "rev-parse", "HEAD")
	vm := &fakePRVM{tries: []map[string]sandbox.File{out(map[string]string{outDir + "pr.md": goodPR})}}
	gh := &fakeGitHub{dir: dir}
	if _, err := pullRequest(t, dir, vm, gh).Open(context.Background()); err != nil {
		t.Fatal(err)
	}
	if git(t, dir, "rev-parse", "HEAD") != head || gh.pushes != 1 {
		t.Errorf("a commit was made, or no push: %+v", gh)
	}
}

func TestPRRetriesWithFeedback(t *testing.T) {
	dir := prRepo(t)
	vm := &fakePRVM{tries: []map[string]sandbox.File{
		out(map[string]string{outDir + "pr.md": "Greet people\n\nNo heading."}),
		out(map[string]string{outDir + "pr.md": "# Greet people\n\nThe greeter uses the name.\n"}),
		out(map[string]string{outDir + "pr.md": goodPR, "internal/greet.go": "package greet // changed\n"}),
		out(map[string]string{outDir + "pr.md": goodPR}),
	}}
	gh := &fakeGitHub{dir: dir}
	p := pullRequest(t, dir, vm, gh)
	p.Tries = 4
	if _, err := p.Open(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(vm.jobs) != 4 {
		t.Fatalf("ran %d jobs, want 4", len(vm.jobs))
	}
	for i, want := range []string{"# <title>", "## Review notes", "internal/greet.go"} {
		prompt := string(vm.jobs[i+1].Files[sandbox.PromptFile].Data)
		if !strings.Contains(prompt, want) {
			t.Errorf("try %d's prompt has no %q:\n%s", i+2, want, prompt)
		}
	}
	if strings.Contains(git(t, dir, "show", "HEAD:internal/greet.go"), "changed") {
		t.Error("the writer's code change was applied")
	}
}

func TestPRFailedChecksStop(t *testing.T) {
	dir := prRepo(t)
	vm := &fakePRVM{tries: []map[string]sandbox.File{out(map[string]string{outDir + "pr.md": goodPR})}}
	gh := &fakeGitHub{dir: dir}
	p := pullRequest(t, dir, vm, gh)
	p.Tries = 2
	p.CheckText = func(dir, file string) (string, error) {
		data, _ := os.ReadFile(file)
		if !strings.HasPrefix(string(data), "Greet people by name\n\n") {
			t.Errorf("checked %q", data)
		}
		return "pr.md:3: long sentence", errors.New("exit status 1")
	}
	_, err := p.Open(context.Background())
	if err == nil || !strings.Contains(err.Error(), "long sentence") {
		t.Fatalf("Open() = %v", err)
	}
	if gh.pushes != 0 || len(vm.jobs) != 2 {
		t.Errorf("pushes = %d, jobs = %d", gh.pushes, len(vm.jobs))
	}
}

func TestPRFragmentCheckFails(t *testing.T) {
	dir := prRepo(t)
	frag := out(map[string]string{outDir + "pr.md": goodPR, outDir + "commit-msg": "docs(changes): add it",
		".changes/0007-demo.md": "nonsense\n"})
	vm := &fakePRVM{tries: []map[string]sandbox.File{frag}}
	gh := &fakeGitHub{dir: dir}
	p := pullRequest(t, dir, vm, gh)
	p.Tries = 1
	p.Applier.Check = func(dir, msgFile string, text []string) (string, error) {
		return "0007-demo.md: no section", errors.New("exit status 1")
	}
	_, err := p.Open(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no section") {
		t.Fatalf("Open() = %v", err)
	}
	if gh.pushes != 0 {
		t.Error("pushed after a failed check")
	}
	clean(t, dir)
}

func TestPRAlreadyOpen(t *testing.T) {
	dir := prRepo(t)
	vm := &fakePRVM{}
	gh := &fakeGitHub{dir: dir, open: &PR{Number: 3, State: "OPEN", URL: "https://github.com/o/r/pull/3"}}
	url, err := pullRequest(t, dir, vm, gh).Open(context.Background())
	if err != nil || url != "https://github.com/o/r/pull/3" || gh.pushes != 0 || len(vm.jobs) != 0 {
		t.Errorf("Open() = %q, %v; pushes %d, jobs %d", url, err, gh.pushes, len(vm.jobs))
	}
}

func TestPRUsageLimitAndPushFailure(t *testing.T) {
	dir := prRepo(t)
	vm := &fakePRVM{tries: []map[string]sandbox.File{out(map[string]string{outDir + "pr.md": goodPR})}, limit: true}
	gh := &fakeGitHub{dir: dir}
	if _, err := pullRequest(t, dir, vm, gh).Open(context.Background()); !errors.Is(err, ErrLimit) || gh.pushes != 0 {
		t.Errorf("Open() = %v, pushes %d", err, gh.pushes)
	}

	vm.limit = false
	gh.pushErr = errors.New("rejected")
	if _, err := pullRequest(t, dir, vm, gh).Open(context.Background()); err == nil || gh.title != "" {
		t.Errorf("Open() = %v, created %q", err, gh.title)
	}
}

func TestPRRefusesMain(t *testing.T) {
	dir := prRepo(t)
	git(t, dir, "checkout", "-q", "main")
	if _, err := pullRequest(t, dir, &fakePRVM{}, &fakeGitHub{dir: dir}).Open(context.Background()); err == nil {
		t.Error("Open() on main = nil")
	}
}

func TestCheckDescription(t *testing.T) {
	dir := prRepo(t)
	p := pullRequest(t, dir, nil, nil)
	tests := []struct {
		name, desc, why string
	}{
		{"good", goodPR, ""},
		{"empty", "  \n", "no description"},
		{"no title", "Greet\n\nBody.", "# <title>"},
		{"long title", "# " + strings.Repeat("a", 71) + "\n\nBody.", "71 characters"},
		{"no body", "# Greet\n", "no body"},
		{"no review notes", "# Greet\n\nBody.\n", "## Review notes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, why := p.CheckDescription(tt.desc)
			if (tt.why == "") != (why == "") || !strings.Contains(why, tt.why) {
				t.Errorf("why = %q, want %q", why, tt.why)
			}
		})
	}

	// With no suggestions, Review notes are not needed.
	os.WriteFile(filepath.Join(dir, "specs/0007-demo/review-report.md"),
		[]byte("# Review\n\n## Findings\n\nNone.\n\n## Suggestions\n\nNone.\n"), 0o644)
	if title, body, why := p.CheckDescription("# Greet\n\nBody.\n"); why != "" || title != "Greet" || body != "Body.\n" {
		t.Errorf("CheckDescription() = %q, %q, %q", title, body, why)
	}
}

func TestReviewSuggestions(t *testing.T) {
	tests := map[string]int{
		cleanReview: 1,
		"# Review\n\n## Findings\n\n- not a suggestion\n\n## Suggestions\n\nNone.\n": 0,
		"# Review\n\n## Suggestions\n\n- a\n- b\n\n## Summary\n\n- not one\n":        2,
		"# Review\n\n## Findings\n\nNone.\n":                                         0,
	}
	for report, want := range tests {
		if got := ReviewSuggestions(report); got != want {
			t.Errorf("ReviewSuggestions(%q) = %d, want %d", report, got, want)
		}
	}
}

func TestFragmentPath(t *testing.T) {
	for branch, want := range map[string]string{
		"feature/0038-kobo": ".changes/0038-kobo.md",
		"fix/a/b":           ".changes/a/b.md",
		"plain":             ".changes/plain.md",
	} {
		if got := FragmentPath(branch); got != want {
			t.Errorf("FragmentPath(%q) = %q, want %q", branch, got, want)
		}
	}
}

// The fragment commit is reported before the push, so a run that
// fails to push resumes at the pull request.
func TestPRReportsFragmentCommit(t *testing.T) {
	dir := prRepo(t)
	vm := &fakePRVM{tries: []map[string]sandbox.File{out(map[string]string{
		outDir + "pr.md":        goodPR,
		outDir + "commit-msg":   "docs(changes): add the fragment of the demo\n\nIt notes the greeter.",
		".changes/0007-demo.md": "### Added\n- Greets by name\n",
	})}}
	gh := &fakeGitHub{dir: dir, pushErr: errors.New("rejected")}
	p := pullRequest(t, dir, vm, gh)
	var got []string
	p.Committed = func(head string) error { got = append(got, head); return nil }
	if _, err := p.Open(context.Background()); err == nil {
		t.Fatal("Open() = nil after a failed push")
	}
	if head := git(t, dir, "rev-parse", "HEAD"); len(got) != 1 || got[0] != head {
		t.Errorf("Committed got %q, want [%s]", got, head)
	}
}

// BeforePush runs after the writer's job is recorded and before the
// push, so a usage commit made there holds the writer's job and is
// what gets pushed.
func TestPRBeforePush(t *testing.T) {
	dir := prRepo(t)
	git(t, dir, "config", "user.name", "t")
	git(t, dir, "config", "user.email", "t@t")
	vm := &fakePRVM{tries: []map[string]sandbox.File{out(map[string]string{
		outDir + "pr.md": goodPR,
	})}}
	gh := &fakeGitHub{dir: dir}
	p := pullRequest(t, dir, vm, gh)
	p.BeforePush = func() error {
		if gh.pushes != 0 {
			t.Errorf("BeforePush ran after the push")
		}
		return CommitUsage(dir, "specs/0007-demo", p.State)
	}
	if _, err := p.Open(context.Background()); err != nil {
		t.Fatal(err)
	}
	if gh.headAtPush != git(t, dir, "rev-parse", "HEAD") {
		t.Errorf("the usage commit is not what was pushed")
	}
	data, err := os.ReadFile(filepath.Join(dir, "specs/0007-demo", UsageFile))
	if err != nil || !strings.Contains(string(data), "pr writer") {
		t.Fatalf("usage.json = %q, %v", data, err)
	}
	if got := git(t, dir, "log", "-1", "--format=%s"); got != "chore(specs): record the usage of 0007" {
		t.Errorf("last commit = %q", got)
	}

	// A failed hook stops the run before the push.
	gh2 := &fakeGitHub{dir: dir}
	p2 := pullRequest(t, dir, &fakePRVM{tries: vm.tries}, gh2)
	p2.BeforePush = func() error { return errors.New("no usage") }
	if _, err := p2.Open(context.Background()); err == nil || gh2.pushes != 0 {
		t.Errorf("Open() = %v after %d pushes, want an error and none", err, gh2.pushes)
	}
}

func TestPRLines(t *testing.T) {
	dir := prRepo(t)
	vm := &fakePRVM{tries: []map[string]sandbox.File{
		out(map[string]string{outDir + "pr.md": "Greet people\n\nNo heading."}),
		out(map[string]string{
			outDir + "pr.md":        goodPR,
			outDir + "commit-msg":   "docs(changes): add the fragment of the demo\n\nIt notes the greeter.",
			".changes/0007-demo.md": "### Added\n- Greets by name\n",
		}),
	}}
	p := pullRequest(t, dir, vm, &fakeGitHub{dir: dir})
	var buf strings.Builder
	p.Out = &buf
	if _, err := p.Open(context.Background()); err != nil {
		t.Fatal(err)
	}
	hasLines(t, strings.Split(buf.String(), "\n"),
		"● Writing the pull request description, try 1.",
		"↻ The pull request description failed a check, try 1 of 3.",
		"● Writing the pull request description, try 2.",
		"✓ Committed the changelog fragment.",
		"→ Opened https://github.com/o/r/pull/7. Approve it and turn on auto-merge; kobo never merges.")
}

func TestPRAlreadyOpenLine(t *testing.T) {
	dir := prRepo(t)
	gh := &fakeGitHub{dir: dir, open: &PR{Number: 3, State: "OPEN", URL: "https://github.com/o/r/pull/3"}}
	p := pullRequest(t, dir, &fakePRVM{}, gh)
	var buf strings.Builder
	p.Out = &buf
	if _, err := p.Open(context.Background()); err != nil {
		t.Fatal(err)
	}
	branch := git(t, dir, "branch", "--show-current")
	hasLines(t, strings.Split(buf.String(), "\n"),
		"→ "+branch+" already has a pull request, https://github.com/o/r/pull/3. Push new commits with kobo push.")
}
