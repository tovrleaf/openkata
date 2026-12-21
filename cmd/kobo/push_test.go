package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/ghapp"
	"github.com/tovrleaf/openkata/internal/settings"
)

// repo makes a repository on branch, with an origin on github.com.
// HOME is empty, so no test reads the real key.
func repo(t *testing.T, branch string) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", branch},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init"},
		{"remote", "add", "origin", "git@github.com:acme/demo.git"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

func TestAppForNotSetUp(t *testing.T) {
	dir := repo(t, "feat/demo")
	var s settings.Settings
	s.Factory.GitHubApp.AppID = 7
	if _, err := appFor(dir, s); !errors.Is(err, ghapp.ErrNotSetUp) {
		t.Errorf("appFor() = %v, want ErrNotSetUp for a missing key", err)
	}
	s.Factory.GitHubApp.AppID = 0
	if _, err := appFor(dir, s); !errors.Is(err, ghapp.ErrNotSetUp) {
		t.Errorf("appFor() = %v, want ErrNotSetUp for no app ID", err)
	}
}

func TestPushRefusesMainAndDetached(t *testing.T) {
	app := &ghapp.App{}
	dir := repo(t, "main")
	var out bytes.Buffer
	if err := pushBranch(app, dir, &out); err == nil || !strings.Contains(err.Error(), "main") {
		t.Errorf("pushBranch on main = %v, want a refusal", err)
	}
	cmd := exec.Command("git", "checkout", "-q", "--detach")
	cmd.Dir = dir
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	if err := pushBranch(app, dir, &out); err == nil || !strings.Contains(err.Error(), "detached") {
		t.Errorf("pushBranch detached = %v, want a refusal", err)
	}
}

func TestPushAndNumberStopWithoutApp(t *testing.T) {
	dir := repo(t, "feat/demo")
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	for name, run := range map[string]func([]string, *bytes.Buffer, *bytes.Buffer) int{
		"push":   func(a []string, o, e *bytes.Buffer) int { return runPush(a, o, e) },
		"number": func(a []string, o, e *bytes.Buffer) int { return runNumber(a, o, e) },
	} {
		var out, errb bytes.Buffer
		if code := run(nil, &out, &errb); code != 1 || !strings.Contains(errb.String(), "not set up") {
			t.Errorf("kobo %s = %d, %q, want 1 and the setup message", name, code, errb.String())
		}
	}
	cmd := exec.Command("git", "branch", "--show-current")
	cmd.Dir = dir
	if b, _ := cmd.Output(); strings.TrimSpace(string(b)) != "feat/demo" {
		t.Errorf("branch = %q, want feat/demo: kobo number renamed it", b)
	}
}

func TestUsageListsPush(t *testing.T) {
	var b bytes.Buffer
	usage(&b)
	if !strings.Contains(b.String(), "\n  push\n") {
		t.Errorf("usage lacks push:\n%s", b.String())
	}
	if _, ok := commands["push"]; !ok {
		t.Error("commands lacks push")
	}
}
