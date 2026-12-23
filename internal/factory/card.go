package factory

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/tovrleaf/openkata/internal/board"
)

// cardFile holds the ID of a work item's card, in its state folder.
// cardLock is the file that SyncCard locks.
const (
	cardFile = "card"
	cardLock = "card.lock"
)

// cardStatus is the Status of each phase, by the table of the spec.
var cardStatus = map[string]string{
	PhasePlanning:  "Planning",
	PhaseApproved:  "Planning",
	PhaseBuilding:  "Building",
	PhaseVerifying: "Verifying",
	PhaseVerified:  "Verifying",
	PhaseFailed:    "Failed",
	PhasePROpen:    "Pull request",
	PhaseMerged:    "Done",
}

// WantedCard gives the card a work item should have. title is the
// spec's title: with none, the slug of the spec folder takes its place.
// usage may be nil. started is the day the number was reserved.
func WantedCard(item ItemStatus, spec Spec, title string, usage *Usage, started string) board.Card {
	if title == "" {
		title = spec.Title
	}
	slug := strings.TrimPrefix(filepath.Base(spec.Dir), spec.Number+"-")
	if title == "" {
		title = slug
	}
	c := board.Card{
		Title:  spec.Number + " · " + title,
		Status: cardStatus[item.Phase],
		Fields: map[string]board.Value{"Branch": board.Text(item.Branch)},
	}
	if n, err := strconv.Atoi(spec.Number); err == nil {
		c.Fields["Spec"] = board.Number(float64(n))
	}
	depth := spec.Depth
	if depth == "Shallow" {
		depth = "Quick"
	}
	if depth != "" {
		c.Fields["Depth"] = board.Option(depth)
	}
	if started != "" {
		c.Fields["Start date"] = board.Date(started)
	}
	if item.PR != nil {
		c.Fields["Pull request"] = board.Text(item.PR.URL)
		if item.PR.State == "MERGED" && len(item.PR.MergedAt) >= 10 {
			c.Fields["Merged"] = board.Date(item.PR.MergedAt[:10])
		}
	}
	if usage != nil && usage.Jobs > 0 {
		c.Fields["Tokens"] = board.Number(float64(usage.Tokens.Sum()))
		c.Fields["Token cost (USD)"] = board.Number(usage.Cost)
		if m := ModelsText(*usage); m != "" {
			c.Fields["Models"] = board.Text(m)
		}
	}
	if spec.Status == "Withdrawn" {
		c.Archived, c.Status = true, ""
		if spec.Reason != "" {
			c.Body = &spec.Reason
		}
	}
	return c
}

// SyncCard makes the card of the work item in dir match what the work
// item holds. create says whether it may make a card. Every error is
// one warning line on out: the board is a view and never stops a command.
func SyncCard(dir string, b board.Client, gh GitHub, create bool, out io.Writer) {
	if err := syncCard(dir, b, gh, create, out); err != nil {
		fmt.Fprintf(out, "warning: board: %s\n", strings.Join(strings.Fields(err.Error()), " "))
	}
}

func syncCard(dir string, b board.Client, gh GitHub, create bool, out io.Writer) error {
	state, err := StateDir(dir)
	if err != nil {
		return err
	}
	spec, err := FindSpec(dir)
	if err != nil {
		return nil // no number, no card
	}
	if err := os.MkdirAll(state, 0o755); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(state, cardLock), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)

	ctx := context.Background()
	branch, err := Git{dir}.Run("branch", "--show-current")
	if err != nil {
		return err
	}
	item := itemStatus(dir, branch, gh)
	n, _ := strconv.Atoi(spec.Number)
	started, _ := Git{dir}.Run("log", "--diff-filter=A", "--format=%cs", "--", filepath.Join(spec.Dir, "spec.md"))
	if i := strings.LastIndex(started, "\n"); i >= 0 {
		started = started[i+1:]
	}
	var usage *Usage
	if jobs, _ := Jobs(state); len(jobs) > 0 {
		u := ComputeUsage(n, jobs)
		usage = &u
	}
	want := WantedCard(item, spec, "", usage, strings.TrimSpace(started))

	idPath := filepath.Join(state, cardFile)
	data, _ := os.ReadFile(idPath)
	id := strings.TrimSpace(string(data))
	if id == "" {
		items, err := b.Items(ctx)
		if err != nil {
			return err
		}
		if it, ok := board.Find(items, n); ok {
			id = it.ID
		}
	}
	if id == "" {
		if !create {
			fmt.Fprintf(out, "no card for %s: run kobo board add %s\n", spec.Number, spec.Number)
			return nil
		}
		line := "Spec folder: " + spec.Dir
		if id, err = b.Create(ctx, want.Title, line); err != nil {
			return err
		}
	}
	if err := os.WriteFile(idPath, []byte(id+"\n"), 0o644); err != nil {
		return err
	}
	_, err = board.Sync(ctx, b, id, want)
	return err
}

// ViewPR asks gh for the state of the pull request at url.
func ViewPR(dir, url string) (*PR, error) {
	cmd := exec.Command("gh", "pr", "view", url, "--json", "number,state,url,mergedAt")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh pr view: %w", err)
	}
	var pr PR
	if err := json.Unmarshal(out, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// SyncMerged reads the board's cards once. For each card in Pull
// request, it asks view about the pull request in the card's field. A
// merged one moves to Done with its Merged date, a closed one to
// Failed. Errors are warnings on out.
func SyncMerged(b board.Client, view func(url string) (*PR, error), out io.Writer) {
	warn := func(err error) {
		fmt.Fprintf(out, "warning: board: %s\n", strings.Join(strings.Fields(err.Error()), " "))
	}
	ctx := context.Background()
	items, err := b.Items(ctx)
	if err != nil {
		warn(err)
		return
	}
	for _, it := range items {
		url := it.Fields["Pull request"].Text
		if it.Status != "Pull request" || url == nil {
			continue
		}
		pr, err := view(*url)
		if err != nil {
			warn(err)
			continue
		}
		want := board.Card{Title: it.Title}
		switch pr.State {
		case "MERGED":
			want.Status = "Done"
			if len(pr.MergedAt) >= 10 {
				want.Fields = map[string]board.Value{"Merged": board.Date(pr.MergedAt[:10])}
			}
		case "CLOSED":
			want.Status = "Failed"
		default:
			continue
		}
		if _, err := board.Sync(ctx, b, it.ID, want); err != nil {
			warn(err)
		}
	}
}
