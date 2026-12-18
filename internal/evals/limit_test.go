package evals

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// An agent stopped by the usage limit is an error, not a low score,
// and it does not run again.
func TestRunnerAgentUsageLimit(t *testing.T) {
	limit, err := os.ReadFile("../sandbox/testdata/claude-p-limit.json")
	if err != nil {
		t.Fatal(err)
	}
	skillDir := setupTestScenario(t, "scenario-0")
	sb := &agentSandbox{res: func(sandbox.Job) (sandbox.Result, error) {
		return sandbox.Result{ExitCode: 1, Stdout: string(limit)}, nil
	}}
	r := testRunner(sb, &fixedCompleter{response: "[]"})
	r.SkillPath = skillDir
	results := r.Run(context.Background(), []Scenario{{Dir: filepath.Join(skillDir, "evals", "scenario-0"), Name: "scenario-0"}})
	var le *LimitError
	if !errors.As(results[0].Err, &le) {
		t.Errorf("Err = %v, want a LimitError", results[0].Err)
	}
	if len(sb.jobs) != 1 {
		t.Errorf("%d agent jobs, want 1", len(sb.jobs))
	}
}

// The judge's plain answer shows the limit in its text.
func TestJudgeUsageLimit(t *testing.T) {
	sb := &agentSandbox{res: func(sandbox.Job) (sandbox.Result, error) {
		return sandbox.Result{ExitCode: 1, Stdout: "Claude AI usage limit reached. Your limit resets at 3pm"}, nil
	}}
	j := NewJudge(sb, sandbox.NewClaudeCode(), "snap", "m", nil)
	_, err := j.Complete(context.Background(), "s", "u")
	var le *LimitError
	if !errors.As(err, &le) || le.Until.IsZero() {
		t.Errorf("Complete() = %v, want a LimitError with a reset time", err)
	}
}

func TestErrors(t *testing.T) {
	if err := Errors([]ScenarioResult{{Name: "a"}}); err != nil {
		t.Errorf("Errors() = %v, want nil", err)
	}
	limit := &LimitError{}
	err := Errors([]ScenarioResult{{Name: "a"}, {Name: "b", Err: errors.New("VM failed")}, {Name: "c", Err: limit}})
	var le *LimitError
	if err == nil || !errors.As(err, &le) {
		t.Errorf("Errors() = %v, want one that holds the LimitError", err)
	}
}

// Each agent and judge VM job is logged, with the scenario.
func TestRunnerLog(t *testing.T) {
	result, err := os.ReadFile("../sandbox/testdata/claude-p-result.json")
	if err != nil {
		t.Fatal(err)
	}
	skillDir := setupTestScenario(t, "scenario-0")
	sb := &agentSandbox{res: func(job sandbox.Job) (sandbox.Result, error) {
		if _, ok := job.Files[sandbox.UserFile]; ok {
			return sandbox.Result{Stdout: `[{"name": "criterion-a", "pass": true, "reason": "ok"}]`}, nil
		}
		return sandbox.Result{Stdout: string(result)}, nil
	}}
	r := testRunner(sb, nil)
	r.Judge = NewJudge(sb, sandbox.NewClaudeCode(), "snap", "m", nil)
	r.SkillPath = skillDir
	var logs []JobLog
	var mu sync.Mutex
	r.Log = func(j JobLog) { mu.Lock(); logs = append(logs, j); mu.Unlock() }
	r.Run(context.Background(), []Scenario{{Dir: filepath.Join(skillDir, "evals", "scenario-0"), Name: "scenario-0"}})
	if len(logs) != 2 {
		t.Fatalf("logs = %+v, want an agent and a judge job", logs)
	}
	agent, judge := logs[0], logs[1]
	if agent.Role != "eval agent" || agent.Scenario != "scenario-0" || agent.Result != "done" || agent.Tokens.Output == 0 {
		t.Errorf("agent log = %+v", agent)
	}
	if judge.Role != "eval judge" || judge.Scenario != "scenario-0" || judge.Result != "done" {
		t.Errorf("judge log = %+v", judge)
	}
}
