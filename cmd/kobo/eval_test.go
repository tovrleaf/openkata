package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/evals"
	"github.com/tovrleaf/openkata/internal/factory"
	"github.com/tovrleaf/openkata/internal/measurements"
	"github.com/tovrleaf/openkata/internal/settings"
)

func TestEvalConfig(t *testing.T) {
	s := settings.Defaults().Evals
	cfg := evalConfig(s, evalFlags{})
	want := evals.Config{Harness: "claude-code", Judge: "claude-code", JudgeModel: "claude-opus-5-5",
		Threshold: 95, Timeout: 5 * time.Minute, Concurrency: 2}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("evalConfig(no flags) = %+v, want %+v", cfg, want)
	}
	// The agent model comes from --model only, never from evals.model.
	if cfg.Model != "" {
		t.Errorf("evalConfig(no flags).Model = %q, want empty", cfg.Model)
	}

	cfg = evalConfig(s, evalFlags{model: "m", judgeModel: "j", threshold: 80, timeout: seconds(time.Minute), output: "o", modelLabel: "M"})
	want = evals.Config{Harness: "claude-code", Judge: "claude-code", Model: "m", JudgeModel: "j",
		ModelLabel: "M", Threshold: 80, Output: "o", Timeout: time.Minute, Concurrency: 2}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("evalConfig(flags) = %+v, want %+v", cfg, want)
	}

	// A timeout under a second stays as it is. Whole seconds made it 0,
	// and every VM then timed out at once.
	if cfg = evalConfig(s, evalFlags{timeout: seconds(500 * time.Millisecond)}); cfg.Timeout != 500*time.Millisecond {
		t.Errorf("evalConfig(500ms).Timeout = %v", cfg.Timeout)
	}
}

func TestSecondsFlag(t *testing.T) {
	for in, want := range map[string]time.Duration{"300": 5 * time.Minute, "5m": 5 * time.Minute, "90s": 90 * time.Second} {
		var s seconds
		if err := s.Set(in); err != nil || time.Duration(s) != want {
			t.Errorf("Set(%q) = %v, %v, want %v", in, time.Duration(s), err, want)
		}
	}
	var s seconds
	if err := s.Set("soon"); err == nil {
		t.Error(`Set("soon") error = nil, want an error`)
	}
}

func TestSettingsRoot(t *testing.T) {
	root := t.TempDir()
	deep := filepath.Join(root, "skills", "s")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, settings.File), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := settingsRoot(deep); got != root {
		t.Errorf("settingsRoot() = %q, want %q", got, root)
	}
}

// skill writes a skill with one scenario in a new repository folder and
// returns the folder and the skill's path in it.
func skill(t *testing.T) (root, path string) {
	t.Helper()
	root = t.TempDir()
	path = filepath.Join(root, "skills", "s")
	for rel, data := range map[string]string{
		"SKILL.md":                 "---\nname: s\n---\n",
		"evals/scenario-1/task.md": "do it",
	} {
		p := filepath.Join(path, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(root, settings.File), nil, 0o644)
	return root, path
}

func TestRunEvalIfStaleSkipsCurrentReport(t *testing.T) {
	root, path := skill(t)
	t.Chdir(root)
	hash, err := measurements.EvalContentHash(path)
	if err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(path, "evals", "results", "m", "2026-12-16T000000.json")
	os.MkdirAll(filepath.Dir(report), 0o755)
	data, _ := json.Marshal(map[string]string{"skill": "s", "content_sha256": hash})
	os.WriteFile(report, data, 0o644)

	var out, errOut strings.Builder
	// Flags after the path work too.
	if code := runEval([]string{"skills/s", "--model", "m", "--if-stale"}, &out, &errOut); code != 0 {
		t.Fatalf("runEval() = %d, stderr %q, want 0", code, errOut.String())
	}
	if !strings.Contains(out.String(), "is current for m, so the eval does not run") {
		t.Errorf("stdout = %q, want it to say the report is current", out.String())
	}
}

func TestRunEvalErrors(t *testing.T) {
	root, _ := skill(t)
	t.Chdir(root)
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no model", []string{"skills/s"}, "no model"},
		{"no skill", []string{"skills/none", "--model", "m"}, "SKILL.md not found"},
		{"unknown harness", []string{"skills/s", "--model", "m", "--harness", "codex"}, `unknown harness "codex"`},
		{"if-stale on a scenario", []string{"skills/s/evals/scenario-1", "--model", "m", "--if-stale"}, "runs a whole skill"},
		{"two paths", []string{"skills/s", "skills/t", "--model", "m"}, "Usage: kobo eval"},
		{"threshold over 100", []string{"skills/s", "--model", "m", "--threshold", "150"}, "--threshold is 150"},
		{"threshold 0", []string{"skills/s", "--model", "m", "--threshold", "0"}, "--threshold is 0"},
		{"negative timeout", []string{"skills/s", "--model", "m", "--timeout", "-5m"}, "--timeout is -5m0s"},
		{"no such scenario", []string{"skills/s/evals/scenario-9", "--model", "m"}, "scenario scenario-9 not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut strings.Builder
			if code := runEval(tt.args, &out, &errOut); code == 0 {
				t.Errorf("runEval() = 0, want an error")
			}
			if !strings.Contains(errOut.String(), tt.want) {
				t.Errorf("stderr = %q, want %q", errOut.String(), tt.want)
			}
		})
	}
}

func TestRunEvalWarnsAboutOldSettings(t *testing.T) {
	root, _ := skill(t)
	t.Chdir(root)
	t.Setenv("OPENKATA_EVAL_MODEL", "x")
	var out, errOut strings.Builder
	runEval([]string{"skills/s"}, &out, &errOut)
	if !strings.Contains(errOut.String(), "warning: OPENKATA_EVAL_MODEL is no longer read") {
		t.Errorf("stderr = %q, want a warning about OPENKATA_EVAL_MODEL", errOut.String())
	}
}

func TestEvalPassed(t *testing.T) {
	for _, tt := range []struct {
		name   string
		result evals.EvalResult
		err    error
		passed bool
		want   string
		limit  bool
	}{
		{"passed", evals.EvalResult{Pass: true}, nil, true, "", false},
		{"low score", evals.EvalResult{}, nil, false, "", false},
		{"scenario error", evals.EvalResult{}, errors.New("scenario-1: agent: VM failed"), false, "VM failed", false},
		{"usage limit", evals.EvalResult{}, fmt.Errorf("scenario-1: %w", &evals.LimitError{}), false, "usage limit", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			passed, err := evalPassed(tt.result, tt.err)
			if passed != tt.passed || (err == nil) != (tt.want == "") ||
				(err != nil && !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("evalPassed() = %v, %v, want %v, %q", passed, err, tt.passed, tt.want)
			}
			if errors.Is(err, factory.ErrLimit) != tt.limit {
				t.Errorf("evalPassed() = %v, ErrLimit %v", err, tt.limit)
			}
		})
	}
}

