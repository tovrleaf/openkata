package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnapshotDir(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sub"), 0755)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0644)
	os.WriteFile(filepath.Join(dir, "sub/b.txt"), []byte("world"), 0644)

	snap, err := snapshotDir(dir)
	if err != nil {
		t.Fatalf("snapshotDir() error: %v", err)
	}
	if len(snap) != 2 {
		t.Fatalf("snapshotDir() got %d files, want 2", len(snap))
	}
	if snap["a.txt"] != "hello" {
		t.Errorf("snap[a.txt] = %q, want %q", snap["a.txt"], "hello")
	}
	if snap["sub/b.txt"] != "world" {
		t.Errorf("snap[sub/b.txt] = %q, want %q", snap["sub/b.txt"], "world")
	}
}

func TestSnapshotDirEmpty(t *testing.T) {
	dir := t.TempDir()
	snap, err := snapshotDir(dir)
	if err != nil {
		t.Fatalf("snapshotDir() error: %v", err)
	}
	if len(snap) != 0 {
		t.Errorf("snapshotDir() got %d files, want 0", len(snap))
	}
}

func TestComputeDiff(t *testing.T) {
	before := map[string]string{
		"keep.txt":    "same",
		"modify.txt":  "old",
		"deleted.txt": "gone",
	}
	after := map[string]string{
		"keep.txt":   "same",
		"modify.txt": "new",
		"added.txt":  "fresh",
	}

	diff := computeDiff(before, after)

	if len(diff.Added) != 1 || diff.Added[0].Path != "added.txt" {
		t.Errorf("Added = %v, want [added.txt]", diff.Added)
	}
	if diff.Added[0].Content != "fresh" {
		t.Errorf("Added[0].Content = %q, want %q", diff.Added[0].Content, "fresh")
	}

	if len(diff.Modified) != 1 || diff.Modified[0].Path != "modify.txt" {
		t.Errorf("Modified = %v, want [modify.txt]", diff.Modified)
	}
	if diff.Modified[0].Content != "new" {
		t.Errorf("Modified[0].Content = %q, want %q", diff.Modified[0].Content, "new")
	}

	if len(diff.Deleted) != 1 || diff.Deleted[0] != "deleted.txt" {
		t.Errorf("Deleted = %v, want [deleted.txt]", diff.Deleted)
	}
}

func TestComputeDiffNoChanges(t *testing.T) {
	snap := map[string]string{"a.txt": "content"}
	diff := computeDiff(snap, snap)

	if len(diff.Added) != 0 || len(diff.Modified) != 0 || len(diff.Deleted) != 0 {
		t.Errorf("expected no changes, got added=%d modified=%d deleted=%d",
			len(diff.Added), len(diff.Modified), len(diff.Deleted))
	}
}

func TestFormatDiffForJudge(t *testing.T) {
	diff := DiffSummary{
		Added:    []FileEntry{{Path: "new.md", Content: "# New"}},
		Modified: []FileEntry{{Path: "old.md", Content: "# Updated"}},
		Deleted:  []string{"removed.txt"},
	}

	result := formatDiffForJudge("agent output here", diff)

	if !strings.Contains(result, "## Agent Output") {
		t.Error("missing Agent Output section")
	}
	if !strings.Contains(result, "agent output here") {
		t.Error("missing agent stdout")
	}
	if !strings.Contains(result, "### Added Files") {
		t.Error("missing Added Files section")
	}
	if !strings.Contains(result, "new.md") {
		t.Error("missing added file name")
	}
	if !strings.Contains(result, "### Modified Files") {
		t.Error("missing Modified Files section")
	}
	if !strings.Contains(result, "### Deleted Files") {
		t.Error("missing Deleted Files section")
	}
	if !strings.Contains(result, "removed.txt") {
		t.Error("missing deleted file name")
	}
}

func TestFormatDiffForJudgeEmpty(t *testing.T) {
	diff := DiffSummary{}
	result := formatDiffForJudge("output", diff)

	if !strings.Contains(result, "## Agent Output") {
		t.Error("missing Agent Output header")
	}
	if strings.Contains(result, "### Added") {
		t.Error("should not contain Added section when empty")
	}
}

func TestUnifiedDiff(t *testing.T) {
	ten := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n"
	tests := []struct {
		name, before, after, want string
	}{
		{"unchanged", ten, ten, ""},
		{
			"changed line",
			ten,
			strings.Replace(ten, "5\n", "five\n", 1),
			"--- a/f\n+++ b/f\n@@ -2,7 +2,7 @@\n 2\n 3\n 4\n-5\n+five\n 6\n 7\n 8\n",
		},
		{
			"added at end",
			"a\nb\n",
			"a\nb\nc\nd\n",
			"--- a/f\n+++ b/f\n@@ -1,2 +1,4 @@\n a\n b\n+c\n+d\n",
		},
		{
			"no final line break",
			"a\nb",
			"a\nc",
			"--- a/f\n+++ b/f\n@@ -1,2 +1,2 @@\n a\n-b\n\\ No newline at end of file\n+c\n\\ No newline at end of file\n",
		},
		{
			"final line break added",
			"a",
			"a\n",
			"--- a/f\n+++ b/f\n@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+a\n",
		},
		{
			"two far changes make two hunks",
			ten + ten,
			"1\ntwo\n3\n4\n5\n6\n7\n8\n9\n10\n1\n2\n3\n4\n5\n6\n7\n8\nnine\n10\n",
			"--- a/f\n+++ b/f\n@@ -1,5 +1,5 @@\n 1\n-2\n+two\n 3\n 4\n 5\n@@ -16,5 +16,5 @@\n 6\n 7\n 8\n-9\n+nine\n 10\n",
		},
		{
			"from empty",
			"",
			"x\n",
			"--- a/f\n+++ b/f\n@@ -0,0 +1 @@\n+x\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := unifiedDiff("f", tt.before, tt.after); got != tt.want {
				t.Errorf("unifiedDiff(%q, %q) =\n%s\nwant\n%s", tt.before, tt.after, got, tt.want)
			}
		})
	}
}

func TestFormatDiffForJudgeShowsDiffAndContents(t *testing.T) {
	diff := computeDiff(map[string]string{"a.md": "keep\nold\n"}, map[string]string{"a.md": "keep\nnew\n"})
	got := formatDiffForJudge("out", diff)
	for _, want := range []string{"-old\n+new\n", "New contents:\n```\nkeep\nnew\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("formatDiffForJudge() =\n%s\nwant it to hold %q", got, want)
		}
	}
	if strings.Index(got, "-old") > strings.Index(got, "New contents:") {
		t.Errorf("formatDiffForJudge() shows the contents before the diff")
	}
}
