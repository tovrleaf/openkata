package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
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
		home, _ := os.UserHomeDir()
		return claudeToken(home, os.Stderr)
	}}
}

// claudeToken reads the token from CLAUDE_CODE_OAUTH_TOKEN, or else from
// ~/.config/openkata/claude-token. While only the eval runner's old file,
// ~/.config/openkata-eval/claude-token, exists, it reads that one and
// tells w how to move it.
func claudeToken(home string, w io.Writer) (string, error) {
	file := filepath.Join(home, ".config", "openkata", "claude-token")
	v, err := ReadToken(claudeTokenEnv, file)
	if !errors.Is(err, ErrNoToken) {
		return v, err
	}
	old := filepath.Join(home, ".config", "openkata-eval", "claude-token")
	if _, statErr := os.Stat(old); statErr != nil {
		return v, err
	}
	if _, statErr := os.Stat(file); statErr == nil {
		return v, err // the new file exists but is empty
	}
	v, oldErr := ReadToken(claudeTokenEnv, old)
	if oldErr == nil {
		fmt.Fprintf(w, "Read the token from %s, which is no longer the place for it. Move it:\n  mkdir -p %s && mv %s %s\n",
			old, filepath.Dir(file), old, file)
	}
	return v, oldErr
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
			`--output-format json --dangerously-skip-permissions < ` + PromptFile,
		"sh", model}
}

// claudeResult is the part of claude -p's JSON result that ParseResult reads.
type claudeResult struct {
	Type           string `json:"type"`
	Result         string `json:"result"`
	IsError        bool   `json:"is_error"`
	APIErrorStatus *int   `json:"api_error_status"`
	NumTurns       int    `json:"num_turns"`
	Usage          struct {
		Input      int `json:"input_tokens"`
		Output     int `json:"output_tokens"`
		CacheWrite int `json:"cache_creation_input_tokens"`
		CacheRead  int `json:"cache_read_input_tokens"`
	} `json:"usage"`
}

// ParseResult reads the JSON object that claude -p --output-format json
// prints last.
func (c *ClaudeCode) ParseResult(stdout string) (AgentResult, error) {
	out := strings.TrimSpace(stdout)
	if i := strings.LastIndex(out, "\n{"); i >= 0 {
		out = out[i+1:]
	}
	var r claudeResult
	if err := json.Unmarshal([]byte(out), &r); err != nil || r.Type != "result" {
		return AgentResult{}, fmt.Errorf("claude printed no JSON result: %s", tailOf(stdout, 200))
	}
	res := AgentResult{
		Text:    r.Result,
		IsError: r.IsError,
		Turns:   r.NumTurns,
		Tokens:  Tokens{Input: r.Usage.Input, Output: r.Usage.Output, CacheWrite: r.Usage.CacheWrite, CacheRead: r.Usage.CacheRead},
	}
	if r.APIErrorStatus != nil {
		res.Status = *r.APIErrorStatus
	}
	return res, nil
}

// claudeLimit is the CLI's own pattern for a usage limit message, found in
// Claude Code 2.1.337. See specs/0038-kobo/notes/claude-p.md.
var claudeLimit = regexp.MustCompile(`(?i)usage limit reached|credit balance is too low|requires usage credits`)

// claudeReset finds a reset time such as "resets at 3pm", "resets at
// 15:30" or "resets at 3:30pm (Europe/Helsinki)".
var claudeReset = regexp.MustCompile(`(?i)resets at (\d{1,2})(?::(\d{2}))?\s*(am|pm)?(?:\s*\(([^)]+)\))?`)

// UsageLimit reports the usage limit when the CLI says so, or when a 429
// names the time it resets. A 429 without one is a rate limit for a
// short while, which the caller retries.
func (c *ClaudeCode) UsageLimit(r AgentResult, now time.Time) (time.Time, bool) {
	if !r.IsError {
		return time.Time{}, false
	}
	resets := resetTime(r.Text, now)
	if claudeLimit.MatchString(r.Text) || (r.Status == 429 && !resets.IsZero()) {
		return resets, true
	}
	return time.Time{}, false
}

// resetTime returns the next time after now that text's "resets at" names,
// in the zone it names or else now's. It is zero when there is none.
func resetTime(text string, now time.Time) time.Time {
	m := claudeReset.FindStringSubmatch(text)
	if m == nil {
		return time.Time{}
	}
	hour, _ := strconv.Atoi(m[1])
	minute, _ := strconv.Atoi(m[2])
	switch strings.ToLower(m[3]) {
	case "pm":
		if hour < 12 {
			hour += 12
		}
	case "am":
		if hour == 12 {
			hour = 0
		}
	}
	if hour > 23 || minute > 59 {
		return time.Time{}
	}
	loc := now.Location()
	if m[4] != "" {
		if l, err := time.LoadLocation(m[4]); err == nil {
			loc = l
		}
	}
	local := now.In(loc)
	t := time.Date(local.Year(), local.Month(), local.Day(), hour, minute, 0, 0, loc)
	if !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

// tailOf returns the last n bytes of s.
func tailOf(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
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
