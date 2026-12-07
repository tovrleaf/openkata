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
			`id="scenario-tab-claude-sonnet-5-5" class="tab scenario-tab active"[^>]*aria-selected="true"[^>]*>Sonnet 5.5<`},
		{"the other model's tab is not selected and falls back to its ID",
			`id="scenario-tab-claude-sonnet-4.6" class="tab scenario-tab"[^>]*aria-selected="false"[^>]*>claude-sonnet-4.6<`},
		{"the first model's scenarios are shown",
			`id="scenario-panel-claude-sonnet-5-5" aria-labelledby="scenario-tab-claude-sonnet-5-5">`},
		{"the other model's scenarios are hidden",
			`id="scenario-panel-claude-sonnet-4.6" aria-labelledby="scenario-tab-claude-sonnet-4.6" hidden>`},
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
