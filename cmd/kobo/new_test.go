package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunNewWithoutHerdr(t *testing.T) {
	t.Setenv("HC_TERMINAL_ID", "")
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	settings := "factory:\n  roles:\n    planner: { harness: claude-code, model: claude-planner-1 }\n"
	if err := os.WriteFile(filepath.Join(dir, "openkata.yaml"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"add", "openkata.yaml"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "chore: start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	t.Chdir(dir)
	var out, errOut strings.Builder
	if code := runNew([]string{"--slug", "demo", "Add", "a", "demo"}, &out, &errOut); code != 0 {
		t.Fatalf("runNew() = %d, stderr %q", code, errOut.String())
	}
	for _, want := range []string{
		"Work item feature/demo in " + filepath.Join(dir, ".worktrees", "demo"),
		"Start planning with:\n  cd " + filepath.Join(dir, ".worktrees", "demo") + ` && claude --model claude-planner-1 "$(cat `,
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("stdout = %q, want %q", out.String(), want)
		}
	}
}

func TestShellQuote(t *testing.T) {
	for in, want := range map[string]string{"/a/b-c.md": "/a/b-c.md", "/a b": "'/a b'", "it's": `'it'\''s'`} {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}
