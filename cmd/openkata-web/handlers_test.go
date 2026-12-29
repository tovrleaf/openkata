package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/cmd/openkata-web/templates"
	"github.com/tovrleaf/openkata/internal/exclude"
	"github.com/tovrleaf/openkata/internal/versionindex"
)

func TestStripFrontmatter(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "no frontmatter",
			in:   "# Hello\n\nWorld",
			want: "# Hello\n\nWorld",
		},
		{
			name: "with frontmatter",
			in:   "---\ntitle: Test\ntags: foo\n---\n# Hello\n\nWorld",
			want: "# Hello\n\nWorld",
		},
		{
			name: "unclosed frontmatter",
			in:   "---\ntitle: Test\n# Hello",
			want: "---\ntitle: Test\n# Hello",
		},
		{
			name: "empty content after frontmatter",
			in:   "---\nfoo: bar\n---\n",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string(stripFrontmatter([]byte(tt.in)))
			if got != tt.want {
				t.Errorf("stripFrontmatter(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestStripFirstH1(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "removes first h1",
			in:   "<h1>Title</h1>\n<p>Body</p>\n",
			want: "<p>Body</p>\n",
		},
		{
			name: "no h1 present",
			in:   "<h2>Sub</h2>\n<p>Body</p>\n",
			want: "<h2>Sub</h2>\n<p>Body</p>\n",
		},
		{
			name: "h1 with attributes",
			in:   "<h1 id=\"title\">Title</h1>\n<p>Rest</p>\n",
			want: "<p>Rest</p>\n",
		},
		{
			name: "only removes first h1",
			in:   "<h1>First</h1>\n<h1>Second</h1>\n",
			want: "<h1>Second</h1>\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripFirstH1(tt.in)
			if got != tt.want {
				t.Errorf("stripFirstH1(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestRenderMarkdown(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		contains []string
		excludes []string
	}{
		{
			name:     "heading",
			in:       "## Section\n\nParagraph.",
			contains: []string{"<h2>Section</h2>", "<p>Paragraph.</p>"},
		},
		{
			name:     "bold and italic",
			in:       "This is **bold** and *italic*.",
			contains: []string{"<strong>bold</strong>", "<em>italic</em>"},
		},
		{
			name:     "unordered list",
			in:       "- one\n- two\n",
			contains: []string{"<ul>", "<li>one</li>", "<li>two</li>"},
		},
		{
			name:     "code block",
			in:       "```go\nfmt.Println()\n```\n",
			contains: []string{"<pre>", "<code", "fmt.Println()"},
		},
		{
			name:     "internal link no target blank",
			in:       "[link](/page)",
			contains: []string{`href="/page"`},
			excludes: []string{`target="_blank"`},
		},
		{
			name:     "external link gets target blank",
			in:       "[ext](https://example.com)",
			contains: []string{`href="https://example.com"`, `target="_blank"`},
		},
		{
			name:     "strips frontmatter",
			in:       "---\ntitle: Test\n---\n# Title\n\nBody text.",
			contains: []string{"<p>Body text.</p>"},
			excludes: []string{"title: Test", "markdown-raw"},
		},
		{
			name:     "strips first h1",
			in:       "# Main Title\n\nContent here.",
			contains: []string{"<p>Content here.</p>"},
			excludes: []string{"<h1>Main Title</h1>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderMarkdown([]byte(tt.in))
			for _, want := range tt.contains {
				if !strings.Contains(got, want) {
					t.Errorf("renderMarkdown(%q) missing %q\ngot: %s", tt.in, want, got)
				}
			}
			for _, exc := range tt.excludes {
				if strings.Contains(got, exc) {
					t.Errorf("renderMarkdown(%q) should not contain %q\ngot: %s", tt.in, exc, got)
				}
			}
		})
	}
}

func TestAddTargetBlankToExternalLinks(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "external https link",
			in:   `<a href="https://example.com">link</a>`,
			want: `<a href="https://example.com" target="_blank">link</a>`,
		},
		{
			name: "external http link",
			in:   `<a href="http://example.com">link</a>`,
			want: `<a href="http://example.com" target="_blank">link</a>`,
		},
		{
			name: "internal link unchanged",
			in:   `<a href="/page">link</a>`,
			want: `<a href="/page">link</a>`,
		},
		{
			name: "mixed links",
			in:   `<a href="/local">a</a> and <a href="https://ext.com">b</a>`,
			want: `<a href="/local">a</a> and <a href="https://ext.com" target="_blank">b</a>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := addTargetBlankToExternalLinks(tt.in)
			if got != tt.want {
				t.Errorf("addTargetBlankToExternalLinks(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestIsExcludedFile(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"tile.json", true},
		{".tesslignore", true},
		{"CHANGELOG.md", true},
		{"references/ACKNOWLEDGMENTS.md", true},
		{"evals/test.yaml", true},
		{"evals/nested/deep.yaml", true},
		{"RATIONALE.md", true},
		{"SKILL.md", false},
		{"assets/diagram.png", false},
		{"references/other.md", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := exclude.FromInstall(tt.path)
			if got != tt.want {
				t.Errorf("exclude.FromInstall(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestGitVersions(t *testing.T) {
	// gitVersions shells out to git, so we test parsing logic indirectly.
	// This test verifies it returns nil for a non-existent skill (no tags).
	versions := gitVersions("skills", "nonexistent-skill-xyz-12345")
	if versions != nil {
		t.Errorf("gitVersions(skills, nonexistent) = %v, want nil", versions)
	}
}

func setupTestSkillDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// Create skill directory with SKILL.md
	skillDir := filepath.Join(dir, "skills", "test-skill")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Test Skill\n\nA test."), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "helper.sh"), []byte("#!/bin/bash\necho hello"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create versions.json
	versionsDir := filepath.Join(dir, "web", "static")
	if err := os.MkdirAll(versionsDir, 0755); err != nil {
		t.Fatal(err)
	}
	versionsJSON := `{
  "skills": {
    "test-skill": {
      "version": "1.2.0",
      "description": "A test skill",
      "tags": "category:test"
    }
  },
  "rules": {}
}`
	if err := os.WriteFile(filepath.Join(versionsDir, "versions.json"), []byte(versionsJSON), 0644); err != nil {
		t.Fatal(err)
	}

	return dir
}

func TestHandleSkillsRouting(t *testing.T) {
	// Save and restore working directory
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestSkillDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	// Create a fake git tag so gitVersions returns something
	// Since we can't easily mock git, we test with the versions.json fallback
	tests := []struct {
		name       string
		path       string
		wantCode   int
		wantHeader string // for redirects
		wantBody   string // substring match
	}{
		{
			name:     "listing",
			path:     "/skills/",
			wantCode: 200,
		},
		{
			name:     "name renders latest version",
			path:     "/skills/test-skill",
			wantCode: 200,
		},
		{
			name:     "specific version renders detail",
			path:     "/skills/test-skill/1.2.0",
			wantCode: 200,
		},
		{
			name:     "raw file serves content",
			path:     "/skills/test-skill/1.2.0/raw/helper.sh",
			wantCode: 200,
			wantBody: "#!/bin/bash",
		},
		{
			name:     "raw file not found",
			path:     "/skills/test-skill/1.2.0/raw/nonexistent.txt",
			wantCode: 404,
		},
		{
			name:     "unknown skill 404",
			path:     "/skills/no-such-skill",
			wantCode: 404,
		},
		{
			name:     "unknown version 404",
			path:     "/skills/test-skill/9.9.9",
			wantCode: 404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			rec := httptest.NewRecorder()
			handleSkills(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("handleSkills(%s) status = %d, want %d", tt.path, rec.Code, tt.wantCode)
			}
			if tt.wantHeader != "" {
				got := rec.Header().Get("Location")
				if got != tt.wantHeader {
					t.Errorf("handleSkills(%s) Location = %q, want %q", tt.path, got, tt.wantHeader)
				}
			}
			if tt.wantBody != "" {
				body := rec.Body.String()
				if !strings.Contains(body, tt.wantBody) {
					t.Errorf("handleSkills(%s) body missing %q, got %q", tt.path, tt.wantBody, body)
				}
			}
		})
	}
}

func TestHandleSkillsRawContentType(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestSkillDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/skills/test-skill/1.2.0/raw/helper.sh", nil)
	rec := httptest.NewRecorder()
	handleSkills(rec, req)

	ct := rec.Header().Get("Content-Type")
	if ct != "text/plain; charset=utf-8" {
		t.Errorf("handleSkills raw Content-Type = %q, want %q", ct, "text/plain; charset=utf-8")
	}
}

func TestHandleSkillsRawLatestRedirect(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestSkillDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/skills/test-skill/raw/helper.sh", nil)
	rec := httptest.NewRecorder()
	handleSkills(rec, req)

	if rec.Code != http.StatusFound {
		t.Errorf("handleSkills(/skills/test-skill/raw/helper.sh) status = %d, want %d", rec.Code, http.StatusFound)
	}
	loc := rec.Header().Get("Location")
	want := "/skills/test-skill/1.2.0/raw/helper.sh"
	if loc != want {
		t.Errorf("handleSkills(/skills/test-skill/raw/helper.sh) Location = %q, want %q", loc, want)
	}
}

func TestFilterChangelogByVersion(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		want    string
	}{
		{
			name: "keeps only matching and older versions",
			input: `# Changelog

## [1.3.0] - 2025-06-01

- New feature

## [1.2.0] - 2025-05-15

- Bug fix

## [1.1.0] - 2025-04-01

- Initial release
`,
			version: "1.2.0",
			want: `## [1.2.0] - 2025-05-15

- Bug fix

## [1.1.0] - 2025-04-01

- Initial release
`,
		},
		{
			name: "keeps all when viewing latest",
			input: `# Changelog

## [1.3.0] - 2025-06-01

- New feature

## [1.2.0] - 2025-05-15

- Bug fix
`,
			version: "1.3.0",
			want: `## [1.3.0] - 2025-06-01

- New feature

## [1.2.0] - 2025-05-15

- Bug fix
`,
		},
		{
			name:    "empty changelog",
			input:   "",
			version: "1.0.0",
			want:    "",
		},
		{
			name: "no matching version keeps nothing after header",
			input: `# Changelog

## [2.0.0] - 2025-07-01

- Breaking change
`,
			version: "1.0.0",
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string(filterChangelogByVersion([]byte(tt.input), tt.version))
			if got != tt.want {
				t.Errorf("filterChangelogByVersion(%q, %q) =\n%q\nwant:\n%q", tt.input, tt.version, got, tt.want)
			}
		})
	}
}

func TestRenderMarkdownFull(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "keeps first H1",
			in:   "# Title\n\nBody text",
			want: "<h1>",
		},
		{
			name: "strips frontmatter but keeps H1",
			in:   "---\nname: test\n---\n\n# Title\n\nBody",
			want: "<h1>",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderMarkdownFull([]byte(tt.in))
			if !strings.Contains(got, tt.want) {
				t.Errorf("renderMarkdownFull(%q) = %q, want to contain %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestLoadSkillDetailLocalFileContents(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestSkillDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	detail := loadArtifactDetailLocal("skills", "test-skill", "1.2.0", "SKILL.md")
	if detail == nil {
		t.Fatal("loadArtifactDetailLocal returned nil")
	}

	// SKILL.md should be in FileContents (not excluded)
	if _, ok := detail.FileContents["SKILL.md"]; !ok {
		t.Error("loadArtifactDetailLocal() FileContents missing SKILL.md")
	}

	// Rendered version should also exist
	if _, ok := detail.FileContents["__rendered__SKILL.md"]; !ok {
		t.Error("loadArtifactDetailLocal() FileContents missing __rendered__SKILL.md")
	}

	// SKILL.md should also be in Files list
	found := false
	for _, f := range detail.Files {
		if f == "SKILL.md" {
			found = true
			break
		}
	}
	if !found {
		t.Error("loadArtifactDetailLocal() Files list missing SKILL.md")
	}

	// Docs (overview) should also be populated
	if detail.Docs == "" {
		t.Error("loadArtifactDetailLocal() Docs is empty")
	}
}

func setupTestRuleDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// Create rule directory with RULE.md
	ruleDir := filepath.Join(dir, "rules", "test-rule")
	if err := os.MkdirAll(ruleDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ruleDir, "RULE.md"), []byte("---\nname: test-rule\n---\n# Test Rule\n\nAlways do the thing."), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ruleDir, "example.sh"), []byte("#!/bin/bash\necho rule"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create versions.json
	versionsDir := filepath.Join(dir, "web", "static")
	if err := os.MkdirAll(versionsDir, 0755); err != nil {
		t.Fatal(err)
	}
	versionsJSON := `{
  "skills": {},
  "rules": {
    "test-rule": {
      "version": "1.0.0",
      "description": "A test rule for testing",
      "tags": "category:testing"
    }
  }
}`
	if err := os.WriteFile(filepath.Join(versionsDir, "versions.json"), []byte(versionsJSON), 0644); err != nil {
		t.Fatal(err)
	}

	return dir
}

func TestHandleRulesRouting(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestRuleDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		path     string
		wantCode int
		wantBody string
	}{
		{name: "listing", path: "/rules/", wantCode: 200},
		{name: "detail latest", path: "/rules/test-rule", wantCode: 200},
		{name: "detail specific version", path: "/rules/test-rule/1.0.0", wantCode: 200},
		{name: "raw file", path: "/rules/test-rule/1.0.0/raw/example.sh", wantCode: 200, wantBody: "#!/bin/bash"},
		{name: "raw file not found", path: "/rules/test-rule/1.0.0/raw/nope.txt", wantCode: 404},
		{name: "unknown rule", path: "/rules/no-such-rule", wantCode: 404},
		{name: "unknown version", path: "/rules/test-rule/9.9.9", wantCode: 404},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			rec := httptest.NewRecorder()
			handleRules(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("handleRules(%s) status = %d, want %d", tt.path, rec.Code, tt.wantCode)
			}
			if tt.wantBody != "" {
				body := rec.Body.String()
				if !strings.Contains(body, tt.wantBody) {
					t.Errorf("handleRules(%s) body missing %q", tt.path, tt.wantBody)
				}
			}
		})
	}
}

func TestHandleRulesRawContentType(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestRuleDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/rules/test-rule/1.0.0/raw/example.sh", nil)
	rec := httptest.NewRecorder()
	handleRules(rec, req)

	ct := rec.Header().Get("Content-Type")
	if ct != "text/plain; charset=utf-8" {
		t.Errorf("handleRules raw Content-Type = %q, want %q", ct, "text/plain; charset=utf-8")
	}
}

func TestHandleRulesRawLatestRedirect(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestRuleDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/rules/test-rule/raw/example.sh", nil)
	rec := httptest.NewRecorder()
	handleRules(rec, req)

	if rec.Code != http.StatusFound {
		t.Errorf("handleRules(/rules/test-rule/raw/example.sh) status = %d, want %d", rec.Code, http.StatusFound)
	}
	loc := rec.Header().Get("Location")
	want := "/rules/test-rule/1.0.0/raw/example.sh"
	if loc != want {
		t.Errorf("handleRules(/rules/test-rule/raw/example.sh) Location = %q, want %q", loc, want)
	}
}

func TestLoadRuleDetailLocalFileContents(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestRuleDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	detail := loadArtifactDetailLocal("rules", "test-rule", "1.0.0", "RULE.md")
	if detail == nil {
		t.Fatal("loadArtifactDetailLocal returned nil")
	}

	if _, ok := detail.FileContents["RULE.md"]; !ok {
		t.Error("FileContents missing RULE.md")
	}
	if _, ok := detail.FileContents["__rendered__RULE.md"]; !ok {
		t.Error("FileContents missing __rendered__RULE.md")
	}
	if detail.Docs == "" {
		t.Error("Docs is empty")
	}
}

func setupTestProfileDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	profileDir := filepath.Join(dir, "profiles", "test-profile")
	if err := os.MkdirAll(profileDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profileDir, "test-profile.md"), []byte("---\ndescription: A test profile\ntags: category:test\n---\n# Test Profile\n\nDoes testing."), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profileDir, "CHANGELOG.md"), []byte("# Changelog\n\n## [1.0.0] - 2025-06-01\n\n- Initial release\n"), 0644); err != nil {
		t.Fatal(err)
	}

	versionsDir := filepath.Join(dir, "web", "static")
	if err := os.MkdirAll(versionsDir, 0755); err != nil {
		t.Fatal(err)
	}
	versionsJSON := `{
  "skills": {},
  "rules": {},
  "profiles": {
    "test-profile": {
      "version": "1.0.0",
      "description": "A test profile",
      "tags": "category:test"
    }
  }
}`
	if err := os.WriteFile(filepath.Join(versionsDir, "versions.json"), []byte(versionsJSON), 0644); err != nil {
		t.Fatal(err)
	}

	return dir
}

func TestHandleProfilesRouting(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestProfileDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		path     string
		wantCode int
		wantBody string
	}{
		{name: "listing", path: "/profiles/", wantCode: 200},
		{name: "detail latest", path: "/profiles/test-profile", wantCode: 200},
		{name: "detail specific version", path: "/profiles/test-profile/1.0.0", wantCode: 200},
		{name: "raw file", path: "/profiles/test-profile/1.0.0/raw", wantCode: 200, wantBody: "# Test Profile"},
		{name: "unknown profile", path: "/profiles/no-such-profile", wantCode: 404},
		{name: "unknown version", path: "/profiles/test-profile/9.9.9", wantCode: 404},
		{name: "archive", path: "/profiles/test-profile/archive", wantCode: 200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			rec := httptest.NewRecorder()
			handleProfiles(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("handleProfiles(%s) status = %d, want %d", tt.path, rec.Code, tt.wantCode)
			}
			if tt.wantBody != "" {
				body := rec.Body.String()
				if !strings.Contains(body, tt.wantBody) {
					t.Errorf("handleProfiles(%s) body missing %q", tt.path, tt.wantBody)
				}
			}
		})
	}
}

func TestLoadArtifactDetailLocalRationale(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	dir := t.TempDir()
	skillDir := filepath.Join(dir, "skills", "test-skill")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Test\n\nBody."), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "RATIONALE.md"), []byte("# Rationale\n\nWhy we did it."), 0644); err != nil {
		t.Fatal(err)
	}

	versionsDir := filepath.Join(dir, "web", "static")
	if err := os.MkdirAll(versionsDir, 0755); err != nil {
		t.Fatal(err)
	}
	versionsJSON := `{"skills":{"test-skill":{"version":"1.0.0","description":"Test","tags":""}},"rules":{},"profiles":{}}`
	if err := os.WriteFile(filepath.Join(versionsDir, "versions.json"), []byte(versionsJSON), 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	detail := loadArtifactDetailLocal("skills", "test-skill", "1.0.0", "SKILL.md")
	if detail == nil {
		t.Fatal("loadArtifactDetailLocal returned nil")
	}
	if detail.Rationale == "" {
		t.Error("loadArtifactDetailLocal() Rationale is empty, want rendered content")
	}
	// RATIONALE.md should NOT be in the Files list (excluded from Files tab)
	for _, f := range detail.Files {
		if f == "RATIONALE.md" {
			t.Error("loadArtifactDetailLocal() Files contains RATIONALE.md, should be excluded")
		}
	}
}

func TestHandleCatalog(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestSkillDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/catalog/", nil)
	rec := httptest.NewRecorder()
	handleCatalog(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("handleCatalog(/catalog/) status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	wantStrings := []string{
		"catalog-page",
		"catalog-input",
		"catalog-results",
	}
	for _, want := range wantStrings {
		if !strings.Contains(body, want) {
			t.Errorf("handleCatalog(/catalog/) body missing %q", want)
		}
	}
}

func TestSkillsListingTagLinks(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestSkillDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/skills/", nil)
	rec := httptest.NewRecorder()
	handleSkills(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("handleSkills(/skills/) status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	// Tags should be links to catalog
	if !strings.Contains(body, `/catalog/?q=category:test`) {
		preview := body
		if len(preview) > 500 {
			preview = preview[:500]
		}
		t.Errorf("handleSkills(/skills/) body missing tag link to catalog, got: %s", preview)
	}
}

func TestSkillDetailTagLinks(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	testDir := setupTestSkillDir(t)
	if err := os.Chdir(testDir); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/skills/test-skill/", nil)
	rec := httptest.NewRecorder()
	handleSkills(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("handleSkills(/skills/test-skill/) status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `/catalog/?q=category:test`) {
		t.Errorf("handleSkills(/skills/test-skill/) body missing tag link to catalog")
	}
}

func TestHandleStats(t *testing.T) {
	t.Run("empty state when no data files", func(t *testing.T) {
		origDir, _ := os.Getwd()
		tmpDir := t.TempDir()
		os.Chdir(tmpDir)
		defer os.Chdir(origDir)

		req := httptest.NewRequest("GET", "/stats/", nil)
		rec := httptest.NewRecorder()
		handleStats(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("handleStats() status = %d, want %d", rec.Code, http.StatusOK)
		}
		if !strings.Contains(rec.Body.String(), "make stats") {
			t.Error("handleStats() empty state should mention 'make stats'")
		}
	})

	t.Run("renders tables with data", func(t *testing.T) {
		origDir, _ := os.Getwd()
		tmpDir := t.TempDir()
		os.Chdir(tmpDir)
		defer os.Chdir(origDir)

		os.MkdirAll(".local/stats", 0o755)
		os.WriteFile(".local/stats/download-events.json", []byte(`[
			{"artifact":"skills/create-adr","version":"1.0.0","source":"web","client":"browser","country":"FI","timestamp":"2026-06-10T00:00:00Z"},
			{"artifact":"skills/create-adr","version":"1.1.0","source":"mcp","client":"Kiro","country":"US","timestamp":"2026-06-11T00:00:00Z"},
			{"artifact":"rules/bash-style","version":"1.0.0","source":"web","client":"curl","country":"FI","timestamp":"2026-06-12T00:00:00Z"}
		]`), 0o644)

		req := httptest.NewRequest("GET", "/stats/", nil)
		rec := httptest.NewRecorder()
		handleStats(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("handleStats() status = %d, want %d", rec.Code, http.StatusOK)
		}
		body := rec.Body.String()
		for _, want := range []string{"skills/create-adr", "rules/bash-style", "browser", "Kiro", "FI", "US", "skills", "rules"} {
			if !strings.Contains(body, want) {
				t.Errorf("handleStats() body missing %q", want)
			}
		}
	})
}

func TestHandleStatsDetail(t *testing.T) {
	origDir, _ := os.Getwd()
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)
	defer os.Chdir(origDir)

	os.MkdirAll(".local/stats", 0o755)
	os.WriteFile(".local/stats/download-events.json", []byte(`[
		{"artifact":"skills/create-adr","version":"1.0.0","source":"web","client":"browser","country":"FI","timestamp":"2026-06-10T00:00:00Z"},
		{"artifact":"skills/create-adr","version":"1.1.0","source":"web","client":"Kiro","country":"US","timestamp":"2026-06-11T00:00:00Z"},
		{"artifact":"skills/create-adr","version":"1.10.0","source":"web","client":"Kiro","country":"US","timestamp":"2026-06-12T00:00:00Z"},
		{"artifact":"skills/create-adr","version":"1.9.0","source":"web","client":"Kiro","country":"US","timestamp":"2026-06-12T00:00:00Z"},
		{"artifact":"rules/bash-style","version":"1.0.0","source":"web","client":"curl","country":"FI","timestamp":"2026-06-12T00:00:00Z"}
	]`), 0o644)

	t.Run("filters by artifact", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/stats/detail?artifact=skills/create-adr", nil)
		rec := httptest.NewRecorder()
		handleStatsDetail(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("handleStatsDetail() status = %d, want %d", rec.Code, http.StatusOK)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "create-adr") {
			t.Error("handleStatsDetail() should contain artifact name")
		}
		if strings.Contains(body, "bash-style") {
			t.Error("handleStatsDetail() should not contain other artifacts")
		}
		// Newest first by number: 1.10.0 is newer than 1.9.0.
		if i, j := strings.Index(body, ">1.10.0<"), strings.Index(body, ">1.9.0<"); i < 0 || i > j {
			t.Errorf("versions not newest first: 1.10.0 at %d, 1.9.0 at %d", i, j)
		}
	})

	t.Run("filters by version", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/stats/detail?artifact=skills/create-adr&version=1.0.0", nil)
		rec := httptest.NewRecorder()
		handleStatsDetail(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("handleStatsDetail() status = %d, want %d", rec.Code, http.StatusOK)
		}
	})
}

func setupTestSkillDirWithBenchmarks(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	skillDir := filepath.Join(dir, "skills", "test-skill")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Test Skill\n\nA test."), 0644); err != nil {
		t.Fatal(err)
	}

	versionsDir := filepath.Join(dir, "web", "static")
	if err := os.MkdirAll(versionsDir, 0755); err != nil {
		t.Fatal(err)
	}
	versionsJSON := `{
  "skills": {
    "test-skill": {
      "version": "1.2.0",
      "description": "A test skill",
      "tags": "category:test",
      "models": {
        "claude-sonnet-4-20250514": {
          "label": "Sonnet 4.6",
          "effectiveness": 92,
          "scenarios": [{"name": "scenario-0", "description": "Basic test", "pass": true}]
        },
        "claude-opus-4-20250514": {
          "label": "Opus 4.6",
          "effectiveness": 96,
          "scenarios": [{"name": "scenario-0", "description": "Basic test", "pass": true}]
        }
      }
    }
  },
  "rules": {}
}`
	if err := os.WriteFile(filepath.Join(versionsDir, "versions.json"), []byte(versionsJSON), 0644); err != nil {
		t.Fatal(err)
	}

	return dir
}

func TestSkillsListingEffectiveness(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	t.Run("shows badge when data exists", func(t *testing.T) {
		testDir := setupTestSkillDirWithBenchmarks(t)
		if err := os.Chdir(testDir); err != nil {
			t.Fatal(err)
		}

		req := httptest.NewRequest("GET", "/skills/", nil)
		rec := httptest.NewRecorder()
		handleSkills(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "96%") {
			t.Error("listing missing best effectiveness score '96%'")
		}
		if !strings.Contains(body, "Opus 4.6") {
			t.Error("listing missing best model label 'Opus 4.6'")
		}
	})

	t.Run("omits badge when no data", func(t *testing.T) {
		testDir := setupTestSkillDir(t)
		if err := os.Chdir(testDir); err != nil {
			t.Fatal(err)
		}

		req := httptest.NewRequest("GET", "/skills/", nil)
		rec := httptest.NewRecorder()
		handleSkills(rec, req)

		body := rec.Body.String()
		if strings.Contains(body, "artifact-effectiveness") {
			t.Error("listing should not contain effectiveness badge without data")
		}
	})
}

func TestSkillDetailBenchmarksTab(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	t.Run("shows tab when data exists", func(t *testing.T) {
		testDir := setupTestSkillDirWithBenchmarks(t)
		if err := os.Chdir(testDir); err != nil {
			t.Fatal(err)
		}

		req := httptest.NewRequest("GET", "/skills/test-skill", nil)
		rec := httptest.NewRecorder()
		handleSkills(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "benchmarks") {
			t.Error("detail page missing benchmarks tab")
		}
		if !strings.Contains(body, "Sonnet 4.6") {
			t.Error("detail page missing model label")
		}
	})

	t.Run("hides tab when no data", func(t *testing.T) {
		testDir := setupTestSkillDir(t)
		if err := os.Chdir(testDir); err != nil {
			t.Fatal(err)
		}

		req := httptest.NewRequest("GET", "/skills/test-skill", nil)
		rec := httptest.NewRecorder()
		handleSkills(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, "panel-benchmarks") {
			t.Error("detail page should not have benchmarks panel without data")
		}
	})
}

// The skills list shows models in the same order on every load, and the
// newest model is the first of them.
func TestLoadArtifactListModelOrder(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "test")
	useFakeBucket(t, fakeBucket{"versions.json": `{"skills": {"s": {"version": "1.0.0",
	  "models": {"d": {"label": "D", "effectiveness": 80}, "b": {"label": "B", "effectiveness": 90},
	             "c": {"label": "C", "effectiveness": 90}, "a": {"label": "A", "effectiveness": 70}}}}}`})
	for range 20 {
		list := loadArtifactList(context.Background(), "skills")
		if len(list) != 1 {
			t.Fatalf("list = %+v", list)
		}
		var ids []string
		for _, m := range list[0].Models {
			ids = append(ids, m.ID)
		}
		if got := strings.Join(ids, ","); got != "a,b,c,d" || list[0].Newest.ID != "a" || list[0].Newest.Effectiveness != 70 {
			t.Fatalf("models %s, newest %s %d; want a,b,c,d and a 70", got, list[0].Newest.ID, list[0].Newest.Effectiveness)
		}
	}
}

// Fixed pages answer only at their own path, not at any path below it.
func TestFixedPagesExactPath(t *testing.T) {
	tests := []struct {
		handler http.HandlerFunc
		page    string
	}{
		{handleHome, "/"},
		{handleCatalog, "/catalog/"},
		{handleGettingStarted, "/getting-started/"},
		{handleDesignSystem, "/design-system/"},
	}
	for _, tt := range tests {
		for path, want := range map[string]int{tt.page: 200, tt.page + "x": 404, tt.page + "x/y": 404} {
			rec := httptest.NewRecorder()
			tt.handler(rec, httptest.NewRequest("GET", path, nil))
			if rec.Code != want {
				t.Errorf("GET %s = %d, want %d", path, rec.Code, want)
			}
		}
	}
}

func TestNewestModelFirst(t *testing.T) {
	tests := []struct {
		name string
		ids  []string
		want []string
	}{
		{"higher version first, whatever the separator",
			[]string{"claude-sonnet-4.6", "claude-sonnet-5-5"},
			[]string{"claude-sonnet-5-5", "claude-sonnet-4.6"}},
		{"a minor version counts",
			[]string{"claude-sonnet-4-5", "claude-sonnet-4.6"},
			[]string{"claude-sonnet-4.6", "claude-sonnet-4-5"}},
		{"numbers are compared as numbers, not text",
			[]string{"model-9", "model-10"},
			[]string{"model-10", "model-9"}},
		{"the same version is ordered by name",
			[]string{"claude-sonnet-5-5", "claude-opus-5-5"},
			[]string{"claude-opus-5-5", "claude-sonnet-5-5"}},
		{"IDs without numbers are ordered by name",
			[]string{"m-b", "m-a"},
			[]string{"m-a", "m-b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slices.SortedFunc(slices.Values(tt.ids), newestModelFirst)
			if !slices.Equal(got, tt.want) {
				t.Errorf("sorted %v with newestModelFirst = %v, want %v", tt.ids, got, tt.want)
			}
		})
	}
}

// The search reads the live index from /versions.json, not a copy built
// into the site.
func TestHandleVersionsJSON(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "test")
	index := `{"skills": {"s": {"version": "1.0.0"}}}`
	useFakeBucket(t, fakeBucket{"versions.json": index})
	rec := httptest.NewRecorder()
	handleVersionsJSON(rec, httptest.NewRequest("GET", "/versions.json", nil))
	if rec.Code != 200 || rec.Body.String() != index || rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("got %d %q %q, want 200, the bucket index and JSON", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}

	useFakeBucket(t, fakeBucket{})
	rec = httptest.NewRecorder()
	handleVersionsJSON(rec, httptest.NewRequest("GET", "/versions.json", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("no index: got %d, want 503", rec.Code)
	}
}

// A skill with a better score on an older model shows the newest model's
// score in the list and on the page.
func TestNewestModelShownOnBothPages(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "test")
	useFakeBucket(t, fakeBucket{"versions.json": `{"skills": {"s": {"version": "1.0.0",
	  "models": {"claude-sonnet-5-5": {"label": "Sonnet 5.5", "effectiveness": 100},
	             "claude-sonnet-5-6": {"label": "Sonnet 5.6", "effectiveness": 93}}}}}`})
	list := loadArtifactList(context.Background(), "skills")
	if len(list) != 1 || list[0].Newest.ID != "claude-sonnet-5-6" || list[0].Newest.Effectiveness != 93 {
		t.Fatalf("list = %+v, want newest claude-sonnet-5-6 with 93", list)
	}
	detail := &templates.ArtifactDetail{Version: "1.0.0"}
	info := versionindex.Artifact{Version: "1.0.0", Models: map[string]versionindex.Model{
		"claude-sonnet-5-5": {Label: "Sonnet 5.5", Effectiveness: 100},
		"claude-sonnet-5-6": {Label: "Sonnet 5.6", Effectiveness: 93},
	}}
	applyIndexScores(detail, info, "")
	if len(detail.Models) != 2 || detail.Models[0].ID != "claude-sonnet-5-6" || detail.Models[0].Effectiveness != 93 {
		t.Fatalf("page models = %+v, want claude-sonnet-5-6 with 93 first", detail.Models)
	}
}

// Equally new models: the one eval_model names comes first. Without it
// the order is by name.
func TestBenchmarkModelsEvalModelTie(t *testing.T) {
	models := map[string]versionindex.Model{"claude-opus-5-6": {}, "claude-sonnet-5-6": {}}
	first := func(eval string) string { return benchmarkModels(models, eval)[0].ID }
	if got := first("claude-sonnet-5-6"); got != "claude-sonnet-5-6" {
		t.Errorf("with eval_model first = %s, want claude-sonnet-5-6", got)
	}
	if got := first(""); got != "claude-opus-5-6" {
		t.Errorf("without eval_model first = %s, want claude-opus-5-6", got)
	}
}
