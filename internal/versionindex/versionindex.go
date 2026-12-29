// Package versionindex defines versions.json, the index of released
// artifacts. The generator writes it and the web and MCP servers read
// it, so they all use these types and agree on its shape.
package versionindex

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Index is the content of versions.json: one map of artifacts for each
// type, keyed by artifact name.
type Index struct {
	// EvalModel is the model of evals.model in openkata.yaml. It is left
	// out when empty.
	EvalModel string `json:"eval_model,omitempty"`

	Skills   map[string]Artifact `json:"skills"`
	Rules    map[string]Artifact `json:"rules"`
	Profiles map[string]Artifact `json:"profiles"`
}

// Artifact is one entry of the index. Version is the newest released
// version. The remaining fields are only written when there is something
// to say, and only skills have them.
type Artifact struct {
	Version     string             `json:"version"`
	Description string             `json:"description"`
	Tags        string             `json:"tags,omitempty"`
	Models      map[string]Model   `json:"models,omitempty"`
	Versions    map[string]Version `json:"versions,omitempty"`
	TesslScore  int                `json:"tessl_score,omitempty"`
	Published   bool               `json:"published,omitempty"`
	Tokens      *Tokens            `json:"tokens,omitempty"`
	Security    *Security          `json:"security,omitempty"`
}

// Version holds what the index says about one older version of a skill:
// the models of its eval reports.
type Version struct {
	Models map[string]Model `json:"models"`
}

// Security is the SkillSpector scan of a skill version. Band is LOW,
// MEDIUM, HIGH or CRITICAL, and Score the risk from 0 to 100, where 0 is
// best. Both come from the static scan with the skill's baseline.
// LLMOnly holds the findings only the LLM stage reported, which do not
// count toward the score. Accepted holds the findings the baseline
// accepts, each with its reason.
type Security struct {
	Band           string            `json:"band"`
	Score          int               `json:"score"`
	Scanner        string            `json:"scanner"`
	ScannerVersion string            `json:"scanner_version"`
	Findings       []SecurityFinding `json:"findings,omitempty"`
	LLMOnly        []SecurityFinding `json:"llm_only_findings,omitempty"`
	Accepted       []SecurityFinding `json:"accepted_findings,omitempty"`
}

// SecurityFinding is one finding of a security scan. LLMVerdict is
// "confirmed" or "disagreed" when the LLM stage reviewed it, and Reason is
// why an accepted finding is safe.
type SecurityFinding struct {
	Rule        string `json:"rule"`
	Severity    string `json:"severity"`
	Pattern     string `json:"pattern"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Explanation string `json:"explanation,omitempty"`
	LLMVerdict  string `json:"llm_verdict,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

// Tokens is the token count of a skill version. Startup counts the name and
// description, which the agent sees before the skill is used. Activation
// counts the whole SKILL.md. Model is the model that counted them.
type Tokens struct {
	Startup    int    `json:"startup"`
	Activation int    `json:"activation"`
	Model      string `json:"model"`
}

// Model is the effectiveness of a skill for one model, from its evals.
type Model struct {
	Label         string     `json:"label"`
	Effectiveness int        `json:"effectiveness"`
	Scenarios     []Scenario `json:"scenarios"`
}

// Scenario is the result of one eval scenario for a model.
type Scenario struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Pass        bool   `json:"pass"`
	Score       int    `json:"score"`
}

// New returns an empty index whose maps are ready to use.
func New() *Index {
	return &Index{
		Skills:   map[string]Artifact{},
		Rules:    map[string]Artifact{},
		Profiles: map[string]Artifact{},
	}
}

// Parse decodes versions.json. A section that is missing from the file is
// an empty map, never nil.
func Parse(data []byte) (*Index, error) {
	idx := New()
	if err := json.Unmarshal(data, idx); err != nil {
		return nil, fmt.Errorf("parse versions.json: %w", err)
	}
	if idx.Skills == nil {
		idx.Skills = map[string]Artifact{}
	}
	if idx.Rules == nil {
		idx.Rules = map[string]Artifact{}
	}
	if idx.Profiles == nil {
		idx.Profiles = map[string]Artifact{}
	}
	return idx, nil
}

// Of returns the artifacts of a type, "skills", "rules" or "profiles". Any
// other type has none.
func (i *Index) Of(artifactType string) map[string]Artifact {
	switch artifactType {
	case "skills":
		return i.Skills
	case "rules":
		return i.Rules
	case "profiles":
		return i.Profiles
	}
	return nil
}

// Marshal encodes the index as versions.json is written: indented with two
// spaces and ending in a newline.
func (i *Index) Marshal() ([]byte, error) {
	data, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// Compare compares two versions such as 1.10.0 by number, part by part,
// so 1.10.0 is newer than 1.9.0. It returns -1, 0 or 1, for use with
// slices.SortFunc. A missing or non-numeric part counts as 0.
func Compare(a, b string) int {
	aParts, bParts := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(aParts) || i < len(bParts); i++ {
		var ai, bi int
		if i < len(aParts) {
			ai, _ = strconv.Atoi(aParts[i])
		}
		if i < len(bParts) {
			bi, _ = strconv.Atoi(bParts[i])
		}
		if c := cmp.Compare(ai, bi); c != 0 {
			return c
		}
	}
	return 0
}
