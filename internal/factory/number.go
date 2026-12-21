package factory

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// numberTries is how many numbers Reserve tries before it gives up.
const numberTries = 5

var (
	numberedBranch = regexp.MustCompile(`^[a-z]+/(\d{4})-`)
	numberedSpec   = regexp.MustCompile(`^specs/(\d{4})-`)
	slugBranch     = regexp.MustCompile(`^([a-z]+)/([a-z0-9][a-z0-9-]*)$`)
)

// NextNumber returns one more than the highest spec number on any local
// or remote-tracking branch: the specs/NNNN-* folders each branch holds,
// and the branch names of the form <type>/NNNN-*. It does not fetch.
func NextNumber(g Git) (int, error) {
	refs, err := g.Run("for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes")
	if err != nil {
		return 0, err
	}
	highest := 0
	see := func(re *regexp.Regexp, s string) {
		if m := re.FindStringSubmatch(s); m != nil {
			if n, _ := strconv.Atoi(m[1]); n > highest {
				highest = n
			}
		}
	}
	for _, ref := range strings.Fields(refs) {
		name := strings.TrimPrefix(ref, "refs/heads/")
		if strings.HasPrefix(ref, "refs/remotes/") {
			// refs/remotes/<remote>/<type>/<name>
			parts := strings.SplitN(strings.TrimPrefix(ref, "refs/remotes/"), "/", 2)
			if len(parts) < 2 || parts[1] == "HEAD" {
				continue
			}
			name = parts[1]
		}
		see(numberedBranch, name)
		files, err := g.Run("ls-tree", "--name-only", ref, "specs/")
		if err != nil {
			return 0, err
		}
		for _, f := range strings.Fields(files) {
			see(numberedSpec, f)
		}
	}
	return highest + 1, nil
}

// PushFunc pushes with git push arguments, to the remote that the
// caller picked. kobo number passes one that pushes as the GitHub App.
type PushFunc func(args ...string) error

// Reserve gives the current branch, <type>/<slug>, the next spec
// number: it fetches from remote, renames the branch to
// <type>/NNNN-<slug> and pushes it with push. The pushed branch is the
// reservation. The push fails when remote has the name already, and
// then Reserve tries the next number. A branch that has a number keeps
// it. Reserve returns the number and the branch name.
func Reserve(g Git, remote string, push PushFunc, out io.Writer) (int, string, error) {
	branch, err := g.Run("branch", "--show-current")
	if err != nil {
		return 0, "", err
	}
	if m := numberedBranch.FindStringSubmatch(branch); m != nil {
		n, _ := strconv.Atoi(m[1])
		fmt.Fprintf(out, "%s has number %04d already.\n", branch, n)
		return n, branch, nil
	}
	m := slugBranch.FindStringSubmatch(branch)
	if m == nil {
		return 0, "", fmt.Errorf("branch %q: want <type>/<slug>, as kobo new makes", branch)
	}
	if _, err := g.Run("fetch", "-q", "--prune", remote); err != nil {
		return 0, "", err
	}
	n, err := NextNumber(g)
	if err != nil {
		return 0, "", err
	}
	current := branch
	// On any failure the branch gets its old name back. A numbered name
	// means the number is reserved, so it must not stay after a push
	// that failed.
	reserved := false
	defer func() {
		if !reserved && current != branch {
			if _, err := g.Run("branch", "-m", current, branch); err != nil {
				fmt.Fprintf(out, "Could not rename %s back to %s: %v\n", current, branch, err)
			}
		}
	}()
	for try := 0; try < numberTries; try, n = try+1, n+1 {
		name := fmt.Sprintf("%s/%04d-%s", m[1], n, m[2])
		if _, err := g.Run("branch", "-m", current, name); err != nil {
			return 0, "", err
		}
		current = name
		// The empty lease fails the push when remote has the branch, but
		// git skips the lease when remote's branch is at the same commit,
		// as two new work items both are at main. So ask first. Two pushes
		// of the same commit in the moment between ask and push can still
		// both succeed.
		taken, err := g.Run("ls-remote", "--heads", remote, "refs/heads/"+name)
		if err != nil {
			return 0, "", err
		}
		if taken == "" {
			err := push("-q", "--force-with-lease=refs/heads/"+name+":", name)
			if err == nil {
				// The push succeeded, so the number is reserved even if
				// the steps below fail.
				reserved = true
				fmt.Fprintf(out, "Reserved %04d: pushed %s to %s.\n", n, name, remote)
				// The push did not go to remote, so fetch the branch
				// and set the upstream here.
				if _, err := g.Run("fetch", "-q", remote, "+refs/heads/"+name+":refs/remotes/"+remote+"/"+name); err != nil {
					fmt.Fprintf(out, "Warning: could not fetch %s: %v\n", name, err)
				} else if err := setUpstream(g, remote, name); err != nil {
					fmt.Fprintf(out, "Warning: could not set the upstream of %s: %v\n", name, err)
				}
				return n, name, nil
			}
			if taken, lsErr := g.Run("ls-remote", "--heads", remote, "refs/heads/"+name); lsErr != nil || taken == "" {
				// Not taken, so the push failed for another reason.
				return 0, "", err
			}
		}
		fmt.Fprintf(out, "%s is taken on %s; trying the next number.\n", name, remote)
	}
	return 0, "", fmt.Errorf("no free number after %d tries; the branch is still %s", numberTries, branch)
}

// setUpstream makes branch track the same branch on remote. It writes
// the config, since git branch -u refuses a remote branch that the
// remote's fetch refspec does not map.
func setUpstream(g Git, remote, branch string) error {
	if _, err := g.Run("config", "branch."+branch+".remote", remote); err != nil {
		return err
	}
	_, err := g.Run("config", "branch."+branch+".merge", "refs/heads/"+branch)
	return err
}
