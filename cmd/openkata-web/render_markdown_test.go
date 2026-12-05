package main

import (
	"strings"
	"testing"
)

// withArtifactLinks replaces the artifact link index for one test.
func withArtifactLinks(t *testing.T, links map[string]string) {
	t.Helper()
	artifactLinksOnce.Do(func() {})
	orig := artifactLinks
	artifactLinks = links
	t.Cleanup(func() { artifactLinks = orig })
}

var renderInputs = map[string]string{
	"table":       "| a | b |\n|---|---|\n| 1 | 2 |\n",
	"raw html":    "<div class=\"note\">kept</div>\n\nText.",
	"h1 and body": "# Title\n\nUse create-adr and grill-me.",
	"frontmatter": "---\nname: x\n---\n# Title\n\nBody.",
	"code":        "Run `grill-me` or `create-adr`.",
	"external":    "[ext](https://example.com) and [int](/x)",
}

func TestRenderMarkdownFullFeatures(t *testing.T) {
	withArtifactLinks(t, map[string]string{
		"create-adr": "/skills/create-adr/",
		"grill-me":   "/skills/grill-me/",
	})
	tests := []struct {
		in       string
		contains []string
		excludes []string
	}{
		{renderInputs["table"], []string{"<table>", "<td>1</td>"}, nil},
		{renderInputs["raw html"], []string{`<div class="note">kept</div>`}, nil},
		{renderInputs["frontmatter"], []string{"<h1>Title</h1>", "<p>Body.</p>"}, []string{"name: x"}},
		{
			renderInputs["h1 and body"],
			[]string{`<a href="/skills/create-adr/" class="artifact-link">create-adr</a>`},
			[]string{`href="/skills/grill-me/"`},
		},
		{
			renderInputs["code"],
			[]string{`<a href="/skills/create-adr/" class="artifact-link"><code>create-adr</code></a>`},
			[]string{`href="/skills/grill-me/"`},
		},
	}
	for _, tt := range tests {
		got := renderMarkdownFull([]byte(tt.in), "grill-me")
		for _, want := range tt.contains {
			if !strings.Contains(got, want) {
				t.Errorf("renderMarkdownFull(%q) missing %q\ngot: %s", tt.in, want, got)
			}
		}
		for _, exc := range tt.excludes {
			if strings.Contains(got, exc) {
				t.Errorf("renderMarkdownFull(%q) contains %q\ngot: %s", tt.in, exc, got)
			}
		}
	}
}

// renderMarkdown is renderMarkdownFull without the first <h1>.
func TestRenderMarkdownIsFullWithoutH1(t *testing.T) {
	withArtifactLinks(t, map[string]string{"create-adr": "/skills/create-adr/"})
	for name, in := range renderInputs {
		for _, self := range [][]string{nil, {"create-adr"}} {
			got := renderMarkdown([]byte(in), self...)
			want := stripFirstH1(renderMarkdownFull([]byte(in), self...))
			if got != want {
				t.Errorf("%s self=%v:\n got %q\nwant %q", name, self, got, want)
			}
		}
	}
}
