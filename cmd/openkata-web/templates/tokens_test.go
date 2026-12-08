package templates

import (
	"context"
	"strings"
	"testing"
)

func TestFormatTokens(t *testing.T) {
	for n, want := range map[int]string{0: "0", 140: "140", 999: "999", 1000: "1.0k", 1849: "1.8k", 1850: "1.9k", 5001: "5.0k", 12345: "12.3k"} {
		if got := FormatTokens(n); got != want {
			t.Errorf("FormatTokens(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestTokenModelLabel(t *testing.T) {
	for id, want := range map[string]string{
		"claude-sonnet-5-5": "Sonnet 5.5",
		"claude-opus-5":     "Opus 5",
		"gpt-6":             "gpt-6",
		"claude-":           "claude-",
	} {
		if got := TokenModelLabel(id); got != want {
			t.Errorf("TokenModelLabel(%q) = %q, want %q", id, got, want)
		}
	}
}

func renderDetail(t *testing.T, skill ArtifactDetail) string {
	t.Helper()
	var b strings.Builder
	if err := SkillDetailPage(skill).Render(context.Background(), &b); err != nil {
		t.Fatalf("SkillDetailPage().Render() error = %v", err)
	}
	return b.String()
}

func TestSkillDetailTokens(t *testing.T) {
	got := renderDetail(t, ArtifactDetail{Name: "s", Version: "1.0.0", Tokens: &TokenCount{Startup: 140, Activation: 1900, Model: "claude-sonnet-5-5"}})
	for _, want := range []string{
		"1.9k tokens on activation",
		"~140 tokens at startup",
		"Counted with Sonnet 5.5. Other files in the skill are read only when needed.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(got, "detail-tokens-count--warn") {
		t.Error("1,900 tokens shown as a warning")
	}

	got = renderDetail(t, ArtifactDetail{Name: "s", Version: "1.0.0", Tokens: &TokenCount{Startup: 200, Activation: 5001, Model: "claude-sonnet-5-5"}})
	if !strings.Contains(got, "detail-tokens-count--warn") || !strings.Contains(got, "Warning: </span>5.0k tokens on activation") {
		t.Error("5,001 tokens not shown as a warning")
	}

	if got := renderDetail(t, ArtifactDetail{Name: "s", Version: "1.0.0"}); strings.Contains(got, "detail-tokens") {
		t.Error("a skill with no count shows one")
	}
}
