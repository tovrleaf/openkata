package evals

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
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
	Timeout     time.Duration // per sandbox run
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

// oldScenarioKeys are scenario.json keys that are no longer read.
var oldScenarioKeys = []string{"sandbox", "network"}

// scenarioJSON mirrors the scenario.json file.
type scenarioJSON struct {
	Description string   `json:"description"`
	Domains     []string `json:"domains"`
}

// DiscoverScenarios finds scenario directories under the skill's evals/ dir.
func DiscoverScenarios(skillPath string) ([]Scenario, error) {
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

// Mode determines if we're running a full skill or single scenario.
type Mode int

const (
	ModeSkill Mode = iota
	ModeScenario
)

// ParsePath determines if the given path is a skill directory or a single scenario.
// SkillName is the folder name of the skill at path, also for ".".
func SkillName(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	return filepath.Base(path)
}

func ParsePath(path string) (skillPath string, mode Mode, scenarioName string) {
	path = filepath.Clean(path)
	base := filepath.Base(path)
	if strings.HasPrefix(base, "scenario-") {
		// Single scenario mode: path is like skills/X/evals/scenario-0
		skillPath = filepath.Dir(filepath.Dir(path))
		return skillPath, ModeScenario, base
	}
	return path, ModeSkill, ""
}
