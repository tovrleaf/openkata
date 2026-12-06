package main

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestLookupHarness(t *testing.T) {
	h, err := lookupHarness("claude-code")
	if err != nil {
		t.Fatalf("lookupHarness(claude-code) error = %v", err)
	}
	if h.Name() != "claude-code" {
		t.Errorf("lookupHarness(claude-code).Name() = %q, want claude-code", h.Name())
	}

	_, err = lookupHarness("codex")
	if err == nil || !strings.Contains(err.Error(), "claude-code") {
		t.Errorf("lookupHarness(codex) error = %v, want it to list claude-code", err)
	}
}

// TestHarnessesPinVersions checks that each harness pins its image and
// what it installs. A floating tag would stay frozen in the cached
// snapshot, so reports from two machines could come from different
// versions.
func TestHarnessesPinVersions(t *testing.T) {
	fullVersion := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	for _, name := range harnessNames() {
		h, err := lookupHarness(name)
		if err != nil {
			t.Fatal(err)
		}
		_, tag, _ := strings.Cut(h.Image(), ":")
		if !fullVersion.MatchString(tag) {
			t.Errorf("%s: Image() = %q, want a full version tag such as node:22.23.5", name, h.Image())
		}
		if !fullVersion.MatchString(h.Version()) {
			t.Errorf("%s: Version() = %q, want a full version", name, h.Version())
		}
		if !strings.Contains(strings.Join(h.Install(), "\n"), "@"+h.Version()) {
			t.Errorf("%s: Install() = %v, want it to install version %s", name, h.Install(), h.Version())
		}
	}
}

func TestClaudeCodeHarness(t *testing.T) {
	h := newClaudeCode()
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
	h := newClaudeCode()
	const model = "claude-sonnet-5-5; rm -rf /"
	tests := []struct {
		name  string
		cmd   []string
		reads []string
	}{
		{"agent", h.AgentCommand(model), []string{jobPromptFile}},
		{"complete", h.CompleteCommand(model), []string{jobSystemFile, jobUserFile}},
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

func TestClaudeCodeSecrets(t *testing.T) {
	h := &claudeCode{token: func() (string, error) { return "tok", nil }}
	got, err := h.Secrets()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Env != "CLAUDE_CODE_OAUTH_TOKEN" || got[0].Value != "tok" ||
		!slices.Equal(got[0].Hosts, []string{"api.anthropic.com"}) {
		t.Errorf("Secrets() = %+v, want one CLAUDE_CODE_OAUTH_TOKEN for api.anthropic.com", got)
	}

	h.token = func() (string, error) { return "", errNoToken }
	if _, err := h.Secrets(); !errors.Is(err, errNoToken) {
		t.Errorf("Secrets() error = %v, want %v", err, errNoToken)
	}
}
