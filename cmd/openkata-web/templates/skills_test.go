package templates

import (
	"context"
	"regexp"
	"strings"
	"testing"
)

func TestSkillsListScores(t *testing.T) {
	claude := BenchmarkModel{ID: "claude-sonnet-5-5", Label: "Sonnet 5.5", Effectiveness: 88}
	tests := []struct {
		name  string
		entry SkillEntry
		want  []string // patterns the row must match
		not   []string // patterns it must not match
	}{
		{
			name:  "both scores come before the downloads, each saying what it measures",
			entry: SkillEntry{Name: "s", TesslScore: 99, HasBenchmarks: true, Newest: claude, Models: []BenchmarkModel{claude}},
			want: []string{
				`(?s)title="Quality score from Tessl"><img [^>]*tessl-icon-black.*?Quality score from Tessl: </span>99%.*` +
					`title="Effectiveness with Sonnet 5.5"><img class="artifact-score-icon" src="[^"]*claude-icon[^"]*".*?Effectiveness with Sonnet 5.5: </span>88%.*` +
					`artifact-downloads`,
			},
		},
		{
			name:  "a model from another maker has no icon",
			entry: SkillEntry{Name: "s", HasBenchmarks: true, Newest: BenchmarkModel{ID: "gpt-6", Label: "GPT 6", Effectiveness: 80}},
			want:  []string{`title="Effectiveness with GPT 6"><span class="visually-hidden">`},
		},
		{
			name:  "the activation count sits next to the scores, in the same font",
			entry: SkillEntry{Name: "s", TesslScore: 99, Tokens: &TokenCount{Startup: 140, Activation: 1900, Model: "claude-sonnet-5-5"}},
			want: []string{
				`(?s)99%.*class="artifact-score artifact-tokens" title="1900 tokens when the skill is used, counted with Sonnet 5.5"><span class="visually-hidden">Tokens on activation: </span>1.9k tok.*artifact-downloads`,
			},
			not: []string{`artifact-tokens--warn`},
		},
		{
			name:  "over 5,000 activation tokens is a warning",
			entry: SkillEntry{Name: "s", Tokens: &TokenCount{Startup: 1, Activation: 5001, Model: "claude-sonnet-5-5"}},
			want:  []string{`artifact-tokens--warn`, `5.0k tok`},
		},
		{
			name: "the security band sits between the quality score and the tokens, with the score and scanner in its tooltip",
			entry: SkillEntry{Name: "s", TesslScore: 99, Security: &SecurityScan{Band: "LOW", Score: 0, Scanner: "SkillSpector", ScannerVersion: "2.14.0"},
				Tokens: &TokenCount{Startup: 1, Activation: 2, Model: "m"}},
			want: []string{
				`(?s)99%.*class="artifact-score artifact-security security-band--low" title="Risk 0/100, SkillSpector 2.14.0"><svg [^>]*security-shield.*?</svg><span class="visually-hidden">Security: Low risk</span></span>.*artifact-tokens`,
			},
		},
		{
			name:  "high and critical are red",
			entry: SkillEntry{Name: "s", Security: &SecurityScan{Band: "CRITICAL", Score: 90, Scanner: "SkillSpector", ScannerVersion: "2.14.0"}},
			want:  []string{`security-band--high`, `Security: Critical risk`},
		},
		{
			name:  "no scores, no score badges",
			entry: SkillEntry{Name: "s"},
			not:   []string{`artifact-score`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := Skills([]SkillEntry{tt.entry}).Render(context.Background(), &b); err != nil {
				t.Fatalf("Skills().Render() error = %v", err)
			}
			got := b.String()
			if i := strings.Index(got, `<summary`); i >= 0 {
				got = got[i:]
			}
			for _, re := range tt.want {
				if !regexp.MustCompile(re).MatchString(got) {
					t.Errorf("Skills(%+v) = %s\nwant a match for %s", tt.entry, got, re)
				}
			}
			for _, re := range tt.not {
				if regexp.MustCompile(re).MatchString(got) {
					t.Errorf("Skills(%+v) = %s\nwant no match for %s", tt.entry, got, re)
				}
			}
		})
	}
}
