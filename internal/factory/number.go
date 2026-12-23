package factory

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// numberTries is how many numbers Reserve tries before it gives up.
const numberTries = 5

var (
	numberedBranch = regexp.MustCompile(`^[a-z]+/(\d{4})-`)
	numberedSpec   = regexp.MustCompile(`^specs/(\d{4})-`)
	slugBranch     = regexp.MustCompile(`^([a-z]+)/([a-z0-9][a-z0-9-]*)$`)
	numberLine     = regexp.MustCompile(`^(\d{4}) (\S+) (\S+)$`)
)

// numbersBranch is the branch that holds the reserved numbers, and
// numbersFile the file on it with one line for each number.
const (
	numbersBranch = "specs-index"
	numbersFile   = "spec-numbers.txt"
)

// scanNumbers returns each spec number on any local or remote-tracking
// branch, with the branch name that has it, or else the spec folder.
// It reads the specs/NNNN-* folders each branch holds and the branch
// names of the form <type>/NNNN-*. It does not fetch.
func scanNumbers(g Git) (map[int]string, error) {
	refs, err := g.Run("for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes")
	if err != nil {
		return nil, err
	}
	found := map[int]string{}
	fromBranch := map[int]bool{}
	see := func(re *regexp.Regexp, s string, branch bool) {
		m := re.FindStringSubmatch(s)
		if m == nil {
			return
		}
		n, _ := strconv.Atoi(m[1])
		if branch {
			found[n], fromBranch[n] = s, true
		} else if !fromBranch[n] {
			found[n] = s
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
		see(numberedBranch, name, true)
		files, err := g.Run("ls-tree", "--name-only", ref, "specs/")
		if err != nil {
			return nil, err
		}
		for _, f := range strings.Fields(files) {
			see(numberedSpec, f, false)
		}
	}
	return found, nil
}

// NextNumber returns one more than the highest spec number on any local
// or remote-tracking branch: the specs/NNNN-* folders each branch holds,
// and the branch names of the form <type>/NNNN-*. It does not fetch.
func NextNumber(g Git) (int, error) {
	found, err := scanNumbers(g)
	if err != nil {
		return 0, err
	}
	highest := 0
	for n := range found {
		if n > highest {
			highest = n
		}
	}
	return highest + 1, nil
}

// PushFunc pushes with git push arguments, to the remote that the
// caller picked. kobo number passes one that pushes as the GitHub App.
type PushFunc func(args ...string) error

// runStdin runs git with args and stdin, and returns its output
// without the trailing newline.
func runStdin(g Git, stdin string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.Dir
	cmd.Stdin = strings.NewReader(stdin)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(errOut.String()))
	}
	return strings.TrimRight(out.String(), "\n"), nil
}

// numberEntry is one line of spec-numbers.txt.
type numberEntry struct {
	N          int
	Name, Date string // the branch, or spec folder, and the date
}

func (e numberEntry) String() string {
	return fmt.Sprintf("%04d %s %s", e.N, e.Name, e.Date)
}

// parseNumbers reads the lines of spec-numbers.txt. A line that does
// not parse is an error that names it.
func parseNumbers(text string) ([]numberEntry, error) {
	var entries []numberEntry
	for i, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		m := numberLine.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("%s line %d %q: want NNNN <branch> <date>", numbersFile, i+1, line)
		}
		n, _ := strconv.Atoi(m[1])
		entries = append(entries, numberEntry{n, m[2], m[3]})
	}
	return entries, nil
}

// readNumbers returns the entries on the remote's specs-index and the
// commit they came from. A remote with no such branch gets the entries
// that the NextNumber scan finds, each dated today, and an empty
// commit. It fetches the branch first.
func readNumbers(g Git, remote string) ([]numberEntry, string, error) {
	head, err := g.Run("ls-remote", "--heads", remote, "refs/heads/"+numbersBranch)
	if err != nil {
		return nil, "", err
	}
	if head == "" {
		found, err := scanNumbers(g)
		if err != nil {
			return nil, "", err
		}
		var entries []numberEntry
		today := time.Now().UTC().Format("2006-01-02")
		for n, name := range found {
			entries = append(entries, numberEntry{n, name, today})
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].N < entries[j].N })
		return entries, "", nil
	}
	tracking := "refs/remotes/" + remote + "/" + numbersBranch
	if _, err := g.Run("fetch", "-q", remote, "+refs/heads/"+numbersBranch+":"+tracking); err != nil {
		return nil, "", err
	}
	parent, err := g.Run("rev-parse", tracking)
	if err != nil {
		return nil, "", err
	}
	text, err := g.Run("show", parent+":"+numbersFile)
	if err != nil {
		return nil, "", err
	}
	entries, err := parseNumbers(text)
	return entries, parent, err
}

// numbersCommit builds a commit that holds entries as spec-numbers.txt,
// on parent when it is not empty. It writes objects only: it does not
// touch the worktree, the index or any branch.
func numbersCommit(g Git, entries []numberEntry, parent string, n int) (string, error) {
	var text strings.Builder
	for _, e := range entries {
		text.WriteString(e.String() + "\n")
	}
	blob, err := runStdin(g, text.String(), "hash-object", "-w", "--stdin")
	if err != nil {
		return "", err
	}
	tree, err := runStdin(g, fmt.Sprintf("100644 blob %s\t%s\n", blob, numbersFile), "mktree")
	if err != nil {
		return "", err
	}
	// A fixed identity, since the commit is bookkeeping and the clone
	// may have none.
	args := []string{"-c", "user.name=kobo", "-c", "user.email=kobo@localhost", "commit-tree", tree, "-m", fmt.Sprintf("Reserve %04d", n)}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	return g.Run(args...)
}

// ReserveNumber adds a line for branch, <type>/<slug>, to
// spec-numbers.txt on the remote's specs-index, with the next number,
// and returns the number. It pushes a new commit with no force and no
// lease, so the remote refuses it when someone else moved the branch.
// Then it reads the branch again and tries the next number, up to
// numberTries times. It never touches the worktree.
func ReserveNumber(g Git, remote string, push PushFunc, branch string, out io.Writer) (int, error) {
	m := slugBranch.FindStringSubmatch(branch)
	if m == nil {
		return 0, fmt.Errorf("branch %q: want <type>/<slug>, as kobo new makes", branch)
	}
	for try := 0; try < numberTries; try++ {
		entries, parent, err := readNumbers(g, remote)
		if err != nil {
			return 0, err
		}
		n := 1
		for _, e := range entries {
			if e.N >= n {
				n = e.N + 1
			}
		}
		name := fmt.Sprintf("%s/%04d-%s", m[1], n, m[2])
		entries = append(entries, numberEntry{n, name, time.Now().UTC().Format("2006-01-02")})
		commit, err := numbersCommit(g, entries, parent, n)
		if err != nil {
			return 0, err
		}
		pushErr := push("-q", commit+":refs/heads/"+numbersBranch)
		if pushErr == nil {
			fmt.Fprintf(out, "Reserved %04d: pushed %s to %s.\n", n, numbersBranch, remote)
			return n, nil
		}
		head, err := g.Run("ls-remote", "--heads", remote, "refs/heads/"+numbersBranch)
		if err != nil {
			return 0, pushErr
		}
		if tip, _, _ := strings.Cut(head, "\t"); tip == parent {
			// The branch did not move, so the push failed for another reason.
			return 0, pushErr
		}
		fmt.Fprintf(out, "%04d is taken on %s; trying the next number.\n", n, remote)
	}
	return 0, fmt.Errorf("no free number after %d tries", numberTries)
}

// Reserve gives the current branch, <type>/<slug>, the next spec
// number: it fetches from remote, reserves the number on specs-index
// with push, and then renames the branch to <type>/NNNN-<slug>. It
// pushes nothing else. When the push fails, the branch keeps its name.
// A branch that has a number keeps it. Reserve returns the number and
// the branch name.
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
	n, err := ReserveNumber(g, remote, push, branch, out)
	if err != nil {
		return 0, "", err
	}
	name := fmt.Sprintf("%s/%04d-%s", m[1], n, m[2])
	if _, err := g.Run("branch", "-m", branch, name); err != nil {
		return 0, "", fmt.Errorf("reserved %04d, but could not rename %s: %w", n, branch, err)
	}
	return n, name, nil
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
