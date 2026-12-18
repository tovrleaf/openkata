package evals

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// fixedCompleter always returns the same response.
type fixedCompleter struct {
	response string
	calls    atomic.Int32
}

func (f *fixedCompleter) Complete(_ context.Context, system, user string) (string, error) {
	f.calls.Add(1)
	return f.response, nil
}

func setupTestScenario(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()

	skillDir := filepath.Join(dir, "test-skill")
	os.MkdirAll(filepath.Join(skillDir, "evals", name), 0755)
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Test Skill"), 0644)

	scenDir := filepath.Join(skillDir, "evals", name)
	os.WriteFile(filepath.Join(scenDir, "task.md"), []byte("Do the thing"), 0644)

	criteria := CriteriaFile{
		Checklist: []Criterion{
			{Name: "criterion-a", Description: "does A", MaxScore: 10},
			{Name: "criterion-b", Description: "does B", MaxScore: 5},
		},
	}
	data, _ := json.Marshal(criteria)
	os.WriteFile(filepath.Join(scenDir, "criteria.json"), data, 0644)

	return skillDir
}

func TestRunnerOrdering(t *testing.T) {
	skillDir := setupTestScenario(t, "scenario-0")

	scen1Dir := filepath.Join(skillDir, "evals", "scenario-1")
	os.MkdirAll(scen1Dir, 0755)
	os.WriteFile(filepath.Join(scen1Dir, "task.md"), []byte("Do another thing"), 0644)
	criteria := CriteriaFile{
		Checklist: []Criterion{
			{Name: "crit-x", Description: "does X", MaxScore: 8},
		},
	}
	data, _ := json.Marshal(criteria)
	os.WriteFile(filepath.Join(scen1Dir, "criteria.json"), data, 0644)

	judgeResp := `[{"name": "criterion-a", "pass": true, "reason": "good"}, {"name": "criterion-b", "pass": true, "reason": "good"}, {"name": "crit-x", "pass": true, "reason": "ok"}]`
	r := testRunner(stdoutSandbox("Here is my detailed response with enough content to pass suspicious check"),
		&fixedCompleter{response: judgeResp})
	r.SkillPath = skillDir
	r.Concurrency = 2

	scenarios := []Scenario{
		{Dir: filepath.Join(skillDir, "evals", "scenario-0"), Name: "scenario-0", Description: "First"},
		{Dir: scen1Dir, Name: "scenario-1", Description: "Second"},
	}

	results := r.Run(context.Background(), scenarios)

	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
	if results[0].Name != "scenario-0" || results[1].Name != "scenario-1" {
		t.Errorf("results = %q, %q, want scenario-0, scenario-1", results[0].Name, results[1].Name)
	}
}

func TestRunnerThrottleRetry(t *testing.T) {
	retryDelay = time.Millisecond
	t.Cleanup(func() { retryDelay = time.Second })
	skillDir := setupTestScenario(t, "scenario-0")

	var calls atomic.Int32
	sb := &agentSandbox{res: func(sandbox.Job) (sandbox.Result, error) {
		if calls.Add(1) <= 2 {
			return sandbox.Result{ExitCode: 1, Stdout: "API Error: 429 rate limit"}, nil
		}
		return sandbox.Result{Stdout: "Detailed response after retry that passes suspicious check"}, nil
	}}
	judgeResp := `[{"name": "criterion-a", "pass": true, "reason": "ok"}, {"name": "criterion-b", "pass": true, "reason": "ok"}]`
	r := testRunner(sb, &fixedCompleter{response: judgeResp})
	r.SkillPath = skillDir

	results := r.Run(context.Background(), []Scenario{{Dir: filepath.Join(skillDir, "evals", "scenario-0"), Name: "scenario-0"}})
	if !results[0].Pass {
		t.Errorf("Run() = %+v, want a pass after retries", results[0])
	}
	if calls.Load() != 3 {
		t.Errorf("sandbox runs = %d, want 3", calls.Load())
	}
}

// A 429 that names no reset time is a short rate limit: the agent runs
// again, and the eval does not stop as on the usage limit.
func TestRunnerRetriesRateLimitResult(t *testing.T) {
	retryDelay = time.Millisecond
	t.Cleanup(func() { retryDelay = time.Second })
	skillDir := setupTestScenario(t, "scenario-0")

	var calls atomic.Int32
	sb := &agentSandbox{res: func(sandbox.Job) (sandbox.Result, error) {
		if calls.Add(1) == 1 {
			return sandbox.Result{ExitCode: 1, Stdout: `{"type":"result","is_error":true,"api_error_status":429,"result":"API Error: 429 rate_limit_error"}`}, nil
		}
		return sandbox.Result{Stdout: "Detailed response after retry that passes suspicious check"}, nil
	}}
	judgeResp := `[{"name": "criterion-a", "pass": true, "reason": "ok"}, {"name": "criterion-b", "pass": true, "reason": "ok"}]`
	r := testRunner(sb, &fixedCompleter{response: judgeResp})
	r.SkillPath = skillDir

	results := r.Run(context.Background(), []Scenario{{Dir: filepath.Join(skillDir, "evals", "scenario-0"), Name: "scenario-0"}})
	if !results[0].Pass || calls.Load() != 2 {
		t.Errorf("Run() = %+v after %d runs, want a pass after one retry", results[0], calls.Load())
	}
}

// seqCompleter returns its errors in turn, then one verdict.
type seqCompleter struct {
	errs  []error
	calls int
}

func (s *seqCompleter) Complete(_ context.Context, system, user string) (string, error) {
	s.calls++
	if s.calls <= len(s.errs) {
		return "", s.errs[s.calls-1]
	}
	return `[{"name": "a", "pass": true, "reason": "ok"}]`, nil
}

func TestRetryNoSleepAfterLastAttempt(t *testing.T) {
	retryDelay = 50 * time.Millisecond
	t.Cleanup(func() { retryDelay = time.Second })
	throttled := errors.New("HTTP 429")
	c := &seqCompleter{errs: []error{throttled, throttled, throttled}}
	start := time.Now()
	_, err := completeWithRetry(context.Background(), c, "", "p")
	// Sleeps 50ms and 100ms between the three attempts, none after.
	if took := time.Since(start); err == nil || c.calls != 3 || took >= 300*time.Millisecond {
		t.Errorf("err %v, calls %d, took %v; want error, 3 calls, under 300ms", err, c.calls, took)
	}
}

func TestAgentText(t *testing.T) {
	h := sandbox.NewClaudeCode()
	if got := agentText(h, `{"type":"result","result":"done with the edits","usage":{"input_tokens":3}}`); got != "done with the edits" {
		t.Errorf("agentText(JSON result) = %q, want the result text", got)
	}
	if got := agentText(h, "plain output"); got != "plain output" {
		t.Errorf("agentText(plain) = %q, want it unchanged", got)
	}
}

// ctxSandbox fails each job with its context's error, as msb does when
// the context ends, and counts the jobs.
type ctxSandbox struct{ runs atomic.Int32 }

func (c *ctxSandbox) Run(ctx context.Context, _ sandbox.Job) (sandbox.Result, error) {
	c.runs.Add(1)
	return sandbox.Result{}, ctx.Err()
}

// A cancel, such as Ctrl-C, reaches the agent's VM and is not retried.
func TestRunnerStopsOnCancel(t *testing.T) {
	skillDir := setupTestScenario(t, "scenario-0")
	sb := &ctxSandbox{}
	r := testRunner(sb, NewJudge(sb, sandbox.NewClaudeCode(), "snap", "m", nil))
	r.SkillPath = skillDir
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	results := r.Run(ctx, []Scenario{{Dir: filepath.Join(skillDir, "evals", "scenario-0"), Name: "scenario-0"}})
	if !errors.Is(results[0].Err, context.Canceled) || sb.runs.Load() != 1 {
		t.Errorf("Run() = %v after %d jobs, want the cancel after one", results[0].Err, sb.runs.Load())
	}
}

// The judge's VM gets the eval's context too.
func TestJudgeUsesContext(t *testing.T) {
	sb := &ctxSandbox{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewJudge(sb, sandbox.NewClaudeCode(), "snap", "m", nil).Complete(ctx, "s", "u"); !errors.Is(err, context.Canceled) {
		t.Errorf("Complete() = %v, want the cancel", err)
	}
}
