package factory

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// RunIn runs git with extra environment variables and stdin.
func (g Git) RunIn(env []string, stdin io.Reader, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.Dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdin = stdin
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return strings.TrimRight(out.String(), "\n"), fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(errOut.String()))
	}
	return strings.TrimRight(out.String(), "\n"), nil
}

// FilesAt returns the files of commit, by path, with their modes and
// links. Submodules are left out.
func FilesAt(g Git, commit string) (map[string]sandbox.File, error) {
	list, err := g.Run("ls-tree", "-r", "-z", commit)
	if err != nil {
		return nil, err
	}
	type entry struct{ mode, blob, path string }
	var entries []entry
	var in bytes.Buffer
	for _, rec := range strings.Split(list, "\x00") {
		// <mode> SP <type> SP <object> TAB <path>
		meta, p, ok := strings.Cut(rec, "\t")
		if !ok {
			continue
		}
		f := strings.Fields(meta)
		if len(f) != 3 || f[1] != "blob" {
			continue
		}
		entries = append(entries, entry{f[0], f[2], p})
		in.WriteString(f[2] + "\n")
	}
	cmd := exec.Command("git", "cat-file", "--batch")
	cmd.Dir = g.Dir
	cmd.Stdin = &in
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git cat-file --batch: %w", err)
	}
	r := bufio.NewReader(bytes.NewReader(out))
	files := make(map[string]sandbox.File, len(entries))
	for _, e := range entries {
		header, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		f := strings.Fields(header) // <object> <type> <size>
		if len(f) != 3 {
			return nil, fmt.Errorf("git cat-file: %q", header)
		}
		size, _ := strconv.Atoi(f[2])
		data := make([]byte, size+1) // and the newline after it
		if _, err := io.ReadFull(r, data); err != nil {
			return nil, err
		}
		data = data[:size]
		switch e.mode {
		case "120000":
			files[e.path] = sandbox.File{Link: string(data)}
		case "100755":
			files[e.path] = sandbox.File{Data: data, Mode: 0o755}
		default:
			files[e.path] = sandbox.File{Data: data, Mode: 0o644}
		}
	}
	return files, nil
}

// Change is one file a task added, changed or removed.
type Change struct {
	Path    string
	File    sandbox.File
	Removed bool
}

func executable(m fs.FileMode) bool { return m&0o111 != 0 }

func sameFile(a, b sandbox.File) bool {
	return a.Link == b.Link && bytes.Equal(a.Data, b.Data) && executable(a.Mode) == executable(b.Mode)
}

// Changes compares the files sent into a VM with the workspace that
// came back. It returns the changes in path order, and the paths of
// links that were added, removed or changed.
func Changes(sent, got map[string]sandbox.File) (changes []Change, links []string) {
	for p, g := range got {
		s, ok := sent[p]
		if ok && sameFile(s, g) {
			continue
		}
		if g.Link != "" || (ok && s.Link != "") {
			links = append(links, p)
			continue
		}
		changes = append(changes, Change{Path: p, File: g})
	}
	for p, s := range sent {
		if _, ok := got[p]; ok {
			continue
		}
		if s.Link != "" {
			links = append(links, p)
			continue
		}
		changes = append(changes, Change{Path: p, Removed: true})
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	sort.Strings(links)
	return changes, links
}

// Checker checks a task's commit message and the changed lines of its
// text files, in the worktree at dir where the work is in place but not
// committed. A failed check returns its output and an error.
type Checker func(dir, msgFile string, textFiles []string) (string, error)

// MakeChecker runs make commit-check on the message and the
// clear-writing script on the changed lines of the text files.
func MakeChecker(dir, msgFile string, textFiles []string) (string, error) {
	var out bytes.Buffer
	var failed error
	run := func(name string, args ...string) {
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		cmd.Stdout, cmd.Stderr = &out, &out
		if err := cmd.Run(); err != nil && failed == nil {
			failed = err
		}
	}
	run("make", "-s", "commit-check", "MSG="+msgFile)
	if len(textFiles) > 0 {
		run("python3", append([]string{"-B", ".agents/skills/clear-writing/scripts/check.py", "--changed", "HEAD"}, textFiles...)...)
	}
	return out.String(), failed
}

// Applier applies builders' work to a work item's worktree, one task
// at a time.
type Applier struct {
	Dir       string // the worktree
	TasksFile string // the plan, relative to Dir, such as specs/0040-x/tasks.md
	Check     Checker
	// Trailer is added to a message that has no Assisted-by line, such
	// as "Assisted-by: Claude Code:claude-sonnet-5-5".
	Trailer string
	Now     func() time.Time
	mu      sync.Mutex
}

// Work is what a builder's VM returned for one task.
type Work struct {
	Task    *Task  // nil for work that is not a task, such as a changelog fragment
	Base    string // the commit whose files the VM got
	Sent    map[string]sandbox.File
	Got     map[string]sandbox.File
	Message string
}

// ErrHandEdit is wrapped when the worktree has a change made by hand
// in a file the task changes.
var ErrHandEdit = errors.New("the worktree has uncommitted changes in files the task changed")

// Apply commits a builder's work on top of HEAD:
//
//  1. Compare the files sent with the workspace. A changed link stops
//     the run, and a change to the plan is dropped. A change to the
//     rest of the spec folder fails the try.
//  2. Build a tree from Base and the changes in a temporary index.
//  3. If HEAD moved past Base, merge with git merge-tree. A conflict
//     sends the task back to run on the new HEAD.
//  4. Set the task Done and add a progress line to the plan, when
//     the work is a task.
//  5. Move the worktree to the tree with git read-tree -m -u, which
//     refuses to overwrite a change made by hand.
//  6. Check the message and the changed text. On a failure, move the
//     worktree back to HEAD.
//  7. Commit the tree on HEAD with the message.
func (a *Applier) Apply(w Work) AttemptResult {
	a.mu.Lock()
	defer a.mu.Unlock()
	g := Git{a.Dir}
	label := "kobo: pull request"
	if w.Task != nil {
		label = "kobo: task " + w.Task.ID
	}

	got, err := dropIgnored(g, w.Sent, w.Got)
	if err != nil {
		return stopped(err)
	}
	changes, links := Changes(w.Sent, got)
	if len(links) > 0 {
		return AttemptResult{Outcome: Stopped, Err: fmt.Errorf("the task added, removed or changed links, which kobo never commits: %s", strings.Join(links, ", "))}
	}
	// The runner writes the plan, and the user writes the rest of the
	// spec folder. The verifier checks the code against the spec, so
	// the work it checks must not change the spec. A fix task may say in
	// a report why a finding is not a problem, so the reports are open.
	specDir := path.Dir(a.TasksFile) + "/"
	reports := []string{specDir + "validation-report.md", specDir + "review-report.md"}
	kept := changes[:0]
	var text, spec []string
	for _, c := range changes {
		if c.Path == a.TasksFile {
			continue // dropped: the runner marks the task Done
		}
		if strings.HasPrefix(c.Path, specDir) && !slices.Contains(reports, c.Path) {
			spec = append(spec, c.Path)
			continue
		}
		kept = append(kept, c)
		if !c.Removed && isText(c.Path) {
			text = append(text, c.Path)
		}
	}
	if len(spec) > 0 {
		return AttemptResult{Outcome: Failed, Feedback: "The task changed the spec folder, which only the user changes: " +
			strings.Join(spec, ", ") + ". Leave those files as they are."}
	}
	if len(kept) == 0 {
		return AttemptResult{Outcome: Failed, Feedback: "The task changed no file. Make the change the task asks for."}
	}

	tmp, err := os.MkdirTemp("", "kobo-apply-")
	if err != nil {
		return stopped(err)
	}
	defer os.RemoveAll(tmp)

	tree, err := buildTree(g, filepath.Join(tmp, "index"), w.Base, kept)
	if err != nil {
		return stopped(err)
	}
	head, err := g.Run("rev-parse", "HEAD")
	if err != nil {
		return stopped(err)
	}
	if head != w.Base {
		side, err := g.Run("commit-tree", tree, "-p", w.Base, "-m", label)
		if err != nil {
			return stopped(err)
		}
		merged, err := g.Run("merge-tree", "--write-tree", "--no-messages", head, side)
		if err != nil {
			// Exit status 1 is a conflict; its first line is still a tree.
			// Any other status, such as 128, is git failing.
			if exitCode(err) == 1 {
				return AttemptResult{Outcome: Conflict}
			}
			return stopped(err)
		}
		tree = strings.SplitN(merged, "\n", 2)[0]
	}

	if IsResolveTask(w.Task) {
		if fb := leftMarkers(g, tree, w.Task); fb != "" {
			return AttemptResult{Outcome: Failed, Feedback: fb}
		}
	}

	msg := strings.TrimSpace(w.Message)
	if msg == "" {
		return AttemptResult{Outcome: Failed, Feedback: "There is no commit message. Write it to /job/out/commit-msg."}
	}
	if a.Trailer != "" && !strings.Contains(msg, "\nAssisted-by:") {
		msg += "\n\n" + a.Trailer
	}
	if w.Task != nil {
		tree, err = a.markDone(g, filepath.Join(tmp, "index2"), tree, w.Task, strings.SplitN(msg, "\n", 2)[0])
		if err != nil {
			return stopped(err)
		}
	}

	// Fresh file stats, so an untouched file is not taken for an edit.
	g.Run("update-index", "-q", "--refresh")
	if _, err := g.Run("read-tree", "-m", "-u", head, tree); err != nil {
		return stopped(fmt.Errorf("%w: %v", ErrHandEdit, err))
	}
	msgFile := filepath.Join(tmp, "commit-msg")
	if err := os.WriteFile(msgFile, []byte(msg+"\n"), 0o644); err != nil {
		return a.undo(g, tree, head, err)
	}
	if a.Check != nil {
		if out, err := a.Check(a.Dir, msgFile, text); err != nil {
			if _, uerr := g.Run("read-tree", "-m", "-u", tree, head); uerr != nil {
				return stopped(fmt.Errorf("a check failed, and the worktree could not go back to HEAD: %v", uerr))
			}
			return AttemptResult{Outcome: Failed, Feedback: strings.TrimSpace(out)}
		}
	}
	commit, err := g.Run("commit-tree", tree, "-p", head, "-F", msgFile)
	if err != nil {
		return a.undo(g, tree, head, err)
	}
	if _, err := g.Run("update-ref", "-m", label, "HEAD", commit, head); err != nil {
		return a.undo(g, tree, head, err)
	}
	return AttemptResult{Outcome: Committed}
}

// dropIgnored leaves out the files a VM added that .gitignore ignores,
// such as build output. A file that was sent is kept even when it
// matches, since git tracks it.
func dropIgnored(g Git, sent, got map[string]sandbox.File) (map[string]sandbox.File, error) {
	var added []string
	for p := range got {
		if _, ok := sent[p]; !ok {
			added = append(added, p)
		}
	}
	if len(added) == 0 {
		return got, nil
	}
	out, err := g.RunIn(nil, strings.NewReader(strings.Join(added, "\x00")+"\x00"),
		"check-ignore", "--no-index", "--stdin", "-z")
	if err != nil && exitCode(err) != 1 { // 1: nothing ignored
		return nil, err
	}
	if out == "" {
		return got, nil
	}
	kept := make(map[string]sandbox.File, len(got))
	for p, f := range got {
		kept[p] = f
	}
	for _, p := range strings.Split(out, "\x00") {
		delete(kept, p)
	}
	return kept, nil
}

func stopped(err error) AttemptResult { return AttemptResult{Outcome: Stopped, Err: err} }

// undo moves the worktree back to head after a failure, and stops.
func (a *Applier) undo(g Git, tree, head string, err error) AttemptResult {
	if _, uerr := g.Run("read-tree", "-m", "-u", tree, head); uerr != nil {
		err = fmt.Errorf("%v; and the worktree could not go back to HEAD: %v", err, uerr)
	}
	return stopped(err)
}

// buildTree writes the tree of base with changes applied, using index
// as a temporary index file.
func buildTree(g Git, index, base string, changes []Change) (string, error) {
	env := []string{"GIT_INDEX_FILE=" + index}
	if _, err := g.RunIn(env, nil, "read-tree", base); err != nil {
		return "", err
	}
	for _, c := range changes {
		if c.Removed {
			if _, err := g.RunIn(env, nil, "update-index", "--force-remove", "--", c.Path); err != nil {
				return "", err
			}
			continue
		}
		blob, err := g.RunIn(nil, bytes.NewReader(c.File.Data), "hash-object", "-w", "--stdin")
		if err != nil {
			return "", err
		}
		mode := "100644"
		if executable(c.File.Mode) {
			mode = "100755"
		}
		if _, err := g.RunIn(env, nil, "update-index", "--add", "--cacheinfo", mode+","+blob+","+c.Path); err != nil {
			return "", err
		}
	}
	return g.RunIn(env, nil, "write-tree")
}

// markDone returns tree with the task set Done in the plan and a line
// added to its progress log.
func (a *Applier) markDone(g Git, index, tree string, t *Task, subject string) (string, error) {
	data, err := g.Run("cat-file", "blob", tree+":"+a.TasksFile)
	if err != nil {
		return "", err
	}
	p, err := ParseTasks([]byte(data + "\n"))
	if err != nil {
		return "", err
	}
	if err := p.SetStatus(t.ID, "Done"); err != nil {
		return "", err
	}
	now := time.Now
	if a.Now != nil {
		now = a.Now
	}
	p.AddProgress(fmt.Sprintf("- %s, task %s: %s", now().Format("2006-01-02"), t.ID, subject))
	return buildTree(g, index, tree, []Change{{Path: a.TasksFile, File: sandbox.File{Data: p.Bytes(), Mode: 0o644}}})
}

// isText reports whether the clear-writing check reads the file. Eval
// fixtures are left out, as in make ci.
func isText(p string) bool {
	if strings.Contains("/"+p, "/evals/") {
		return false
	}
	switch strings.ToLower(filepath.Ext(p)) {
	case ".md", ".markdown", ".mdx", ".txt", ".templ":
		return true
	}
	return false
}
