package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/gittest"
	"github.com/tovrleaf/openkata/internal/measurements"
)

func TestMain(m *testing.M) {
	gittest.Isolate()
	os.Exit(m.Run())
}

const skillMD = "---\nname: demo\ndescription: Does a demo.\nmetadata:\n  version: \"1.1.0\"\n---\n\n# Demo\n"

// repo makes a git repository with skills/demo, tagged v1.0.0 with an
// older SKILL.md, and changes into it.
func repo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	git(t, "init", "-q")
	write(t, "skills/demo/SKILL.md", strings.Replace(skillMD, "1.1.0", "1.0.0", 1))
	git(t, "add", ".")
	git(t, "commit", "-q", "-m", "init")
	git(t, "tag", "skills/demo/v1.0.0")
	write(t, "skills/demo/SKILL.md", skillMD)
	return dir
}

func git(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixClock(t *testing.T) {
	t.Helper()
	at := time.Date(2026, 12, 8, 10, 15, 0, 0, time.UTC)
	now = func() time.Time { at = at.Add(time.Second); return at }
	t.Cleanup(func() { now = time.Now })
}

func TestQuality(t *testing.T) {
	repo(t)
	fixClock(t)
	var out strings.Builder
	if err := run([]string{"quality", "skills/demo", "97"}, &out); err != nil {
		t.Fatal(err)
	}
	q, ok := measurements.QualityFor("skills/demo", "1.1.0")
	if !ok || q.Score != 97 || q.SkillSHA256 != measurements.Hash([]byte(skillMD)) {
		t.Errorf("QualityFor = %+v, %v", q, ok)
	}
	if !strings.Contains(out.String(), "demo 1.1.0: quality 97") {
		t.Errorf("output %q", out.String())
	}
}

func TestQualityAtTag(t *testing.T) {
	repo(t)
	fixClock(t)
	if err := run([]string{"quality", "-at", "v1.0.0", "skills/demo", "90"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	q, ok := measurements.QualityFor("skills/demo", "1.0.0")
	old := strings.Replace(skillMD, "1.1.0", "1.0.0", 1)
	if !ok || q.Score != 90 || q.SkillSHA256 != measurements.Hash([]byte(old)) {
		t.Errorf("QualityFor = %+v, %v", q, ok)
	}
}

func TestQualityRejects(t *testing.T) {
	repo(t)
	for _, args := range [][]string{
		{"quality", "skills/demo", ""},
		{"quality", "skills/demo", "101"},
		{"quality", "skills/demo", "-1"},
		{"quality", "skills/demo", "9x"},
		{"quality", "skills/demo"},
		{"quality", "rules/demo", "90"},
		{"quality", "skills/missing", "90"},
		{"quality", "-at", "skills/other/v1.0.0", "skills/demo", "90"},
	} {
		if err := run(args, &strings.Builder{}); err == nil {
			t.Errorf("run(%q) succeeded, want an error", args)
		}
	}
	if files := measurements.ReadDir("skills/demo", measurements.QualityDir); len(files) != 0 {
		t.Errorf("rejected calls wrote %d files", len(files))
	}
}
