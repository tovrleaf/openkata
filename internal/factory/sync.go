package factory

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// SyncResult is what Sync found.
type SyncResult struct {
	// Base is the hash of origin/main the branch sits on after the sync.
	Base string
	// Moved is true when the sync rebased the branch.
	Moved bool
	// Count is how many commits of the branch the rebase moved.
	Count int
	// Conflicts lists the files that conflicted, with their markers
	// committed. It is empty when the rebase was clean.
	Conflicts []string
	// OldBase is the merge base of the branch and origin/main before the
	// rebase.
	OldBase string
}

// Sync fetches main from origin and rebases the branch in g.Dir onto it.
// It commits conflicts that hold markers, and aborts on any other. It
// reports its outcome to out.
func Sync(g Git, out io.Writer) (SyncResult, error) {
	var res SyncResult
	if files, err := g.Run("diff", "--name-only", "HEAD"); err != nil {
		return res, err
	} else if files != "" {
		return res, fmt.Errorf("the worktree has changes that are not committed: %s; commit or stash them and run kobo run again",
			strings.Join(strings.Split(files, "\n"), ", "))
	}

	env := []string{"GIT_TERMINAL_PROMPT=0"}
	if os.Getenv("GIT_SSH_COMMAND") == "" {
		if cfg, _ := g.Run("config", "--get", "core.sshCommand"); cfg == "" {
			env = append(env, "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
		}
	}
	if _, err := g.RunIn(env, nil, "fetch", "-q", "origin", "main"); err != nil {
		return res, err
	}
	base, err := g.Run("rev-parse", "origin/main")
	if err != nil {
		return res, err
	}
	res.Base = base

	if _, err := g.Run("merge-base", "--is-ancestor", base, "HEAD"); err == nil {
		fmt.Fprintln(out, "origin/main has not moved.")
		return res, nil
	}
	// An untracked file that origin/main adds would stop the rebase.
	added, err := g.Run("diff", "--name-only", "-z", "--diff-filter=A", "HEAD", base)
	if err != nil {
		return res, err
	}
	if added != "" {
		untracked, err := g.Run("ls-files", "--others", "--exclude-standard", "-z")
		if err != nil {
			return res, err
		}
		have := map[string]bool{}
		for _, f := range splitNul(untracked) {
			have[f] = true
		}
		var clash []string
		for _, f := range splitNul(added) {
			if have[f] {
				clash = append(clash, f)
			}
		}
		if len(clash) > 0 {
			return SyncResult{}, fmt.Errorf("the worktree has files that are not committed and that origin/main adds: %s; commit or remove them and run kobo run again",
				strings.Join(clash, ", "))
		}
	}

	if res.OldBase, err = g.Run("merge-base", "HEAD", base); err != nil {
		return res, err
	}
	count, err := g.Run("rev-list", "--count", base+"..HEAD")
	if err != nil {
		return res, err
	}
	res.Count, _ = strconv.Atoi(count)
	res.Moved = true

	rebase := []string{"GIT_EDITOR=true"}
	_, rerr := g.RunIn(rebase, nil, "-c", "merge.conflictStyle=diff3", "rebase", base)
	seen := map[string]bool{}
	for rerr != nil {
		unmerged, err := g.Run("diff", "--name-only", "-z", "--diff-filter=U")
		if err != nil {
			g.Run("rebase", "--abort")
			return SyncResult{}, err
		}
		files := splitNul(unmerged)
		if len(files) == 0 {
			g.Run("rebase", "--abort")
			return SyncResult{}, fmt.Errorf("the rebase onto origin/main failed: %w; rebase onto origin/main by hand and run kobo run again", rerr)
		}
		var bad []string
		for _, f := range files {
			if !markedConflict(g, f) {
				bad = append(bad, f)
			}
		}
		if len(bad) > 0 {
			g.Run("rebase", "--abort")
			return SyncResult{}, fmt.Errorf("the rebase onto origin/main has conflicts that kobo cannot mark: %s; rebase onto origin/main by hand and run kobo run again",
				strings.Join(bad, ", "))
		}
		for _, f := range files {
			if !seen[f] {
				seen[f] = true
				res.Conflicts = append(res.Conflicts, f)
			}
		}
		if _, err := g.Run(append([]string{"add", "--"}, files...)...); err != nil {
			g.Run("rebase", "--abort")
			return SyncResult{}, err
		}
		_, rerr = g.RunIn(rebase, nil, "-c", "merge.conflictStyle=diff3", "rebase", "--continue")
	}

	fmt.Fprintf(out, "Rebased onto origin/main at %s. Moved %d commits.\n", short(base), res.Count)
	return res, nil
}

// splitNul splits the output of a git command that ends names with NUL.
func splitNul(s string) []string {
	var out []string
	for _, f := range strings.Split(s, "\x00") {
		if f != "" {
			out = append(out, f)
		}
	}
	return out
}

func short(hash string) string {
	if len(hash) > 7 {
		return hash[:7]
	}
	return hash
}

// markedConflict reports whether file has stages 2 and 3 in the index
// and a line that starts with the start marker.
func markedConflict(g Git, file string) bool {
	stages, err := g.Run("ls-files", "-u", "--", file)
	if err != nil {
		return false
	}
	has := map[string]bool{}
	for _, line := range strings.Split(stages, "\n") {
		// <mode> <hash> <stage>\t<path>
		if f := strings.Fields(line); len(f) >= 3 {
			has[f[2]] = true
		}
	}
	if !has["2"] || !has["3"] {
		return false
	}
	fh, err := os.Open(filepath.Join(g.Dir, file))
	if err != nil {
		return false
	}
	defer fh.Close()
	r := bufio.NewReader(fh)
	for {
		line, err := r.ReadString('\n')
		if strings.HasPrefix(line, "<<<<<<< ") {
			return true
		}
		if err != nil {
			return false
		}
	}
}

// SyncBranch rebases the worktree g onto origin/main and records the
// new base in run and v. A conflict adds the resolve task to the plan
// at tasksFile, which the next build runs. It saves run to state.
func SyncBranch(g Git, tasksFile string, out io.Writer, run *Run, state string, v *Verifier) (SyncResult, error) {
	res, err := Sync(g, out)
	if err != nil {
		return res, err
	}
	run.Base, v.Base = res.Base, res.Base
	if len(res.Conflicts) > 0 {
		if _, err := AddResolveTask(g, tasksFile, res); err != nil {
			return res, err
		}
	}
	return res, run.Save(state)
}
