package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// KiroCompleter shells out to kiro-cli chat.
type KiroCompleter struct {
	Model     string
	Timeout   time.Duration
	AgentMode bool
	SkillPath string
}

// NewKiroCompleter creates a completer that uses kiro-cli.
func NewKiroCompleter(model string, timeout time.Duration) *KiroCompleter {
	if timeout == 0 {
		timeout = 120 * time.Second
	}
	return &KiroCompleter{Model: model, Timeout: timeout}
}

// Complete sends a prompt to kiro-cli and returns the cleaned response.
func (k *KiroCompleter) Complete(system, user string) (string, error) {
	prompt := system + "\n\n" + user

	ctx, cancel := context.WithTimeout(context.Background(), k.Timeout)
	defer cancel()

	args := []string{"chat", "--no-interactive"}
	var dir string

	if k.AgentMode && k.SkillPath != "" {
		// Create temp dir with .kiro/agents/eval-agent.json
		tmpDir, err := os.MkdirTemp("", "openkata-eval-agent-*")
		if err != nil {
			return "", fmt.Errorf("creating temp dir: %w", err)
		}
		defer os.RemoveAll(tmpDir)
		dir = tmpDir

		agentDir := filepath.Join(tmpDir, ".kiro", "agents")
		if err := os.MkdirAll(agentDir, 0755); err != nil {
			return "", fmt.Errorf("creating agent dir: %w", err)
		}

		// Write eval-agent.json (no tools for direct mode)
		agentCfg := map[string]interface{}{
			"name":      "eval-agent",
			"resources": []string{"file://skill/SKILL.md", "file://skill/references/**", "file://skill/scripts/**", "file://skill/assets/**"},
		}
		data, _ := json.Marshal(agentCfg)
		if err := os.WriteFile(filepath.Join(agentDir, "eval-agent.json"), data, 0644); err != nil {
			return "", fmt.Errorf("writing agent config: %w", err)
		}

		// Symlink skill into temp dir
		skillLink := filepath.Join(tmpDir, "skill")
		absSkill, err := filepath.Abs(k.SkillPath)
		if err == nil {
			err = os.Symlink(absSkill, skillLink)
		}
		if err != nil {
			return "", fmt.Errorf("linking skill: %w", err)
		}

		args = []string{"chat", "--agent", "eval-agent", "--no-interactive"}
	}
	if k.Model != "" {
		args = append(args, "--model", k.Model)
	}
	cmd := exec.CommandContext(ctx, "kiro-cli", append(args, prompt)...)
	cmd.Dir = dir
	cmd.WaitDelay = 5 * time.Second

	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("kiro-cli timed out after %s", k.Timeout)
		}
		if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
			return "", fmt.Errorf("kiro-cli failed: %w\nstderr: %s", err, exitErr.Stderr)
		}
		return "", fmt.Errorf("kiro-cli failed: %w", err)
	}

	if len(out) == 0 {
		return "", fmt.Errorf("kiro-cli returned empty response")
	}

	return cleanOutput(string(out)), nil
}
