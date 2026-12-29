package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/tovrleaf/openkata/internal/versionindex"
)

// releasedSkill writes a skill with a security file for version and two
// reports. The older report tested the released text, and the newer one
// has another shipped_sha256.
func releasedSkill(t *testing.T, root, version string) {
	t.Helper()
	rep := func(hash string, pct int) string {
		return `{"skill_version":"` + version + `","shipped_sha256":"` + hash +
			`","config":{"model_label":"M"},"overall_percentage":` + string(rune('0'+pct/10)) + `0}`
	}
	writeReports(t, root, map[string]string{
		"skills/alpha/SKILL.md":                                skillMD("alpha", "Alpha skill.", "a"),
		"skills/alpha/evals/security/2026-06-01T100000.json":   `{"skill_version":"` + version + `","shipped_sha256":"released","band":"LOW"}`,
		"skills/alpha/evals/results/m1/2026-06-01T100000.json": rep("released", 70),
		"skills/alpha/evals/results/m1/2026-06-09T100000.json": rep("edited", 90),
	})
}

func TestLocalIndexCountsOnlyReleasedReports(t *testing.T) {
	root := t.TempDir()
	releasedSkill(t, root, "1.0.0")
	t.Chdir(root)
	for _, args := range [][]string{{"init", "-q"}, {"commit", "-q", "--allow-empty", "-m", "c"}, {"tag", "skills/alpha/v1.0.0"}} {
		cmd := exec.Command("git", args...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	out := filepath.Join(root, "out", "versions.json")
	old := *output
	*output = out
	defer func() { *output = old }()
	runLocal()

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var idx versionindex.Index
	if err := json.Unmarshal(data, &idx); err != nil {
		t.Fatal(err)
	}
	if got := idx.Skills["alpha"].Models["m1"].Effectiveness; got != 70 {
		t.Errorf("local Models[m1].Effectiveness = %d, want 70 from the report that tested the release", got)
	}
}

func TestBucketIndexCountsOnlyReleasedReports(t *testing.T) {
	root := t.TempDir()
	// The test bucket's newest alpha is 1.10.0.
	releasedSkill(t, root, "1.10.0")
	idx, err := buildIndexFromBucket(context.Background(), testBucket(), "bucket", root)
	if err != nil {
		t.Fatalf("buildIndexFromBucket() error = %v", err)
	}
	if got := idx.Skills["alpha"].Models["m1"].Effectiveness; got != 70 {
		t.Errorf("bucket Models[m1].Effectiveness = %d, want 70 from the report that tested the release", got)
	}
}
