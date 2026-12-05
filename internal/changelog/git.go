package changelog

import (
	"bufio"
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	// ErrShallowClone means the repository's history is cut short, so the
	// releases cannot be rebuilt from it.
	ErrShallowClone = errors.New("shallow clone, full history is needed")
	// ErrNoChangelog means the commit has no CHANGELOG.md to put the
	// releases in.
	ErrNoChangelog = errors.New("no CHANGELOG.md in the commit")
	// ErrSharedCommit means two release tags point to one commit. Only
	// one of them could hold the commit's changes, so the other would
	// drop out of the changelog.
	ErrSharedCommit = errors.New("two release tags on one commit")
)

// FragmentDir holds the changelog fragments, relative to the repository.
const FragmentDir = ".changes"

// ShippedPaths are the paths whose changes reach the site and the MCP
// server. A release needs a change under one of them.
var ShippedPaths = []string{"cmd", "internal", "web", "go.mod", "go.sum"}

// Options select what Releases and Generate read.
type Options struct {
	// Commit is the commit to build at, HEAD when empty. Fragments and
	// CHANGELOG.md are read as they are in this commit.
	Commit string
	// Since is the newest release that is not generated, such as
	// "v0.16.0". Only newer releases are listed. When empty, or when no
	// such tag exists, every release is listed.
	Since string
	// Unreleased lists the changes after the newest release in an
	// Unreleased section.
	Unreleased bool
	// Base, such as "origin/main", treats the commits after it as one
	// pull request that is not merged yet. Their fragments count
	// together, and when they add none, one entry stands in for all of
	// them. A pull request build sets it, so its own commits are listed
	// as they will be once merged.
	Base string
}

// PendingTitle stands in for a pull request that is not merged yet and
// adds no fragment, since its title is not in git.
const PendingTitle = "This pull request, which adds no fragment"

// Release is one release, or the unreleased changes when Version is
// empty.
type Release struct {
	Version string // "0.17.0", without the v
	Date    string // the tag's date, YYYY-MM-DD
	Notes   Notes
	// StandIns are the entries that stand in for a missing fragment:
	// commits that change a shipped path and add none.
	StandIns []string
}

var releaseTag = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// commit is one commit on the first-parent history.
type commit struct {
	hash      string
	merge     bool
	subject   string
	body      string
	fragments []string // fragment paths it adds, compared to its first parent
	shipped   bool     // it changes a shipped path, compared to its first parent
}

// Releases rebuilds the releases at opt.Commit, newest first, from the
// release tags and the fragments on its first-parent history. A fragment
// belongs to the first release tagged at or after the commit that last
// added it. Its text is read at opt.Commit, so a later fix shows in the
// release it first shipped in. A commit that changes a shipped path but
// adds no fragment is listed under Changed: a merge by its pull request
// title, any other commit by its subject.
func Releases(dir string, opt Options) ([]Release, error) {
	g, err := newGitRunner(dir)
	if err != nil {
		return nil, err
	}
	target, err := g.revParse(cmp.Or(opt.Commit, "HEAD"))
	if err != nil {
		return nil, err
	}
	return g.releases(target, opt)
}

func (g *gitRunner) releases(target string, opt Options) ([]Release, error) {
	tags, err := g.releaseTags()
	if err != nil {
		return nil, err
	}

	// The range starts after the Since release, when it exists.
	rangeArg := target
	since, hasSince := tags.byName[opt.Since]
	if hasSince {
		rangeArg = since.commit + ".." + target
	}
	commits, err := g.firstParent(rangeArg)
	if err != nil {
		return nil, err
	}
	if opt.Base != "" {
		if commits, err = g.collapse(commits, opt.Base, target); err != nil {
			return nil, err
		}
	}

	// Fragment text at the target commit, read in one git process.
	var paths []string
	for _, c := range commits {
		paths = append(paths, c.fragments...)
	}
	texts, err := g.readFiles(target, paths)
	if err != nil {
		return nil, err
	}

	var releases []Release
	var pending Release
	for _, c := range commits {
		if err := addCommit(&pending, c, texts); err != nil {
			return nil, err
		}
		tag, ok := tags.byCommit[c.hash]
		if !ok || (hasSince && !versionNewer(tag.nums, since.nums)) {
			continue
		}
		pending.Version, pending.Date = tag.name[1:], tag.date
		releases = append(releases, pending)
		pending = Release{}
	}
	if opt.Unreleased && !pending.Notes.Empty() {
		releases = append(releases, pending)
	}
	slices.Reverse(releases)
	return releases, nil
}

// addCommit adds a commit's fragments to the release, or its stand-in
// entry.
func addCommit(r *Release, c commit, texts map[string][]byte) error {
	added := false
	for _, path := range c.fragments {
		text, ok := texts[path]
		if !ok {
			continue // removed again by the target commit
		}
		n, err := ParseFragment(path, text)
		if err != nil {
			return err
		}
		r.Notes.Merge(n)
		added = true
	}
	if !added && c.shipped {
		if title := standIn(c); title != "" {
			r.Notes.Add("Changed", title)
			r.StandIns = append(r.StandIns, title)
		}
	}
	return nil
}

// conventional matches a Conventional Commits subject, to strip its
// type and scope from a stand-in entry.
var conventional = regexp.MustCompile(`^[a-z]+(\([^)]*\))?!?: `)

// standIn returns the entry for a commit without a fragment: a merge's
// pull request title, the first line of its body, or any other commit's
// subject without its type and scope. The first letter is a capital.
func standIn(c commit) string {
	title := c.subject
	if c.merge {
		for _, line := range strings.Split(c.body, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				title = line
				break
			}
		}
	}
	title = strings.TrimSpace(conventional.ReplaceAllString(title, ""))
	if title == "" {
		return ""
	}
	first, size := utf8.DecodeRuneInString(title)
	return string(unicode.ToUpper(first)) + title[size:]
}

// Generate writes the changelog at opt.Commit: CHANGELOG.md as it is in
// that commit, with the releases put before its first "## " heading. The
// result depends only on the commit, never on the working tree.
func Generate(dir string, opt Options) ([]byte, error) {
	g, err := newGitRunner(dir)
	if err != nil {
		return nil, err
	}
	target, err := g.revParse(cmp.Or(opt.Commit, "HEAD"))
	if err != nil {
		return nil, err
	}
	releases, err := g.releases(target, opt)
	if err != nil {
		return nil, err
	}
	files, err := g.readFiles(target, []string{"CHANGELOG.md"})
	if err != nil {
		return nil, err
	}
	archive, ok := files["CHANGELOG.md"]
	if !ok {
		return nil, fmt.Errorf("%w %s", ErrNoChangelog, target)
	}
	return Render(archive, releases), nil
}

// Render puts the releases into a changelog file before its first "## "
// heading, or at its end when it has none.
func Render(archive []byte, releases []Release) []byte {
	head, tail := string(archive), ""
	if strings.HasPrefix(head, "## ") {
		head, tail = "", head
	} else if i := strings.Index(head, "\n## "); i >= 0 {
		head, tail = head[:i+1], head[i+1:]
	}

	var b strings.Builder
	b.WriteString(strings.TrimRight(head, "\n"))
	for _, r := range releases {
		b.WriteString("\n\n")
		b.WriteString(strings.TrimRight(Section(r.Version, r.Date, r.Notes), "\n"))
	}
	if tail != "" {
		b.WriteString("\n\n")
		b.WriteString(strings.TrimRight(tail, "\n"))
	}
	b.WriteString("\n")
	return []byte(b.String())
}

type tag struct {
	name   string
	commit string
	date   string
	nums   [3]int
}

type tagSet struct {
	byName   map[string]tag
	byCommit map[string]tag // the release tag on each commit
}

func versionNewer(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

// gitRunner runs git in one repository.
type gitRunner struct {
	git string
	dir string
}

func newGitRunner(dir string) (*gitRunner, error) {
	git, err := exec.LookPath("git")
	if err != nil {
		return nil, fmt.Errorf("git is not available: %w", err)
	}
	g := &gitRunner{git: git, dir: dir}
	out, err := g.run(nil, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(out)) == "true" {
		return nil, fmt.Errorf("%w: %s", ErrShallowClone, dir)
	}
	return g, nil
}

// run runs git with the C locale and returns its output. stdin may be nil.
func (g *gitRunner) run(stdin io.Reader, args ...string) ([]byte, error) {
	cmd := exec.Command(g.git, append([]string{"-c", "core.quotepath=off"}, args...)...)
	cmd.Dir = g.dir
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.Stdin = stdin
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s in %s: %w: %s", args[0], g.dir, err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func (g *gitRunner) revParse(rev string) (string, error) {
	out, err := g.run(nil, "rev-parse", "--verify", "--quiet", rev+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("no commit %q: %w", rev, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// releaseTags lists the vX.Y.Z tags with the commit each points to,
// annotated or not, and the tag's date. Two release tags on one commit
// are an error. Extra arguments, such as --merged=<commit>, narrow the
// list.
func (g *gitRunner) releaseTags(extra ...string) (tagSet, error) {
	args := append([]string{"for-each-ref",
		"--format=%(refname:short)%09%(objectname)%09%(*objectname)%09%(creatordate:short)"},
		extra...)
	out, err := g.run(nil, append(args, "refs/tags/v*")...)
	if err != nil {
		return tagSet{}, err
	}
	set := tagSet{byName: map[string]tag{}, byCommit: map[string]tag{}}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 4 {
			continue
		}
		m := releaseTag.FindStringSubmatch(f[0])
		if m == nil {
			continue
		}
		t := tag{name: f[0], commit: cmp.Or(f[2], f[1]), date: f[3]}
		for i := range t.nums {
			t.nums[i], _ = strconv.Atoi(m[i+1])
		}
		if prev, ok := set.byCommit[t.commit]; ok {
			older, newer := prev.name, t.name
			if versionNewer(prev.nums, t.nums) {
				older, newer = newer, older
			}
			return tagSet{}, fmt.Errorf("%w: %s and %s both tag %.7s; delete one of them",
				ErrSharedCommit, older, newer, t.commit)
		}
		set.byName[t.name] = t
		set.byCommit[t.commit] = t
	}
	return set, nil
}

// Record separators for git log output: they cannot occur in a commit
// message that git accepts as text.
const (
	recStart = "\x01"
	fieldSep = "\x02"
	recEnd   = "\x03"
)

// firstParent lists the first-parent commits in rangeArg, oldest first,
// with the fragments each adds and whether it changes a shipped path.
// Merges are compared to their first parent, so a fragment added on a
// merged branch counts for the merge. Three git processes read it,
// however long the history is.
func (g *gitRunner) firstParent(rangeArg string) ([]commit, error) {
	out, err := g.run(nil, "log", "--first-parent", "--reverse",
		"--format="+recStart+"%H"+fieldSep+"%P"+fieldSep+"%s"+fieldSep+"%b"+recEnd, rangeArg)
	if err != nil {
		return nil, err
	}
	var commits []commit
	index := map[string]int{}
	for _, rec := range strings.Split(string(out), recStart) {
		rec, _, _ = strings.Cut(rec, recEnd)
		f := strings.SplitN(rec, fieldSep, 4)
		if len(f) != 4 {
			continue
		}
		index[f[0]] = len(commits)
		commits = append(commits, commit{
			hash:    f[0],
			merge:   len(strings.Fields(f[1])) > 1,
			subject: f[2],
			body:    f[3],
		})
	}

	// Fragments added, newest change last, so a fragment added again
	// after a delete counts from its last add.
	out, err = g.run(nil, "log", "--first-parent", "--reverse", "--diff-merges=first-parent",
		"--no-renames", "--name-status", "--format="+recStart+"%H", rangeArg, "--", FragmentDir+"/")
	if err != nil {
		return nil, err
	}
	lastAdd := map[string]string{} // fragment path → commit that last added it
	var current string
	for _, line := range strings.Split(string(out), "\n") {
		if h, ok := strings.CutPrefix(line, recStart); ok {
			current = h
			continue
		}
		status, path, ok := strings.Cut(line, "\t")
		if !ok || !strings.HasSuffix(path, ".md") {
			continue
		}
		switch status {
		case "A":
			lastAdd[path] = current
		case "D":
			delete(lastAdd, path)
		}
	}
	paths := make([]string, 0, len(lastAdd))
	for p := range lastAdd {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	for _, p := range paths {
		if i, ok := index[lastAdd[p]]; ok {
			commits[i].fragments = append(commits[i].fragments, p)
		}
	}

	// Commits that change a shipped path.
	args := []string{"log", "--first-parent", "--diff-merges=first-parent", "--no-patch", "--format=%H", rangeArg, "--"}
	out, err = g.run(nil, append(args, ShippedPaths...)...)
	if err != nil {
		return nil, err
	}
	for _, h := range strings.Fields(string(out)) {
		if i, ok := index[h]; ok {
			commits[i].shipped = true
		}
	}
	return commits, nil
}

// readFiles returns the content of each path as it is in commit, read in
// one git process. A path that does not exist there is left out.
func (g *gitRunner) readFiles(commit string, paths []string) (map[string][]byte, error) {
	files := map[string][]byte{}
	if len(paths) == 0 {
		return files, nil
	}
	var in bytes.Buffer
	for _, p := range paths {
		fmt.Fprintf(&in, "%s:%s\n", commit, p)
	}
	out, err := g.run(&in, "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	r := bufio.NewReader(bytes.NewReader(out))
	for _, p := range paths {
		header, err := r.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("git cat-file: read header for %s: %w", p, err)
		}
		f := strings.Fields(header)
		if len(f) == 2 && f[1] == "missing" {
			continue
		}
		if len(f) != 3 {
			return nil, fmt.Errorf("git cat-file: unexpected header %q for %s", header, p)
		}
		size, err := strconv.Atoi(f[2])
		if err != nil {
			return nil, fmt.Errorf("git cat-file: bad size in %q: %w", header, err)
		}
		data := make([]byte, size+1) // the content and its trailing newline
		if _, err := io.ReadFull(r, data); err != nil {
			return nil, fmt.Errorf("git cat-file: read %s: %w", p, err)
		}
		files[p] = data[:size]
	}
	return files, nil
}

// collapse joins the commits after base into one commit at the end, as
// the merge of a pull request would be: it adds all their fragments, and
// changes a shipped path when any of them does.
func (g *gitRunner) collapse(commits []commit, base, target string) ([]commit, error) {
	baseHash, err := g.revParse(base)
	if err != nil {
		return nil, err
	}
	out, err := g.run(nil, "rev-list", baseHash+".."+target)
	if err != nil {
		return nil, err
	}
	after := map[string]bool{}
	for _, h := range strings.Fields(string(out)) {
		after[h] = true
	}
	pending := commit{hash: target, merge: true, subject: PendingTitle}
	kept := commits[:0:0]
	for _, c := range commits {
		if !after[c.hash] {
			kept = append(kept, c)
			continue
		}
		pending.fragments = append(pending.fragments, c.fragments...)
		pending.shipped = pending.shipped || c.shipped
	}
	if len(kept) == len(commits) {
		return commits, nil
	}
	return append(kept, pending), nil
}
