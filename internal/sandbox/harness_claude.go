package sandbox

import (
	"os"
	"path/filepath"
)

// The pinned versions. The snapshot name hashes them, so changing one
// rebuilds the snapshot on every machine on its next run.
const (
	claudeCodeImage   = "node:22.23.5"
	claudeCodeVersion = "2.1.337"
)

// claudeTokenEnv is the variable Claude Code reads a subscription token from.
const claudeTokenEnv = "CLAUDE_CODE_OAUTH_TOKEN"

// ClaudeCode runs Claude Code on a subscription token from `claude setup-token`.
type ClaudeCode struct {
	// token returns the token's value. Tests replace it.
	token func() (string, error)
}

func NewClaudeCode() *ClaudeCode {
	return &ClaudeCode{token: func() (string, error) {
		return ReadToken(claudeTokenEnv, defaultClaudeTokenFile())
	}}
}

// defaultClaudeTokenFile is ~/.config/openkata-eval/claude-token.
func defaultClaudeTokenFile() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "openkata-eval", "claude-token")
}

func (c *ClaudeCode) Name() string  { return "claude-code" }
func (c *ClaudeCode) Image() string { return claudeCodeImage }
func (c *ClaudeCode) User() string  { return "node" }
func (c *ClaudeCode) Home() string  { return "/home/node" }

func (c *ClaudeCode) Install() []string {
	return []string{
		"npm install -g @anthropic-ai/claude-code@" + claudeCodeVersion,
		"claude --version",
		// Skill scripts use python3.
		"command -v python3 || (apt-get update -qq && apt-get install -y -qq --no-install-recommends python3)",
	}
}

func (c *ClaudeCode) SkillDir(skill string) string {
	return c.Home() + "/.claude/skills/" + skill
}

// The model is passed as "$1", so it is never parsed as shell.
func (c *ClaudeCode) AgentCommand(model string) []string {
	return []string{"sh", "-c",
		`CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1 exec claude -p --model "$1" ` +
			`--dangerously-skip-permissions < ` + PromptFile,
		"sh", model}
}

func (c *ClaudeCode) CompleteCommand(model string) []string {
	return []string{"sh", "-c",
		`CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1 exec claude -p --model "$1" ` +
			`--tools "" --system-prompt "$(cat ` + SystemFile + `)" < ` + UserFile,
		"sh", model}
}

func (c *ClaudeCode) Domains() []string {
	return []string{"api.anthropic.com", "claude.ai", "platform.claude.com"}
}

func (c *ClaudeCode) Secrets() ([]Secret, error) {
	v, err := c.token()
	if err != nil {
		return nil, err
	}
	return []Secret{{Env: claudeTokenEnv, Hosts: []string{"api.anthropic.com"}, Value: v}}, nil
}

func (c *ClaudeCode) DefaultJudgeModel() string { return "claude-opus-5-5" }
