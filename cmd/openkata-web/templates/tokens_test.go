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
	// A count alone is enough for a Benchmarks tab.
	got := renderDetail(t, ArtifactDetail{Name: "s", Version: "1.0.0", Tokens: &TokenCount{Startup: 140, Activation: 1900, Model: "claude-sonnet-5-5"}})
	panel := got[strings.Index(got, `id="panel-benchmarks"`):]
	for _, want := range []string{
		"<h3>Token Cost</h3>",
		"<th>Model</th><th>At startup</th><th>On activation</th>",
		"claude-icon",
		"Sonnet 5.5</span></td><td>~140</td><td>1.9k</td>",
		"Other files in the skill are read only when needed.",
	} {
		if !strings.Contains(panel, want) {
			t.Errorf("Benchmarks tab lacks %q", want)
		}
	}
	if !strings.Contains(got, `aria-controls="panel-benchmarks"`) && !strings.Contains(got, `data-tab="benchmarks"`) && !strings.Contains(got, ">Benchmarks<") {
		t.Error("no Benchmarks tab button")
	}
	if strings.Contains(got, "benchmark-tokens-warn") {
		t.Error("1,900 tokens shown as a warning")
	}
	if i := strings.Index(got, `id="panel-overview"`); strings.Contains(got[i:strings.Index(got, `id="panel-files"`)], "Token Cost") {
		t.Error("token cost is on the Overview tab")
	}

	got = renderDetail(t, ArtifactDetail{Name: "s", Version: "1.0.0", Tokens: &TokenCount{Startup: 200, Activation: 5001, Model: "claude-sonnet-5-5"}})
	if !strings.Contains(got, "benchmark-tokens-warn") || !strings.Contains(got, "Warning: </span>5.0k</td>") {
		t.Error("5,001 tokens not shown as a warning")
	}

	if got := renderDetail(t, ArtifactDetail{Name: "s", Version: "1.0.0"}); strings.Contains(got, "Token Cost") || strings.Contains(got, `id="panel-benchmarks"`) {
		t.Error("a skill with no count shows token cost or a Benchmarks tab")
	}
}
