package factory

import (
	"context"
	"errors"
	"os"
	"testing"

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
