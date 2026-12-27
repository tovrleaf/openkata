package factory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/tovrleaf/openkata/internal/board"
)

// cardFile holds the ID of a work item's card, in its state folder.
// cardLock is the file that SyncCard locks.
const (
	cardFile = "card"
	cardLock = "card.lock"
)

// cardGone is the age of the card file at which a card that is not on
// the board counts as deleted, not as one that has not shown yet.
const cardGone = 10 * time.Minute

// stripControl drops the control characters of s but the newline and the tab.
func stripControl(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r < 0x20 && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s)
}

// cardStatus is the Status of each phase, by the table of the spec.
var cardStatus = map[string]string{
	PhasePlanning:  statusPlanning,
	PhaseApproved:  statusPlanning,
	PhaseBuilding:  statusBuilding,
	PhaseVerifying: statusVerify,
	PhaseVerified:  statusVerify,
	PhaseFailed:    statusFailed,
	PhasePROpen:    statusPR,
	PhaseMerged:    statusDone,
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
		Title:  stripControl(spec.Number + " · " + title),
		Status: cardStatus[item.Phase],
		Fields: map[string]board.Value{FieldBranch: board.Text(item.Branch)},
	}
	if n, err := strconv.Atoi(spec.Number); err == nil {
		c.Fields[FieldSpec] = board.Number(float64(n))
	}
	depth := spec.Depth
	if depth == "Shallow" {
		depth = "Quick"
	}
	if depth != "" {
		c.Fields[FieldDepth] = board.Option(depth)
	}
	if started != "" {
		c.Fields[FieldStart] = board.Date(started)
	}
	if item.PR != nil {
		c.Fields[FieldPR] = board.Text(item.PR.URL)
		if item.PR.State == "MERGED" && len(item.PR.MergedAt) >= 10 {
			c.Fields[FieldMerged] = board.Date(item.PR.MergedAt[:10])
		}
	}
	if usage != nil && usage.Jobs > 0 {
		c.Fields[FieldTokens] = board.Number(float64(usage.Tokens.Sum()))
		c.Fields[FieldRunTime] = board.Number(math.Round(usage.Seconds / 60))
		if usage.Cost > 0 {
			c.Fields[FieldCost] = board.Number(math.Round(usage.Cost*100) / 100)
			if m := ModelsText(*usage); m != "" {
				c.Fields[FieldModels] = board.Text(m)
			}
		}
	}
	if spec.Status == "Withdrawn" {
		c.Archived, c.Status = true, ""
		if spec.Reason != "" {
			r := stripControl(spec.Reason)
			c.Body = &r
		}
	}
	return c
}

// SyncCard makes the card of the work item in dir match what the work
// item holds. create says whether it may make a card. Every error is
// one warning line on out: the board is a view and never stops a command.
func SyncCard(dir string, b board.Client, gh GitHub, create bool, out io.Writer) {
	if err := TrySyncCard(dir, b, gh, create, out); err != nil {
		fmt.Fprintf(out, "warning: board: %s\n", strings.Join(strings.Fields(err.Error()), " "))
	}
}

// TrySyncCard is SyncCard that returns its error.
func TrySyncCard(dir string, b board.Client, gh GitHub, create bool, out io.Writer) error {
	state, err := StateDir(dir)
	if err != nil {
		return err
	}
	spec, n, want, err := wantedFor(dir, state, gh)
	if err != nil || n == 0 {
		return err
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
	idPath := filepath.Join(state, cardFile)
	data, _ := os.ReadFile(idPath)
	saved := strings.TrimSpace(string(data))
	id := saved
	save := func() error {
		if id == saved {
			return nil
		}
		return os.WriteFile(idPath, []byte(id+"\n"), 0o644)
	}
	// newCard creates the card, saves its ID and fills it in. The ID is
	// saved before the fill, so a failed fill makes no second card.
	newCard := func() error {
		line := "Spec folder: " + spec.Dir
		if want.Body != nil {
			line = *want.Body
		}
		newID, err := b.Create(ctx, want.Title, line)
		if err != nil {
			return err
		}
		id = newID
		if err := save(); err != nil {
			return err
		}
		_, err = board.Fill(ctx, b, id, want)
		return err
	}
	if id == "" {
		items, err := b.Items(ctx)
		if err != nil {
			return err
		}
		if it, ok := board.Find(items, n); ok {
			id = it.ID
		} else if !create {
			fmt.Fprintf(out, "no card for %s: run kobo board add %s\n", spec.Number, spec.Number)
			return nil
		} else {
			return newCard()
		}
		if err := save(); err != nil {
			return err
		}
	}
	_, err = board.Sync(ctx, b, id, want)
	if !errors.Is(err, board.ErrNoItem) {
		return err
	}
	// The saved card is not on the board. Look for it again.
	items, ierr := b.Items(ctx)
	if ierr != nil {
		return ierr
	}
	if it, ok := board.Find(items, n); ok {
		id = it.ID
		if err := save(); err != nil {
			return err
		}
		_, err = board.Sync(ctx, b, id, want)
		return err
	}
	if fi, serr := os.Stat(idPath); serr == nil && time.Since(fi.ModTime()) >= cardGone {
		if create {
			return newCard()
		}
		fmt.Fprintf(out, "no card for %s: run kobo board add %s\n", spec.Number, spec.Number)
		return nil
	}
	fmt.Fprintf(out, "warning: board: card %s is not on the board yet; keeping its ID\n", id)
	return nil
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
		url := it.Fields[FieldPR].Text
		if it.Status != statusPR || url == nil {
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
			want.Status = statusDone
			if len(pr.MergedAt) >= 10 {
				want.Fields = map[string]board.Value{FieldMerged: board.Date(pr.MergedAt[:10])}
			}
		case "CLOSED":
			want.Status = statusFailed
		default:
			continue
		}
		if _, err := board.Sync(ctx, b, it.ID, want); err != nil {
			warn(err)
		}
	}
}

// PreviewCard gives the card that SyncCard would write for the work
// item in dir, without touching the board.
func PreviewCard(dir string, gh GitHub) (board.Card, error) {
	state, err := StateDir(dir)
	if err != nil {
		return board.Card{}, err
	}
	_, n, want, err := wantedFor(dir, state, gh)
	if err == nil && n == 0 {
		err = fmt.Errorf("the branch has no spec number")
	}
	return want, err
}

// wantedFor reads the work item in dir and gives its spec, its number
// and the card it should have. The number is 0 when the branch has none.
// A numbered branch with no spec folder yet, as right after kobo
// number, gets a spec made from the branch name.
func wantedFor(dir, state string, gh GitHub) (Spec, int, board.Card, error) {
	g := Git{dir}
	branch, err := g.Run("branch", "--show-current")
	if err != nil {
		return Spec{}, 0, board.Card{}, err
	}
	m := numberedBranch.FindStringSubmatch(branch)
	if m == nil {
		return Spec{}, 0, board.Card{}, nil // no number, no card
	}
	spec, err := FindSpec(dir)
	if err != nil {
		slug := branch[strings.Index(branch, "/")+1:]
		spec = Spec{Dir: filepath.Join("specs", slug), Number: m[1]}
	}
	n, _ := strconv.Atoi(spec.Number)
	started := reservedOn(g, n)
	if started == "" {
		started, _ = g.Run("log", "--diff-filter=A", "--format=%cs", "--", filepath.Join(spec.Dir, "spec.md"))
		if i := strings.LastIndex(started, "\n"); i >= 0 {
			started = started[i+1:]
		}
	}
	item := itemStatus(dir, branch, gh)
	var usage *Usage
	if jobs, _ := Jobs(state); len(jobs) > 0 {
		u := ComputeUsage(n, jobs)
		usage = &u
	}
	return spec, n, WantedCard(item, spec, "", usage, strings.TrimSpace(started)), nil
}

// reservedOn returns the day that number n was reserved, from
// spec-numbers.txt on origin/specs-index, or "". When the line is not
// in the local copy it fetches the branch once.
func reservedOn(g Git, n int) string {
	tracking := "refs/remotes/origin/" + numbersBranch
	find := func() string {
		text, err := g.Run("show", tracking+":"+numbersFile)
		if err != nil {
			return ""
		}
		entries, _ := parseNumbers(text)
		for _, e := range entries {
			if e.N == n && e.Date != "-" {
				return e.Date
			}
		}
		return ""
	}
	if d := find(); d != "" {
		return d
	}
	if _, err := g.Run("fetch", "-q", "origin", "+refs/heads/"+numbersBranch+":"+tracking); err != nil {
		return ""
	}
	return find()
}
