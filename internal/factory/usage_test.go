package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

func TestUsageTotals(t *testing.T) {
	jobs := []Job{
		{Role: "builder", Seconds: 10, Tokens: sandbox.Tokens{Input: 1, Output: 2, CacheWrite: 3, CacheRead: 4}, Cost: 1,
			Models: map[string]sandbox.ModelUsage{"claude-opus-5-5": {Tokens: sandbox.Tokens{Input: 1}, Cost: 1}}},
		{Role: "builder", Seconds: 5.5, Tokens: sandbox.Tokens{Output: 10}, Cost: 2,
			Models: map[string]sandbox.ModelUsage{"claude-opus-5-5": {Cost: 2}}},
		{Role: "eval", Seconds: 1, Tokens: sandbox.Tokens{Input: 100}},
	}
	u := ComputeUsage(47, jobs)
	if u.Jobs != 3 || u.Seconds != 16.5 || u.Cost != 3 || u.Tokens.Input != 101 || u.Tokens.Output != 12 {
		t.Errorf("totals: %+v", u)
	}
	if r := u.Roles["builder"]; r.Jobs != 2 || r.Cost != 3 || r.Tokens.Output != 12 {
		t.Errorf("builder: %+v", r)
	}
	if m := u.Models["claude-opus-5-5"]; m.Cost != 3 || m.Tokens.Input != 1 {
		t.Errorf("opus: %+v", m)
	}
	if len(u.Notes) != 3 {
		t.Errorf("notes: %v", u.Notes)
	}
}

func TestModelsText(t *testing.T) {
	u := Usage{Models: map[string]ModelFigures{
		"claude-sonnet-5-5":        {Cost: 3.6},
		"claude-opus-5-5-20260101": {Cost: 6.4},
	}}
	if got, want := ModelsText(u), "Opus 5.5 64% · Sonnet 5.5 36%"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	u = Usage{Models: map[string]ModelFigures{
		"claude-haiku-5-5":  {Tokens: UsageTokens{Input: 1}},
		"claude-sonnet-5-5": {Tokens: UsageTokens{Input: 3}},
	}}
	if got, want := ModelsText(u), "Sonnet 5.5 75% · Haiku 5.5 25%"; got != want {
		t.Errorf("tokens: got %q, want %q", got, want)
	}
	if got := ModelsText(Usage{}); got != "" {
		t.Errorf("empty: %q", got)
	}
}

func TestCommitUsage(t *testing.T) {
	root := mainRepo(t)
	git(t, root, "config", "user.name", "t")
	git(t, root, "config", "user.email", "t@t")
	git(t, root, "config", "commit.gpgsign", "false")
	spec := "specs/0047-kobo-board"
	if err := os.MkdirAll(filepath.Join(root, spec), 0o755); err != nil {
		t.Fatal(err)
	}
	state := t.TempDir()
	if err := AddJob(state, Job{Role: "builder", Seconds: 2, Cost: 1}); err != nil {
		t.Fatal(err)
	}
	// An unrelated staged-away change must stay out of the commit.
	os.WriteFile(filepath.Join(root, "other.txt"), []byte("x"), 0o644)
	git(t, root, "add", "other.txt")

	if err := CommitUsage(root, spec, state); err != nil {
		t.Fatal(err)
	}
	if got := git(t, root, "log", "-1", "--format=%s"); got != "chore(specs): record the usage of 0047" {
		t.Errorf("subject %q", got)
	}
	if got := git(t, root, "show", "--name-only", "--format=", "HEAD"); got != spec+"/usage.json" {
		t.Errorf("files %q", got)
	}
	if !strings.Contains(git(t, root, "status", "--porcelain"), "A  other.txt") {
		t.Error("other.txt not left staged")
	}
	head := git(t, root, "rev-parse", "HEAD")
	if err := CommitUsage(root, spec, state); err != nil {
		t.Fatal(err)
	}
	if git(t, root, "rev-parse", "HEAD") != head {
		t.Error("committed an unchanged file")
	}
}

func TestModelNameEmptyParts(t *testing.T) {
	for id, want := range map[string]string{
		"":              "",
		"claude--x":     "X",
		"claude-opus-5": "Opus 5",
	} {
		if got := modelName(id); got != want {
			t.Errorf("modelName(%q) = %q, want %q", id, got, want)
		}
	}
}
