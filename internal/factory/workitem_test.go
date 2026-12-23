package factory

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/board"
	"github.com/tovrleaf/openkata/internal/board/boardtest"
	"github.com/tovrleaf/openkata/internal/gittest"
)

func TestMain(m *testing.M) {
	gittest.Isolate()
	os.Exit(m.Run())
}

// git runs git in dir with a fixed identity, and fails the test on an
// error.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := Git{dir}.Run(append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// mainRepo makes a repository on main with one commit and returns it.
func mainRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	// Resolve /tmp links, so paths compare equal with git's.
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "chore: start")
	return dir
}

func TestSlug(t *testing.T) {
	for idea, want := range map[string]string{
		"Add a dark mode toggle":                                   "add-a-dark-mode-toggle",
		"Fix: the MCP server's 500 on /mcp, again! Soon":           "fix-the-mcp-servers-500",
		"  Évaluer   les skills  ":                                 "valuer-les-skills",
		"supercalifragilisticexpialidocious-and-even-longer-words": "supercalifragilisticexpialidocious-and",
	} {
		if got := Slug(idea); got != want {
			t.Errorf("Slug(%q) = %q, want %q", idea, got, want)
		}
	}
}

func TestNew(t *testing.T) {
	root := mainRepo(t)
	w, err := New(root, "Add a dark mode toggle", "")
	if err != nil {
		t.Fatal(err)
	}
	want := WorkItem{Branch: "feature/add-a-dark-mode-toggle", Slug: "add-a-dark-mode-toggle",
		Dir: filepath.Join(root, ".worktrees", "add-a-dark-mode-toggle")}
	if w.Branch != want.Branch || w.Slug != want.Slug || w.Dir != want.Dir {
		t.Errorf("New() = %+v, want %+v", w, want)
	}
	if got := git(t, w.Dir, "branch", "--show-current"); got != w.Branch {
		t.Errorf("worktree is on %q, want %q", got, w.Branch)
	}
	if git(t, w.Dir, "rev-parse", "HEAD") != git(t, root, "rev-parse", "main") {
		t.Error("the branch does not start at main")
	}
	// The brief is in the worktree's git folder, so git does not see it.
	if !strings.Contains(w.Brief, filepath.Join(".git", "worktrees", w.Slug, "kobo")) {
		t.Errorf("brief at %s, want it in the worktree's git folder", w.Brief)
	}
	data, err := os.ReadFile(w.Brief)
	if err != nil || !strings.Contains(string(data), "Add a dark mode toggle") || !strings.Contains(string(data), "kobo-plan") {
		t.Errorf("brief = %q, %v", data, err)
	}
	if out := git(t, w.Dir, "status", "--porcelain"); out != "" {
		t.Errorf("the worktree is not clean:\n%s", out)
	}
}

func TestNewWithSlug(t *testing.T) {
	root := mainRepo(t)
	w, err := New(root, "Add a dark mode toggle", "dark-mode")
	if err != nil {
		t.Fatal(err)
	}
	if w.Branch != "feature/dark-mode" {
		t.Errorf("branch = %q, want feature/dark-mode", w.Branch)
	}
}

func TestNewRefuses(t *testing.T) {
	root := mainRepo(t)
	w, err := New(root, "first idea", "first")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, dir, idea, slug, want string
	}{
		{"inside a worktree", w.Dir, "second idea", "second", ""},
		{"worktree exists", root, "first idea", "first", "exists"},
		{"no idea", root, "  ", "", "no idea"},
		{"bad slug", root, "idea", "Bad_Slug", "lowercase"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.dir, tt.idea, tt.slug)
			if err == nil {
				t.Fatal("New() succeeded")
			}
			if tt.want == "" && !errors.Is(err, ErrInWorktree) {
				t.Errorf("New() = %v, want ErrInWorktree", err)
			}
			if tt.want != "" && !strings.Contains(err.Error(), tt.want) {
				t.Errorf("New() = %v, want %q", err, tt.want)
			}
		})
	}

	// A branch left from an earlier work item blocks its slug too.
	git(t, root, "branch", "feature/taken")
	if _, err := New(root, "idea", "taken"); err == nil || !strings.Contains(err.Error(), "branch feature/taken exists") {
		t.Errorf("New() with a taken branch = %v", err)
	}
}

// A git failure is told apart from exit status 1: 128 contains the text
// "exit status 1", and was taken for a merge conflict.
func TestExitCode(t *testing.T) {
	_, err := Git{t.TempDir()}.Run("rev-parse", "HEAD")
	if got := exitCode(err); got != 128 {
		t.Errorf("exitCode(git outside a repository) = %d, want 128: %v", got, err)
	}
	repo := t.TempDir()
	git(t, repo, "init", "-q")
	_, err = Git{repo}.Run("check-ignore", "--no-index", "nothing")
	if got := exitCode(err); got != 1 {
		t.Errorf("exitCode(check-ignore that matches nothing) = %d, want 1: %v", got, err)
	}
	if got := exitCode(errors.New("exit status 1")); got != -1 {
		t.Errorf("exitCode(plain error) = %d, want -1", got)
	}
}

func TestFindCards(t *testing.T) {
	f := &boardtest.Fake{Cards: []board.Item{
		{ID: "1", Card: board.Card{Title: "Add Dark Mode", Status: "Backlog"}},
		{ID: "2", Card: board.Card{Title: "Dark done", Status: "Done"}},
		{ID: "3", Card: board.Card{Title: "Light", Status: "Backlog"}},
		{ID: "4", Linked: true, Card: board.Card{Title: "Dark issue", Status: "Backlog"}},
	}}
	got, err := FindCards(context.Background(), f, "dark")
	if err != nil || len(got) != 1 || got[0].ID != "1" {
		t.Errorf("FindCards = %v, %v", got, err)
	}
	body := "Why."
	if idea := CardIdea(board.Item{Card: board.Card{Title: "T", Body: &body}}); idea != "T\n\nWhy." {
		t.Errorf("CardIdea = %q", idea)
	}
}
