package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShippedCopiesWhatUsersInstall(t *testing.T) {
	repo(t)
	write(t, "skills/demo/scripts/run.sh", "echo hi\n")
	write(t, "skills/demo/evals/scenario-1/task.md", "task")
	write(t, "skills/demo/CHANGELOG.md", "# Changelog")
	dest := t.TempDir()

	if err := run([]string{"shipped", "skills/demo", dest}, io.Discard); err != nil {
		t.Fatalf("shipped error = %v", err)
	}
	for _, rel := range []string{"SKILL.md", "scripts/run.sh"} {
		if _, err := os.Stat(filepath.Join(dest, "demo", rel)); err != nil {
			t.Errorf("%s was not copied: %v", rel, err)
		}
	}
	for _, rel := range []string{"evals", "CHANGELOG.md"} {
		if _, err := os.Stat(filepath.Join(dest, "demo", rel)); err == nil {
			t.Errorf("%s was copied, but users never install it", rel)
		}
	}
	if err := run([]string{"shipped", "skills/demo", dest}, io.Discard); err == nil {
		t.Error("a second copy into the same folder gave no error")
	}
}

func TestShippedAtTag(t *testing.T) {
	repo(t)
	dest := t.TempDir()
	if err := run([]string{"shipped", "-at", "v1.0.0", "skills/demo", dest}, io.Discard); err != nil {
		t.Fatalf("shipped -at error = %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dest, "demo", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got == skillMD {
		t.Error("shipped -at v1.0.0 copied the working tree, not the tag")
	}
}

func TestShippedRejects(t *testing.T) {
	repo(t)
	tests := []struct {
		name string
		args []string
	}{
		{"not a skill folder", []string{"shipped", "rules/demo", t.TempDir()}},
		{"a tag of another skill", []string{"shipped", "-at", "skills/other/v1.0.0", "skills/demo", t.TempDir()}},
		{"no destination", []string{"shipped", "skills/demo"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := run(tt.args, io.Discard); err == nil {
				t.Errorf("run(%v) gave no error", tt.args)
			}
		})
	}
}

func TestChanged(t *testing.T) {
	repo(t)
	write(t, "skills/other/SKILL.md", "---\nname: other\n---\n")
	git(t, "add", ".")
	git(t, "commit", "-q", "-m", "base")
	git(t, "branch", "base")

	changed := func(t *testing.T) string {
		t.Helper()
		var out strings.Builder
		if err := run([]string{"changed", "base"}, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if got := changed(t); got != "" {
		t.Errorf("changed with no edit = %q, want none", got)
	}
	write(t, "skills/demo/evals/security/2026-01-01T000000.json", "{}")
	write(t, "skills/demo/CHANGELOG.md", "# Changelog")
	if got := changed(t); got != "" {
		t.Errorf("changed after a measurement and a changelog = %q, want none", got)
	}
	write(t, "skills/demo/evals/security/baseline.yaml", "version: 2\n")
	if got := changed(t); got != "demo\n" {
		t.Errorf("changed after a new baseline = %q, want demo", got)
	}
	write(t, "skills/new/SKILL.md", "---\nname: new\n---\n")
	write(t, "skills/other/scripts/run.sh", "echo\n")
	if got := changed(t); got != "demo\nnew\nother\n" {
		t.Errorf("changed = %q, want demo, new and other", got)
	}
}
