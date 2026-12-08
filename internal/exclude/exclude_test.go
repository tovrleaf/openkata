package exclude

import "testing"

func TestFromInstall(t *testing.T) {
	for path, want := range map[string]bool{
		"SKILL.md":                             false,
		"references/fixes.md":                  false,
		"scripts/scan.mjs":                     false,
		"references/CHANGELOG.md":              false,
		"CHANGELOG.md":                         true,
		"RATIONALE.md":                         true,
		"tile.json":                            true,
		".tesslignore":                         true,
		"references/ACKNOWLEDGMENTS.md":        true,
		"evals/scenario-0/task.md":             true,
		"evals/quality/2026-12-08T104804.json": true,
		"evals/tokens/2026-12-08T111048.json":  true,
		"evals/results/claude-sonnet-5-5/2026-12-08T114434.json": true,
		".tessl-plugin/plugin.json":                              true,
	} {
		if got := FromInstall(path); got != want {
			t.Errorf("FromInstall(%q) = %v, want %v", path, got, want)
		}
	}
}
