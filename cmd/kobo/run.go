package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/tovrleaf/openkata/internal/evals"
	"github.com/tovrleaf/openkata/internal/factory"
	"github.com/tovrleaf/openkata/internal/ghapp"
	hdr "github.com/tovrleaf/openkata/internal/herdr"
	"github.com/tovrleaf/openkata/internal/sandbox"
	"github.com/tovrleaf/openkata/internal/settings"
)

// maxWait is the longest kobo run waits for a usage limit to reset.
// A later reset stops the run, and kobo run resumes it.
const maxWait = 6 * time.Hour

// runRun runs kobo run: it builds the approved plan of the work item
// in the current worktree.
func runRun(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var o runFlags
	fs.IntVar(&o.concurrency, "concurrency", 0, "tasks that build at once (default: factory.concurrency)")
	fs.IntVar(&o.taskTries, "task-tries", 0, "tries each task gets (default: factory.task_tries)")
	fs.IntVar(&o.rounds, "verification-rounds", 0, "verification rounds the work item gets (default: factory.verification_rounds)")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: kobo run [flags]\n\n"+
			"Builds the approved plan of the work item in this worktree: each\n"+
			"task in a fresh VM, applied and committed here. Then it verifies\n"+
			"the work: make ci, stale evals, the verifier and the reviewer.\n"+
			"Each source that fails adds a fix task, and the build runs again.\n"+
			"Once a round passes, a PR writer VM writes the description, and\n"+
			"kobo pushes the branch and opens the pull request. It never merges.\n"+
			"Run it again to resume a stopped run. A flag overrides\n"+
			"openkata.yaml for this run.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		if err == nil {
			fs.Usage()
		}
		return 2
	}
	bad := ""
	fs.Visit(func(f *flag.Flag) {
		if n, _ := strconv.Atoi(f.Value.String()); n < 1 && bad == "" {
			bad = f.Name
		}
	})
	if bad != "" {
		fmt.Fprintf(stderr, "error: --%s must be 1 or more\n", bad)
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "%s %v\n", factory.SymFail, err)
		return 1
	}
	if err := build(cwd, o, stdout, stderr); err != nil {
		fmt.Fprintf(stderr, "%s %v\n", factory.SymFail, err)
		return 1
	}
	return 0
}

// runFlags are kobo run's flags. Zero keeps the setting.
type runFlags struct{ concurrency, taskTries, rounds int }

// apply sets the flags that were given over the settings.
func (o runFlags) apply(f *settings.Factory) {
	if o.concurrency > 0 {
		f.Concurrency = o.concurrency
	}
	if o.taskTries > 0 {
		f.TaskTries = o.taskTries
	}
	if o.rounds > 0 {
		f.VerificationRounds = o.rounds
	}
}

func build(dir string, o runFlags, stdout, stderr io.Writer) error {
	spec, err := factory.FindSpec(dir)
	if err != nil {
		return err
	}
	if spec.Status != "Implementing" {
		return fmt.Errorf("%s has status %s: approve the plan with kobo approve first", spec.Dir, spec.Status)
	}
	root, err := factory.Git{Dir: dir}.Run("rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	if err := factory.CheckApproved(factory.Git{Dir: root}, spec); err != nil {
		return err
	}
	state, err := factory.StateDir(dir)
	if err != nil {
		return err
	}
	run, err := factory.Start(state)
	if err != nil {
		return err
	}
	defer func() { notifyPlanner(hdr.Herdr{}, root, spec.Dir, state, stdout) }()
	fail := func(why error) error { return failRun(run, root, spec.Dir, state, why, stderr) }
	run.OnSave = func(*factory.Run) { syncBoard(root, false, stderr) }

	s, warnings, err := settings.Load(root, sandbox.Names())
	for _, w := range warnings {
		fmt.Fprintf(stderr, "%s %s\n", factory.SymWarn, w)
	}
	if err != nil {
		return fail(err)
	}
	o.apply(&s.Factory)
	role := s.Factory.Roles.Builder
	h, err := sandbox.Lookup(role.Harness)
	if err != nil {
		return fail(err)
	}
	tasksFile := filepath.Join(spec.Dir, "tasks.md")
	data, err := os.ReadFile(filepath.Join(root, tasksFile))
	if err != nil {
		return fail(err)
	}
	plan, err := factory.ParseTasks(data)
	if err != nil {
		return fail(err)
	}
	if problems := plan.Check(); len(problems) > 0 {
		return fail(errors.New("the plan is not ready:\n  " + strings.Join(problems, "\n  ")))
	}

	app, err := appFor(root, s)
	if err != nil {
		return fail(err)
	}
	if err := sandbox.CheckMsb(); err != nil {
		return fail(err)
	}
	prOpen, err := hasOpenPR(factory.GH{Dir: root}, factory.Git{Dir: root})
	if err != nil {
		return fail(err)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	vms := vmSetup{ctx: ctx, timeout: time.Duration(s.Factory.JobTimeout),
		prefix: "kobo-" + filepath.Base(spec.Dir) + "-", state: state, out: stdout,
		tc: toolchain(s.Factory.Toolchain), snaps: &sandbox.Snapshots{Exec: sandbox.OSExecutor{}, Out: stderr}}
	vm, err := vms.vm(role.Harness)
	if err != nil {
		return fail(err)
	}

	// A run killed before its VMs ended leaves them behind.
	if n, err := sandbox.RemoveNamed(ctx, sandbox.OSExecutor{}, vms.prefix); err != nil {
		fmt.Fprintf(stderr, "%s removing old VMs: %v\n", factory.SymWarn, err)
	} else if n > 0 {
		fmt.Fprint(stdout, removedLine(n))
	}

	b := &factory.Builder{
		VM: vm, Dir: root, TasksFile: tasksFile, Model: role.Model,
		Applier: &factory.Applier{Dir: root, TasksFile: tasksFile, Check: factory.MakeChecker,
			Trailer: "Assisted-by: " + agentName(vm.Harness.Name()) + ":" + role.Model},
	}
	sched := &factory.Scheduler{
		Concurrency: s.Factory.Concurrency, Tries: s.Factory.TaskTries,
		Work: b.Attempt, Run: run, State: state, Out: stdout,
		Wait: func(until time.Time) bool {
			if until.IsZero() || time.Until(until) > maxWait {
				return false
			}
			fmt.Fprintf(stdout, "%s Waiting for the usage limit to reset at %s.\n", factory.SymPause, until.Local().Format("15:04"))
			select {
			case <-time.After(time.Until(until) + time.Minute):
				return true
			case <-ctx.Done():
				return false
			}
		},
	}
	verifier, err := newVerifier(vms, s, root, spec.Dir)
	if err != nil {
		return fail(err)
	}
	buildAll := func(ctx context.Context) error {
		data, err := os.ReadFile(filepath.Join(root, tasksFile))
		if err != nil {
			return err
		}
		if sched.Plan, err = factory.ParseTasks(data); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "%s Building %s: %d tasks, %d at a time, with %s %s.\n",
			factory.SymRound, spec.Dir, len(sched.Plan.Tasks), s.Factory.Concurrency, h.Name(), role.Model)
		return sched.Schedule(ctx)
	}
	limited := func(err error) error {
		if errors.Is(err, factory.ErrLimit) {
			err = fmt.Errorf("%w. Run kobo run again once it resets", err)
		}
		return fail(err)
	}
	sync := branchSync(prOpen, factory.Git{Dir: root}, tasksFile, stdout, run, state, verifier)
	rounds := func(ctx context.Context) error {
		return factory.RoundsSynced(ctx, run, state, s.Factory.VerificationRounds,
			func(ctx context.Context) error { _, err := sync(ctx); return err },
			buildAll, verifier.Verify)
	}
	late := lateRebase{sync: sync, ci: func(ctx context.Context) (*factory.Failure, error) {
		return verifier.CI(ctx, run.Round)
	}, fix: func(f factory.Failure, base string) error {
		_, err := factory.AddRebaseFixTask(factory.Git{Dir: root}, tasksFile, f, base)
		return err
	}}
	openPR := func(ctx context.Context, committed func(head string) error) (string, error) {
		pr, err := newPullRequest(vms, s, app, root, spec.Dir)
		if err != nil {
			return "", err
		}
		pr.Committed = committed
		pr.Base = run.Base
		pr.BeforePush = func() error {
			if err := factory.CommitUsage(root, spec.Dir, state); err != nil {
				return err
			}
			return committed(headOf(root))
		}
		return pr.Open(ctx)
	}
	if err := verifyAndOpen(ctx, run, state, root, spec.Dir, rounds, late, openPR, stdout); err != nil {
		return limited(err)
	}
	return nil
}

// branchSync returns the sync that build runs before each round and
// before the PR writer. On a branch with an open pull request it does
// not fetch or rebase: it keeps the branch and says so once.
func branchSync(prOpen bool, g factory.Git, tasksFile string, out io.Writer, run *factory.Run, state string, v *factory.Verifier) func(context.Context) (factory.SyncResult, error) {
	noted := false
	return func(context.Context) (factory.SyncResult, error) {
		if !prOpen {
			return factory.SyncBranch(g, tasksFile, out, run, state, v)
		}
		if !noted {
			noted = true
			fmt.Fprintf(out, "%s The branch has an open pull request, so kobo run does not rebase it.\n", factory.SymWarn)
		}
		return keepBase(g, run, state, v)
	}
}

// hasOpenPR reports whether the current branch has an open pull
// request. The syncs would rebase the local branch, which then no
// longer matches the pull request.
func hasOpenPR(gh factory.GitHub, g factory.Git) (bool, error) {
	branch, err := g.Run("branch", "--show-current")
	if err != nil || branch == "" {
		return false, err
	}
	pr, err := gh.PRFor(branch)
	if err != nil {
		return false, err
	}
	return pr != nil && pr.State == "OPEN", nil
}

// keepBase stands in for the sync on a branch with an open pull request.
// It leaves the branch alone and takes the base from the merge base with
// origin/main.
func keepBase(g factory.Git, run *factory.Run, state string, v *factory.Verifier) (factory.SyncResult, error) {
	base, err := g.Run("merge-base", "HEAD", "origin/main")
	if err != nil {
		return factory.SyncResult{}, err
	}
	run.Base, v.Base = base, base
	return factory.SyncResult{Base: base}, run.Save(state)
}

// commitUsage commits usage.json of a work item once it has a job. A
// failure is a warning, since the run's own result matters more.
func commitUsage(root, specDir, state string, stderr io.Writer) {
	if jobs, _ := factory.Jobs(state); len(jobs) == 0 {
		return
	}
	if err := factory.CommitUsage(root, specDir, state); err != nil {
		fmt.Fprintf(stderr, "%s recording the usage: %v\n", factory.SymWarn, err)
	}
}

// headOf is the HEAD commit of the repository at root.
func headOf(root string) string {
	head, _ := factory.Git{Dir: root}.Run("rev-parse", "HEAD")
	return head
}

// lateRebase is the sync before the PR writer. sync rebases the branch,
// ci runs make ci alone, and fix commits the task for a failed make ci
// after the rebase onto base.
type lateRebase struct {
	sync func(context.Context) (factory.SyncResult, error)
	ci   func(context.Context) (*factory.Failure, error)
	fix  func(f factory.Failure, base string) error
}

// verifyAndOpen runs the verification rounds, unless the run passed them
// at HEAD already, and then opens the pull request. A run that stopped
// after verification thus goes straight to the pull request. The PR
// step's committed hook records its fragment commit as verified, since
// the fragment changes nothing that was checked.
func verifyAndOpen(ctx context.Context, run *factory.Run, state, root, specDir string,
	rounds func(context.Context) error, late lateRebase, openPR func(context.Context, func(head string) error) (string, error), stdout io.Writer) error {
	g := factory.Git{Dir: root}
	head, err := g.Run("rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if run.Verified != "" && run.Verified == head {
		fmt.Fprintf(stdout, "%s %s passed verification at this commit, so the pull request is next.\n", factory.SymDone, specDir)
	} else {
		if err := rounds(ctx); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "%s %s is built and verified, in round %d.\n", factory.SymDone, specDir, run.Round)
		if run.Verified, err = g.Run("rev-parse", "HEAD"); err != nil {
			return err
		}
	}
	run.Stage = factory.StageVerified
	if err := run.Save(state); err != nil {
		return err
	}
	// The last sync, before the PR writer. A move runs make ci alone. A
	// conflict or a failed make ci sends the run back to the rounds.
	// The re-entry round counts against verification_rounds, and gets
	// the next number. When no round is left, rounds stops the run.
	for {
		res, err := late.sync(ctx)
		if err != nil {
			return err
		}
		if !res.Moved {
			break
		}
		if len(res.Conflicts) == 0 {
			fail, err := late.ci(ctx)
			if err != nil {
				return err
			}
			if fail == nil {
				if run.Verified, err = g.Run("rev-parse", "HEAD"); err != nil {
					return err
				}
				break
			}
			if err := late.fix(*fail, res.Base); err != nil {
				return err
			}
		}
		run.Verified = ""
		run.Late = true
		if err := rounds(ctx); err != nil {
			return err
		}
		if run.Verified, err = g.Run("rev-parse", "HEAD"); err != nil {
			return err
		}
		run.Stage = factory.StageVerified
		if err := run.Save(state); err != nil {
			return err
		}
	}
	if err := run.Save(state); err != nil {
		return err
	}
	url, err := openPR(ctx, func(head string) error {
		run.Verified = head
		return run.Save(state)
	})
	if err != nil {
		return err
	}
	run.PullRequest = url
	run.Stage = factory.StageDone
	return run.Save(state)
}

// herdrAvailable reports whether kobo runs in the Herdr app. Tests
// replace it.
var herdrAvailable = hdr.Available

// notifyPlanner sends the result of the run to the work item's planner
// pane, when kobo runs in Herdr. A failed send is a warning: it changes
// neither the run's error nor its result.
func notifyPlanner(hd hdr.Herdr, root, specDir, state string, out io.Writer) {
	if !herdrAvailable() {
		return
	}
	run, err := factory.LoadRun(state)
	if err == nil && run == nil {
		err = errors.New("no run state")
	}
	if err != nil {
		fmt.Fprintf(out, "%s sending the result to the planner: %v\n", factory.SymWarn, err)
		return
	}
	text, _ := factory.Result(run)
	msg := fmt.Sprintf("kobo run of %s ended: %s. Log: %s", specDir, text, filepath.Join(state, factory.RunLog))
	if err := hd.Notify(root, msg); err != nil {
		fmt.Fprintf(out, "%s sending the result to the planner: %v\n", factory.SymWarn, err)
	}
}

// newPullRequest sets up the PR writer, with the toolchain so that it
// can check a changelog fragment.
func newPullRequest(vms vmSetup, s settings.Settings, app *ghapp.App, root, specDir string) (*factory.PullRequest, error) {
	role := s.Factory.Roles.PRWriter
	vm, err := vms.vm(role.Harness)
	if err != nil {
		return nil, err
	}
	tasksFile := filepath.Join(specDir, "tasks.md")
	return &factory.PullRequest{
		VM: vm, Dir: root, SpecDir: specDir, Model: role.Model,
		Applier: &factory.Applier{Dir: root, TasksFile: tasksFile, Check: factory.FragmentChecker(factory.MakeChecker),
			Trailer: "Assisted-by: " + agentName(vm.Harness.Name()) + ":" + role.Model},
		CheckText: factory.ClearWriting,
		GitHub:    factory.AppPublisher{GH: factory.GH{Dir: root}, App: app, Lease: true},
		Tries:     s.Factory.TaskTries,
	}, nil
}

// toolchain is the settings' toolchain as the sandbox takes it.
func toolchain(t settings.Toolchain) sandbox.Toolchain {
	return sandbox.Toolchain{Install: t.Install, Domains: t.Domains, Memory: t.Memory, CPUs: t.CPUs}
}

// vmSetup makes the VM of each role of a run: its harness, with the
// snapshot of that harness and the toolchain.
type vmSetup struct {
	ctx     context.Context
	timeout time.Duration
	prefix  string // names the run's VMs
	state   string
	out     io.Writer
	tc      sandbox.Toolchain
	snaps   *sandbox.Snapshots
}

func (v vmSetup) vm(harness string) (factory.VM, error) {
	h, err := sandbox.Lookup(harness)
	if err != nil {
		return factory.VM{}, err
	}
	snap, err := v.snaps.Ensure(v.ctx, h, v.tc)
	if err != nil {
		return factory.VM{}, fmt.Errorf("snapshot: %w", err)
	}
	secrets, err := h.Secrets()
	if err != nil {
		return factory.VM{}, fmt.Errorf("%s: %w", h.Name(), err)
	}
	return factory.VM{Harness: h, Snapshot: snap, Sandbox: sandbox.NewNamedMsb(v.timeout, v.prefix), Secrets: secrets,
		Domains: v.tc.Domains, Memory: v.tc.Memory, CPUs: v.tc.CPUs, State: v.state, Out: v.out}, nil
}

// newVerifier sets up the verification of the work item. The verifier
// and the reviewer use one harness, with the toolchain.
func newVerifier(vms vmSetup, s settings.Settings, root, specDir string) (*factory.Verifier, error) {
	roles := s.Factory.Roles
	vm, err := vms.vm(roles.Verifier.Harness)
	if err != nil {
		return nil, err
	}
	state, stdout, prefix := vms.state, vms.out, vms.prefix
	return &factory.Verifier{
		VM: vm, Dir: root, SpecDir: specDir,
		VerifierModel: roles.Verifier.Model, ReviewerModel: roles.Reviewer.Model, Review: roles.Reviewer.On(),
		EvalModel: s.Evals.Model,
		// The eval of kobo eval, with the settings loaded here. It writes
		// the report, unless a scenario did not finish: that stops the
		// run. The verifier runs it only when the report is not current.
		Eval: func(ctx context.Context, skillDir string) (bool, error) {
			e, err := newSkillEval(evalConfig(s.Evals, evalFlags{model: s.Evals.Model}), skillDir)
			if err != nil {
				return false, err
			}
			e.strict, e.log, e.prefix = true, evalLog(state, filepath.Base(skillDir), stdout), prefix
			return evalPassed(e.run(ctx, stdout, stdout))
		},
	}, nil
}

// agentName is the harness's name as the Assisted-by trailer writes it.
func agentName(harness string) string {
	if harness == "claude-code" {
		return "Claude Code"
	}
	return harness
}

// evalLog adds each VM job of a skill's eval to the run log. Scenarios
// run side by side, so it writes one line at a time.
func evalLog(state, skill string, out io.Writer) func(evals.JobLog) {
	var mu sync.Mutex
	return func(j evals.JobLog) {
		mu.Lock()
		defer mu.Unlock()
		err := factory.AddJob(state, factory.Job{Role: j.Role, Task: skill + "/" + j.Scenario,
			Start: j.Start, Seconds: j.Seconds, Tokens: j.Tokens, Result: j.Result})
		if err != nil {
			fmt.Fprintf(out, "%s writing the job log: %v\n", factory.SymWarn, err)
		}
	}
}

// failRun records why the run stopped and commits the usage. A run that
// had passed verification keeps its Verified commit across the usage
// commit, so the next kobo run does not verify again.
func failRun(run *factory.Run, root, specDir, state string, why error, stderr io.Writer) error {
	run.Stage, run.Stopped = factory.StageFailed, why.Error()
	run.Save(state)
	verified := run.Verified != "" && run.Verified == headOf(root)
	commitUsage(root, specDir, state, stderr)
	if verified {
		// The usage commit changes nothing that was checked.
		run.Verified = headOf(root)
		run.Save(state)
	}
	return why
}

// removedLine is the log line for the VMs that a stopped run left.
func removedLine(n int) string {
	return fmt.Sprintf("%s Removed %d VMs a stopped run left.\n", factory.SymWarn, n)
}
