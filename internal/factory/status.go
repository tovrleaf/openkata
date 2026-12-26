package factory

import (
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"
	"unicode/utf8"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// The phases of a work item.
const (
	PhasePlanning  = "planning"
	PhaseApproved  = "approved"
	PhaseBuilding  = "building"
	PhaseVerified  = "verified"
	PhaseVerifying = "verifying"
	PhaseFailed    = "failed"
	PhasePROpen    = "pull request open"
	PhaseMerged    = "merged"
)

// More ANSI codes, for the table of kobo status.
const (
	ansiDim     = "2"
	ansiMagenta = "35"
)

// PR is a branch's pull request.
type PR struct {
	Number int    `json:"number"`
	State  string `json:"state"` // OPEN, MERGED, CLOSED
	URL    string `json:"url"`
	// MergedAt is the time GitHub merged the pull request, or "".
	MergedAt string `json:"mergedAt"`
}

// GitHub finds a branch's pull request.
type GitHub interface {
	// PRFor returns the newest pull request from branch, or nil.
	PRFor(branch string) (*PR, error)
}

// GH asks the gh CLI in Dir.
type GH struct{ Dir string }

// PRFor runs gh pr list for the branch.
func (g GH) PRFor(branch string) (*PR, error) {
	cmd := exec.Command("gh", "pr", "list", "--head", branch, "--state", "all",
		"--json", "number,state,url,mergedAt", "--limit", "1")
	cmd.Dir = g.Dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh pr list: %w", err)
	}
	var prs []PR
	if err := json.Unmarshal(out, &prs); err != nil {
		return nil, err
	}
	if len(prs) == 0 {
		return nil, nil
	}
	return &prs[0], nil
}

// ItemStatus is what kobo status shows for one work item.
type ItemStatus struct {
	Branch string
	Dir    string
	Phase  string
	PR     *PR
	Jobs   int
	Time   time.Duration
	Tokens sandbox.Tokens
	// Stopped says why a failed run stopped.
	Stopped string
	// Problem says what could not be read, such as gh failing.
	Problem string
}

// Status reads the work items of the repository that holds dir. From the
// main checkout it reads every linked worktree with a branch. From a
// work item's worktree it reads only that worktree's item. It changes
// nothing. A gh failure is noted on the item and does not stop the
// others.
func Status(dir string, gh GitHub) ([]ItemStatus, error) {
	trees, err := workTrees(dir)
	if err != nil {
		return nil, err
	}
	main, err := MainCheckout(dir)
	if err != nil {
		return nil, err
	}
	if !main {
		top, err := topLevel(dir)
		if err != nil {
			return nil, err
		}
		var own [][2]string
		for _, w := range trees {
			if samePath(w[0], top) {
				own = append(own, w)
			}
		}
		trees = own
	}
	var items []ItemStatus
	for _, w := range trees {
		items = append(items, itemStatus(w[0], w[1], gh))
	}
	return items, nil
}

// workTrees returns the folder and branch of each work item: each
// worktree on a branch, apart from the main checkout.
func workTrees(dir string) ([][2]string, error) {
	list, err := Git{dir}.Run("worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	var trees [][2]string
	first := true
	for _, block := range strings.Split(list, "\n\n") {
		var path, branch string
		for _, line := range strings.Split(block, "\n") {
			switch {
			case strings.HasPrefix(line, "worktree "):
				path = strings.TrimPrefix(line, "worktree ")
			case strings.HasPrefix(line, "branch refs/heads/"):
				branch = strings.TrimPrefix(line, "branch refs/heads/")
			}
		}
		// The first entry is the main checkout, not a work item.
		if first || path == "" || branch == "" {
			first = false
			continue
		}
		trees = append(trees, [2]string{path, branch})
	}
	return trees, nil
}

// RunningItems returns the folders of the work items whose kobo run is
// running now.
func RunningItems(dir string) ([]string, error) {
	trees, err := workTrees(dir)
	if err != nil {
		return nil, err
	}
	var running []string
	for _, w := range trees {
		if state, err := StateDir(w[0]); err == nil && Running(state) {
			running = append(running, w[0])
		}
	}
	return running, nil
}

func itemStatus(dir, branch string, gh GitHub) ItemStatus {
	s := ItemStatus{Branch: branch, Dir: dir, Phase: PhasePlanning}
	var notes []string
	if state, err := StateDir(dir); err == nil {
		run, err := LoadRun(state)
		if err != nil {
			notes = append(notes, err.Error())
		}
		jobs, _ := Jobs(state)
		for _, j := range jobs {
			s.Jobs++
			s.Time += time.Duration(j.Seconds * float64(time.Second))
			s.Tokens.Input += j.Tokens.Input
			s.Tokens.Output += j.Tokens.Output
			s.Tokens.CacheWrite += j.Tokens.CacheWrite
			s.Tokens.CacheRead += j.Tokens.CacheRead
		}
		pr, err := gh.PRFor(branch)
		if err != nil {
			notes = append(notes, err.Error())
		}
		s.PR = pr
		s.Phase = phase(dir, run, Running(state), pr)
		if s.Phase == PhaseFailed && run != nil {
			s.Stopped = run.Stopped
		}
	}
	s.Problem = strings.Join(notes, "; ")
	return s
}

// phase picks the work item's phase. A live run comes first, then the
// pull request, then a run that stopped, then the spec's status.
func phase(dir string, run *Run, running bool, pr *PR) string {
	if running && run != nil && (run.Stage == StageBuilding || run.Stage == StageVerifying) {
		return run.Stage
	}
	if pr != nil {
		switch pr.State {
		case "MERGED":
			return PhaseMerged
		case "OPEN":
			return PhasePROpen
		case "CLOSED":
			return PhaseFailed
		}
	}
	if run != nil && run.Stage == StageFailed {
		return PhaseFailed
	}
	if run != nil && run.Stage == StageVerified {
		return PhaseVerified
	}
	if spec, err := FindSpec(dir); err == nil && (spec.Status == "Implementing" || spec.Status == "Done") {
		return PhaseApproved
	}
	return PhasePlanning
}

// column is one column of the status table.
type column struct {
	header string
	cell   func(ItemStatus) string
	// code gives the color of a cell, or "".
	code func(ItemStatus) string
}

func prText(s ItemStatus) string {
	if s.PR == nil {
		return "-"
	}
	return fmt.Sprintf("#%d %s", s.PR.Number, strings.ToLower(s.PR.State))
}

func tokensText(s ItemStatus) string {
	if s.Jobs == 0 {
		return "-"
	}
	return count(s.Tokens.Input+s.Tokens.CacheWrite+s.Tokens.CacheRead) + "/" + count(s.Tokens.Output)
}

var (
	colBranch = column{"BRANCH", func(s ItemStatus) string { return s.Branch }, nil}
	colPhase  = column{"PHASE", func(s ItemStatus) string { return s.Phase },
		func(s ItemStatus) string { return phaseCode(s.Phase) }}
	colPR = column{"PULL REQUEST", prText, func(s ItemStatus) string {
		if s.PR == nil {
			return ""
		}
		return prCode(s.PR.State)
	}}
	colJobs   = column{"JOBS", func(s ItemStatus) string { return fmt.Sprint(s.Jobs) }, nil}
	colTime   = column{"TIME", func(s ItemStatus) string { return s.Time.Round(time.Second).String() }, nil}
	colTokens = column{"TOKENS IN/OUT", tokensText, nil}
)

// PrintStatus writes items as a table. With color, the header is bold,
// the phase and the pull request take the color of their meaning, and
// the lines under the table are red.
func PrintStatus(w io.Writer, items []ItemStatus, color bool) {
	printTable(w, items, color, []column{colBranch, colPhase, colPR, colJobs, colTime, colTokens})
}

// PrintItemStatus writes the table of one work item's worktree: the
// columns PHASE, JOBS, TIME and TOKENS IN/OUT, then the stopped and
// problem lines, as PrintStatus does.
func PrintItemStatus(w io.Writer, item ItemStatus, color bool) {
	printTable(w, []ItemStatus{item}, color, []column{colPhase, colJobs, colTime, colTokens})
}

// StatusTitle is the first line of kobo status. A branch of a work item
// loses everything up to and with its first slash. With no branch, it
// is the title of the main checkout.
func StatusTitle(branch string, now time.Time) string {
	clock := now.Format("15:04:05")
	if branch == "" {
		return "kobo status \u00b7 " + clock
	}
	if _, rest, ok := strings.Cut(branch, "/"); ok {
		branch = rest
	}
	return "kobo status \u00b7 " + branch + " \u00b7 " + clock
}

func printTable(w io.Writer, items []ItemStatus, color bool, cols []column) {
	if len(items) == 0 {
		fmt.Fprintln(w, "No work items. Start one with kobo new \"<idea>\".")
		return
	}
	rows := [][]string{make([]string, len(cols))}
	for i, c := range cols {
		rows[0][i] = c.header
	}
	for _, s := range items {
		r := make([]string, len(cols))
		for i, c := range cols {
			r[i] = c.cell(s)
		}
		rows = append(rows, r)
	}
	if color {
		writeColored(w, rows, items, cols)
	} else {
		tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		for _, r := range rows {
			fmt.Fprintln(tw, strings.Join(r, "\t"))
		}
		tw.Flush()
	}
	for _, s := range items {
		if s.Stopped != "" {
			fmt.Fprintln(w, paintCode(fmt.Sprintf("%s stopped: %s", filepath.Base(s.Dir), s.Stopped), ansiRed, color))
		}
		if s.Problem != "" {
			fmt.Fprintln(w, paintCode(fmt.Sprintf("%s: %s", filepath.Base(s.Dir), s.Problem), ansiRed, color))
		}
	}
}

// writeColored writes rows with each column as wide as its widest plain
// cell plus two spaces, so the columns line up once the escape codes
// are taken out. The last column is not padded. rows[0] is the header.
func writeColored(w io.Writer, rows [][]string, items []ItemStatus, cols []column) {
	widths := make([]int, len(rows[0]))
	for _, r := range rows {
		for i, c := range r {
			if n := utf8.RuneCountInString(c); n > widths[i] {
				widths[i] = n
			}
		}
	}
	for ri, r := range rows {
		var b strings.Builder
		for i, c := range r {
			code := ""
			switch {
			case ri == 0:
				code = ansiBold
			case cols[i].code != nil:
				code = cols[i].code(items[ri-1])
			}
			pad := ""
			if i < len(r)-1 {
				pad = strings.Repeat(" ", widths[i]-utf8.RuneCountInString(c)+2)
			}
			b.WriteString(paintCode(c, code, true) + pad)
		}
		fmt.Fprintln(w, b.String())
	}
}

// paintCode wraps s in the ANSI code, or returns s when color is false
// or code is empty.
func paintCode(s, code string, color bool) string {
	if !color || code == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + ansiReset
}

// phaseCode is the color of a phase.
func phaseCode(phase string) string {
	switch phase {
	case PhaseFailed:
		return ansiRed
	case PhaseBuilding, PhaseVerifying:
		return ansiYellow
	case PhaseVerified, PhasePROpen:
		return ansiGreen
	case PhaseMerged:
		return ansiDim
	}
	return ""
}

// prCode is the color of a pull request state.
func prCode(state string) string {
	switch state {
	case "OPEN":
		return ansiGreen
	case "MERGED":
		return ansiMagenta
	case "CLOSED":
		return ansiRed
	}
	return ""
}

// count writes n as 950, 12.3k or 4.5M.
func count(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1000:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return fmt.Sprint(n)
}
