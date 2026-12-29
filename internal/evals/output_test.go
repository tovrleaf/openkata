package evals

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/measurements"
)

func TestWriteJSONOutput(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "results.json")

	cfg := Config{
		Harness:    "claude-code",
		Model:      "claude-sonnet-5-5",
		Judge:      "claude-code",
		JudgeModel: "claude-opus-5-5",
		ModelLabel: "Sonnet 5.5",
	}
	result := EvalResult{
		Scenarios: []ScenarioResult{
			{
				Name:        "scenario-0",
				Description: "Test scenario",
				Criteria: []CriterionResult{
					{Name: "crit-a", Pass: true, Score: 10, MaxScore: 10},
					{Name: "crit-b", Pass: false, Score: 0, MaxScore: 5, Reason: "missing"},
				},
				Score:      10,
				MaxScore:   15,
				Percentage: 66.7,
				Pass:       false,
			},
		},
		OverallPercentage: 66.7,
		Threshold:         95,
		Pass:              false,
	}

	err := WriteJSONOutput(outPath, "commit-conventions", testSkill, cfg, result, false)
	if err != nil {
		t.Fatalf("WriteJSONOutput() error: %v", err)
	}

	// Find the written file (has timestamp appended)
	entries, _ := os.ReadDir(dir)
	if len(entries) == 0 {
		t.Fatal("no output file written")
	}

	data, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatalf("reading output: %v", err)
	}

	var out JSONOutput
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("parsing output JSON: %v", err)
	}

	if out.Skill != "commit-conventions" {
		t.Errorf("Skill = %q, want %q", out.Skill, "commit-conventions")
	}
	var raw struct {
		Config map[string]string `json:"config"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	wantConfig := map[string]string{
		"harness": "claude-code", "agent_model": "claude-sonnet-5-5",
		"judge_harness": "claude-code", "judge_model": "claude-opus-5-5", "model_label": "Sonnet 5.5",
	}
	if !maps.Equal(raw.Config, wantConfig) {
		t.Errorf("config = %v, want %v", raw.Config, wantConfig)
	}
	if len(out.Scenarios) != 1 {
		t.Fatalf("len(Scenarios) = %d, want 1", len(out.Scenarios))
	}
	if out.Scenarios[0].Score != 10 {
		t.Errorf("Scenarios[0].Score = %d, want 10", out.Scenarios[0].Score)
	}
	if out.Pass {
		t.Error("Pass = true, want false")
	}
	wantHash, err := measurements.EvalContentHash(testSkill)
	if err != nil {
		t.Fatal(err)
	}
	if out.ContentSHA256 != wantHash {
		t.Errorf("content_sha256 = %q, want %q", out.ContentSHA256, wantHash)
	}
	files, err := measurements.Shipped(testSkill, "")
	if err != nil {
		t.Fatal(err)
	}
	wantShipped := measurements.ShippedHash(files)
	if out.ShippedSHA256 == "" || out.ShippedSHA256 != wantShipped {
		t.Errorf("shipped_sha256 = %q, want %q", out.ShippedSHA256, wantShipped)
	}
}

func TestWriteJSONOutputDirectory(t *testing.T) {
	dir := t.TempDir()

	cfg := Config{Harness: "claude-code", Model: "test", JudgeModel: "test"}
	result := EvalResult{Threshold: 95}

	err := WriteJSONOutput(dir, "test-skill", testSkill, cfg, result, false)
	if err != nil {
		t.Fatalf("WriteJSONOutput() error: %v", err)
	}

	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("expected 1 file, got %d", len(entries))
	}
	if !strings.HasPrefix(entries[0].Name(), "results-") {
		t.Errorf("filename %q doesn't start with 'results-'", entries[0].Name())
	}
}

func TestResolveOutputPath(t *testing.T) {
	now := time.Date(2026, 6, 18, 11, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "file with extension",
			path: "/tmp/nonexistent/results.json",
			want: "/tmp/nonexistent/results-2026-06-18T110000.json",
		},
		{
			name: "file without extension",
			path: "/tmp/nonexistent/output",
			want: "/tmp/nonexistent/output-2026-06-18T110000.json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveOutputPath(tt.path, now)
			if got != tt.want {
				t.Errorf("resolveOutputPath(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}

	// Test directory case
	t.Run("directory", func(t *testing.T) {
		dir := t.TempDir()
		got := resolveOutputPath(dir, now)
		want := filepath.Join(dir, "results-2026-06-18T110000.json")
		if got != want {
			t.Errorf("resolveOutputPath(dir) = %q, want %q", got, want)
		}
	})
}

func TestParseSkillVersion(t *testing.T) {
	tests := []struct {
		name      string
		changelog string
		want      string
	}{
		{
			name:      "version found",
			changelog: "# Changelog\n\n## [Unreleased]\n\n## [1.2.3] - 2026-06-01\n\n### Added\n- stuff\n",
			want:      "1.2.3",
		},
		{
			name:      "no unreleased, direct version",
			changelog: "## [0.5.0] - 2026-01-01\n",
			want:      "0.5.0",
		},
		{
			name:      "no changelog file",
			changelog: "",
			want:      "",
		},
		{
			name:      "no version headings",
			changelog: "# Changelog\n\nNo versions yet.\n",
			want:      "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.changelog != "" {
				if err := os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte(tt.changelog), 0644); err != nil {
					t.Fatal(err)
				}
			}
			got := parseSkillVersion(dir)
			if got != tt.want {
				t.Errorf("parseSkillVersion(%q) = %q, want %q", tt.changelog, got, tt.want)
			}
		})
	}
}

// The model is one folder under results/, which is where the site reads
// reports from, whatever characters the model name has.
func TestAutoResolvePath(t *testing.T) {
	now := time.Date(2026, 6, 21, 19, 43, 0, 0, time.UTC)
	for model, folder := range map[string]string{
		"claude-sonnet-4.6": "claude-sonnet-4.6",
		"openai/gpt-4o":     "openai_gpt-4o",
		"..":                "_",
	} {
		got := AutoResolvePath("skills/commit-conventions", model, now)
		want := filepath.Join("skills", "commit-conventions", "evals", "results", folder, "2026-06-21T194300.json")
		if got != want {
			t.Errorf("AutoResolvePath(%q) = %q, want %q", model, got, want)
		}
	}
}

// A report with a scenario that did not finish has no content hash, so
// it never counts as current.
func TestWriteJSONOutputUnfinished(t *testing.T) {
	skill := t.TempDir()
	os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("---\nname: s\n---\n"), 0o644)
	out := filepath.Join(t.TempDir(), "r.json")
	result := EvalResult{Scenarios: []ScenarioResult{{Name: "scenario-0", Err: &LimitError{}}}}
	if err := WriteJSONOutput(out, "s", skill, Config{}, result, true); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(out)
	var got JSONOutput
	json.Unmarshal(data, &got)
	if got.ContentSHA256 != "" {
		t.Errorf("an unfinished report has the hash %q", got.ContentSHA256)
	}
	if got.ShippedSHA256 == "" {
		t.Error("an unfinished report has no shipped hash")
	}
	result.Scenarios[0].Err = nil
	if err := WriteJSONOutput(out, "s", skill, Config{}, result, true); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(out)
	json.Unmarshal(data, &got)
	if got.ContentSHA256 == "" {
		t.Error("a finished report has no hash")
	}
}
