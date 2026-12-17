package evals

import (
	"errors"
	"os"
	"path/filepath"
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
	results := r.Run([]Scenario{{Dir: filepath.Join(skillDir, "evals", "scenario-0"), Name: "scenario-0"}})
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
	_, err := j.Complete("s", "u")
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
