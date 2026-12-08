package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tovrleaf/openkata/internal/measurements"
)

// tokenModel is the model the counts are made with: the one the
// effectiveness evals use.
const tokenModel = "claude-sonnet-5-5"

// overheadPrompt is the prompt of the call whose input tokens are taken
// away from every count. It is one character, as the method in the spec
// describes.
const overheadPrompt = "x"

// recordTokens counts and records the given skills, or, with none given,
// every skill whose SKILL.md has no token file with a matching hash.
func recordTokens(skillDirs []string, tag string, out io.Writer) error {
	var sources []skillSource
	var err error
	if len(skillDirs) == 0 {
		if tag != "" {
			return errors.New("AT needs a skill: make tokens skills/<name> AT=<tag>")
		}
		sources, err = uncounted("skills")
	} else {
		sources, err = loadSkills(skillDirs, tag)
	}
	if err != nil {
		return err
	}
	return countAll(sources, out)
}

// countAll counts the skills and writes a token file for each.
func countAll(sources []skillSource, out io.Writer) error {
	if len(sources) == 0 {
		fmt.Fprintln(out, "Every skill has a count for its SKILL.md.")
		return nil
	}
	c, err := newCounter()
	if err != nil {
		return err
	}
	defer os.RemoveAll(c.dir)

	for _, src := range sources {
		name, desc := measurements.Frontmatter(src.content)
		if name == "" || desc == "" {
			return fmt.Errorf("%s: the frontmatter needs a name and a description", src.name)
		}
		startup, err := c.count("name: " + name + "\ndescription: " + desc)
		if err != nil {
			return fmt.Errorf("%s: counting startup tokens: %w", src.name, err)
		}
		activation, err := c.count(string(src.content))
		if err != nil {
			return fmt.Errorf("%s: counting activation tokens: %w", src.name, err)
		}
		path, err := writeFile(src.dir, measurements.TokensDir, measurements.Tokens{
			SkillVersion:      src.version,
			Startup:           startup,
			Activation:        activation,
			Model:             tokenModel,
			ClaudeCodeVersion: c.version,
			SkillSHA256:       measurements.Hash(src.content),
		})
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s %s: %d tokens at startup, %d on activation, %s\n",
			src.name, src.version, startup, activation, path)
	}
	return nil
}

// uncounted returns the skills under dir whose SKILL.md has no token file
// with its hash. A skill whose SKILL.md changed since the release its
// version names is measured as released.
func uncounted(dir string) ([]skillSource, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*", "SKILL.md"))
	if err != nil {
		return nil, err
	}
	var sources []skillSource
	for _, p := range paths {
		src, err := loadSkill(filepath.Dir(p), "")
		var changed *changedSinceTagError
		if errors.As(err, &changed) {
			src, err = loadSkill(filepath.Dir(p), changed.tag)
		}
		if errors.Is(err, errNoVersion) {
			fmt.Fprintf(os.Stderr, "skipped: %v\n", err)
			continue
		}
		if err != nil {
			return nil, err
		}
		if !hasHash(measurements.ReadDir(src.dir, measurements.TokensDir), measurements.Hash(src.content)) {
			sources = append(sources, src)
		}
	}
	return sources, nil
}

// loadSkills loads each named skill, at tag when it is set.
func loadSkills(dirs []string, tag string) ([]skillSource, error) {
	var sources []skillSource
	for _, dir := range dirs {
		src, err := loadSkill(dir, tag)
		if err != nil {
			return nil, err
		}
		sources = append(sources, src)
	}
	return sources, nil
}

func hasHash(files []measurements.File, hash string) bool {
	for _, f := range files {
		var t measurements.Tokens
		if json.Unmarshal(f.Data, &t) == nil && t.SkillSHA256 == hash {
			return true
		}
	}
	return false
}

// counter counts the tokens of a text with claude -p. A call reports the
// input tokens of the whole request. The tokens of a call with a
// one-character prompt are the overhead, and a text's count is its call
// minus that.
type counter struct {
	dir      string // empty folder the calls run in
	version  string // Claude Code version
	overhead int
}

// newCounter reads the Claude Code version and measures the overhead,
// twice. Two different results mean the overhead is not stable, and the
// counts would not be either.
func newCounter() (*counter, error) {
	out, err := exec.Command("claude", "--version").Output()
	if err != nil {
		return nil, fmt.Errorf("claude --version: %w", err)
	}
	version, _, _ := strings.Cut(strings.TrimSpace(string(out)), " ")
	if version == "" {
		return nil, errors.New("claude --version printed nothing")
	}

	dir, err := os.MkdirTemp("", "measure-tokens-")
	if err != nil {
		return nil, err
	}
	c := &counter{dir: dir, version: version}
	first, err := c.inputTokens(overheadPrompt)
	if err == nil {
		var second int
		second, err = c.inputTokens(overheadPrompt)
		if err == nil && first != second {
			err = fmt.Errorf("the overhead changed between two calls, %d and %d tokens", first, second)
		}
	}
	if err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("measuring the overhead: %w", err)
	}
	c.overhead = first
	return c, nil
}

func (c *counter) count(text string) (int, error) {
	total, err := c.inputTokens(text)
	if err != nil {
		return 0, err
	}
	n := total - c.overhead
	if n <= 0 {
		return 0, fmt.Errorf("the call reported %d input tokens, no more than the overhead of %d", total, c.overhead)
	}
	return n, nil
}

// inputTokens sends prompt to claude -p and returns the input tokens it
// reports, cached or not. The call has no tools, skills or MCP servers, a
// fixed system prompt, and runs in an empty folder, so only the prompt
// changes between calls.
func (c *counter) inputTokens(prompt string) (int, error) {
	cmd := exec.Command("claude", "-p",
		"--output-format", "json",
		"--model", tokenModel,
		"--system-prompt", "Reply with OK.",
		"--tools", "",
		"--disable-slash-commands",
		"--strict-mcp-config",
		"--no-session-persistence",
	)
	cmd.Dir = c.dir
	cmd.Stdin = strings.NewReader(prompt)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("claude -p: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var result struct {
		IsError bool   `json:"is_error"`
		Result  string `json:"result"`
		Usage   *struct {
			InputTokens              int `json:"input_tokens"`
			CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
			CacheReadInputTokens     int `json:"cache_read_input_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return 0, fmt.Errorf("claude -p printed no JSON result: %w", err)
	}
	if result.IsError {
		return 0, fmt.Errorf("claude -p failed: %s", result.Result)
	}
	if result.Usage == nil {
		return 0, errors.New("claude -p reported no usage")
	}
	u := result.Usage
	total := u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens
	if total <= 0 {
		return 0, errors.New("claude -p reported no input tokens")
	}
	return total, nil
}
