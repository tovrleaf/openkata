package changelog

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Types are the Conventional Commits types the git-naming rule allows.
var Types = []string{
	"feat", "fix", "docs", "style", "refactor", "perf", "test",
	"build", "ci", "chore", "revert", "release",
}

// ErrSubject is wrapped by every error about a commit subject that does
// not follow Conventional Commits.
var ErrSubject = errors.New("commit subject does not follow Conventional Commits")

// Subject is a parsed commit subject: type(scope)!: description.
type Subject struct {
	Type        string
	Scope       string // empty when the subject has none
	Breaking    bool   // the subject has "!" before the colon
	Description string
}

var subjectRe = regexp.MustCompile(`^([a-z]+)(\(([^()]*)\))?(!)?: (.*)$`)

// ParseSubject reads a commit subject in the Conventional Commits form
// type(scope)!: description, with an optional scope and "!". The type
// must be one of Types. An error wraps ErrSubject and says what is wrong.
func ParseSubject(s string) (Subject, error) {
	fail := func(format string, args ...any) (Subject, error) {
		return Subject{}, fmt.Errorf("%w: %q: %s", ErrSubject, s, fmt.Sprintf(format, args...))
	}
	m := subjectRe.FindStringSubmatch(s)
	if m == nil {
		head, _, found := strings.Cut(s, ":")
		switch {
		case !found:
			return fail("want type(scope): description, with a colon and a space")
		case !strings.HasPrefix(s[len(head):], ": "):
			return fail("want a space after the colon")
		default:
			return fail("want a lowercase type, an optional (scope) and an optional ! before the colon")
		}
	}
	sub := Subject{Type: m[1], Scope: m[3], Breaking: m[4] == "!", Description: m[5]}
	if !slices.Contains(Types, sub.Type) {
		return fail("type %q is not one of %s", sub.Type, strings.Join(Types, ", "))
	}
	if m[2] == "()" {
		return fail("the scope is empty; leave out the parentheses")
	}
	if strings.TrimSpace(sub.Description) == "" {
		return fail("the description is empty")
	}
	return sub, nil
}

// breakingFooter matches a Conventional Commits breaking change footer.
var breakingFooter = regexp.MustCompile(`(?m)^BREAKING[ -]CHANGE: `)

// IsBreaking reports whether a commit is a breaking change: its subject
// has "!", or its body has a BREAKING CHANGE footer.
func IsBreaking(sub Subject, body string) bool {
	return sub.Breaking || breakingFooter.MatchString(body)
}

// Next is the release a commit makes.
type Next struct {
	// Version is the release tag, such as "v0.17.0", or "" when the
	// commit makes no release.
	Version string
	// New is false when the commit already has this release tag, so it
	// must not be tagged again.
	New bool
}

// NextRelease works out the release that commit makes, HEAD when empty.
// A commit that already has a release tag gives that tag back, not new.
// Otherwise the commits that count are those since the newest release
// tag the commit contains that change a shipped path, leaving out merge
// commits. With none, there is no release. A feat raises the minor
// number and any other type the patch. A breaking change raises the
// major number, or the minor while the major is 0. A subject that does
// not parse counts as a patch, since the checks on pull requests catch
// it before it reaches main.
func NextRelease(dir, commit string) (Next, error) {
	g, err := newGitRunner(dir)
	if err != nil {
		return Next{}, err
	}
	target, err := g.revParse(cmp.Or(commit, "HEAD"))
	if err != nil {
		return Next{}, err
	}
	tags, err := g.releaseTags("--merged=" + target)
	if err != nil {
		return Next{}, err
	}
	if t, ok := tags.byCommit[target]; ok {
		return Next{Version: t.name}, nil
	}

	var newest tag
	for _, t := range tags.byName {
		if newest.name == "" || versionNewer(t.nums, newest.nums) {
			newest = t
		}
	}
	rangeArg := target
	if newest.name != "" {
		rangeArg = newest.commit + ".." + target
	}

	args := []string{"log", "--no-merges",
		"--format=" + recStart + "%s" + fieldSep + "%b" + recEnd, rangeArg, "--"}
	out, err := g.run(nil, append(args, ShippedPaths...)...)
	if err != nil {
		return Next{}, err
	}
	counted, minor, breaking := 0, false, false
	for _, rec := range strings.Split(string(out), recStart) {
		rec, _, _ = strings.Cut(rec, recEnd)
		subject, body, ok := strings.Cut(rec, fieldSep)
		if !ok {
			continue
		}
		counted++
		sub, err := ParseSubject(subject)
		if err != nil {
			continue
		}
		minor = minor || sub.Type == "feat"
		breaking = breaking || IsBreaking(sub, body)
	}
	if counted == 0 {
		return Next{}, nil
	}

	v := newest.nums
	switch {
	case breaking && v[0] > 0:
		v = [3]int{v[0] + 1, 0, 0}
	case breaking || minor:
		v = [3]int{v[0], v[1] + 1, 0}
	default:
		v[2]++
	}
	return Next{Version: fmt.Sprintf("v%d.%d.%d", v[0], v[1], v[2]), New: true}, nil
}

// BadSubject is a commit whose subject does not parse.
type BadSubject struct {
	Hash string
	Err  error
}

// CheckSubjects parses the subject of every non-merge commit in
// rangeArg, such as "origin/main..HEAD", and returns those that do not
// follow Conventional Commits, oldest first.
func CheckSubjects(dir, rangeArg string) ([]BadSubject, error) {
	g, err := newGitRunner(dir)
	if err != nil {
		return nil, err
	}
	out, err := g.run(nil, "log", "--no-merges", "--reverse", "--format=%h"+fieldSep+"%s", rangeArg)
	if err != nil {
		return nil, err
	}
	var bad []BadSubject
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		hash, subject, ok := strings.Cut(line, fieldSep)
		if !ok {
			continue
		}
		if _, err := ParseSubject(subject); err != nil {
			bad = append(bad, BadSubject{Hash: hash, Err: err})
		}
	}
	return bad, nil
}
