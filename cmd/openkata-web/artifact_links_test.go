package main

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const linksIndex = `{"skills": {"create-adr": {"version": "1.0.0"}},
  "rules": {"bash-style": {"version": "1.0.0"}},
  "profiles": {"spec-planner": {"version": "1.0.0"}}}`

var wantLinks = map[string]string{
	"create-adr":   "/skills/create-adr/",
	"bash-style":   "/rules/bash-style/",
	"spec-planner": "/profiles/spec-planner/",
}

func TestBuildArtifactLinksLocal(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "")
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "web/static"), 0755)
	os.WriteFile(filepath.Join(dir, "web/static/versions.json"), []byte(linksIndex), 0644)
	t.Chdir(dir)
	if got := buildArtifactLinks(context.Background()); !maps.Equal(got, wantLinks) {
		t.Errorf("links = %v, want %v", got, wantLinks)
	}
}

// In Lambda there is no web/static on disk, so the links come from the
// bucket's index. A failed read must not turn linking off for the life
// of the instance.
func TestArtifactLinksLambda(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "test")
	t.Chdir(t.TempDir())
	withArtifactLinks(t, nil)

	useFakeBucket(t, fakeBucket{})
	if got := renderMarkdownFull([]byte("Use create-adr.")); strings.Contains(got, "<a ") {
		t.Fatalf("no index: got a link: %s", got)
	}
	useFakeBucket(t, fakeBucket{"versions.json": linksIndex})
	got := renderMarkdownFull([]byte("Use create-adr."))
	if !strings.Contains(got, `<a href="/skills/create-adr/" class="artifact-link">create-adr</a>`) {
		t.Errorf("after the index appears: %s", got)
	}
}

// A name inside a longer word is skipped, and a later whole-word use in
// the same text is still linked.
func TestLinkSegmentSkipsPartOfWord(t *testing.T) {
	links := map[string]string{"create-adr": "/skills/create-adr/"}
	got := linkSegment("my_create-adr, then create-adr.", []string{"create-adr"}, links, "")
	want := `my_create-adr, then <a href="/skills/create-adr/" class="artifact-link">create-adr</a>.`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
