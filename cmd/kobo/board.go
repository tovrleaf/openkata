package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/tovrleaf/openkata/internal/board"
	"github.com/tovrleaf/openkata/internal/factory"
)

// history is where kobo board add finds what it knows about a spec.
type history interface {
	// Worktree returns the worktree of the open work item with this
	// number, or "".
	Worktree(num string) string
	// Spec returns the folder of the spec on main and the text of its
	// spec.md, or of brief.md when it has no spec.md. It fails when the
	// folder or both files are missing.
	Spec(num string) (dir, text string, err error)
	// Started returns the day of the commit that added dir/spec.md, or
	// dir/brief.md when spec.md was never added.
	Started(dir string) string
	// MergedPR returns the merged pull request whose branch matches
	// the number, and its branch, or nil.
	MergedPR(num string) (*factory.PR, string, error)
	// PR returns the pull request with this number and its branch.
	PR(n int) (*factory.PR, string, error)
}

// runBoard runs kobo board.
func runBoard(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "setup" {
		return runBoardSetup(args[1:], stdout, stderr)
	}
	if len(args) == 0 || args[0] != "add" {
		fmt.Fprintln(stderr, "Usage: kobo board add [--dry-run] [--pr N] NNNN\n"+
			"       kobo board setup [--dry-run]")
		return 2
	}
	fs := flag.NewFlagSet("kobo board add", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dry := fs.Bool("dry-run", false, "print the card and write nothing")
	pr := fs.Int("pr", 0, "the number of the pull request that built the spec")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: kobo board add [--dry-run] [--pr N] NNNN\n\n"+
			"Puts one spec on the board. It refuses a spec that has a card.")
		fs.PrintDefaults()
	}
	// Go's flag package stops at the first argument that is not a
	// flag, so parse again after the number to accept flags there.
	var pos []string
	rest := args[1:]
	for {
		if err := fs.Parse(rest); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			break
		}
		pos = append(pos, fs.Arg(0))
		rest = fs.Args()[1:]
	}
	if len(pos) != 1 || !regexp.MustCompile(`^\d{4}$`).MatchString(pos[0]) {
		fs.Usage()
		return 2
	}
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "kobo board: %v\n", err)
		return 1
	}
	root, err := factory.Git{Dir: wd}.Run("rev-parse", "--show-toplevel")
	if err != nil {
		fmt.Fprintf(stderr, "kobo board: %v\n", err)
		return 1
	}
	b := boardClient(root, stderr)
	if b == nil {
		fmt.Fprintln(stderr, "kobo board: factory.board is not set in openkata.yaml, or gh is missing")
		return 1
	}
	if err := boardAdd(b, gitHistory{root}, pos[0], *pr, *dry, stdout, stderr); err != nil {
		fmt.Fprintf(stderr, "kobo board: %v\n", err)
		return 1
	}
	return 0
}

// boardAdd puts the spec with this number on the board.
func boardAdd(b board.Client, h history, num string, pr int, dry bool, stdout, stderr io.Writer) error {
	ctx := context.Background()
	n, _ := strconv.Atoi(num)
	items, err := b.Items(ctx)
	if err != nil {
		return err
	}
	// found is a card left without its Spec, such as by a failed fill.
	found, hasCard := board.Find(items, n)
	if v, ok := found.Fields[factory.FieldSpec]; hasCard && ok && (v.Number != nil || v.Text != nil || v.Date != nil || v.Option != nil) {
		return fmt.Errorf("%s already has a card", num)
	}
	if wt := h.Worktree(num); wt != "" {
		if dry {
			card, err := factory.PreviewCard(wt, factory.GH{Dir: wt})
			if err != nil {
				return err
			}
			printCard(stdout, card)
			return nil
		}
		if err := factory.TrySyncCard(wt, b, factory.GH{Dir: wt}, true, stderr); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Added spec %s\n", num)
		return nil
	}
	dir, text, err := h.Spec(num)
	if err != nil {
		return err
	}
	spec := parseSpec(dir, num, text)
	var merged *factory.PR
	var branch string
	if pr != 0 {
		merged, branch, err = h.PR(pr)
	} else {
		merged, branch, err = h.MergedPR(num)
	}
	if err != nil {
		return err
	}
	phase := factory.PhasePlanning
	if spec.Status == "Done" || spec.Status == "Implementing" {
		phase = factory.PhaseMerged
	}
	card := factory.WantedCard(factory.ItemStatus{Branch: branch, Phase: phase, PR: merged},
		spec, "", nil, h.Started(dir))
	if branch == "" {
		delete(card.Fields, factory.FieldBranch)
	}
	switch spec.Status {
	case "Draft":
		card.Status = factory.StatusBacklog
	case "Withdrawn":
		card.Status = ""
	}
	if dry {
		printCard(stdout, card)
		return nil
	}
	if hasCard {
		if _, err := board.Sync(ctx, b, found.ID, card); err != nil {
			return err
		}
	} else {
		body := "Spec folder: " + dir
		if card.Body != nil {
			body = *card.Body
		}
		id, err := b.Create(ctx, card.Title, body)
		if err != nil {
			return err
		}
		if _, err := board.Fill(ctx, b, id, card); err != nil {
			return err
		}
	}
	fmt.Fprintf(stdout, "Added %s\n", card.Title)
	return nil
}

func printCard(w io.Writer, c board.Card) {
	fmt.Fprintf(w, "Title: %s\n", c.Title)
	if c.Status != "" {
		fmt.Fprintf(w, "Status: %s\n", c.Status)
	}
	if c.Archived {
		fmt.Fprintln(w, "Archived: yes")
	}
	if c.Body != nil {
		fmt.Fprintf(w, "Body: %s\n", *c.Body)
	}
	names := make([]string, 0, len(c.Fields))
	for k := range c.Fields {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		v := c.Fields[k]
		switch {
		case v.Text != nil:
			fmt.Fprintf(w, "%s: %s\n", k, *v.Text)
		case v.Number != nil:
			fmt.Fprintf(w, "%s: %s\n", k, strconv.FormatFloat(*v.Number, 'f', -1, 64))
		case v.Date != nil:
			fmt.Fprintf(w, "%s: %s\n", k, *v.Date)
		case v.Option != nil:
			fmt.Fprintf(w, "%s: %s\n", k, *v.Option)
		}
	}
}

var specField = regexp.MustCompile(`^(status|depth):\s*(.*)$`)

// parseSpec reads the frontmatter, the title and the reason of a
// withdrawn spec from the text of spec.md or brief.md.
func parseSpec(dir, num, text string) factory.Spec {
	s := factory.Spec{Dir: dir, Number: num}
	lines := strings.Split(text, "\n")
	body := 0
	for i, line := range lines {
		if i > 0 && line == "---" {
			body = i + 1
			break
		}
		if f := specField.FindStringSubmatch(line); f != nil {
			if f[1] == "status" {
				s.Status = strings.TrimSpace(f[2])
			} else {
				s.Depth = strings.TrimSpace(f[2])
			}
		}
	}
	rest := lines[body:]
	for i, line := range rest {
		if !strings.HasPrefix(line, "# ") {
			continue
		}
		s.Title = strings.TrimSpace(line[2:])
		var para []string
		for _, l := range rest[i+1:] {
			if strings.TrimSpace(l) == "" {
				if len(para) > 0 {
					break
				}
				continue
			}
			if len(para) == 0 && !strings.HasPrefix(l, "Withdrawn") {
				break
			}
			para = append(para, strings.TrimSpace(l))
		}
		s.Reason = strings.Join(para, " ")
		break
	}
	return s
}

// gitHistory reads the history from git and gh in the repository at root.
type gitHistory struct{ root string }

// specFiles are the files that can describe a spec, best first. A Quick
// spec can have only brief.md. Next to a spec.md, brief.md holds the idea.
var specFiles = []string{"spec.md", "brief.md"}

func (g gitHistory) Worktree(num string) string {
	out, err := factory.Git{Dir: g.root}.Run("worktree", "list", "--porcelain")
	if err != nil {
		return ""
	}
	re := regexp.MustCompile(`^branch refs/heads/[a-z]+/` + num + `-`)
	var path string
	for _, line := range strings.Split(out, "\n") {
		if p, ok := strings.CutPrefix(line, "worktree "); ok {
			path = p
		} else if re.MatchString(line) {
			return path
		}
	}
	return ""
}

func (g gitHistory) Spec(num string) (string, string, error) {
	out, err := factory.Git{Dir: g.root}.Run("ls-tree", "--name-only", "main", "specs/")
	if err != nil {
		return "", "", err
	}
	dir := ""
	for _, name := range strings.Split(out, "\n") {
		if strings.HasPrefix(name, "specs/"+num+"-") {
			dir = name
		}
	}
	if dir == "" {
		return "", "", fmt.Errorf("no specs/%s-* folder on main", num)
	}
	for _, name := range specFiles {
		text, err := factory.Git{Dir: g.root}.Run("show", "main:"+dir+"/"+name)
		if err == nil {
			return dir, text, nil
		}
	}
	return "", "", fmt.Errorf("%s has no spec.md or brief.md", dir)
}

func (g gitHistory) Started(dir string) string {
	for _, name := range specFiles {
		out, _ := factory.Git{Dir: g.root}.Run("log", "--diff-filter=A", "--format=%cs", "main", "--", dir+"/"+name)
		if days := strings.Fields(out); len(days) > 0 {
			return days[len(days)-1]
		}
	}
	return ""
}

type ghPR struct {
	factory.PR
	Head string `json:"headRefName"`
}

func (g gitHistory) MergedPR(num string) (*factory.PR, string, error) {
	cmd := exec.Command("gh", "pr", "list", "--state", "merged", "--limit", "200",
		"--json", "number,state,url,mergedAt,headRefName")
	cmd.Dir = g.root
	out, err := cmd.Output()
	if err != nil {
		return nil, "", fmt.Errorf("gh pr list: %w", err)
	}
	var prs []ghPR
	if err := json.Unmarshal(out, &prs); err != nil {
		return nil, "", err
	}
	re := regexp.MustCompile(`^[a-z]+/` + num + `-`)
	for _, p := range prs {
		if re.MatchString(p.Head) {
			pr := p.PR
			return &pr, p.Head, nil
		}
	}
	return nil, "", nil
}

func (g gitHistory) PR(n int) (*factory.PR, string, error) {
	cmd := exec.Command("gh", "pr", "view", strconv.Itoa(n),
		"--json", "number,state,url,mergedAt,headRefName")
	cmd.Dir = g.root
	out, err := cmd.Output()
	if err != nil {
		return nil, "", fmt.Errorf("gh pr view %d: %w", n, err)
	}
	var p ghPR
	if err := json.Unmarshal(out, &p); err != nil {
		return nil, "", err
	}
	return &p.PR, p.Head, nil
}
