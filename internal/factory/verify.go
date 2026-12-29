package factory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/tovrleaf/openkata/internal/measurements"
	"github.com/tovrleaf/openkata/internal/sandbox"
)

// Failure is a source that failed a verification round: make ci, a
// skill's eval, the verifier or the reviewer. Each one becomes a fix
// task.
type Failure struct {
	Source string // "make ci", "the verifier", "the reviewer", "the eval of skills/x"
	Report string // the report the fix task names, relative to the worktree
	Detail string // text the fix task carries, when the report is not in git
}

// Verifier runs one verification round of a built work item.
type Verifier struct {
	VM
	Dir           string // the worktree
	Base          string // the hash the diffs, logs and make ci start at
	SpecDir       string // specs/NNNN-slug, relative to Dir
	VerifierModel string
	ReviewerModel string
	Review        bool // false skips the reviewer
	EvalModel     string
	// Eval runs kobo eval on a skill folder whose report is not current
	// and writes its report. It returns whether the skill passed.
	Eval func(ctx context.Context, skillDir string) (passed bool, err error)
}

// Verify runs round: the stale evals first, then make ci, then the
// verifier and the reviewer side by side. It commits the eval reports,
// then the verifier's and reviewer's reports with a fix task for each
// failed source. It returns the failed sources; none means the round
// passed.
func (v *Verifier) Verify(ctx context.Context, round int) ([]Failure, error) {
	g := Git{v.Dir}
	// The checks judge the code against spec.md, so it must be the one
	// the user approved. A change stops the run; it is not a fix task.
	if err := CheckApproved(g, Spec{Dir: v.SpecDir, Number: specNumber(v.SpecDir)}); err != nil {
		return nil, err
	}
	base := v.Base
	if base == "" {
		return nil, errors.New("the verifier has no base hash")
	}

	// The evals first, then make ci on a bundle that holds their
	// reports, since make ci checks that they are current.
	var failures []Failure
	evalFailures, err := v.evals(ctx, g, base, round)
	if err != nil {
		return nil, err
	}
	ciSummary, ciFail, err := v.ci(ctx, round, fmt.Sprintf("ci-round-%d.log", round))
	if err != nil {
		return nil, err
	}
	if ciFail != nil {
		failures = append(failures, *ciFail)
	}
	failures = append(failures, evalFailures...)

	// The verifier and the reviewer, side by side, on HEAD with the eval
	// reports.
	head, err := g.Run("rev-parse", "HEAD")
	if err != nil {
		return nil, err
	}
	files, err := FilesAt(g, head)
	if err != nil {
		return nil, err
	}
	logText, err := g.Run("log", "--stat", base+"..HEAD")
	if err != nil {
		return nil, err
	}
	type outcome struct {
		report string
		data   []byte
		err    error
	}
	results := map[string]*outcome{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	run := func(name string, job sandbox.Job, reportName string) {
		defer wg.Done()
		data, err := v.agent(ctx, name, job, reportName)
		mu.Lock()
		results[name] = &outcome{report: path.Join(v.SpecDir, reportName), data: data, err: err}
		mu.Unlock()
	}

	tasks, design, grilling := path.Join(v.SpecDir, "tasks.md"), path.Join(v.SpecDir, "design.md"), path.Join(v.SpecDir, "grilling.md")
	vDiff, err := g.Run("diff", base, "HEAD", "--", ".", ":!"+tasks, ":!"+design, ":!"+grilling)
	if err != nil {
		return nil, err
	}
	vFiles := without(files, func(p string) bool { return p == tasks || p == design || p == grilling })
	vJob := v.inputJob(vFiles, v.VerifierModel, verifierPrompt(v.SpecDir), map[string]string{
		"/job/diff.patch": vDiff + "\n", "/job/ci.md": ciSummary, "/job/log.txt": logText + "\n"})
	wg.Add(1)
	go run("verifier", vJob, "validation-report.md")

	if v.Review {
		rDiff, err := g.Run("diff", base, "HEAD", "--", ".", ":!"+v.SpecDir)
		if err != nil {
			return nil, err
		}
		rFiles := without(files, func(p string) bool { return strings.HasPrefix(p, v.SpecDir+"/") })
		rJob := v.inputJob(rFiles, v.ReviewerModel, reviewerPrompt, map[string]string{"/job/diff.patch": rDiff + "\n"})
		wg.Add(1)
		go run("reviewer", rJob, "review-report.md")
	} else {
		v.printf(SymWarn + " The reviewer is turned off in openkata.yaml, so it does not run.\n")
	}
	wg.Wait()

	var reports []string
	for _, name := range []string{"verifier", "reviewer"} {
		o := results[name]
		if o == nil {
			continue
		}
		if o.err != nil {
			return nil, o.err
		}
		if err := os.WriteFile(filepath.Join(v.Dir, o.report), o.data, 0o644); err != nil {
			return nil, err
		}
		reports = append(reports, o.report)
		var failed int
		if name == "verifier" {
			failed = FailedRequirements(string(o.data))
		} else {
			failed = ReviewFindings(string(o.data))
		}
		if failed > 0 {
			v.printf(SymFail+" The %s found %d problems. See %s.\n", name, failed, o.report)
			failures = append(failures, Failure{Source: "the " + name, Report: o.report})
		} else {
			v.printf(SymOK+" The %s found no problem.\n", name)
		}
	}

	// A fix task for each failed source, committed with the reports.
	if len(failures) > 0 {
		data, err := os.ReadFile(filepath.Join(v.Dir, tasks))
		if err != nil {
			return nil, err
		}
		plan, err := ParseTasks(data)
		if err != nil {
			return nil, err
		}
		for _, f := range failures {
			title, fields := fixTask(f, round)
			if _, err := plan.AddTask(title, fields...); err != nil {
				return nil, err
			}
		}
		if err := os.WriteFile(filepath.Join(v.Dir, tasks), plan.Bytes(), 0o644); err != nil {
			return nil, err
		}
		reports = append(reports, tasks)
	}
	msg := fmt.Sprintf("docs(specs): add the reports of round %d of spec %s", round, specNumber(v.SpecDir))
	if len(failures) > 0 {
		msg += fmt.Sprintf("\n\nRound %d found problems, so the plan has a fix task for each source\nthat failed.", round)
	}
	if err := commitPaths(g, msg, reports); err != nil {
		return nil, err
	}
	return failures, nil
}

// CI runs make ci alone, with BASE set to the base hash, and returns
// its Failure, or nil when it passed.
func (v *Verifier) CI(ctx context.Context, round int) (*Failure, error) {
	if v.Base == "" {
		return nil, errors.New("the verifier has no base hash")
	}
	_, fail, err := v.ci(ctx, round, fmt.Sprintf("ci-late-%d.log", round))
	return fail, err
}

// ci runs make ci BASE=<hash> in a VM from a bundle of the repository.
// Its output goes to the run folder. It returns the summary the
// verifier reads, and a Failure when a check failed.
func (v *Verifier) ci(ctx context.Context, round int, logName string) (string, *Failure, error) {
	tmp, err := os.MkdirTemp("", "kobo-ci-")
	if err != nil {
		return "", nil, err
	}
	defer os.RemoveAll(tmp)
	bundle := filepath.Join(tmp, "repo.bundle")
	if _, err := (Git{v.Dir}).Run("bundle", "create", "-q", bundle, "--all"); err != nil {
		return "", nil, err
	}
	job := sandbox.Job{
		Snapshot: v.Snapshot, User: v.Harness.User(), Home: v.Harness.Home(),
		Bundle:  bundle,
		Command: []string{"sh", "-c", "make ci BASE=" + v.Base + " 2>&1"},
		// No secrets: make ci needs no agent.
		Domains: append([]string{}, v.Domains...),
		Memory:  v.Memory, CPUs: v.CPUs,
	}
	start := v.now()
	v.printf(SymRound+" Round %d: make ci.\n", round)
	res, err := v.Sandbox.Run(ctx, job)
	logged := Job{Role: "make ci", Start: start, Seconds: v.now().Sub(start).Seconds()}
	if err != nil {
		logged.Result = "error"
		v.log(logged)
		return "", nil, fmt.Errorf("the make ci VM: %w", err)
	}
	out := res.Stdout + res.Stderr
	logFile := filepath.Join(v.State, logName)
	if err := os.WriteFile(logFile, []byte(out), 0o644); err != nil {
		return "", nil, err
	}
	if res.ExitCode == 0 {
		logged.Result = "passed"
		v.log(logged)
		v.printf(SymOK + " make ci passed.\n")
		return "make ci BASE=" + v.Base + " passed:\n\n```text\n" + tail(out, 4000) + "\n```\n", nil, nil
	}
	logged.Result = "failed"
	v.log(logged)
	v.printf(SymFail+" make ci failed. See %s.\n", logFile)
	summary := ciFailures(out)
	return "make ci BASE=" + v.Base + " failed:\n\n```text\n" + summary + "\n```\n",
		&Failure{Source: "make ci", Detail: summary}, nil
}

// ciFailures returns the failed checks' sections of make ci's output,
// or its end when it has none.
func ciFailures(out string) string {
	if i := strings.Index(out, "\n--- "); i >= 0 {
		return tail(out[i+1:], 6000)
	}
	return tail(out, 3000)
}

// evals runs kobo eval for each skill the work item changed whose
// report for the eval model is not current, and commits the reports.
func (v *Verifier) evals(ctx context.Context, g Git, base string, round int) ([]Failure, error) {
	if v.Eval == nil {
		return nil, nil
	}
	changed, err := g.Run("diff", "--name-only", base, "HEAD", "--", "skills/")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var skills []string
	for _, p := range strings.Fields(changed) {
		parts := strings.SplitN(p, "/", 3)
		if len(parts) < 3 || seen[parts[1]] || !measurements.EvalCovers(parts[2]) {
			continue
		}
		seen[parts[1]] = true
		dir := "skills/" + parts[1]
		if m, _ := filepath.Glob(filepath.Join(v.Dir, dir, "evals", "scenario-*", "task.md")); len(m) > 0 {
			skills = append(skills, dir)
		}
	}
	sort.Strings(skills)
	var failures []Failure
	for _, dir := range skills {
		current, report, err := measurements.EvalCurrent(filepath.Join(v.Dir, dir), v.EvalModel)
		if err != nil {
			return nil, err
		}
		if current {
			// The files have not changed since that report, so running
			// the eval again gives no new answer. A failed report still
			// fails the round, as when a fix task left the skill alone.
			passed, err := reportPassed(report)
			if err != nil {
				return nil, err
			}
			if !passed {
				rel, _ := filepath.Rel(v.Dir, report)
				failures = append(failures, Failure{Source: "the eval of " + dir, Report: filepath.ToSlash(rel)})
			}
			continue
		}
		v.printf(SymRound+" Round %d: the eval of %s.\n", round, dir)
		passed, err := v.Eval(ctx, filepath.Join(v.Dir, dir))
		if err != nil {
			return nil, fmt.Errorf("the eval of %s: %w", dir, err)
		}
		results := path.Join(dir, "evals", "results", measurements.ResultsFolder(v.EvalModel))
		if err := v.dropBranchReports(g, base, dir); err != nil {
			return nil, err
		}
		msg := fmt.Sprintf("docs(skills): add the %s eval report of %s", v.EvalModel, path.Base(dir))
		if err := commitPaths(g, msg, []string{results}); err != nil {
			return nil, err
		}
		if !passed {
			failures = append(failures, Failure{Source: "the eval of " + dir, Report: results})
		}
	}
	return failures, nil
}

// dropBranchReports removes the reports of the eval model that the
// branch added since base, except the newest, so one report of the
// branch stays. A report the base holds is never removed.
func (v *Verifier) dropBranchReports(g Git, base, dir string) error {
	folder := path.Join(dir, "evals", "results", measurements.ResultsFolder(v.EvalModel))
	added, err := g.Run("diff", "--name-only", "--diff-filter=A", base, "HEAD", "--", folder)
	if err != nil {
		return err
	}
	_, newest, err := measurements.EvalCurrent(filepath.Join(v.Dir, dir), v.EvalModel)
	if err != nil {
		return err
	}
	for _, p := range strings.Fields(added) {
		full := filepath.Join(v.Dir, filepath.FromSlash(p))
		if path.Ext(p) != ".json" || full == newest {
			continue
		}
		if err := os.Remove(full); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

// reportPassed reads whether an eval report passed.
func reportPassed(report string) (bool, error) {
	data, err := os.ReadFile(report)
	if err != nil {
		return false, err
	}
	var r struct {
		Pass bool `json:"pass"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return false, fmt.Errorf("%s: %w", report, err)
	}
	return r.Pass, nil
}

// agent runs the verifier or the reviewer and returns its report.
func (v *Verifier) agent(ctx context.Context, role string, job sandbox.Job, report string) ([]byte, error) {
	res, err := v.run(ctx, role, "", job)
	if err != nil {
		return nil, err
	}
	f, ok := res.Workspace[outDir+report]
	if !ok || len(strings.TrimSpace(string(f.Data))) == 0 {
		res.record("no report")
		return nil, fmt.Errorf("the %s wrote no %s: %s", role, report, tail(res.Stderr+"\n"+res.Stdout, 800))
	}
	res.record("report")
	return f.Data, nil
}

// inputJob is an agent's VM job, with inputs added under /job. /job/out
// comes back in the workspace.
func (v *Verifier) inputJob(files map[string]sandbox.File, model, prompt string, inputs map[string]string) sandbox.Job {
	job := v.job(model, files, prompt)
	for p, text := range inputs {
		job.Files[p] = sandbox.Text([]byte(text))
	}
	return job
}

// agentJob is the job of an agent: the files in /work, the repository's
// skills where the harness finds them, and the prompt. It copies
// /job/out into the workspace, and keeps the agent's exit status.
func agentJob(h sandbox.Harness, model, snapshot string, files map[string]sandbox.File, prompt string) sandbox.Job {
	all := make(map[string]sandbox.File, len(files)+64)
	for p, f := range files {
		all[sandbox.WorkDir+"/"+p] = f
	}
	for name, skill := range Skills(files) {
		for rel, f := range skill {
			all[h.SkillDir(name)+"/"+rel] = f
		}
	}
	all[sandbox.PromptFile] = sandbox.Text([]byte(prompt))
	agent := h.AgentCommand(model)
	quoted := make([]string, len(agent))
	for i, s := range agent {
		quoted[i] = shQuote(s)
	}
	cmd := "mkdir -p /job/out; " + strings.Join(quoted, " ") + "; status=$?; " +
		"mkdir -p " + sandbox.WorkDir + "/" + outDir + " && cp -a /job/out/. " + sandbox.WorkDir + "/" + outDir + "; " +
		"exit $status"
	return sandbox.Job{
		Snapshot:      snapshot,
		User:          h.User(),
		Home:          h.Home(),
		Files:         all,
		CopyWorkspace: true,
		Command:       []string{"sh", "-c", cmd},
		Domains:       append([]string{}, h.Domains()...),
	}
}

func verifierPrompt(specDir string) string {
	return "Use the kobo-verify skill to verify the work item of " + specDir + " against its spec, " +
		specDir + "/spec.md.\n\nThe repository is in /work. The inputs are in /job. " +
		"Write the report to /job/out/validation-report.md.\n"
}

const reviewerPrompt = "Use the kobo-review skill to review the code of this branch.\n\n" +
	"The repository is in /work, and the diff is /job/diff.patch. " +
	"Write the report to /job/out/review-report.md.\n"

func without(files map[string]sandbox.File, drop func(string) bool) map[string]sandbox.File {
	out := make(map[string]sandbox.File, len(files))
	for p, f := range files {
		if !drop(p) {
			out[p] = f
		}
	}
	return out
}

var (
	uncheckedLine = regexp.MustCompile(`(?m)^\s*- \[ \]`)
	findingHead   = regexp.MustCompile(`(?m)^###\s+\S`)
)

// FailedRequirements counts the unchecked requirements of a validation
// report.
func FailedRequirements(report string) int {
	return len(uncheckedLine.FindAllString(report, -1))
}

// ReviewFindings counts the findings of a review report: the ###
// headings of its Findings section.
func ReviewFindings(report string) int {
	_, rest, ok := strings.Cut(report, "\n## Findings")
	if !ok {
		return 0
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return len(findingHead.FindAllString(rest, -1))
}

// fixTask returns the title and fields of the fix task for f.
func fixTask(f Failure, round int) (string, []Field) {
	return fixTaskTitled(f, fmt.Sprintf("Fix what %s found in round %d", f.Source, round))
}

// AddRebaseFixTask commits a fix task for the make ci failure f that
// followed the rebase onto base. It returns the task's ID.
func AddRebaseFixTask(g Git, tasksFile string, f Failure, base string) (string, error) {
	full := filepath.Join(g.Dir, tasksFile)
	data, err := os.ReadFile(full)
	if err != nil {
		return "", err
	}
	plan, err := ParseTasks(data)
	if err != nil {
		return "", err
	}
	title, fields := fixTaskTitled(f, "Fix what make ci found after the rebase onto "+short(base))
	id, err := plan.AddTask(title, fields...)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(full, plan.Bytes(), 0o644); err != nil {
		return "", err
	}
	msg := "docs(specs): add the task that fixes make ci after the rebase\n\nmake ci failed on the branch after the rebase onto origin/main at " +
		short(base) + ".\nThe plan has a fix task for it."
	if err := commitPaths(g, msg, []string{tasksFile}); err != nil {
		return "", err
	}
	return id, nil
}

// fixTaskTitled returns the fields of the fix task for f with title.
func fixTaskTitled(f Failure, title string) (string, []Field) {
	goal, done := title, "Every problem that "+f.Source+" found is fixed"
	if f.Report != "" {
		goal += ", in `" + f.Report + "`"
		done += ", or the report says why it is not one"
	}
	verify := "The tests of the packages you change"
	if f.Source == "make ci" {
		verify = "Fix each check below. The builder VM cannot run `make ci`, since it has no `.git`"
	}
	fields := []Field{{"Status", "Pending"}, {"Goal", goal}, {"Boundary", "`*`"},
		{"Depends", "None"}, {"Done when", done}, {"Verify", verify}}
	if f.Detail != "" {
		fields = append(fields, Field{"Details", "the output of the failed checks:\n\n```text\n" + f.Detail + "\n```"})
	}
	return title, fields
}

// commitPaths commits the given paths alone, so files the user staged
// by hand stay staged and out of the commit.
func commitPaths(g Git, msg string, paths []string) error {
	if _, err := g.Run(append([]string{"add", "--"}, paths...)...); err != nil {
		return err
	}
	if out, _ := g.Run(append([]string{"diff", "--cached", "--name-only", "--"}, paths...)...); out == "" {
		return nil // nothing changed
	}
	_, err := g.Run(append([]string{"commit", "-q", "-m", msg, "--only", "--"}, paths...)...)
	return err
}

func specNumber(specDir string) string {
	n, _, _ := strings.Cut(path.Base(specDir), "-")
	return n
}

// Rounds builds and verifies a work item until a round passes or rounds
// run out. build runs the pending tasks; verify runs one round. A run
// that resumes keeps its round count, unless a round passed before: the
// branch changed since, and none of its rounds failed. The passed commit
// is forgotten then, so the count starts again only once.
func Rounds(ctx context.Context, run *Run, state string, rounds int,
	build func(context.Context) error, verify func(context.Context, int) ([]Failure, error)) error {
	return RoundsSynced(ctx, run, state, rounds, nil, build, verify)
}

// RoundsSynced is Rounds with a sync that runs before each build, so
// before each round. A sync may add a task, which the build then runs.
// It does not use up a round.
func RoundsSynced(ctx context.Context, run *Run, state string, rounds int, sync func(context.Context) error,
	build func(context.Context) error, verify func(context.Context, int) ([]Failure, error)) error {
	if run.Verified != "" {
		run.Round, run.Verified = 0, ""
	}
	for {
		// A resumed run that used its rounds builds nothing more: no
		// round would check it.
		if run.Round >= rounds {
			if run.Late {
				return fmt.Errorf("origin/main moved after the last of the %d rounds that openkata.yaml allows. "+
					"Run kobo run --verification-rounds %d to allow one more",
					run.Round, run.Round+1)
			}
			return fmt.Errorf("verification failed %d rounds, the most openkata.yaml allows. "+
				"See the reports in the spec folder, or run kobo run --verification-rounds %d to allow one more",
				run.Round, run.Round+1)
		}
		run.Stage = StageBuilding
		if err := run.Save(state); err != nil {
			return err
		}
		if sync != nil {
			if err := sync(ctx); err != nil {
				return err
			}
		}
		if err := build(ctx); err != nil {
			return err
		}
		run.Round++
		run.Stage = StageVerifying
		if err := run.Save(state); err != nil {
			return err
		}
		failures, err := verify(ctx, run.Round)
		if err != nil {
			// The checks did not finish, so the round does not count.
			run.Round--
			if serr := run.Save(state); serr != nil {
				return errors.Join(err, serr)
			}
			return err
		}
		if len(failures) == 0 {
			run.Stage = StageVerified
			return run.Save(state)
		}
		names := make([]string, len(failures))
		for i, f := range failures {
			names[i] = f.Source
		}
		if run.Round >= rounds {
			return fmt.Errorf("round %d failed: %s. That was the last round openkata.yaml allows. See the reports in the spec folder",
				run.Round, strings.Join(names, ", "))
		}
	}
}
