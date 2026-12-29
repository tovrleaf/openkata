package templates

import (
	"regexp"
	"strings"
	"testing"
)

// metaOf returns the header's detail-meta paragraph.
func metaOf(t *testing.T, page string) string {
	t.Helper()
	m := regexp.MustCompile(`(?s)<p class="detail-meta">.*?</p>`).FindString(page)
	if m == "" {
		t.Fatalf("page has no detail-meta: %s", page)
	}
	return m
}

func scoredSkill() ArtifactDetail {
	return ArtifactDetail{
		Type: "skills", Name: "demo", Version: "1.0.0", Downloads: 20,
		TesslScore: 98,
		Security:   &SecurityScan{Band: "LOW"},
		Tokens:     &TokenCount{Activation: 2000, Model: "claude-sonnet-5-5"},
		Models: []BenchmarkModel{
			{ID: "claude-sonnet-5-6", Label: "Sonnet 5.6", Effectiveness: 93},
			{ID: "claude-sonnet-5-5", Label: "Sonnet 5.5", Effectiveness: 100},
		},
	}
}

func TestSkillDetailScoreRow(t *testing.T) {
	seps := func(s string) int { return strings.Count(s, `class="artifact-sep`) }
	tests := []struct {
		name     string
		mod      func(*ArtifactDetail)
		figures  int
		group    bool
		wantText []string
	}{
		{"all four", func(*ArtifactDetail) {}, 4, true,
			[]string{"Quality score from Tessl", "Security: ", "Tokens on activation", "Effectiveness with Sonnet 5.6", "93%"}},
		{"some", func(d *ArtifactDetail) { d.Security = nil; d.Tokens = nil }, 2, true,
			[]string{"98%", "93%"}},
		{"only the last", func(d *ArtifactDetail) {
			d.TesslScore = 0
			d.Security = nil
			d.Tokens = nil
		}, 1, true, []string{"93%"}},
		{"none", func(d *ArtifactDetail) {
			d.TesslScore = 0
			d.Security = nil
			d.Tokens = nil
			d.Models = nil
		}, 0, false, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := scoredSkill()
			tt.mod(&d)
			meta := metaOf(t, renderDetail(t, d))
			if got := strings.Contains(meta, `class="artifact-scores"`); got != tt.group {
				t.Fatalf("group present = %v, want %v\n%s", got, tt.group, meta)
			}
			// Between figures, one after the group, one before the
			// archive link.
			want := 1
			if tt.group {
				want = tt.figures - 1 + 2
			}
			if got := seps(meta); got != want {
				t.Errorf("separators = %d, want %d\n%s", got, want, meta)
			}
			if got := strings.Count(meta, `href="#benchmarks"`); got != tt.figures {
				t.Errorf("links = %d, want %d", got, tt.figures)
			}
			if tt.group {
				end := strings.Index(meta, `<span class="artifact-sep artifact-sep--after-scores"`)
				if end < 0 {
					t.Fatalf("no separator after the group\n%s", meta)
				}
				before := strings.TrimSpace(meta[:end])
				if !strings.HasSuffix(before, "</span>") {
					t.Fatalf("group does not end before the separator: %s", before)
				}
				group := strings.TrimSpace(strings.TrimSuffix(before, "</span>"))
				if strings.HasSuffix(group, `<span class="artifact-sep">|</span>`) {
					t.Errorf("group ends with a separator: %s", group)
				}
			}
			for _, w := range tt.wantText {
				if !strings.Contains(meta, w) {
					t.Errorf("meta lacks %q\n%s", w, meta)
				}
			}
			for _, w := range []string{"20 ↓", ".tar.gz"} {
				if !strings.Contains(meta, w) {
					t.Errorf("meta lacks %q", w)
				}
			}
		})
	}
}

func TestSkillDetailTokenWarnInsideLink(t *testing.T) {
	d := scoredSkill()
	d.Tokens = &TokenCount{Activation: TokenWarnAbove + 1, Model: "claude-sonnet-5-5"}
	meta := metaOf(t, renderDetail(t, d))
	re := regexp.MustCompile(`(?s)<a class="artifact-score-link" href="#benchmarks">\s*<span class="artifact-score artifact-tokens artifact-tokens--warn"`)
	if !re.MatchString(meta) {
		t.Errorf("warning class is not on the span inside the link\n%s", meta)
	}
}

func TestSkillDetailOlderVersionHasNoScoreRow(t *testing.T) {
	d := ArtifactDetail{
		Type: "skills", Name: "demo", Version: "0.9.0", Downloads: 3,
		Versions: []string{"1.0.0", "0.9.0"},
	}
	page := renderDetail(t, d)
	meta := metaOf(t, page)
	if strings.Contains(meta, "artifact-scores") || strings.Contains(meta, "#benchmarks") {
		t.Errorf("older version has a score row\n%s", meta)
	}
	if got := strings.Count(meta, `class="artifact-sep`); got != 1 {
		t.Errorf("separators = %d, want 1", got)
	}
}
