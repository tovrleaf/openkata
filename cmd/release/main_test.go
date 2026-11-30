package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{
			"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false",
		}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	commit := func(subject, path string) {
		t.Helper()
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(subject), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", "-A")
		git("commit", "-q", "-m", subject)
	}
	output := func() string {
		t.Helper()
		var out bytes.Buffer
		if err := run(dir, "HEAD", &out); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		return out.String()
	}

	git("init", "-q", "-b", "main")
	commit("chore: start", "web/a.txt")
	git("tag", "v0.16.0")

	if got, want := output(), "version=v0.16.0\nnew=false\n"; got != want {
		t.Errorf("run() on a tagged commit = %q, want %q", got, want)
	}

	commit("docs(specs): plan", "specs/x.md")
	if got, want := output(), "version=\nnew=false\n"; got != want {
		t.Errorf("run() after a specs-only commit = %q, want %q", got, want)
	}

	commit("feat(web): add a page", "web/page.txt")
	if got, want := output(), "version=v0.17.0\nnew=true\n"; got != want {
		t.Errorf("run() after a feat = %q, want %q", got, want)
	}
}
