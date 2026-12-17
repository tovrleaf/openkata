package evals

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// mockCompleter returns preset responses for testing.
type mockCompleter struct {
	responses []string
	calls     int
}

func (m *mockCompleter) Complete(_ context.Context, system, user string) (string, error) {
	if m.calls >= len(m.responses) {
		return "", fmt.Errorf("no more mock responses")
	}
	resp := m.responses[m.calls]
	m.calls++
	return resp, nil
}

func TestParseJudgeResponse(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    int
		wantErr bool
	}{
		{
			name: "clean JSON array",
			raw:  `[{"name": "a", "pass": true, "reason": "good"}]`,
			want: 1,
		},
		{
			name: "with preamble text",
			raw:  "Here is my evaluation:\n[{\"name\": \"a\", \"pass\": true, \"reason\": \"ok\"}]",
			want: 1,
		},
		{
			name: "with ANSI codes",
			raw:  "\x1b[32m[{\"name\": \"a\", \"pass\": false, \"reason\": \"bad\"}]\x1b[0m",
			want: 1,
		},
		{
			name: "with header lines",
			raw:  "> Model: claude\n[{\"name\": \"x\", \"pass\": true, \"reason\": \"yes\"}]",
			want: 1,
		},
		{
			name: "trailing text after JSON",
			raw:  `[{"name": "a", "pass": true, "reason": "ok"}] some extra text`,
			want: 1,
		},
		{
			name:    "no JSON at all",
			raw:     "This response has no structured data",
			wantErr: true,
		},
		{
			name: "multiple verdicts",
			raw:  `[{"name": "a", "pass": true, "reason": "x"}, {"name": "b", "pass": false, "reason": "y"}]`,
			want: 2,
		},
		{
			name: "wrapped in markdown code fences",
			raw:  "```json\n[{\"name\": \"a\", \"pass\": true, \"reason\": \"ok\"}]\n```",
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verdicts, err := parseJudgeResponse(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Error("parseJudgeResponse() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseJudgeResponse() error: %v", err)
			}
			if len(verdicts) != tt.want {
				t.Errorf("parseJudgeResponse() got %d verdicts, want %d", len(verdicts), tt.want)
			}
		})
	}
}

func TestJudgeEval_HappyPath(t *testing.T) {
	mock := &mockCompleter{
		responses: []string{
			`[{"name": "criterion-a", "pass": true, "reason": "good"}, {"name": "criterion-b", "pass": false, "reason": "missing"}]`,
		},
	}

	criteria := &CriteriaFile{
		Context: "test context",
		Checklist: []Criterion{
			{Name: "criterion-a", Description: "Does A", MaxScore: 10},
			{Name: "criterion-b", Description: "Does B", MaxScore: 5},
		},
	}

	verdicts, err := judgeEval(context.Background(), mock, "A detailed agent response that is more than twenty characters.", criteria)
	if err != nil {
		t.Fatalf("judgeEval() error: %v", err)
	}
	if len(verdicts) != 2 {
		t.Fatalf("judgeEval() got %d verdicts, want 2", len(verdicts))
	}
	if !verdicts[0].Pass {
		t.Error("judgeEval() verdicts[0] should pass")
	}
	if verdicts[1].Pass {
		t.Error("judgeEval() verdicts[1] should fail")
	}
}

func TestJudgeEval_RetryOnParseFailure(t *testing.T) {
	mock := &mockCompleter{
		responses: []string{
			"This is not JSON at all",
			`[{"name": "a", "pass": true, "reason": "recovered"}]`,
		},
	}

	criteria := &CriteriaFile{
		Checklist: []Criterion{
			{Name: "a", Description: "test", MaxScore: 10},
		},
	}

	verdicts, err := judgeEval(context.Background(), mock, "A sufficiently long agent response for testing purposes.", criteria)
	if err != nil {
		t.Fatalf("judgeEval() should succeed on retry, got: %v", err)
	}
	if len(verdicts) != 1 {
		t.Fatalf("judgeEval() got %d verdicts, want 1", len(verdicts))
	}
	if mock.calls != 2 {
		t.Errorf("judgeEval() made %d calls, want 2 (retry)", mock.calls)
	}
}

func TestJudgeEval_SuspiciousResult(t *testing.T) {
	mock := &mockCompleter{
		responses: []string{
			`[{"name": "a", "pass": true, "reason": "ok"}]`,
		},
	}

	criteria := &CriteriaFile{
		Checklist: []Criterion{
			{Name: "a", Description: "test", MaxScore: 10},
		},
	}

	// Short agent response + all pass = suspicious
	_, err := judgeEval(context.Background(), mock, "short", criteria)
	if err == nil {
		t.Error("judgeEval() should fail with suspicious result for trivial agent response")
	}
	if err != nil && !contains(err.Error(), "suspicious") {
		t.Errorf("judgeEval() error should mention 'suspicious', got: %v", err)
	}
}

func TestIsSuspicious(t *testing.T) {
	tests := []struct {
		name     string
		response string
		verdicts []Verdict
		want     bool
	}{
		{
			name:     "short response all pass",
			response: "ok",
			verdicts: []Verdict{{Pass: true}},
			want:     true,
		},
		{
			name:     "long response all pass",
			response: "This is a long enough response with good content",
			verdicts: []Verdict{{Pass: true}},
			want:     false,
		},
		{
			name:     "short response some fail",
			response: "ok",
			verdicts: []Verdict{{Pass: true}, {Pass: false}},
			want:     false,
		},
		{
			name:     "empty verdicts",
			response: "ok",
			verdicts: []Verdict{},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isSuspicious(tt.response, tt.verdicts)
			if got != tt.want {
				t.Errorf("isSuspicious(%q, %v) = %v, want %v", tt.response, tt.verdicts, got, tt.want)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestJudgeRetriesThrottling(t *testing.T) {
	retryDelay = time.Millisecond
	t.Cleanup(func() { retryDelay = time.Second })
	throttled := errors.New("HTTP 429: rate limit")
	c := &seqCompleter{errs: []error{throttled, throttled}}
	crit := &CriteriaFile{Checklist: []Criterion{{Name: "a", MaxScore: 1}}}
	v, err := judgeEval(context.Background(), c, "A response long enough to not be suspicious.", crit)
	if err != nil || len(v) != 1 || c.calls != 3 {
		t.Errorf("verdicts %v, err %v, calls %d; want 1 verdict after 3 calls", v, err, c.calls)
	}
}

func TestParseJudgeResponseLaterBracket(t *testing.T) {
	tests := map[string]string{
		"bracket in prose":  "Checked [all] items:\n[{\"name\": \"a\", \"pass\": true, \"reason\": \"ok\"}]",
		"brace before list": "{note} [] [{\"name\": \"a\", \"pass\": true, \"reason\": \"ok\"}] done [x]",
	}
	for name, raw := range tests {
		v, err := parseJudgeResponse(raw)
		if err != nil || len(v) != 1 || v[0].Name != "a" {
			t.Errorf("%s: verdicts %v, err %v", name, v, err)
		}
	}
}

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

func TestCleanOutput(t *testing.T) {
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
			got := cleanOutput(tt.in)
			if got != tt.want {
				t.Errorf("cleanOutput(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// fakeSandbox returns a fixed result and records the job.
type fakeSandbox struct {
	job sandbox.Job
	res sandbox.Result
	err error
}

func (f *fakeSandbox) Run(_ context.Context, job sandbox.Job) (sandbox.Result, error) {
	f.job = job
	return f.res, f.err
}

func TestHarnessCompleter(t *testing.T) {
	sb := &fakeSandbox{res: sandbox.Result{Stdout: `[{"name": "a", "pass": true, "reason": "ok"}]`}}
	h := sandbox.NewClaudeCode()
	secrets := []sandbox.Secret{{Env: "CLAUDE_CODE_OAUTH_TOKEN", Hosts: []string{"api.anthropic.com"}, Value: "t"}}
	c := &harnessCompleter{sandbox: sb, harness: h, snapshot: "snap", model: "claude-opus-5-5", secrets: secrets}

	criteria := &CriteriaFile{Checklist: []Criterion{{Name: "a", MaxScore: 10}}}
	verdicts, err := judgeEval(context.Background(), c, "a long enough agent response", criteria)
	if err != nil {
		t.Fatalf("judgeEval() error = %v", err)
	}
	if len(verdicts) != 1 || !verdicts[0].Pass {
		t.Errorf("judgeEval() = %+v, want one passing verdict", verdicts)
	}

	j := sb.job
	if string(j.Files[sandbox.SystemFile].Data) != judgeSystemPrompt {
		t.Errorf("job system file = %q, want the judge system prompt", j.Files[sandbox.SystemFile].Data)
	}
	if !strings.Contains(string(j.Files[sandbox.UserFile].Data), "a long enough agent response") {
		t.Errorf("job user file = %q, want the agent response", j.Files[sandbox.UserFile].Data)
	}
	if !slices.Equal(j.Command, h.CompleteCommand("claude-opus-5-5")) {
		t.Errorf("job command = %v, want the harness's CompleteCommand", j.Command)
	}
	if j.Snapshot != "snap" || j.User != "node" || j.CopyWorkspace || len(j.Secrets) != 1 {
		t.Errorf("job = %+v, want snapshot snap, user node, no workdir and the secret", j)
	}
}

func TestHarnessCompleterFailures(t *testing.T) {
	tests := []struct {
		name     string
		res      sandbox.Result
		err      error
		throttle bool
	}{
		{"sandbox error", sandbox.Result{}, sandbox.ErrTimeout, false},
		{"non-zero exit", sandbox.Result{ExitCode: 1, Stderr: "API Error: 429 rate limit"}, nil, true},
		{"empty output", sandbox.Result{Stdout: " \n"}, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &harnessCompleter{sandbox: &fakeSandbox{res: tt.res, err: tt.err}, harness: sandbox.NewClaudeCode()}
			_, err := c.Complete(context.Background(), "s", "u")
			if err == nil {
				t.Fatal("Complete() error = nil, want an error")
			}
			if tt.err != nil && !errors.Is(err, tt.err) {
				t.Errorf("Complete() error = %v, want %v", err, tt.err)
			}
			if got := isThrottleError(err); got != tt.throttle {
				t.Errorf("isThrottleError(%v) = %v, want %v", err, got, tt.throttle)
			}
		})
	}
}
