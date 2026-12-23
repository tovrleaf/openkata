package main

import (
	"io"

	"github.com/tovrleaf/openkata/internal/board"
	"github.com/tovrleaf/openkata/internal/board/boardtest"
	"github.com/tovrleaf/openkata/internal/factory"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunNewWithoutHerdr(t *testing.T) {
	t.Setenv("HC_TERMINAL_ID", "")
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	settings := "factory:\n  roles:\n    planner: { model: claude-planner-1 }\n"
	if err := os.WriteFile(filepath.Join(dir, "openkata.yaml"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"add", "openkata.yaml"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "chore: start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	t.Chdir(dir)
	var out, errOut strings.Builder
	if code := runNew([]string{"--slug", "demo", "Add", "a", "demo"}, &out, &errOut); code != 0 {
		t.Fatalf("runNew() = %d, stderr %q", code, errOut.String())
	}
	for _, want := range []string{
		"Work item feature/demo in " + filepath.Join(dir, ".worktrees", "demo"),
		"Start planning with:\n  cd " + filepath.Join(dir, ".worktrees", "demo") + ` && claude --model claude-planner-1 "$(cat `,
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("stdout = %q, want %q", out.String(), want)
		}
	}
}

func TestShellQuote(t *testing.T) {
	for in, want := range map[string]string{"/a/b-c.md": "/a/b-c.md", "/a b": "'/a b'", "it's": `'it'\''s'`} {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

// cardRepo makes a repository with a board and a fake board of cards.
func cardRepo(t *testing.T, withBoard bool, cards ...board.Item) string {
	t.Helper()
	dir := boardRepo(t, withBoard)
	for _, args := range [][]string{
		{"checkout", "-q", "-b", "main"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "chore: start"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	f := &boardtest.Fake{Cards: cards}
	old := newBoard
	newBoard = func(string, io.Writer) board.Client { return f }
	t.Cleanup(func() { newBoard = old })
	t.Setenv("HC_TERMINAL_ID", "")
	t.Chdir(dir)
	return dir
}

func TestRunNewCard(t *testing.T) {
	body := "Show cards."
	dir := cardRepo(t, true,
		board.Item{ID: "c1", Card: board.Card{Title: "Add Dark Mode", Body: &body, Status: "Backlog"}},
		board.Item{ID: "c2", Card: board.Card{Title: "Other", Status: "Backlog"}},
		board.Item{ID: "c3", Card: board.Card{Title: "Dark done", Status: "Done"}})
	var out, errOut strings.Builder
	if code := runNew([]string{"--card", "dark MODE"}, &out, &errOut); code != 0 {
		t.Fatalf("runNew() = %d, stderr %q", code, errOut.String())
	}
	wt := filepath.Join(dir, ".worktrees", "add-dark-mode")
	state, err := factory.StateDir(wt)
	if err != nil {
		t.Fatal(err)
	}
	id, err := os.ReadFile(filepath.Join(state, "card"))
	if err != nil || strings.TrimSpace(string(id)) != "c1" {
		t.Errorf("card = %q, %v", id, err)
	}
	brief, _ := os.ReadFile(filepath.Join(state, "brief.md"))
	if !strings.Contains(string(brief), "Add Dark Mode\n\nShow cards.") {
		t.Errorf("brief = %q", brief)
	}
}

func TestRunNewCardNoMatch(t *testing.T) {
	for name, words := range map[string]string{"none": "zzz", "several": "d"} {
		t.Run(name, func(t *testing.T) {
			dir := cardRepo(t, true,
				board.Item{ID: "c1", Card: board.Card{Title: "Add dark", Status: "Backlog"}},
				board.Item{ID: "c2", Card: board.Card{Title: "Add day", Status: "Backlog"}})
			var out, errOut strings.Builder
			if code := runNew([]string{"--card", words}, &out, &errOut); code == 0 {
				t.Fatal("runNew() = 0, want failure")
			}
			if name == "several" && !strings.Contains(errOut.String(), "Add day") {
				t.Errorf("stderr = %q, want the list", errOut.String())
			}
			if _, err := os.Stat(filepath.Join(dir, ".worktrees")); err == nil {
				t.Error("a worktree was made")
			}
		})
	}
}

func TestRunNewCardNoBoard(t *testing.T) {
	cardRepo(t, false)
	var out, errOut strings.Builder
	if code := runNew([]string{"--card", "x"}, &out, &errOut); code == 0 {
		t.Fatal("runNew() = 0, want failure")
	}
	if !strings.Contains(errOut.String(), "factory.board is not set") {
		t.Errorf("stderr = %q", errOut.String())
	}
}
