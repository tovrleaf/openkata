package factory

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// maxTitle is the longest pull request title, as github-create-pr sets.
const maxTitle = 70

// fragmentDir holds the changelog fragments.
const fragmentDir = ".changes/"

// Publisher pushes a branch and opens its pull request.
type Publisher interface {
	GitHub
	// Push pushes the branch, with make push YES=1.
	Push() error
	// Create opens a pull request from branch to main and returns its URL.
	Create(branch, title, bodyFile string) (string, error)
}

// PullRequest opens the pull request of a verified work item. A PR
// writer VM writes the description and, when AGENTS.md asks for one, a
// changelog fragment. The host checks both, commits the fragment,
// pushes and opens the pull request. It never merges.
type PullRequest struct {
	Dir      string // the worktree
	SpecDir  string // specs/NNNN-slug, relative to Dir
	Harness  sandbox.Harness
	Model    string
	Snapshot string
	Sandbox  sandbox.Sandbox
	Secrets  []sandbox.Secret
	Domains  []string // the toolchain's
	Memory   string
	CPUs     int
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
	Tries     int
	State     string // the run state folder
	Out       io.Writer
	Now       func() time.Time
}

func (p *PullRequest) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

func (p *PullRequest) printf(format string, args ...any) {
	if p.Out != nil {
		fmt.Fprintf(p.Out, format, args...)
	}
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
		p.printf("%s already has a pull request, %s. Push new commits with make push.\n", branch, pr.URL)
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
			p.printf("The pull request description failed a check, try %d of %d.\n", try, tries)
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
		if err := p.GitHub.Push(); err != nil {
			return "", fmt.Errorf("pushing %s: %w", branch, err)
		}
		url, err := p.GitHub.Create(branch, title, bodyFile)
		if err != nil {
			return "", fmt.Errorf("opening the pull request: %w", err)
		}
		p.printf("Opened %s. Review and merge it; kobo never merges.\n", url)
		return url, nil
	}
	return "", fmt.Errorf("the pull request description failed its checks %d times:\n%s", tries, feedback)
}

// write runs one PR writer job and checks what it wrote. It commits the
// fragment when there is one. A failed check returns why, for the next
// try; an error stops the run.
func (p *PullRequest) write(ctx context.Context, g Git, branch string, try int, feedback string) (title, body, why string, err error) {
	base, err := g.Run("merge-base", "main", "HEAD")
	if err != nil {
		return "", "", "", fmt.Errorf("finding the merge base with main: %w", err)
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
	job := agentJob(p.Harness, p.Model, p.Snapshot, sent, p.Prompt(branch, try, feedback))
	job.Files["/job/diff.patch"] = sandbox.Text([]byte(diff + "\n"))
	job.Files["/job/log.txt"] = sandbox.Text([]byte(logText + "\n"))
	job.Domains = append(job.Domains, p.Domains...)
	job.Secrets, job.Memory, job.CPUs = p.Secrets, p.Memory, p.CPUs

	start := p.now()
	p.printf("Writing the pull request description, try %d.\n", try)
	res, err := p.Sandbox.Run(ctx, job)
	logged := Job{Role: "pr writer", Start: start, Seconds: p.now().Sub(start).Seconds()}
	record := func(result string) {
		logged.Result = result
		if lerr := AddJob(p.State, logged); lerr != nil {
			p.printf("writing the job log: %v\n", lerr)
		}
	}
	if err != nil {
		record("error")
		return "", "", "", fmt.Errorf("the PR writer VM: %w", err)
	}
	if r, perr := p.Harness.ParseResult(res.Stdout); perr == nil {
		logged.Tokens = r.Tokens
		if until, limited := p.Harness.UsageLimit(r, p.now()); limited {
			record("usage limit")
			return "", "", "", fmt.Errorf("the PR writer: %w%s", ErrLimit, untilText(until))
		}
	}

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
		p.printf("Committed the changelog fragment.\n")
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

// GHPublisher pushes with make push YES=1 and opens pull requests with
// the gh CLI, in Dir.
type GHPublisher struct {
	GH
	Out io.Writer
}

// Push runs make push YES=1.
func (g GHPublisher) Push() error {
	cmd := exec.Command("make", "-s", "push", "YES=1")
	cmd.Dir = g.Dir
	cmd.Stdout, cmd.Stderr = g.Out, g.Out
	return cmd.Run()
}

// Create runs gh pr create.
func (g GHPublisher) Create(branch, title, bodyFile string) (string, error) {
	cmd := exec.Command("gh", "pr", "create", "--base", "main", "--head", branch,
		"--title", title, "--body-file", bodyFile)
	cmd.Dir = g.Dir
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("gh pr create: %w: %s", err, strings.TrimSpace(errOut.String()))
	}
	lines := strings.Fields(out.String())
	if len(lines) == 0 {
		return "", fmt.Errorf("gh pr create printed no URL")
	}
	return lines[len(lines)-1], nil
}
