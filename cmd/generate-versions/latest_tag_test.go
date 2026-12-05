package main

import (
	"os"
	"os/exec"
	"testing"

	"github.com/tovrleaf/openkata/internal/gittest"
)

func TestMain(m *testing.M) {
	gittest.Isolate()
	os.Exit(m.Run())
}

func TestLatestTag(t *testing.T) {
	t.Chdir(t.TempDir())
	git := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("commit", "-q", "--allow-empty", "-m", "c")
	for _, tag := range []string{"skills/x/v1.9.0", "skills/x/v1.10.0", "skills/x/v1.2.0", "skills/xy/v9.0.0"} {
		git("tag", tag)
	}

	for prefix, want := range map[string]string{
		"skills/x":       "1.10.0",
		"skills/xy":      "9.0.0",
		"skills/missing": "0.0.0",
	} {
		if got := latestTag(prefix); got != want {
			t.Errorf("latestTag(%q) = %q, want %q", prefix, got, want)
		}
	}
}
