package factory

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tovrleaf/openkata/internal/ghapp"
	"github.com/tovrleaf/openkata/internal/sandbox"
)

// maxTitle is the longest pull request title, as github-create-pr sets.
const maxTitle = 70

// fragmentDir holds the changelog fragments.
const fragmentDir = ".changes/"

// Publisher pushes a branch and opens its pull request.
type Publisher interface {
	GitHub
	// Push pushes the branch as the GitHub App.
	Push(branch string) error
	// Create opens a pull request from branch to main and returns its URL.
	Create(branch, title, bodyFile string) (string, error)
}

// PullRequest opens the pull request of a verified work item. A PR
// writer VM writes the description and, when AGENTS.md asks for one, a
// changelog fragment. The host checks both, commits the fragment,
// pushes and opens the pull request. It never merges.
type PullRequest struct {
	VM
	Dir     string // the worktree
	Base    string // the hash the diff and log start at
	SpecDir string // specs/NNNN-slug, relative to Dir
	Model   string
	// Applier commits the fragment. Its Check also runs on it.
	Applier *Applier
	// CheckText checks the title and description in a file. A failed
	// check returns its output and an error.
	CheckText func(dir, file string) (string, error)
	GitHub    Publisher
	// Committed, when set, gets the new HEAD after the fragment is
	// committed and before the push. kobo run records it as verified,
	// since the fragment changes nothing that was checked.
	Committed func(head string) error
	// BeforePush, when set, runs after the writer's job is recorded and
	// before the push. A failure stops the run.
	BeforePush func() error
	Tries      int
}

// Open writes, checks and opens the pull request, and returns its URL.
// When the branch has an open pull request, it pushes nothing and
// returns that one.
func (p *PullRequest) Open(ctx context.Context) (string, error) {
	g := Git{p.Dir}
	branch, err := g.Run("branch", "--show-current")
	if err != nil {
		return "", err
	}
	if branch == "" || branch == "main" {
		return "", fmt.Errorf("kobo opens a pull request only from a work item's branch, not %q", branch)
	}
	if pr, err := p.GitHub.PRFor(branch); err != nil {
		return "", err
	} else if pr != nil && pr.State == "OPEN" {
		p.printf(SymNext+" %s already has a pull request, %s. Push new commits with kobo push.\n", branch, pr.URL)
		return pr.URL, nil
	}

	tries := max(p.Tries, 1)
	feedback := ""
	for try := 1; try <= tries; try++ {
		title, body, why, err := p.write(ctx, g, branch, try, feedback)
		if err != nil {
			return "", err
		}
		if why != "" {
			feedback = why
			p.printf(SymRetry+" The pull request description failed a check, try %d of %d.\n", try, tries)
			continue
		}
		tmp, err := os.MkdirTemp("", "kobo-pr-")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(tmp)
		bodyFile := filepath.Join(tmp, "body.md")
		if err := os.WriteFile(bodyFile, []byte(body), 0o644); err != nil {
			return "", err
		}
		if p.BeforePush != nil {
			if err := p.BeforePush(); err != nil {
				return "", err
			}
		}
		if err := p.GitHub.Push(branch); err != nil {
			return "", fmt.Errorf("pushing %s: %w", branch, err)
		}
		url, err := p.GitHub.Create(branch, title, bodyFile)
		if err != nil {
			return "", fmt.Errorf("opening the pull request: %w", err)
		}
		p.printf(SymNext+" Opened %s. Approve it and turn on auto-merge; kobo never merges.\n", url)
		return url, nil
	}
	return "", fmt.Errorf("the pull request description failed its checks %d times:\n%s", tries, feedback)
}

// write runs one PR writer job and checks what it wrote. It commits the
// fragment when there is one. A failed check returns why, for the next
// try; an error stops the run.
func (p *PullRequest) write(ctx context.Context, g Git, branch string, try int, feedback string) (title, body, why string, err error) {
	base := p.Base
	if base == "" {
		return "", "", "", errors.New("the pull request has no base hash")
	}
	head, err := g.Run("rev-parse", "HEAD")
	if err != nil {
		return "", "", "", err
	}
	sent, err := FilesAt(g, head)
	if err != nil {
		return "", "", "", err
	}
	diff, err := g.Run("diff", base, "HEAD")
	if err != nil {
		return "", "", "", err
	}
	logText, err := g.Run("log", "--stat", base+"..HEAD")
	if err != nil {
		return "", "", "", err
	}
	job := p.job(p.Model, sent, p.Prompt(branch, try, feedback))
	job.Files["/job/diff.patch"] = sandbox.Text([]byte(diff + "\n"))
	job.Files["/job/log.txt"] = sandbox.Text([]byte(logText + "\n"))

	p.printf(SymRound+" Writing the pull request description, try %d.\n", try)
	res, err := p.run(ctx, "pr writer", "", job)
	if err != nil {
		return "", "", "", err
	}
	record := res.record

	got := map[string]sandbox.File{}
	var desc, msg string
	for rel, f := range res.Workspace {
		switch {
		case rel == outDir+"pr.md":
			desc = string(f.Data)
		case rel == outDir+"commit-msg":
			msg = string(f.Data)
		case strings.HasPrefix(rel, outDir):
		default:
			got[rel] = f
		}
	}
	title, body, why = p.CheckDescription(desc)
	if why == "" && p.CheckText != nil {
		why = p.checkText(title, body)
	}
	if why != "" {
		record("check failed")
		return "", "", why, nil
	}

	// Only a changelog fragment may change.
	got, err = dropIgnored(g, sent, got)
	if err != nil {
		return "", "", "", err
	}
	changes, links := Changes(sent, got)
	var other []string
	for _, c := range changes {
		if !strings.HasPrefix(c.Path, fragmentDir) || c.Removed {
			other = append(other, c.Path)
		}
	}
	other = append(other, links...)
	if len(other) > 0 {
		record("check failed")
		return "", "", "You changed files other than a changelog fragment, which the PR writer must not do: " +
			strings.Join(other, ", ") + ". Change nothing but " + fragmentDir + ".", nil
	}
	if len(changes) > 0 {
		out := p.Applier.Apply(Work{Base: head, Sent: sent, Got: got, Message: msg})
		switch out.Outcome {
		case Failed:
			record("check failed")
			return "", "", out.Feedback, nil
		case Stopped:
			record("stopped")
			return "", "", "", out.Err
		case Conflict:
			record("stopped")
			return "", "", "", fmt.Errorf("HEAD moved while the PR writer ran")
		}
		p.printf(SymOK + " Committed the changelog fragment.\n")
		if p.Committed != nil {
			head, err := g.Run("rev-parse", "HEAD")
			if err == nil {
				err = p.Committed(head)
			}
			if err != nil {
				record("stopped")
				return "", "", "", err
			}
		}
	}
	record("written")
	return title, body, "", nil
}

func (p *PullRequest) checkText(title, body string) string {
	tmp, err := os.MkdirTemp("", "kobo-pr-check-")
	if err != nil {
		return err.Error()
	}
	defer os.RemoveAll(tmp)
	file := filepath.Join(tmp, "pr.md")
	if err := os.WriteFile(file, []byte(title+"\n\n"+body), 0o644); err != nil {
		return err.Error()
	}
	out, err := p.CheckText(p.Dir, file)
	if err != nil {
		return "The clear-writing check failed on the title or description:\n" + strings.TrimSpace(out)
	}
	return ""
}

// CheckDescription splits pr.md into its title and body and checks its
// shape. why says what is wrong, or is empty.
func (p *PullRequest) CheckDescription(desc string) (title, body, why string) {
	desc = strings.TrimSpace(desc)
	if desc == "" {
		return "", "", "There is no description. Write it to /job/out/pr.md."
	}
	first, rest, _ := strings.Cut(desc, "\n")
	title, ok := strings.CutPrefix(strings.TrimSpace(first), "# ")
	if !ok || strings.TrimSpace(title) == "" {
		return "", "", "The first line of /job/out/pr.md must be the title, as `# <title>`."
	}
	title = strings.TrimSpace(title)
	if n := len([]rune(title)); n > maxTitle {
		return "", "", fmt.Sprintf("The title has %d characters. Keep it under %d.", n, maxTitle+1)
	}
	body = strings.TrimSpace(rest)
	if body == "" {
		return "", "", "The description has a title and no body."
	}
	report, err := os.ReadFile(filepath.Join(p.Dir, p.SpecDir, "review-report.md"))
	if err == nil && ReviewSuggestions(string(report)) > 0 && !reviewNotes.MatchString(body) {
		return "", "", "The reviewer made suggestions. List them under a `## Review notes` heading."
	}
	return title, body + "\n", ""
}

var (
	reviewNotes = regexp.MustCompile(`(?m)^##\s+Review notes\s*$`)
	listItem    = regexp.MustCompile(`(?m)^\s*[-*]\s+\S`)
)

// ReviewSuggestions counts the list items of a review report's
// Suggestions section.
func ReviewSuggestions(report string) int {
	_, rest, ok := strings.Cut(report, "\n## Suggestions")
	if !ok {
		return 0
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return len(listItem.FindAllString(rest, -1))
}

// Prompt is what the PR writer gets.
func (p *PullRequest) Prompt(branch string, try int, feedback string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Use the kobo-pr skill to write the pull request description of branch %s, "+
		"the work item of %s.\n\n", branch, p.SpecDir)
	b.WriteString("The repository is in /work, and the inputs are in /job. ")
	fmt.Fprintf(&b, "If AGENTS.md asks for a changelog fragment, it is %s.\n", FragmentPath(branch))
	if try > 1 && feedback != "" {
		fmt.Fprintf(&b, "\nThis is try %d. The last try failed this check, so fix what it says:\n\n```text\n%s\n```\n", try, feedback)
	}
	return b.String()
}

// FragmentPath is the changelog fragment of a branch:
// .changes/<branch without its type>.md.
func FragmentPath(branch string) string {
	_, name, ok := strings.Cut(branch, "/")
	if !ok {
		name = branch
	}
	return path.Join(fragmentDir, name+".md")
}

// FragmentChecker adds the changelog fragment check to check.
func FragmentChecker(check Checker) Checker {
	return func(dir, msgFile string, textFiles []string) (string, error) {
		out, err := check(dir, msgFile, textFiles)
		cmd := exec.Command("go", "run", "./cmd/changelog", "check")
		cmd.Dir = dir
		var buf bytes.Buffer
		cmd.Stdout, cmd.Stderr = &buf, &buf
		if cerr := cmd.Run(); cerr != nil && err == nil {
			err = cerr
		}
		return out + buf.String(), err
	}
}

// ClearWriting runs the clear-writing script on a file.
func ClearWriting(dir, file string) (string, error) {
	cmd := exec.Command("python3", "-B", ".agents/skills/clear-writing/scripts/check.py", file)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// AppPublisher pushes and opens pull requests as the GitHub App. It
// reads pull requests with the gh CLI, in Dir. It mints a token for
// each call, which lasts an hour. With Lease set, Push may replace a
// branch on origin that was rebased. Without it, Push is a plain push.
type AppPublisher struct {
	GH
	App   *ghapp.App
	Lease bool
}

// Push pushes the branch to the app's push URL, then fetches it from
// origin and sets it as the upstream. With Lease set, it pushes
// with a lease on the hash of refs/remotes/origin/<branch>, which is
// what kobo last saw of the branch, so a rebased branch replaces the old one only when origin
// still holds that hash. Without Lease, git refuses a branch that is
// not a fast-forward.
func (a AppPublisher) Push(branch string) error {
	ctx := context.Background()
	token, err := a.App.Token(ctx)
	if err != nil {
		return err
	}
	g := Git{a.Dir}
	args := []string{branch}
	if a.Lease {
		// The lease is the hash kobo last saw. It is empty when kobo
		// has not seen the branch on origin.
		hash, _ := g.Run("rev-parse", "--verify", "-q", "refs/remotes/origin/"+branch)
		args = []string{"--force-with-lease=refs/heads/" + branch + ":" + hash, branch}
	}
	if err := a.App.Push(g, token, args...); err != nil {
		if strings.Contains(err.Error(), "(stale info)") {
			return fmt.Errorf("branch %s on origin changed since kobo read it: bring its commits into the local branch (rebase onto origin/%s or merge it), then run again", branch, branch)
		}
		return err
	}
	if _, err := g.Run("fetch", "-q", "origin", "+refs/heads/"+branch+":refs/remotes/origin/"+branch); err != nil {
		return err
	}
	return setUpstream(g, "origin", branch)
}

// Create opens the pull request from branch to main as the app.
func (a AppPublisher) Create(branch, title, bodyFile string) (string, error) {
	body, err := os.ReadFile(bodyFile)
	if err != nil {
		return "", err
	}
	ctx := context.Background()
	token, err := a.App.Token(ctx)
	if err != nil {
		return "", err
	}
	return a.App.CreatePR(ctx, token, branch, title, string(body))
}
