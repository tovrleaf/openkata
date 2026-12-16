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
			"task in a fresh VM, applied and committed here. Run it again to\n"+
			"resume a stopped run.")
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
		Plan: plan, Concurrency: s.Factory.Concurrency, Tries: s.Factory.TaskTries,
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
	fmt.Fprintf(stdout, "Building %s: %d tasks, %d at a time, with %s %s.\n",
		spec.Dir, len(plan.Tasks), s.Factory.Concurrency, h.Name(), role.Model)
	if err := sched.Schedule(ctx); err != nil {
		if errors.Is(err, factory.ErrLimit) {
			err = fmt.Errorf("%w. Run kobo run again once it resets", err)
		}
		return fail(err)
	}
	run.Stage, run.Running = factory.StageBuilt, nil
	if err := run.Save(state); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Every task of %s is committed.\n", spec.Dir)
	return nil
}

// agentName is the harness's name as the Assisted-by trailer writes it.
func agentName(harness string) string {
	if harness == "claude-code" {
		return "Claude Code"
	}
	return harness
}
