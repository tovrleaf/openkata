package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeKiro puts a kiro-cli on PATH that prints its arguments, one per
// line, and whether the skill link exists in its working directory.
func fakeKiro(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\nfor a in \"$@\"; do echo \"$a\"; done\n[ -e skill/SKILL.md ] && echo skill-linked\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "kiro-cli"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestKiroCompleterArgs(t *testing.T) {
	fakeKiro(t)
	skill := t.TempDir()
	os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("# S"), 0644)

	tests := []struct {
		name string
		k    *KiroCompleter
		want string
	}{
		{"plain", &KiroCompleter{Timeout: 5 * time.Second},
			"chat --no-interactive SYS\n\nUSER"},
		{"plain with model", &KiroCompleter{Model: "m1", Timeout: 5 * time.Second},
			"chat --no-interactive --model m1 SYS\n\nUSER"},
		{"agent", &KiroCompleter{AgentMode: true, SkillPath: skill, Timeout: 5 * time.Second},
			"chat --agent eval-agent --no-interactive SYS\n\nUSER skill-linked"},
		{"agent with model", &KiroCompleter{Model: "m1", AgentMode: true, SkillPath: skill, Timeout: 5 * time.Second},
			"chat --agent eval-agent --no-interactive --model m1 SYS\n\nUSER skill-linked"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := tt.k.Complete("SYS", "USER")
			if err != nil {
				t.Fatal(err)
			}
			// One argument per line; the prompt itself holds a blank line.
			got := strings.ReplaceAll(out, "\n", " ")
			want := strings.ReplaceAll(tt.want, "\n", " ")
			if got != want {
				t.Errorf("args = %q, want %q", got, want)
			}
		})
	}
}
