package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/tovrleaf/openkata/internal/factory"
	"github.com/tovrleaf/openkata/internal/sandbox"
	"github.com/tovrleaf/openkata/internal/settings"
)

// maxWait is the longest kobo run waits for a usage limit to reset.
// A later reset stops the run, and kobo run resumes it.
const maxWait = 6 * time.Hour

// runRun runs kobo run: it builds the approved plan of the work item
// in the current worktree.
func runRun(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "Usage: kobo run\n\n"+
			"Builds the approved plan of the work item in this worktree: each\n"+
			"task in a fresh VM, applied and committed here. Then it verifies\n"+
			"the work: make ci, stale evals, the verifier and the reviewer.\n"+
			"Each source that fails adds a fix task, and the build runs again.\n"+
			"Run it again to resume a stopped run.")
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := build(cwd, stdout, stderr); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

func build(dir string, stdout, stderr io.Writer) error {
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
	s, warnings, err := settings.Load(root, knownHarness)
	for _, w := range warnings {
		fmt.Fprintf(stderr, "warning: %s\n", w)
	}
	if err != nil {
		return err
	}
	role := s.Factory.Roles.Builder
	h, err := sandbox.Lookup(role.Harness)
	if err != nil {
		return err
	}
	tasksFile := filepath.Join(spec.Dir, "tasks.md")
	data, err := os.ReadFile(filepath.Join(root, tasksFile))
	if err != nil {
		return err
	}
	plan, err := factory.ParseTasks(data)
	if err != nil {
		return err
	}
	if problems := plan.Check(); len(problems) > 0 {
		return errors.New("the plan is not ready:\n  " + strings.Join(problems, "\n  "))
	}

	state, err := factory.StateDir(dir)
	if err != nil {
		return err
	}
	run, err := factory.Start(state, time.Now())
	if err != nil {
		return err
	}
	fail := func(why error) error {
		run.Stage, run.Stopped = factory.StageFailed, why.Error()
		run.Running = nil
		run.Save(state)
		return why
	}

	if err := sandbox.CheckMsb(); err != nil {
		return fail(err)
	}
	secrets, err := h.Secrets()
	if err != nil {
		return fail(fmt.Errorf("%s: %w", h.Name(), err))
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	tc := sandbox.Toolchain{Install: s.Factory.Toolchain.Install, Domains: s.Factory.Toolchain.Domains,
		Memory: s.Factory.Toolchain.Memory, CPUs: s.Factory.Toolchain.CPUs}
	snaps := &sandbox.Snapshots{Exec: sandbox.OSExecutor{}, Out: stderr}
	snap, err := snaps.Ensure(ctx, h, tc)
	if err != nil {
		return fail(fmt.Errorf("snapshot: %w", err))
	}

	// A run killed before its VMs ended leaves them behind.
	prefix := "kobo-" + filepath.Base(spec.Dir) + "-"
	if n, err := sandbox.RemoveNamed(ctx, sandbox.OSExecutor{}, prefix); err != nil {
		fmt.Fprintf(stderr, "warning: removing old VMs: %v\n", err)
	} else if n > 0 {
		fmt.Fprintf(stdout, "Removed %d VMs a stopped run left.\n", n)
	}

	b := &factory.Builder{
		Dir: root, TasksFile: tasksFile, Harness: h, Model: role.Model, Snapshot: snap,
		Sandbox: sandbox.NewNamedMsb(time.Duration(s.Factory.JobTimeout), prefix), Secrets: secrets,
		Domains: tc.Domains, Memory: tc.Memory, CPUs: tc.CPUs, State: state,
		Applier: &factory.Applier{Dir: root, TasksFile: tasksFile, Check: factory.MakeChecker,
			Trailer: "Assisted-by: " + agentName(h.Name()) + ":" + role.Model},
	}
	sched := &factory.Scheduler{
		Concurrency: s.Factory.Concurrency, Tries: s.Factory.TaskTries,
		Work: b.Attempt, Run: run, State: state, Out: stdout,
		Wait: func(until time.Time) bool {
			if until.IsZero() || time.Until(until) > maxWait {
				return false
			}
			fmt.Fprintf(stdout, "Waiting for the usage limit to reset at %s.\n", until.Local().Format("15:04"))
			select {
			case <-time.After(time.Until(until) + time.Minute):
				return true
			case <-ctx.Done():
				return false
			}
		},
	}
	verifier, err := newVerifier(ctx, s, root, spec.Dir, state, prefix, tc, snaps, stdout)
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
		fmt.Fprintf(stdout, "Building %s: %d tasks, %d at a time, with %s %s.\n",
			spec.Dir, len(sched.Plan.Tasks), s.Factory.Concurrency, h.Name(), role.Model)
		return sched.Schedule(ctx)
	}
	err = factory.Rounds(ctx, run, state, s.Factory.VerificationRounds, buildAll, verifier.Verify)
	run.Running = nil
	if err != nil {
		if errors.Is(err, factory.ErrLimit) {
			err = fmt.Errorf("%w. Run kobo run again once it resets", err)
		}
		return fail(err)
	}
	fmt.Fprintf(stdout, "%s is built and verified, in round %d.\n", spec.Dir, run.Round)
	return nil
}

// newVerifier sets up the verification of the work item. The verifier
// and the reviewer use one harness, with the toolchain.
func newVerifier(ctx context.Context, s settings.Settings, root, specDir, state, prefix string,
	tc sandbox.Toolchain, snaps *sandbox.Snapshots, stdout io.Writer) (*factory.Verifier, error) {
	roles := s.Factory.Roles
	h, err := sandbox.Lookup(roles.Verifier.Harness)
	if err != nil {
		return nil, err
	}
	if roles.Reviewer.On() && roles.Reviewer.Harness != roles.Verifier.Harness {
		return nil, fmt.Errorf("the reviewer uses harness %s and the verifier %s. Both must use one harness",
			roles.Reviewer.Harness, roles.Verifier.Harness)
	}
	snap, err := snaps.Ensure(ctx, h, tc)
	if err != nil {
		return nil, fmt.Errorf("snapshot: %w", err)
	}
	secrets, err := h.Secrets()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", h.Name(), err)
	}
	return &factory.Verifier{
		Dir: root, SpecDir: specDir, Harness: h, Snapshot: snap,
		Sandbox: sandbox.NewNamedMsb(time.Duration(s.Factory.JobTimeout), prefix), Secrets: secrets,
		Domains: tc.Domains, Memory: tc.Memory, CPUs: tc.CPUs,
		VerifierModel: roles.Verifier.Model, ReviewerModel: roles.Reviewer.Model, Review: roles.Reviewer.On(),
		EvalModel: s.Evals.Model, State: state, Out: stdout,
		// kobo eval, in this process. It writes the report; a score
		// below the threshold or an error exits 1.
		Eval: func(ctx context.Context, skillDir string) (bool, error) {
			return runEval([]string{"--if-stale", "--model", s.Evals.Model, skillDir}, stdout, stdout) == 0, nil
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
