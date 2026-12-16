package measurements

import (
	"os"
	"path/filepath"
	"testing"
)

// skillFiles is a skill with one scenario, its results and the files an
// eval never sees.
var skillFiles = map[string]string{
	"SKILL.md":                               "---\nname: s\n---\nDo it.\n",
	"references/guide.md":                    "guide",
	"scripts/check.py":                       "#!/usr/bin/env python3\n",
	"assets/logo.svg":                        "<svg/>",
	"evals/scenario-1/task.md":               "task",
	"evals/scenario-1/scenario.json":         `{"description":"d"}`,
	"evals/scenario-1/criteria.json":         `{"criteria":[]}`,
	"evals/scenario-1/inputs/doc.md":         "input",
	"evals/scenario-1/inputs/sub/more.md":    "more",
	"evals/scenario-1/notes.md":              "scenario notes",
	"evals/results/m/2026-01-01T000000.json": `{"pass":true}`,
	"CHANGELOG.md":                           "# Changelog",
	"RATIONALE.md":                           "why",
	"references/ACKNOWLEDGMENTS.md":          "thanks",
	"._SKILL.md":                             "mac junk",
}

func writeSkill(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, data := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func hashOf(t *testing.T, dir string) string {
	t.Helper()
	h, err := EvalContentHash(dir)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestEvalContentHash(t *testing.T) {
	base := hashOf(t, writeSkill(t, skillFiles))
	if again := hashOf(t, writeSkill(t, skillFiles)); again != base {
		t.Fatalf("EvalContentHash() = %q then %q for the same files, want the same", base, again)
	}

	changes := map[string]bool{
		"SKILL.md":                               true,
		"references/guide.md":                    true,
		"scripts/check.py":                       true,
		"assets/logo.svg":                        true,
		"evals/scenario-1/task.md":               true,
		"evals/scenario-1/scenario.json":         true,
		"evals/scenario-1/criteria.json":         true,
		"evals/scenario-1/inputs/doc.md":         true,
		"evals/scenario-1/inputs/sub/more.md":    true,
		"evals/scenario-1/notes.md":              false,
		"evals/results/m/2026-01-01T000000.json": false,
		"CHANGELOG.md":                           false,
		"RATIONALE.md":                           false,
		"references/ACKNOWLEDGMENTS.md":          false,
		"._SKILL.md":                             false,
	}
	for rel, counts := range changes {
		t.Run(rel, func(t *testing.T) {
			files := map[string]string{}
			for k, v := range skillFiles {
				files[k] = v
			}
			files[rel] += " changed"
			if got := hashOf(t, writeSkill(t, files)) != base; got != counts {
				t.Errorf("changing %s changed the hash = %v, want %v", rel, got, counts)
			}
		})
	}

	t.Run("new file", func(t *testing.T) {
		files := map[string]string{"references/new.md": "new"}
		for k, v := range skillFiles {
			files[k] = v
		}
		if hashOf(t, writeSkill(t, files)) == base {
			t.Error("adding references/new.md kept the hash, want a new one")
		}
	})
	t.Run("renamed file", func(t *testing.T) {
		files := map[string]string{}
		for k, v := range skillFiles {
			files[k] = v
		}
		files["references/guide2.md"] = files["references/guide.md"]
		delete(files, "references/guide.md")
		if hashOf(t, writeSkill(t, files)) == base {
			t.Error("renaming a file kept the hash, want a new one")
		}
	})
}

func TestEvalCurrent(t *testing.T) {
	report := func(t *testing.T, dir, model, name, body string) {
		t.Helper()
		p := filepath.Join(dir, "evals", "results", model, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	withHash := func(h string) string { return `{"skill":"s","content_sha256":"` + h + `"}` }

	tests := []struct {
		name    string
		reports map[string]string // file name in results/claude-sonnet-5-5 -> body
		other   bool              // a current report for another model only
		edit    bool              // change SKILL.md after the reports
		want    bool
	}{
		{name: "no reports"},
		{name: "current", reports: map[string]string{"2026-12-01T000000.json": "HASH"}, want: true},
		{name: "older report current, newest stale", reports: map[string]string{
			"2026-12-01T000000.json": "HASH", "2026-12-02T000000.json": "stale"}},
		{name: "newest current", reports: map[string]string{
			"2026-12-01T000000.json": "stale", "2026-12-02T000000.json": "HASH"}, want: true},
		{name: "report without the field", reports: map[string]string{"2026-12-01T000000.json": ""}},
		{name: "skill changed after the report", reports: map[string]string{"2026-12-01T000000.json": "HASH"}, edit: true},
		{name: "another model's report", other: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeSkill(t, map[string]string{"SKILL.md": "s", "evals/scenario-1/task.md": "t"})
			h := hashOf(t, dir)
			for name, body := range tt.reports {
				switch body {
				case "HASH":
					body = withHash(h)
				case "":
					body = `{"skill":"s"}`
				default:
					body = withHash(body)
				}
				report(t, dir, "claude-sonnet-5-5", name, body)
			}
			if tt.other {
				report(t, dir, "claude-opus-5-5", "2026-12-01T000000.json", withHash(h))
			}
			if tt.edit {
				os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("changed"), 0o644)
			}
			got, _, err := EvalCurrent(dir, "claude-sonnet-5-5")
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("EvalCurrent() = %v, want %v", got, tt.want)
			}
		})
	}
}
