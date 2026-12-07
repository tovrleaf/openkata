package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config holds all resolved configuration for the eval runner.
type Config struct {
	// Harness runs the agent, and Judge runs the judge.
	Harness     string
	Judge       string
	Model       string
	JudgeModel  string
	ModelLabel  string
	Threshold   int
	Output      string
	Timeout     int // seconds per sandbox run
	Concurrency int
	// Warnings name old settings that are no longer read.
	Warnings []string
}

// Scenario holds a discovered scenario.
type Scenario struct {
	Dir         string
	Name        string
	Description string
	// Domains the scenario's VM may reach besides the harness's.
	Domains []string
	// Warnings name old scenario.json keys that are no longer read.
	Warnings []string
}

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
	oldScenarioKeys = []string{"sandbox", "network"}
)

// scenarioJSON mirrors the scenario.json file.
type scenarioJSON struct {
	Description string   `json:"description"`
	Domains     []string `json:"domains"`
}

// defaultConfig returns configuration defaults. The model has none.
func defaultConfig() Config {
	return Config{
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
func loadConfig(flags *flagValues) Config {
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

// discoverScenarios finds scenario directories under the skill's evals/ dir.
func discoverScenarios(skillPath string) ([]Scenario, error) {
	evalsDir := filepath.Join(skillPath, "evals")
	entries, err := os.ReadDir(evalsDir)
	if err != nil {
		return nil, fmt.Errorf("no evals directory found: %w", err)
	}

	var scenarios []Scenario
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "scenario-") {
			continue
		}
		dir := filepath.Join(evalsDir, e.Name())
		s := Scenario{Dir: dir, Name: e.Name()}
		if data, err := os.ReadFile(filepath.Join(dir, "scenario.json")); err == nil {
			var sj scenarioJSON
			if err := json.Unmarshal(data, &sj); err != nil {
				s.Warnings = append(s.Warnings, fmt.Sprintf("scenario.json is not valid JSON: %v", err))
			}
			s.Description = sj.Description
			s.Domains = sj.Domains
			var keys map[string]json.RawMessage
			if json.Unmarshal(data, &keys) == nil {
				for _, k := range oldScenarioKeys {
					if _, ok := keys[k]; ok {
						s.Warnings = append(s.Warnings, fmt.Sprintf("scenario.json: %q is no longer read and has no effect", k))
					}
				}
			}
		}
		scenarios = append(scenarios, s)
	}

	sort.Slice(scenarios, func(i, j int) bool {
		return scenarios[i].Name < scenarios[j].Name
	})
	return scenarios, nil
}

// parseMode determines if we're running a full skill or single scenario.
type parseMode int

const (
	modeSkill parseMode = iota
	modeScenario
)

// parsePath determines if the given path is a skill directory or a single scenario.
// skillName is the folder name of the skill at path, also for ".".
func skillName(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	return filepath.Base(path)
}

func parsePath(path string) (skillPath string, mode parseMode, scenarioName string) {
	path = filepath.Clean(path)
	base := filepath.Base(path)
	if strings.HasPrefix(base, "scenario-") {
		// Single scenario mode: path is like skills/X/evals/scenario-0
		skillPath = filepath.Dir(filepath.Dir(path))
		return skillPath, modeScenario, base
	}
	return path, modeSkill, ""
}
