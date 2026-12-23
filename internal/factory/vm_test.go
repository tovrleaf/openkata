package factory

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// endVM ends each job as msb would: a timeout when the context ends, or
// else the result it holds.
type endVM struct{ res sandbox.Result }

func (e endVM) Run(ctx context.Context, _ sandbox.Job) (sandbox.Result, error) {
	if ctx.Err() != nil {
		return sandbox.Result{}, sandbox.ErrTimeout
	}
	return e.res, nil
}

func testVM(t *testing.T, res sandbox.Result) *VM {
	t.Helper()
	h, err := sandbox.Lookup("claude-code")
	if err != nil {
		t.Fatal(err)
	}
	return &VM{Harness: h, Snapshot: "snap", Sandbox: endVM{res}, State: t.TempDir()}
}

func lastJob(t *testing.T, state string) Job {
	t.Helper()
	jobs, err := Jobs(state)
	if err != nil || len(jobs) == 0 {
		t.Fatalf("Jobs() = %v, %v", jobs, err)
	}
	return jobs[len(jobs)-1]
}

// Ctrl-C ends a job of any role as stopped. msb reports a timeout then,
// and the verifier and the PR writer said "timed out".
func TestVMRunStopped(t *testing.T) {
	for _, role := range []string{"builder", "verifier", "reviewer", "pr writer"} {
		m := testVM(t, sandbox.Result{})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := m.run(ctx, role, "", sandbox.Job{})
		if !errors.Is(err, context.Canceled) || errors.Is(err, sandbox.ErrTimeout) {
			t.Errorf("%s: run() = %v, want the cancel and no timeout", role, err)
		}
		if j := lastJob(t, m.State); j.Result != "stopped" || j.Role != role {
			t.Errorf("%s: logged %+v, want stopped", role, j)
		}
	}
}

// The usage limit of any role wraps ErrLimit, with the reset time.
func TestVMRunLimit(t *testing.T) {
	limit, err := os.ReadFile("../sandbox/testdata/claude-p-limit.json")
	if err != nil {
		t.Fatal(err)
	}
	m := testVM(t, sandbox.Result{ExitCode: 1, Stdout: string(limit)})
	_, err = m.run(context.Background(), "verifier", "", sandbox.Job{})
	var reached *LimitReached
	if !errors.Is(err, ErrLimit) || !errors.As(err, &reached) || reached.Until.IsZero() {
		t.Errorf("run() = %v, want ErrLimit with a reset time", err)
	}
	if j := lastJob(t, m.State); j.Result != "usage limit" {
		t.Errorf("logged %+v, want usage limit", j)
	}
}

// seqVM returns its results in turn, and then the last one again.
type seqVM struct {
	results []sandbox.Result
	runs    int
}

func (s *seqVM) Run(context.Context, sandbox.Job) (sandbox.Result, error) {
	r := s.results[min(s.runs, len(s.results)-1)]
	s.runs++
	return r, nil
}

const (
	rateLimited = `{"type":"result","is_error":true,"api_error_status":429,"result":"API Error: 429 rate_limit_error"}`
	jobDone     = `{"type":"result","is_error":false,"result":"done"}`
)

// A 429 with no reset time is a short rate limit: the job runs again,
// and the try is not spent. Before, the builder lost a try to it, and
// the other roles stopped the run.
func TestVMRunRetriesRateLimit(t *testing.T) {
	waits := rateLimitWaits
	rateLimitWaits = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { rateLimitWaits = waits })

	m := testVM(t, sandbox.Result{})
	vm := &seqVM{results: []sandbox.Result{{ExitCode: 1, Stdout: rateLimited}, {ExitCode: 1, Stdout: rateLimited}, {Stdout: jobDone}}}
	m.Sandbox = vm
	var buf strings.Builder
	m.Out = &buf
	a, err := m.run(context.Background(), "builder", "3", sandbox.Job{})
	if err != nil || a.Agent == nil || a.Agent.IsError || vm.runs != 3 {
		t.Fatalf("run() = %+v, %v after %d jobs, want the finished job after 3", a, err, vm.runs)
	}
	if jobs, _ := Jobs(m.State); len(jobs) != 2 || jobs[0].Result != "rate limited" {
		t.Errorf("job log = %+v, want two rate limited jobs", jobs)
	}
	hasLines(t, strings.Split(buf.String(), "\n"), "⏸ The builder hit a rate limit. Trying again in 1ms.")

	// After the last wait, the rate limit is the job's result.
	vm = &seqVM{results: []sandbox.Result{{ExitCode: 1, Stdout: rateLimited}}}
	m.Sandbox = vm
	a, err = m.run(context.Background(), "verifier", "", sandbox.Job{})
	if err != nil || a.Agent == nil || a.Agent.Status != 429 || vm.runs != 3 {
		t.Errorf("run() = %+v, %v after %d jobs, want the 429 after 3", a, err, vm.runs)
	}
}

// A job's cost and models come from the harness's result.
func TestVMRunLogsCostAndModels(t *testing.T) {
	out, err := os.ReadFile("../sandbox/testdata/claude-p-result.json")
	if err != nil {
		t.Fatal(err)
	}
	m := testVM(t, sandbox.Result{Stdout: string(out)})
	a, err := m.run(context.Background(), "builder", "1", sandbox.Job{})
	if err != nil {
		t.Fatal(err)
	}
	a.record("done")
	j := lastJob(t, m.State)
	if j.Cost != 0.00130173 || j.Models["claude-haiku-5-5"].Tokens.CacheRead != 9773 {
		t.Errorf("logged %+v, want the cost and the haiku model", j)
	}
}
