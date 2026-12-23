package factory

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// VM is what an agent's jobs run on: the harness, its snapshot with the
// toolchain, the sandbox and the VM's limits. The builder, the verifier
// and the PR writer each have one.
type VM struct {
	Harness sandbox.Harness
	// Snapshot has the harness and the toolchain.
	Snapshot string
	Sandbox  sandbox.Sandbox
	Secrets  []sandbox.Secret
	Domains  []string // the toolchain's, added to the harness's
	Memory   string
	CPUs     int
	State    string    // the run state folder, for the job log
	Out      io.Writer // the run's output; nil prints nothing
	Now      func() time.Time
}

func (m *VM) now() time.Time {
	if m.Now != nil {
		return m.Now()
	}
	return time.Now()
}

func (m *VM) printf(format string, args ...any) {
	if m.Out != nil {
		fmt.Fprintf(m.Out, format, args...)
	}
}

func (m *VM) log(j Job) {
	if err := AddJob(m.State, j); err != nil {
		m.printf(SymWarn+" writing the job log: %v\n", err)
	}
}

// job is an agent's job on this VM: the files in /work, the skills and
// the prompt, with the VM's limits.
func (m *VM) job(model string, files map[string]sandbox.File, prompt string) sandbox.Job {
	job := agentJob(m.Harness, model, m.Snapshot, files, prompt)
	job.Domains = append(job.Domains, m.Domains...)
	job.Secrets, job.Memory, job.CPUs = m.Secrets, m.Memory, m.CPUs
	return job
}

// LimitReached is the usage limit that stopped a role's job. It wraps
// ErrLimit.
type LimitReached struct {
	Role  string
	Until time.Time // when the limit resets; zero when unknown
}

func (e *LimitReached) Error() string {
	return fmt.Sprintf("the %s: %v%s", e.Role, ErrLimit, untilText(e.Until))
}

func (e *LimitReached) Unwrap() error { return ErrLimit }

// agentRun is a job that ran to its end. The caller records how it
// ended in the job log.
type agentRun struct {
	sandbox.Result
	Agent  *sandbox.AgentResult // nil when the harness printed no result
	logged Job
	vm     *VM
}

func (a *agentRun) record(result string) {
	a.logged.Result = result
	a.vm.log(a.logged)
}

// rateLimitWaits are the waits before each new try of a job that a rate
// limit refused: an error with status 429 and no reset time. That limit
// lasts seconds, unlike the usage limit. Tests shorten them.
var rateLimitWaits = []time.Duration{30 * time.Second, 2 * time.Minute}

// run runs job for role, and task when it has one. A job that a rate
// limit refused runs again, after each of rateLimitWaits. A job that does
// not run to its end is logged here, and returns an error:
//   - the context's, wrapped, when the run was stopped, as on Ctrl-C.
//     The VM then reports a timeout, but the job did not fail
//   - one that wraps sandbox.ErrTimeout when the job ran out of time
//   - a *LimitReached when the usage limit stopped it
func (m *VM) run(ctx context.Context, role, task string, job sandbox.Job) (*agentRun, error) {
	for _, wait := range rateLimitWaits {
		a, err := m.runOnce(ctx, role, task, job)
		if err != nil || a.Agent == nil || !a.Agent.IsError || a.Agent.Status != 429 {
			return a, err
		}
		a.record("rate limited")
		m.printf(SymPause+" The %s hit a rate limit. Trying again in %s.\n", role, wait)
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, fmt.Errorf("the run was stopped: %w", ctx.Err())
		}
	}
	return m.runOnce(ctx, role, task, job)
}

func (m *VM) runOnce(ctx context.Context, role, task string, job sandbox.Job) (*agentRun, error) {
	start := m.now()
	res, err := m.Sandbox.Run(ctx, job)
	a := &agentRun{Result: res, vm: m,
		logged: Job{Role: role, Task: task, Start: start, Seconds: m.now().Sub(start).Seconds()}}
	switch {
	case ctx.Err() != nil:
		a.record("stopped")
		return nil, fmt.Errorf("the run was stopped: %w", ctx.Err())
	case errors.Is(err, sandbox.ErrTimeout):
		a.record("timed out")
		return nil, fmt.Errorf("the %s VM: %w", role, err)
	case err != nil:
		a.record("error")
		return nil, fmt.Errorf("the %s VM: %w", role, err)
	}
	if r, perr := m.Harness.ParseResult(res.Stdout); perr == nil {
		a.Agent = &r
		a.logged.Tokens = r.Tokens
		a.logged.Cost = r.Cost
		a.logged.Models = r.Models
		if until, limited := m.Harness.UsageLimit(r, m.now()); limited {
			a.record("usage limit")
			return nil, &LimitReached{Role: role, Until: until}
		}
	}
	return a, nil
}
