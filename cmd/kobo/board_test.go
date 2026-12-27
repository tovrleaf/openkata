package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/board"
	"github.com/tovrleaf/openkata/internal/board/boardtest"
	"github.com/tovrleaf/openkata/internal/factory"
)

type fakeHistory struct {
	dir, text string
	pr        *factory.PR
	branch    string
	started   string
	worktree  string
}

func (f fakeHistory) Worktree(string) string { return f.worktree }
func (f fakeHistory) Spec(string) (string, string, error) {
	if f.text == "" {
		return "", "", errors.New("specs/0009-x has no spec.md or brief.md")
	}
	return f.dir, f.text, nil
}
func (f fakeHistory) Started(string) string { return f.started }
func (f fakeHistory) MergedPR(string) (*factory.PR, string, error) {
	return f.pr, f.branch, nil
}
func (f fakeHistory) PR(int) (*factory.PR, string, error) { return f.pr, f.branch, nil }

func TestBoardAddDone(t *testing.T) {
	h := fakeHistory{
		dir:     "specs/0043-thing",
		text:    "---\nstatus: Done\ndepth: Shallow\n---\n\n# Thing\n",
		pr:      &factory.PR{Number: 5, State: "MERGED", URL: "https://x/pull/5", MergedAt: "2026-12-01T10:00:00Z"},
		branch:  "feat/0043-thing",
		started: "2026-11-20",
	}
	b, out := &boardtest.Fake{}, &bytes.Buffer{}
	if err := boardAdd(b, h, "0043", 0, false, out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if len(b.Cards) != 1 {
		t.Fatalf("cards = %d", len(b.Cards))
	}
	c := b.Cards[0]
	if c.Title != "0043 · Thing" || c.Status != "Done" ||
		*c.Fields["Depth"].Option != "Quick" ||
		*c.Fields["Merged"].Date != "2026-12-01" ||
		*c.Fields["Start date"].Date != "2026-11-20" ||
		*c.Fields["Pull request"].Text != "https://x/pull/5" ||
		*c.Fields["Branch"].Text != "feat/0043-thing" {
		t.Errorf("card = %+v", c)
	}
}

func TestBoardAddDraftIsBacklog(t *testing.T) {
	h := fakeHistory{dir: "specs/0050-idea", text: "---\nstatus: Draft\ndepth: Standard\n---\n# Idea\n"}
	b := &boardtest.Fake{}
	if err := boardAdd(b, h, "0050", 0, false, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	c := b.Cards[0]
	if c.Status != "Backlog" || c.Fields["Pull request"].Text != nil || c.Fields["Merged"].Date != nil {
		t.Errorf("card = %+v", c)
	}
}

func TestBoardAddWithdrawn(t *testing.T) {
	h := fakeHistory{dir: "specs/0022-old", text: "---\nstatus: Withdrawn\ndepth: Standard\n---\n# Old\n\nWithdrawn 2026-01-01: not needed.\n"}
	b := &boardtest.Fake{}
	if err := boardAdd(b, h, "0022", 0, false, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	c := b.Cards[0]
	if !c.Archived || c.Status != "" || c.Body == nil || *c.Body != "Withdrawn 2026-01-01: not needed." {
		t.Errorf("card = %+v", c)
	}
}

func TestBoardAddDryRun(t *testing.T) {
	h := fakeHistory{dir: "specs/0050-idea", text: "---\nstatus: Draft\ndepth: Deep\n---\n# Idea\n"}
	b, out := &boardtest.Fake{}, &bytes.Buffer{}
	if err := boardAdd(b, h, "0050", 0, true, out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if b.Writes != 0 || len(b.Cards) != 0 {
		t.Errorf("writes = %d", b.Writes)
	}
	for _, want := range []string{"Status: Backlog\n", "Depth: Deep\n", "Spec: 50\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("out = %q, want %q", out, want)
		}
	}
}

func TestBoardAddRefuses(t *testing.T) {
	n := 43.0
	b := &boardtest.Fake{Cards: []board.Item{{ID: "i1", Card: board.Card{
		Fields: map[string]board.Value{"Spec": {Number: &n}}}}}}
	h := fakeHistory{dir: "specs/0043-thing", text: "---\nstatus: Done\n---\n# T\n"}
	err := boardAdd(b, h, "0043", 0, false, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "already has a card") || b.Writes != 0 {
		t.Errorf("err = %v, writes = %d", err, b.Writes)
	}
	err = boardAdd(&boardtest.Fake{}, fakeHistory{}, "0009", 0, false, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "no spec.md") {
		t.Errorf("err = %v", err)
	}
}

func TestGitHistorySpec(t *testing.T) {
	dir := t.TempDir()
	git := func(date string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=T", "-c", "user.email=t@example.com",
			"-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null"}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+date+"T12:00:00Z")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	add := func(date, name, text string) {
		t.Helper()
		path := filepath.Join(dir, "specs", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		git(date, "add", ".")
		git(date, "commit", "-qm", "add "+name)
	}
	git("2026-05-01", "init", "-q", "-b", "main")
	add("2026-05-10", "0005-quick/brief.md", "---\nstatus: Done\ndepth: Quick\n---\n\n# Quick Thing\n")
	add("2026-06-01", "0006-both/brief.md", "the idea\n")
	add("2026-06-02", "0006-both/spec.md", "---\nstatus: Draft\ndepth: Standard\n---\n\n# Both\n")
	add("2026-06-03", "0007-none/notes.md", "notes\n")

	h := gitHistory{dir}
	for _, tt := range []struct{ num, dir, title, status, depth, started string }{
		{"0005", "specs/0005-quick", "Quick Thing", "Done", "Quick", "2026-05-10"},
		{"0006", "specs/0006-both", "Both", "Draft", "Standard", "2026-06-02"},
	} {
		d, text, err := h.Spec(tt.num)
		if err != nil {
			t.Errorf("Spec(%s): %v", tt.num, err)
			continue
		}
		s := parseSpec(d, tt.num, text)
		if d != tt.dir || s.Title != tt.title || s.Status != tt.status || s.Depth != tt.depth {
			t.Errorf("Spec(%s) = %+v", tt.num, s)
		}
		if got := h.Started(d); got != tt.started {
			t.Errorf("Started(%s) = %q, want %q", d, got, tt.started)
		}
	}
	_, _, err := h.Spec("0007")
	if err == nil || !strings.Contains(err.Error(), "no spec.md or brief.md") {
		t.Errorf("err = %v", err)
	}
}

// numberedWorktree makes a repository on a numbered branch with a spec.
func numberedWorktree(t *testing.T) string {
	t.Helper()
	fakeGH(t)
	dir := boardRepo(t, false)
	if out, err := exec.Command("git", "-C", dir, "checkout", "-q", "-b", "feat/0099-demo").CombinedOutput(); err != nil {
		t.Fatalf("git: %v: %s", err, out)
	}
	spec := filepath.Join(dir, "specs", "0099-demo")
	if err := os.MkdirAll(spec, 0o755); err != nil {
		t.Fatal(err)
	}
	text := "---\nstatus: Draft\ndepth: Standard\n---\n\n# Demo\n"
	if err := os.WriteFile(filepath.Join(spec, "spec.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// failCreate is a board whose Create fails.
type failCreate struct{ boardtest.Fake }

func (f *failCreate) Create(context.Context, string, string) (string, error) {
	return "", errors.New("no option for Depth")
}

func TestBoardAddWorktreeDryRun(t *testing.T) {
	h := fakeHistory{worktree: numberedWorktree(t)}
	b, out := &boardtest.Fake{}, &bytes.Buffer{}
	if err := boardAdd(b, h, "0099", 0, true, out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Title: 0099 · Demo") || len(b.Cards) != 0 {
		t.Errorf("out = %q, cards = %d", out, len(b.Cards))
	}
}

func TestBoardAddWorktreeAdds(t *testing.T) {
	h := fakeHistory{worktree: numberedWorktree(t)}
	b, out := &boardtest.Fake{}, &bytes.Buffer{}
	if err := boardAdd(b, h, "0099", 0, false, out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if len(b.Cards) != 1 || !strings.HasPrefix(out.String(), "Added") {
		t.Errorf("out = %q, cards = %d", out, len(b.Cards))
	}
}

func TestBoardAddWorktreeFailureIsAnError(t *testing.T) {
	h := fakeHistory{worktree: numberedWorktree(t)}
	err := boardAdd(&failCreate{}, h, "0099", 0, false, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "Depth") {
		t.Errorf("err = %v", err)
	}
}

func TestBoardAddFlagAfterNumber(t *testing.T) {
	t.Chdir(boardRepo(t, false))
	for _, args := range [][]string{
		{"add", "0043", "--dry-run"},
		{"add", "--dry-run", "0043"},
		{"add", "0043", "--pr", "7"},
	} {
		// Past parsing, the run stops at the missing board: exit 1.
		if code := runBoard(args, &bytes.Buffer{}, &bytes.Buffer{}); code != 1 {
			t.Errorf("runBoard(%v) = %d, want 1", args, code)
		}
	}
	for _, args := range [][]string{{"add", "0043", "0044"}, {"add", "--dry-run"}, {"add", "43"}} {
		if code := runBoard(args, &bytes.Buffer{}, &bytes.Buffer{}); code != 2 {
			t.Errorf("runBoard(%v) = %d, want 2", args, code)
		}
	}
}
