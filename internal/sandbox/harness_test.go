package sandbox

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLookupHarness(t *testing.T) {
	h, err := Lookup("claude-code")
	if err != nil {
		t.Fatalf("Lookup(claude-code) error = %v", err)
	}
	if h.Name() != "claude-code" {
		t.Errorf("Lookup(claude-code).Name() = %q, want claude-code", h.Name())
	}

	_, err = Lookup("codex")
	if err == nil || !strings.Contains(err.Error(), "claude-code") {
		t.Errorf("Lookup(codex) error = %v, want it to list claude-code", err)
	}
}

// TestHarnessesPinVersions checks that each harness pins its image and
// what it installs. A floating tag would stay frozen in the cached
// snapshot, so reports from two machines could come from different
// versions.
func TestHarnessesPinVersions(t *testing.T) {
	fullVersion := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	for _, name := range Names() {
		h, err := Lookup(name)
		if err != nil {
			t.Fatal(err)
		}
		_, tag, _ := strings.Cut(h.Image(), ":")
		if !fullVersion.MatchString(tag) {
			t.Errorf("%s: Image() = %q, want a full version tag such as node:22.23.5", name, h.Image())
		}
		installsPinned := regexp.MustCompile(`@\d+\.\d+\.\d+\b`)
		if !installsPinned.MatchString(strings.Join(h.Install(), "\n")) {
			t.Errorf("%s: Install() = %v, want it to install a pinned version", name, h.Install())
		}
	}
}

func TestClaudeCodeHarness(t *testing.T) {
	h := NewClaudeCode()
	if got := h.SkillDir("clear-writing"); got != "/home/node/.claude/skills/clear-writing" {
		t.Errorf("SkillDir(clear-writing) = %q", got)
	}
	if !strings.HasPrefix(h.SkillDir("x"), h.Home()+"/") {
		t.Errorf("SkillDir(x) = %q, want it under Home() %q", h.SkillDir("x"), h.Home())
	}
	if h.User() == "root" {
		t.Errorf("User() = root, want a user other than root")
	}
	want := []string{"api.anthropic.com", "claude.ai", "platform.claude.com"}
	if got := h.Domains(); !slices.Equal(got, want) {
		t.Errorf("Domains() = %v, want %v", got, want)
	}
	if got := h.DefaultJudgeModel(); got != "claude-opus-5-5" {
		t.Errorf("DefaultJudgeModel() = %q, want claude-opus-5-5", got)
	}
}

func TestClaudeCodeCommands(t *testing.T) {
	h := NewClaudeCode()
	const model = "claude-sonnet-5-5; rm -rf /"
	tests := []struct {
		name  string
		cmd   []string
		reads []string
	}{
		{"agent", h.AgentCommand(model), []string{PromptFile}},
		{"complete", h.CompleteCommand(model), []string{SystemFile, UserFile}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The model is the last argument on its own, never inside the script.
			if got := tt.cmd[len(tt.cmd)-1]; got != model {
				t.Errorf("last argument = %q, want the model %q", got, model)
			}
			script := tt.cmd[2]
			if strings.Contains(script, model) {
				t.Errorf("script %q holds the model, want it passed as $1", script)
			}
			for _, f := range tt.reads {
				if !strings.Contains(script, f) {
					t.Errorf("script %q does not read %s", script, f)
				}
			}
		})
	}
	if !strings.Contains(h.CompleteCommand("m")[2], `--tools ""`) {
		t.Errorf("CompleteCommand allows tools, want --tools \"\"")
	}
}

func TestClaudeCodeAgentPrintsJSON(t *testing.T) {
	h := NewClaudeCode()
	if !strings.Contains(h.AgentCommand("m")[2], "--output-format json") {
		t.Errorf("AgentCommand = %q, want --output-format json", h.AgentCommand("m")[2])
	}
	if strings.Contains(h.CompleteCommand("m")[2], "--output-format") {
		t.Errorf("CompleteCommand = %q, want plain text for the judge", h.CompleteCommand("m")[2])
	}
}

func readTestdata(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestClaudeCodeParseResult(t *testing.T) {
	h := NewClaudeCode()
	got, err := h.ParseResult(readTestdata(t, "claude-p-result.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := AgentResult{Text: "ok", Turns: 1, Tokens: Tokens{Input: 2, Output: 4, CacheWrite: 6009, CacheRead: 9773}}
	if got != want {
		t.Errorf("ParseResult() = %+v, want %+v", got, want)
	}
	if _, limited := h.UsageLimit(got, time.Now()); limited {
		t.Error("UsageLimit(normal result) = limited, want not")
	}

	// Output before the result, such as a warning, is skipped.
	if got, err := h.ParseResult("warning: something\n" + `{"type":"result","result":"hi"}`); err != nil || got.Text != "hi" {
		t.Errorf("ParseResult(with a line before) = %+v, %v, want text hi", got, err)
	}
	for _, bad := range []string{"", "plain text", `{"type":"system"}`} {
		if _, err := h.ParseResult(bad); err == nil {
			t.Errorf("ParseResult(%q) error = nil, want an error", bad)
		}
	}
}

func TestClaudeCodeUsageLimit(t *testing.T) {
	h := NewClaudeCode()
	helsinki, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		t.Skip("no time zone data:", err)
	}
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, helsinki)
	r, err := h.ParseResult(readTestdata(t, "claude-p-limit.json"))
	if err != nil {
		t.Fatal(err)
	}
	resets, limited := h.UsageLimit(r, now)
	if !limited {
		t.Fatalf("UsageLimit(limit result) = not limited, want limited")
	}
	if want := time.Date(2026, 12, 16, 15, 0, 0, 0, helsinki); !resets.Equal(want) {
		t.Errorf("UsageLimit() resets = %v, want %v", resets, want)
	}

	tests := []struct {
		name    string
		r       AgentResult
		limited bool
		resets  time.Time
	}{
		{"429 without a time", AgentResult{IsError: true, Status: 429, Text: "Request rejected (429)"}, false, time.Time{}},
		{"message without a status", AgentResult{IsError: true, Text: "Usage limit reached"}, true, time.Time{}},
		{"credit balance", AgentResult{IsError: true, Text: "Credit balance is too low"}, true, time.Time{}},
		{"time already passed today", AgentResult{IsError: true, Status: 429, Text: "resets at 9am"}, true, time.Date(2026, 12, 17, 9, 0, 0, 0, helsinki)},
		{"24-hour time", AgentResult{IsError: true, Status: 429, Text: "resets at 15:30"}, true, time.Date(2026, 12, 16, 15, 30, 0, 0, helsinki)},
		{"midnight", AgentResult{IsError: true, Status: 429, Text: "resets at 12am"}, true, time.Date(2026, 12, 17, 0, 0, 0, 0, helsinki)},
		{"other error", AgentResult{IsError: true, Status: 500, Text: "overloaded"}, false, time.Time{}},
		{"not an error", AgentResult{Text: "I hit the usage limit reached text in a file"}, false, time.Time{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resets, limited := h.UsageLimit(tt.r, now)
			if limited != tt.limited || !resets.Equal(tt.resets) {
				t.Errorf("UsageLimit() = %v, %v, want %v, %v", resets, limited, tt.resets, tt.limited)
			}
		})
	}
}

func TestClaudeCodeSecrets(t *testing.T) {
	h := &ClaudeCode{token: func() (string, error) { return "tok", nil }}
	got, err := h.Secrets()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Env != "CLAUDE_CODE_OAUTH_TOKEN" || got[0].Value != "tok" ||
		!slices.Equal(got[0].Hosts, []string{"api.anthropic.com"}) {
		t.Errorf("Secrets() = %+v, want one CLAUDE_CODE_OAUTH_TOKEN for api.anthropic.com", got)
	}

	h.token = func() (string, error) { return "", ErrNoToken }
	if _, err := h.Secrets(); !errors.Is(err, ErrNoToken) {
		t.Errorf("Secrets() error = %v, want %v", err, ErrNoToken)
	}
}

func TestClaudeToken(t *testing.T) {
	t.Setenv(claudeTokenEnv, "")
	put := func(t *testing.T, home, dir, value string) {
		t.Helper()
		p := filepath.Join(home, ".config", dir, "claude-token")
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("new file", func(t *testing.T) {
		home := t.TempDir()
		put(t, home, "openkata", "new-tok\n")
		put(t, home, "openkata-eval", "old-tok")
		var out strings.Builder
		if got, err := claudeToken(home, &out); err != nil || got != "new-tok" || out.Len() != 0 {
			t.Errorf("claudeToken() = %q, %v, printed %q; want new-tok, no hint", got, err, out.String())
		}
	})
	t.Run("only the old file", func(t *testing.T) {
		home := t.TempDir()
		put(t, home, "openkata-eval", "old-tok")
		var out strings.Builder
		got, err := claudeToken(home, &out)
		if err != nil || got != "old-tok" {
			t.Fatalf("claudeToken() = %q, %v, want old-tok", got, err)
		}
		if !strings.Contains(out.String(), "mv "+filepath.Join(home, ".config", "openkata-eval", "claude-token")) ||
			!strings.Contains(out.String(), filepath.Join(home, ".config", "openkata", "claude-token")) {
			t.Errorf("claudeToken() printed %q, want how to move the file", out.String())
		}
	})
	t.Run("variable first", func(t *testing.T) {
		home := t.TempDir()
		put(t, home, "openkata-eval", "old-tok")
		t.Setenv(claudeTokenEnv, "env-tok")
		if got, err := claudeToken(home, io.Discard); err != nil || got != "env-tok" {
			t.Errorf("claudeToken() = %q, %v, want env-tok", got, err)
		}
	})
	t.Run("none", func(t *testing.T) {
		_, err := claudeToken(t.TempDir(), io.Discard)
		if !errors.Is(err, ErrNoToken) || !strings.Contains(err.Error(), filepath.Join(".config", "openkata", "claude-token")) {
			t.Errorf("claudeToken() error = %v, want ErrNoToken naming the new file", err)
		}
	})
}
