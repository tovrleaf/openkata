package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// newRepo makes a repository with v0.16.0, a released v0.17.0 and
// unreleased changes after it: one with a fragment, one without.
func newRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	git := func(date string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{
			"-c", "user.name=Test", "-c", "user.email=test@example.com",
			"-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false",
		}, args...)...)
		cmd.Dir = dir
		stamp := date + "T12:00:00+0000"
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_DATE="+stamp, "GIT_COMMITTER_DATE="+stamp)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	commit := func(date, subject string, files map[string]string) {
		t.Helper()
		writeFiles(t, dir, files)
		git(date, "add", "-A")
		git(date, "commit", "-q", "-m", subject)
	}

	git("2026-01-01", "init", "-q", "-b", "main")
	commit("2026-01-01", "chore: start", map[string]string{
		"CHANGELOG.md": "# Changelog\n\nPreamble.\n\n## Earlier releases\n\nOn GitHub.\n",
		"web/a.txt":    "a",
	})
	git("2026-01-01", "tag", "v0.16.0")
	commit("2026-01-02", "feat(web): add a page", map[string]string{
		".changes/page.md": "### Added\n- A page\n",
		"web/page.txt":     "p",
	})
	git("2026-01-03", "tag", "-a", "v0.17.0", "-m", "v0.17.0")
	commit("2026-01-04", "fix(web): mend the link", map[string]string{
		".changes/link.md": "### Fixed\n- A broken link\n",
		"web/page.txt":     "p2",
	})
	commit("2026-01-05", "refactor(web): tidy the page", map[string]string{"web/page.txt": "p3"})
	return dir
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for path, content := range files {
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// runCmd runs the command with args and returns its exit code and output.
func runCmd(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(stdin), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestCheck(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		".changes/good.md": "### Added\n- Good\n",
	})
	if code, out, errOut := runCmd(t, "", "-dir", dir, "check"); code != 0 || !strings.Contains(out, "1 fragments are valid") {
		t.Errorf("check on a valid fragment = %d, %q, %q, want 0 and a count", code, out, errOut)
	}

	writeFiles(t, dir, map[string]string{
		".changes/bad.md":   "### Improved\n- Bad\n",
		".changes/worse.md": "- No heading\n",
	})
	code, out, errOut := runCmd(t, "", "-dir", dir, "check")
	if code != 1 {
		t.Errorf("check with malformed fragments = %d, want 1", code)
	}
	for _, want := range []string{".changes/bad.md:1:", ".changes/worse.md:1:"} {
		if !strings.Contains(out, want) {
			t.Errorf("check output = %q, want it to name %s", out, want)
		}
	}
	if !strings.Contains(errOut, "2 of 3 fragments") {
		t.Errorf("check error = %q, want the count of malformed fragments", errOut)
	}
}

func TestCheckMessage(t *testing.T) {
	tests := []struct {
		name string
		msg  string
		want int
	}{
		{"valid", "feat(web): add a page\n\nWhy.\n", 0},
		{"comment lines first", "# Please enter the message\n\nfix: mend\n", 0},
		{"merge", "Merge branch 'main' into feature/x\n", 0},
		{"fixup", "fixup! feat: add a page\n", 0},
		{"no type", "Add a page\n", 1},
		{"unknown type", "feature: add a page\n", 1},
		{"empty", "\n# only comments\n", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _, errOut := runCmd(t, tt.msg, "check-message")
			if code != tt.want {
				t.Errorf("check-message with %q = %d (%s), want %d", tt.msg, code, errOut, tt.want)
			}
		})
	}

	t.Run("from a file", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "COMMIT_EDITMSG")
		if err := os.WriteFile(file, []byte("nope\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if code, _, errOut := runCmd(t, "", "check-message", file); code != 1 || !strings.Contains(errOut, "Conventional Commits") {
			t.Errorf("check-message %s = %d, %q, want 1 and the reason", file, code, errOut)
		}
	})
}

func TestUnreleased(t *testing.T) {
	dir := newRepo(t)
	code, out, errOut := runCmd(t, "", "-dir", dir, "unreleased")
	if code != 0 {
		t.Fatalf("unreleased = %d, %s", code, errOut)
	}
	want := "## [Unreleased]\n\n### Changed\n- Tidy the page\n\n### Fixed\n- A broken link\n" +
		"\nThese changes have no fragment in .changes/, so their title stands in:\n- Tidy the page\n"
	if out != want {
		t.Errorf("unreleased output =\n%s\nwant\n%s", out, want)
	}
}

func TestNotes(t *testing.T) {
	dir := newRepo(t)
	for _, version := range []string{"v0.17.0", "0.17.0"} {
		code, out, errOut := runCmd(t, "", "-dir", dir, "notes", version)
		if code != 0 || out != "### Added\n- A page\n" {
			t.Errorf("notes %s = %d, %q, %q, want 0 and the Added section", version, code, out, errOut)
		}
	}
	if code, _, _ := runCmd(t, "", "-dir", dir, "notes", "v0.18.0"); code != 1 {
		t.Errorf("notes v0.18.0 = %d, want 1 for a release that does not exist", code)
	}
}

func TestWrite(t *testing.T) {
	dir := newRepo(t)
	file := filepath.Join(t.TempDir(), "generated", "CHANGELOG.md")

	if code, _, errOut := runCmd(t, "", "-dir", dir, "write", "-unreleased", file); code != 0 {
		t.Fatalf("write -unreleased = %d, %s", code, errOut)
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"## [Unreleased]", "## [0.17.0] - 2026-01-03", "## Earlier releases"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("written changelog lacks %q:\n%s", want, got)
		}
	}

	if code, _, errOut := runCmd(t, "", "-dir", dir, "write", file); code != 0 {
		t.Fatalf("write = %d, %s", code, errOut)
	}
	got, _ = os.ReadFile(file)
	if strings.Contains(string(got), "Unreleased") {
		t.Errorf("write without -unreleased has an Unreleased section:\n%s", got)
	}
}

func TestCheckCommits(t *testing.T) {
	dir := newRepo(t)
	if code, out, errOut := runCmd(t, "", "-dir", dir, "check-commits", "v0.16.0..HEAD"); code != 0 {
		t.Errorf("check-commits on good subjects = %d, %q, %q, want 0", code, out, errOut)
	}

	writeFiles(t, dir, map[string]string{"web/z.txt": "z"})
	for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=T", "-c", "user.email=t@e", "commit", "-q", "-m", "Tidy up"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	code, out, _ := runCmd(t, "", "-dir", dir, "check-commits", "v0.16.0..HEAD")
	if code != 1 || !strings.Contains(out, `"Tidy up"`) {
		t.Errorf("check-commits with a bad subject = %d, %q, want 1 naming it", code, out)
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"nope"}, {"notes"}, {"check-commits"},
		{"unreleased", "-nope"}, {"write", "-nope", "f"}} {
		if code, _, _ := runCmd(t, "", args...); code != 2 {
			t.Errorf("run(%q) = %d, want 2", args, code)
		}
	}
}
