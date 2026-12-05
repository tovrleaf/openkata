package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStripANSI(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "no ansi",
			in:   "hello world",
			want: "hello world",
		},
		{
			name: "color codes",
			in:   "\x1b[32mgreen\x1b[0m text",
			want: "green text",
		},
		{
			name: "bold and reset",
			in:   "\x1b[1mbold\x1b[0m normal",
			want: "bold normal",
		},
		{
			name: "multiple sequences",
			in:   "\x1b[31m\x1b[1merror\x1b[0m: something failed",
			want: "error: something failed",
		},
		{
			name: "cursor movement",
			in:   "\x1b[2Kmoved\x1b[0m",
			want: "moved",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripANSI(tt.in)
			if got != tt.want {
				t.Errorf("stripANSI(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCleanKiroOutput(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "strips header and ansi",
			in:   "> Using model claude-sonnet-4.6\n> Session started\n\x1b[32mHello\x1b[0m world",
			want: "Hello world",
		},
		{
			name: "preserves content lines",
			in:   "> Header\nline one\nline two\n",
			want: "line one\nline two",
		},
		{
			name: "empty input",
			in:   "",
			want: "",
		},
		{
			name: "only headers",
			in:   "> header1\n> header2\n",
			want: "",
		},
		{
			name: "mixed content",
			in:   "> info\nfirst\n> more info\nsecond",
			want: "first\nsecond",
		},
		{
			name: "strips markdown code fences",
			in:   "```json\n[{\"name\": \"a\"}]\n```",
			want: "[{\"name\": \"a\"}]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanKiroOutput(tt.in)
			if got != tt.want {
				t.Errorf("cleanKiroOutput(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestKiroSkillLinkFailure(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "kiro-cli"), []byte("#!/bin/sh\necho hi\n"), 0o755)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	// A skill path with a NUL byte cannot be linked.
	k := &KiroCompleter{Timeout: 5 * time.Second, AgentMode: true, SkillPath: "bad\x00path"}
	if _, err := k.Complete("s", "u"); err == nil {
		t.Error("Complete ran without the skill linked")
	}
}
