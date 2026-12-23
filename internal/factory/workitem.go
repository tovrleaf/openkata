// Package factory runs a work item from idea to pull request: the
// branch and its worktree, spec numbers, the plan in tasks.md, the run
// state and the status of every work item. See specs/0038-kobo.
package factory

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tovrleaf/openkata/internal/board"
)

// exitCode is the exit status of a command that ran and failed, or -1
// when it did not run.
func exitCode(err error) int {
	var e *exec.ExitError
	if errors.As(err, &e) {
		return e.ExitCode()
	}
	return -1
}

// Git runs git in Dir.
type Git struct{ Dir string }

// Run runs git with args and returns its output without the trailing
// newline. A failure's error holds git's message.
func (g Git) Run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.Dir
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(errOut.String()))
	}
	return strings.TrimRight(out.String(), "\n"), nil
}

// WorkItem is one branch in its own worktree.
type WorkItem struct {
	Branch string // feature/<slug>
	Slug   string
	Dir    string // the worktree, <root>/.worktrees/<slug>
	Brief  string // the brief file, in the worktree's state folder
}

// slugWords is how many words of the idea make its slug.
const slugWords = 5

var (
	slugOK  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	nonWord = regexp.MustCompile(`[^a-z0-9]+`)
)

// Slug makes a branch-name slug from the first words of idea: lowercase
// letters and digits joined by hyphens, at most 40 characters.
func Slug(idea string) string {
	// "server's" becomes "servers", not "server-s".
	idea = strings.NewReplacer("'", "", "’", "").Replace(strings.ToLower(idea))
	words := strings.Fields(nonWord.ReplaceAllString(idea, " "))
	if len(words) > slugWords {
		words = words[:slugWords]
	}
	s := strings.Join(words, "-")
	for len(s) > 40 {
		i := strings.LastIndex(s, "-")
		if i < 0 {
			s = s[:40]
			break
		}
		s = s[:i]
	}
	return s
}

// ErrInWorktree is returned when New runs inside a linked worktree.
var ErrInWorktree = errors.New("already in a worktree: run kobo new from the main checkout")

// StateDir returns the folder that holds the run state of the worktree
// at dir: kobo/ in its git folder. It is outside the tracked files and
// goes when the worktree goes.
func StateDir(dir string) (string, error) {
	gitDir, err := Git{dir}.Run("rev-parse", "--path-format=absolute", "--git-dir")
	if err != nil {
		return "", err
	}
	return filepath.Join(gitDir, "kobo"), nil
}

// Brief is the text a planning session starts with.
func Brief(idea string) string {
	return "Plan this work item. Read .agents/skills/kobo-plan/SKILL.md and\n" +
		"follow it.\n\nThe idea, in the user's words:\n\n" + strings.TrimSpace(idea) + "\n"
}

// New starts a work item from the main checkout that holds dir. It
// makes branch feature/<slug> and the worktree .worktrees/<slug> from
// main, and writes the brief to the worktree's state folder. An empty
// slug is made from the idea. It links in no ignored files.
func New(dir, idea, slug string) (WorkItem, error) {
	if strings.TrimSpace(idea) == "" {
		return WorkItem{}, errors.New("no idea: say what the work item is for")
	}
	g := Git{dir}
	gitDir, err := g.Run("rev-parse", "--path-format=absolute", "--git-dir")
	if err != nil {
		return WorkItem{}, err
	}
	common, err := g.Run("rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return WorkItem{}, err
	}
	if gitDir != common {
		return WorkItem{}, ErrInWorktree
	}
	root, err := g.Run("rev-parse", "--show-toplevel")
	if err != nil {
		return WorkItem{}, err
	}
	if slug == "" {
		slug = Slug(idea)
	}
	if !slugOK.MatchString(slug) {
		return WorkItem{}, fmt.Errorf("slug %q: use lowercase letters, digits and hyphens", slug)
	}
	w := WorkItem{Branch: "feature/" + slug, Slug: slug, Dir: filepath.Join(root, ".worktrees", slug)}
	if _, err := os.Lstat(w.Dir); err == nil {
		return WorkItem{}, fmt.Errorf("%s exists: pick another slug with --slug", w.Dir)
	}
	if _, err := g.Run("rev-parse", "-q", "--verify", "refs/heads/"+w.Branch); err == nil {
		return WorkItem{}, fmt.Errorf("branch %s exists: pick another slug with --slug", w.Branch)
	}
	if _, err := g.Run("worktree", "add", "-q", "-b", w.Branch, w.Dir, "main"); err != nil {
		return WorkItem{}, err
	}
	state, err := StateDir(w.Dir)
	if err != nil {
		return WorkItem{}, err
	}
	if err := os.MkdirAll(state, 0o755); err != nil {
		return WorkItem{}, err
	}
	w.Brief = filepath.Join(state, "brief.md")
	if err := os.WriteFile(w.Brief, []byte(Brief(idea)), 0o644); err != nil {
		return WorkItem{}, err
	}
	return w, nil
}

// FindCards returns the draft cards in Backlog whose title holds words,
// ignoring case.
func FindCards(ctx context.Context, c board.Client, words string) ([]board.Item, error) {
	items, err := c.Items(ctx)
	if err != nil {
		return nil, err
	}
	want := strings.ToLower(strings.TrimSpace(words))
	var found []board.Item
	for _, it := range items {
		if it.Status == "Backlog" && !it.Archived && !it.Linked && strings.Contains(strings.ToLower(it.Title), want) {
			found = append(found, it)
		}
	}
	return found, nil
}

// CardIdea is the idea of a work item that starts from a card: its
// title and its body.
func CardIdea(it board.Item) string {
	idea := it.Title
	if it.Body != nil && strings.TrimSpace(*it.Body) != "" {
		idea += "\n\n" + strings.TrimSpace(*it.Body)
	}
	return idea
}

// KeepCard writes the card ID to the state folder of the work item, so
// that the card follows the work item.
func KeepCard(w WorkItem, id string) error {
	state, err := StateDir(w.Dir)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(state, cardFile), []byte(id+"\n"), 0o644)
}

// topLevel returns the root folder of the worktree that holds dir.
func topLevel(dir string) (string, error) {
	return Git{dir}.Run("rev-parse", "--show-toplevel")
}

// samePath reports whether a and b name the same folder.
func samePath(a, b string) bool {
	if ra, err := filepath.EvalSymlinks(a); err == nil {
		a = ra
	}
	if rb, err := filepath.EvalSymlinks(b); err == nil {
		b = rb
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// MainCheckout reports whether dir is in the main checkout: the first
// worktree that git worktree list gives.
func MainCheckout(dir string) (bool, error) {
	list, err := Git{dir}.Run("worktree", "list", "--porcelain")
	if err != nil {
		return false, err
	}
	first, _, _ := strings.Cut(list, "\n")
	main := strings.TrimPrefix(first, "worktree ")
	top, err := topLevel(dir)
	if err != nil {
		return false, err
	}
	return samePath(main, top), nil
}
