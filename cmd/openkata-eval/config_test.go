package main

import (
	"os"
	"strings"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, v := range append([]string{"OPENKATA_EVAL_HARNESS", "OPENKATA_EVAL_JUDGE", "OPENKATA_EVAL_MODEL",
		"OPENKATA_EVAL_JUDGE_MODEL", "OPENKATA_EVAL_THRESHOLD", "OPENKATA_EVAL_TIMEOUT"}, oldEnvVars...) {
		t.Setenv(v, "")
	}

	cfg := loadConfig(&flagValues{})
	if cfg.Harness != "claude-code" || cfg.Judge != "claude-code" || cfg.Model != "" || cfg.JudgeModel != "" ||
		cfg.Timeout != 300 || cfg.Threshold != 95 || cfg.Concurrency != 2 || len(cfg.Warnings) != 0 {
		t.Errorf("loadConfig() defaults = %+v", cfg)
	}

	os.WriteFile(configFile, []byte("model: from-file\ntimeout: 60\nbackend: kiro\nsandbox:\n  image: x\n"), 0o644)
	t.Setenv("OPENKATA_EVAL_MODEL", "from-env")
	t.Setenv("OPENKATA_EVAL_BACKEND", "kiro")
	cfg = loadConfig(&flagValues{judge: "flag-judge"})
	if cfg.Model != "from-env" || cfg.Timeout != 60 || cfg.Judge != "flag-judge" {
		t.Errorf("loadConfig() = %+v, want model from-env, timeout 60, judge flag-judge", cfg)
	}
	warned := strings.Join(cfg.Warnings, "\n")
	for _, want := range []string{`"backend"`, `"sandbox"`, "OPENKATA_EVAL_BACKEND"} {
		if !strings.Contains(warned, want) {
			t.Errorf("loadConfig() warnings = %q, want one about %s", warned, want)
		}
	}

	cfg = loadConfig(&flagValues{model: "from-flag"})
	if cfg.Model != "from-flag" {
		t.Errorf("loadConfig() model = %q, want from-flag", cfg.Model)
	}
}
