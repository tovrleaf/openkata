package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/tovrleaf/openkata/internal/evals"
	"gopkg.in/yaml.v3"
)

// yamlConfig mirrors the .openkata-eval.yaml file structure.
type yamlConfig struct {
	Harness     string `yaml:"harness"`
	Judge       string `yaml:"judge"`
	Model       string `yaml:"model"`
	JudgeModel  string `yaml:"judge_model"`
	Threshold   int    `yaml:"threshold"`
	Timeout     int    `yaml:"timeout"`
	Concurrency int    `yaml:"concurrency"`
}

// Old settings that are no longer read. Setting one gives a warning.
var (
	oldConfigKeys = []string{"backend", "direct_timeout", "http", "sandbox"}
	oldEnvVars    = []string{
		"OPENKATA_EVAL_BACKEND", "OPENKATA_EVAL_DIRECT_TIMEOUT",
		"OPENKATA_EVAL_HTTP_BASE_URL", "OPENKATA_EVAL_HTTP_API_KEY",
	}
)

// defaultConfig returns configuration defaults. The model has none.
func defaultConfig() evals.Config {
	return evals.Config{
		Harness:     "claude-code",
		Judge:       "claude-code",
		Threshold:   95,
		Timeout:     300,
		Concurrency: 2,
	}
}

// configFile is read from the folder the runner starts in.
const configFile = ".openkata-eval.yaml"

// loadConfig resolves config in order: defaults → yaml → env → flags.
// Flag values are only applied if explicitly set (non-zero/non-empty).
// The judge model stays empty unless set: it defaults to the judge
// harness's model, which main knows.
func loadConfig(flags *flagValues) evals.Config {
	cfg := defaultConfig()

	if data, err := os.ReadFile(configFile); err == nil {
		var yc yamlConfig
		if err := yaml.Unmarshal(data, &yc); err != nil {
			cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("%s is not valid YAML and was ignored: %v", configFile, err))
		} else {
			setString(&cfg.Harness, yc.Harness)
			setString(&cfg.Judge, yc.Judge)
			setString(&cfg.Model, yc.Model)
			setString(&cfg.JudgeModel, yc.JudgeModel)
			setInt(&cfg.Threshold, yc.Threshold)
			setInt(&cfg.Timeout, yc.Timeout)
			setInt(&cfg.Concurrency, yc.Concurrency)
		}
		var keys map[string]any
		if yaml.Unmarshal(data, &keys) == nil {
			for _, k := range oldConfigKeys {
				if _, ok := keys[k]; ok {
					cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("%s: %q is no longer read and has no effect", configFile, k))
				}
			}
		}
	}

	setString(&cfg.Harness, os.Getenv("OPENKATA_EVAL_HARNESS"))
	setString(&cfg.Judge, os.Getenv("OPENKATA_EVAL_JUDGE"))
	setString(&cfg.Model, os.Getenv("OPENKATA_EVAL_MODEL"))
	setString(&cfg.JudgeModel, os.Getenv("OPENKATA_EVAL_JUDGE_MODEL"))
	setIntEnv(&cfg.Threshold, "OPENKATA_EVAL_THRESHOLD")
	setIntEnv(&cfg.Timeout, "OPENKATA_EVAL_TIMEOUT")
	for _, v := range oldEnvVars {
		if os.Getenv(v) != "" {
			cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("%s is no longer read and has no effect", v))
		}
	}

	setString(&cfg.Harness, flags.harness)
	setString(&cfg.Judge, flags.judge)
	setString(&cfg.Model, flags.model)
	setString(&cfg.JudgeModel, flags.judgeModel)
	setInt(&cfg.Threshold, flags.threshold)
	setInt(&cfg.Timeout, flags.timeout)
	setString(&cfg.Output, flags.output)
	setString(&cfg.ModelLabel, flags.modelLabel)
	return cfg
}

func setString(dst *string, v string) {
	if v != "" {
		*dst = v
	}
}

func setInt(dst *int, v int) {
	if v > 0 {
		*dst = v
	}
}

func setIntEnv(dst *int, name string) {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil {
		setInt(dst, n)
	}
}

// flagValues holds raw CLI flag values.
type flagValues struct {
	harness    string
	judge      string
	model      string
	judgeModel string
	threshold  int
	timeout    int
	output     string
	modelLabel string
}
