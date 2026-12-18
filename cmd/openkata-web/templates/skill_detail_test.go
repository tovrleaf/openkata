package templates

import (
	"context"
	"regexp"
	"strings"
	"testing"
)

func TestSkillDetailScenarioTabs(t *testing.T) {
	skill := ArtifactDetail{
		Type: "skills", Name: "demo", Version: "1.0.0",
		Models: []BenchmarkModel{
			{ID: "claude-sonnet-5-5", Label: "Sonnet 5.5", Effectiveness: 88,
				Scenarios: []BenchmarkScenario{{Name: "scenario-new", Score: 90}}},
			{ID: "claude-sonnet-4.6", Effectiveness: 87,
				Scenarios: []BenchmarkScenario{{Name: "scenario-old", Score: 80}}},
		},
	}
	var b strings.Builder
	if err := SkillDetailPage(skill).Render(context.Background(), &b); err != nil {
		t.Fatalf("SkillDetailPage().Render() error = %v", err)
	}
	got := b.String()

	tests := []struct {
		name string
		re   string
	}{
		{"the first model's tab is selected",
			`id="scenario-tab-claude-sonnet-5-5" class="tab scenario-tab active"[^>]*aria-pressed="true"[^>]*>Sonnet 5.5<`},
		{"the other model's tab is not selected and falls back to its ID",
			`id="scenario-tab-claude-sonnet-4.6" class="tab scenario-tab"[^>]*aria-pressed="false"[^>]*>claude-sonnet-4.6<`},
		{"the first model's scenarios are shown",
			`id="scenario-panel-claude-sonnet-5-5">`},
		{"the other model's scenarios are hidden",
			`id="scenario-panel-claude-sonnet-4.6" hidden>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !regexp.MustCompile(tt.re).MatchString(got) {
				t.Errorf("SkillDetailPage() benchmarks = %s\nwant a match for %s", benchmarks(got), tt.re)
			}
		})
	}
}

// benchmarks returns the benchmarks panel of a page, to keep failure
// messages short.
func benchmarks(page string) string {
	if i := strings.Index(page, `id="panel-benchmarks"`); i >= 0 {
		return page[i:]
	}
	return page
}

func TestSkillDetailBenchmarkTables(t *testing.T) {
	skill := ArtifactDetail{
		Type: "skills", Name: "demo", Version: "1.0.0", TesslScore: 99,
		Models: []BenchmarkModel{
			{ID: "claude-sonnet-5-5", Label: "Sonnet 5.5", Effectiveness: 88},
			{ID: "gpt-6", Label: "GPT 6", Effectiveness: 80},
		},
	}
	var b strings.Builder
	if err := SkillDetailPage(skill).Render(context.Background(), &b); err != nil {
		t.Fatalf("SkillDetailPage().Render() error = %v", err)
	}
	got := benchmarks(b.String())

	tests := []struct {
		name string
		re   string
	}{
		{"the Tessl logo and name are in the first column, the score in the second",
			`(?s)<td><a [^>]*class="benchmark-name"><img [^>]*tessl-icon-black[^>]*>.*?Tessl</a></td><td><a [^>]*>99%</a></td>`},
		{"a Claude model has the Claude icon before its name",
			`(?s)<td><span class="benchmark-name"><img class="benchmark-icon" src="[^"]*claude-icon[^"]*" alt="">\s*Sonnet 5.5</span></td><td>88%</td>`},
		{"another maker's model has no icon",
			`(?s)<td><span class="benchmark-name">\s*GPT 6</span></td><td>80%</td>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !regexp.MustCompile(tt.re).MatchString(got) {
				t.Errorf("SkillDetailPage() benchmarks = %s\nwant a match for %s", got, tt.re)
			}
		})
	}
}

func TestSkillDetailSecurity(t *testing.T) {
	render := func(t *testing.T, s *SecurityScan) string {
		t.Helper()
		skill := ArtifactDetail{Type: "skills", Name: "demo", Version: "1.0.0", Security: s}
		var b strings.Builder
		if err := SkillDetailPage(skill).Render(context.Background(), &b); err != nil {
			t.Fatalf("SkillDetailPage().Render() error = %v", err)
		}
		return b.String()
	}

	t.Run("a security scan alone shows the Benchmarks tab", func(t *testing.T) {
		got := render(t, &SecurityScan{Band: "LOW", Scanner: "SkillSpector", ScannerVersion: "2.14.0"})
		if !strings.Contains(got, `id="panel-benchmarks"`) {
			t.Error("no Benchmarks tab for a skill with only a security scan")
		}
		if !strings.Contains(benchmarks(got), "The scan found nothing.") {
			t.Errorf("a clean scan does not say so: %s", benchmarks(got))
		}
	})

	t.Run("no scan, no tab", func(t *testing.T) {
		if got := render(t, nil); strings.Contains(got, `id="panel-benchmarks"`) {
			t.Error("a Benchmarks tab with nothing in it")
		}
	})

	got := benchmarks(render(t, &SecurityScan{
		Band: "MEDIUM", Score: 48, Scanner: "SkillSpector", ScannerVersion: "2.14.0",
		Findings: []SecurityFinding{{Rule: "TM1", Severity: "HIGH", Pattern: "Tool Parameter Abuse", File: "references/hooks.md", Line: 11,
			Explanation: "Flags can bypass checks.", LLMVerdict: "disagreed"}},
		LLMOnly:  []SecurityFinding{{Rule: "SDI-1", Severity: "LOW", Pattern: "Hidden upload", File: "SKILL.md", Line: 3, LLMVerdict: "confirmed"}},
		Accepted: []SecurityFinding{{Rule: "AST4", Severity: "MEDIUM", Pattern: "subprocess", File: "scripts/a.py", Line: 9, Reason: "It runs git with a list."}},
	}))
	tests := []struct {
		name string
		re   string
	}{
		{"the band and the score, with a link to the scanner",
			`(?s)class="security-band security-band--medium">.*?Medium risk</span>.*?Risk 48 of 100, from\s*<a href="https://github.com/NVIDIA/SkillSpector" target="_blank" rel="noopener">SkillSpector</a>\s*2.14.0`},
		{"a finding with where it is and the LLM's verdict",
			`(?s)security-severity--high">High</td><td><span class="security-pattern">Tool Parameter Abuse</span>\s*<span class="security-where">TM1 · <a href="#files:references-hooks-md:L11">references/hooks.md line 11</a></span>\s*<span class="security-explanation">Flags can bypass checks.</span></td><td>Disagreed</td>`},
		{"LLM-only findings apart, as not counted", `(?s)<h4>Found only by the LLM</h4>.*?do not count toward the score.*?Hidden upload.*?<td>Confirmed</td>`},
		{"accepted findings with their reason", `(?s)<h4>Accepted</h4>.*?<th>Why it is safe</th>.*?subprocess.*?<td>It runs git with a list.</td>`},
		{"what the score does not mean", `not every attack`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !regexp.MustCompile(tt.re).MatchString(got) {
				t.Errorf("SkillDetailPage() benchmarks = %s\nwant a match for %s", got, tt.re)
			}
		})
	}
}

// Every verdict SkillSpector gives has a label: a finding the LLM looked
// at is never shown as not reviewed.
func TestLLMVerdictLabel(t *testing.T) {
	for verdict, want := range map[string]string{
		"confirmed":      "Confirmed",
		"disagreed":      "Disagreed",
		"low-confidence": "Unsure",
		"uncertain":      "Unsure",
		"skipped":        "Not reviewed",
		"":               "Not reviewed",
	} {
		if got := LLMVerdictLabel(verdict); got != want {
			t.Errorf("LLMVerdictLabel(%q) = %q, want %q", verdict, got, want)
		}
	}
}
