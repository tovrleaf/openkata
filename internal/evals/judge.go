package evals

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// Criterion represents a single eval criterion from criteria.json.
type Criterion struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	MaxScore    int    `json:"max_score"`
}

// CriteriaFile represents the criteria.json file.
type CriteriaFile struct {
	Context   string      `json:"context"`
	Type      string      `json:"type"`
	Checklist []Criterion `json:"checklist"`
}

// Verdict is the judge's result for one criterion.
type Verdict struct {
	Name   string `json:"name"`
	Pass   bool   `json:"pass"`
	Reason string `json:"reason"`
}

// judgeSystemPrompt is the system prompt for the judge model.
const judgeSystemPrompt = `You are an eval judge. You evaluate an AI agent's response against a checklist of criteria.

For each criterion, determine independently whether the agent's response satisfies it.

Return ONLY a JSON array of objects with these fields:
- "name": the criterion name (exact match)
- "pass": true if satisfied, false otherwise
- "reason": brief explanation

Example output:
[{"name": "criterion-a", "pass": true, "reason": "clearly demonstrated"}, {"name": "criterion-b", "pass": false, "reason": "not addressed"}]

Do not include any text outside the JSON array.`

// loadCriteria reads and parses criteria.json from a scenario directory.
func loadCriteria(scenarioDir string) (*CriteriaFile, error) {
	data, err := os.ReadFile(filepath.Join(scenarioDir, "criteria.json"))
	if err != nil {
		return nil, fmt.Errorf("reading criteria.json: %w", err)
	}
	var cf CriteriaFile
	if err := json.Unmarshal(data, &cf); err != nil {
		return nil, fmt.Errorf("parsing criteria.json: %w", err)
	}
	return &cf, nil
}

// buildJudgeUserMessage constructs the user message for the judge call.
func buildJudgeUserMessage(agentResponse string, criteria *CriteriaFile) string {
	var sb strings.Builder
	sb.WriteString("## Agent Response\n\n")
	sb.WriteString(agentResponse)
	sb.WriteString("\n\n## Evaluation Criteria\n\n")
	if criteria.Context != "" {
		sb.WriteString("Context: ")
		sb.WriteString(criteria.Context)
		sb.WriteString("\n\n")
	}
	for _, c := range criteria.Checklist {
		sb.WriteString(fmt.Sprintf("- **%s** (max %d points): %s\n", c.Name, c.MaxScore, c.Description))
	}
	return sb.String()
}

// judgeEval sends the agent response to the judge and parses verdicts.
// Retries once on parse failure.
func judgeEval(ctx context.Context, completer Completer, agentResponse string, criteria *CriteriaFile) ([]Verdict, error) {
	userMsg := buildJudgeUserMessage(agentResponse, criteria)

	verdicts, err := callJudge(ctx, completer, userMsg)
	var limit *LimitError
	if errors.As(err, &limit) {
		return nil, err
	}
	if err != nil {
		// Retry once
		verdicts, err = callJudge(ctx, completer, userMsg)
		if err != nil {
			return nil, fmt.Errorf("judge parse failed after retry: %w", err)
		}
	}

	// Sanity check: empty/trivial agent response + all pass = suspicious
	if isSuspicious(agentResponse, verdicts) {
		return nil, fmt.Errorf("suspicious result: trivial agent response (%d chars) with all criteria passing", len(agentResponse))
	}

	return verdicts, nil
}

// callJudge makes a single judge completion call and parses the JSON response.
func callJudge(ctx context.Context, completer Completer, userMsg string) ([]Verdict, error) {
	raw, err := completeWithRetry(ctx, completer, judgeSystemPrompt, userMsg)
	if err != nil {
		return nil, err
	}
	return parseJudgeResponse(raw)
}

// parseJudgeResponse extracts a JSON array of verdicts from raw judge output.
func parseJudgeResponse(raw string) ([]Verdict, error) {
	// Strip ANSI and header lines
	cleaned := cleanOutput(raw)

	// Try each "[" in turn: prose before the array may hold brackets too.
	// A decoder reads one value and ignores any text after it.
	for i, c := range cleaned {
		if c != '[' {
			continue
		}
		var verdicts []Verdict
		if err := json.NewDecoder(strings.NewReader(cleaned[i:])).Decode(&verdicts); err == nil && len(verdicts) > 0 {
			return verdicts, nil
		}
	}

	if os.Getenv("OPENKATA_EVAL_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "[debug] judge raw (%d bytes): %s\n", len(raw), raw)
	}
	return nil, fmt.Errorf("failed to parse judge JSON")
}

// isSuspicious returns true if the agent response looks trivial but all criteria pass.
func isSuspicious(agentResponse string, verdicts []Verdict) bool {
	if len(strings.TrimSpace(agentResponse)) >= 20 {
		return false
	}
	for _, v := range verdicts {
		if !v.Pass {
			return false
		}
	}
	return len(verdicts) > 0
}

// ansiPattern matches ANSI escape sequences.
var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

// cleanOutput strips ANSI codes, "> " header lines and markdown fences from
// a harness's output.
func cleanOutput(raw string) string {
	// Strip ANSI escape sequences
	cleaned := stripANSI(raw)

	// Remove header lines starting with "> " and markdown code fences
	lines := strings.Split(cleaned, "\n")
	var result []string
	for _, line := range lines {
		if strings.HasPrefix(line, "> ") {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			continue
		}
		result = append(result, line)
	}

	return strings.TrimSpace(strings.Join(result, "\n"))
}

// stripANSI removes ANSI escape sequences from a string.
func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

// harnessCompleter answers prompts with a harness in a fresh sandbox, so
// the judge can be any harness. It implements Completer.
type harnessCompleter struct {
	sandbox  sandbox.Sandbox
	harness  sandbox.Harness
	snapshot string
	model    string
	secrets  []sandbox.Secret
}

// NewJudge returns a Completer that runs h's CompleteCommand with model
// in a fresh VM from snapshot, with secrets.
func NewJudge(sb sandbox.Sandbox, h sandbox.Harness, snapshot, model string, secrets []sandbox.Secret) Completer {
	return &harnessCompleter{sandbox: sb, harness: h, snapshot: snapshot, model: model, secrets: secrets}
}

// Complete runs the harness's CompleteCommand with the prompts in files.
// A command that fails is an error that holds the end of its output, so
// completeWithRetry can see a rate limit.
func (c *harnessCompleter) Complete(ctx context.Context, system, user string) (string, error) {
	h := c.harness
	res, err := c.sandbox.Run(ctx, sandbox.Job{
		Snapshot: c.snapshot,
		User:     h.User(),
		Home:     h.Home(),
		Files: map[string]sandbox.File{
			sandbox.SystemFile: sandbox.Text([]byte(system)),
			sandbox.UserFile:   sandbox.Text([]byte(user)),
		},
		Command: h.CompleteCommand(c.model),
		Domains: h.Domains(),
		Secrets: c.secrets,
	})
	if err != nil {
		return "", fmt.Errorf("%s: %w", h.Name(), err)
	}
	if lerr := limitIn(h, res); lerr != nil {
		return "", lerr
	}
	if res.ExitCode != 0 {
		return "", fmt.Errorf("%s exited with %d: %s", h.Name(), res.ExitCode, tail(res.Stderr+"\n"+res.Stdout, 500))
	}
	if strings.TrimSpace(res.Stdout) == "" {
		return "", fmt.Errorf("%s returned an empty response", h.Name())
	}
	return res.Stdout, nil
}

// tail returns the last n bytes of s, trimmed.
func tail(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		s = "…" + s[len(s)-n:]
	}
	return s
}
