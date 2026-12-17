package factory

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/tovrleaf/openkata/internal/exclude"
	"github.com/tovrleaf/openkata/internal/sandbox"
)

// outDir is where a builder's /job/out lands in the workspace that
// comes back. The job command copies it there, since only /work is
// copied out of a VM. The runner takes it out before applying.
const outDir = ".kobo-out/"

// skillsDir holds the repository's local skills, as links into skills/
// or as folders.
const skillsDir = ".agents/skills/"

// Builder runs one try of a task in a fresh VM and applies its work.
type Builder struct {
	Dir       string // the worktree
	TasksFile string // the plan, relative to Dir
	Harness   sandbox.Harness
	Model     string
	Snapshot  string
	Sandbox   sandbox.Sandbox
	Secrets   []sandbox.Secret
	Domains   []string // the toolchain's, added to the harness's
	Memory    string
	CPUs      int
	Applier   *Applier
	State     string    // the run state folder, for the job log
	Out       io.Writer // the run's output; nil prints nothing
	Now       func() time.Time
}

func (b *Builder) now() time.Time {
	if b.Now != nil {
		return b.Now()
	}
	return time.Now()
}

// Attempt runs one try of a task: a builder VM with the files at HEAD,
// then Apply. It is the scheduler's Worker.
func (b *Builder) Attempt(ctx context.Context, a Attempt) AttemptResult {
	g := Git{b.Dir}
	base, err := g.Run("rev-parse", "HEAD")
	if err != nil {
		return stopped(err)
	}
	sent, err := FilesAt(g, base)
	if err != nil {
		return stopped(err)
	}
	job := b.Job(sent, a)

	start := b.now()
	res, err := b.Sandbox.Run(ctx, job)
	logged := Job{Role: "builder", Task: a.Task.ID, Start: start, Seconds: b.now().Sub(start).Seconds()}
	record := func(result string) {
		logged.Result = result
		if lerr := AddJob(b.State, logged); lerr != nil {
			if b.Out != nil {
				fmt.Fprintf(b.Out, "writing the job log: %v\n", lerr)
			}
		}
	}
	if ctx.Err() != nil {
		// Ctrl-C or SIGTERM: the VM reports a timeout, but the task
		// did not fail.
		record("stopped")
		return stopped(fmt.Errorf("the run was stopped: %w", ctx.Err()))
	}
	if errors.Is(err, sandbox.ErrTimeout) {
		record("timed out")
		return AttemptResult{Outcome: Failed, Feedback: "The job ran out of time. Do less, or work faster: " + err.Error()}
	}
	if err != nil {
		record("error")
		return stopped(fmt.Errorf("the builder VM: %w", err))
	}
	r, perr := b.Harness.ParseResult(res.Stdout)
	if perr == nil {
		logged.Tokens = r.Tokens
		if until, limited := b.Harness.UsageLimit(r, b.now()); limited {
			record("usage limit")
			return AttemptResult{Outcome: Limited, Until: until}
		}
	}
	if res.ExitCode != 0 || (perr == nil && r.IsError) {
		record("failed")
		return AttemptResult{Outcome: Failed, Feedback: "The builder stopped with an error: " + tail(res.Stderr+"\n"+res.Stdout, 1500)}
	}

	got := map[string]sandbox.File{}
	msg := ""
	for p, f := range res.Workspace {
		switch {
		case p == outDir+"commit-msg":
			msg = string(f.Data)
		case strings.HasPrefix(p, outDir):
		default:
			got[p] = f
		}
	}
	out := b.Applier.Apply(Work{Task: a.Task, Base: base, Sent: sent, Got: got, Message: msg})
	record(map[Outcome]string{Committed: "committed", Failed: "check failed", Conflict: "conflict", Stopped: "stopped"}[out.Outcome])
	return out
}

// Job returns the VM job for one try of a task: the files of HEAD in
// /work, the repository's skills where the harness finds skills, and
// the prompt.
func (b *Builder) Job(sent map[string]sandbox.File, a Attempt) sandbox.Job {
	job := agentJob(b.Harness, b.Model, b.Snapshot, sent, Prompt(b.TasksFile, a))
	job.Domains = append(job.Domains, b.Domains...)
	job.Secrets, job.Memory, job.CPUs = b.Secrets, b.Memory, b.CPUs
	return job
}

// Skills returns the repository's local skills from the files of a
// commit, by name: each folder or link under .agents/skills/, with the
// files an install leaves out left out here too.
func Skills(files map[string]sandbox.File) map[string]map[string]sandbox.File {
	skills := map[string]map[string]sandbox.File{}
	add := func(name, prefix string) {
		for p, f := range files {
			rel, ok := strings.CutPrefix(p, prefix)
			if !ok || f.Link != "" || exclude.FromInstall(rel) {
				continue
			}
			if skills[name] == nil {
				skills[name] = map[string]sandbox.File{}
			}
			skills[name][rel] = f
		}
	}
	var names []string
	seen := map[string]bool{}
	for p := range files {
		rest, ok := strings.CutPrefix(p, skillsDir)
		if !ok {
			continue
		}
		name, _, _ := strings.Cut(rest, "/")
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		if f, ok := files[skillsDir+name]; ok && f.Link != "" {
			// A link such as ../../skills/<name>.
			target := path.Clean(path.Join(path.Dir(skillsDir+name), f.Link))
			add(name, target+"/")
			continue
		}
		add(name, skillsDir+name+"/")
	}
	delete(skills, "README.md")
	return skills
}

// Prompt is what a builder gets for one try of a task.
func Prompt(tasksFile string, a Attempt) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Use the kobo-build skill to build task %s of %s: %s.\n\n", a.Task.ID, tasksFile, a.Task.Title)
	b.WriteString("The repository is in /work, at the commit the task starts from.\n")
	if a.Try > 1 && a.Feedback != "" {
		fmt.Fprintf(&b, "\nThis is try %d. The last try failed this check, so fix what it says:\n\n```text\n%s\n```\n", a.Try, a.Feedback)
	}
	return b.String()
}

// shQuote quotes s for sh.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func tail(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return "…" + s[len(s)-n:]
	}
	return s
}
