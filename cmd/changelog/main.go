// Command changelog checks the changelog fragments and commit subjects,
// and builds the site's changelog and release notes from git.
//
//	changelog [-dir DIR] [-since TAG] COMMAND [ARGS]
//
// Commands:
//
//	check                 check every fragment in .changes/
//	unreleased [-base REF]
//	                      print the notes not released yet; with -base,
//	                      the commits after REF count as one pull request
//	write [-unreleased] FILE
//	                      write the whole changelog to FILE
//	notes VERSION         print one release's notes without its heading
//	check-commits RANGE   check the subjects of the commits in RANGE
//	check-message [FILE]  check a commit message's subject, from FILE or
//	                      standard input
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tovrleaf/openkata/internal/changelog"
)

// sinceDefault is the newest release before the changelog was
// generated. Its notes and older ones stay as GitHub releases.
const sinceDefault = "v0.16.0"

const usage = `usage: changelog [-dir DIR] [-since TAG] COMMAND [ARGS]

commands:
  check                  check every fragment in .changes/
  unreleased [-base REF] print the notes not released yet; with -base,
                         the commits after REF count as one pull request
  write [-unreleased] FILE
                         write the whole changelog to FILE
  notes VERSION          print one release's notes without its heading
  check-commits RANGE    check the subjects of the commits in RANGE
  check-message [FILE]   check a commit message's subject
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// errUsage is returned by a command whose flags are wrong.
var errUsage = errors.New("usage")

// run runs the command and returns the exit code: 0 on success, 1 when a
// check fails or the command errs, 2 on a usage error.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("changelog", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }
	dir := fs.String("dir", ".", "repository directory")
	since := fs.String("since", sinceDefault, "newest release that is not generated")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return 2
	}
	cmd, rest := fs.Arg(0), fs.Args()[1:]

	var err error
	switch cmd {
	case "check":
		err = check(*dir, stdout)
	case "unreleased":
		err = unreleased(*dir, *since, rest, stdout, stderr)
	case "write":
		err = write(*dir, *since, rest, stderr)
	case "notes":
		if len(rest) != 1 {
			fs.Usage()
			return 2
		}
		err = notes(*dir, *since, rest[0], stdout)
	case "check-commits":
		if len(rest) != 1 {
			fs.Usage()
			return 2
		}
		err = checkCommits(*dir, rest[0], stdout)
	case "check-message":
		err = checkMessage(rest, stdin)
	default:
		fmt.Fprintf(stderr, "changelog: unknown command %q\n", cmd)
		fs.Usage()
		return 2
	}
	if errors.Is(err, errUsage) {
		return 2 // the flag set has printed the error and usage
	}
	if err != nil {
		fmt.Fprintln(stderr, "changelog:", err)
		return 1
	}
	return 0
}

// errCheck reports that a check found problems it has already printed.
var errCheck = errors.New("check failed")

// check parses every fragment in the working tree's .changes/ and lists
// every problem, not only the first.
func check(dir string, out io.Writer) error {
	paths, err := filepath.Glob(filepath.Join(dir, changelog.FragmentDir, "*.md"))
	if err != nil {
		return err
	}
	failed := 0
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if _, err := changelog.ParseFragment(filepath.ToSlash(rel), data); err != nil {
			fmt.Fprintln(out, err)
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("%w: %d of %d fragments are malformed", errCheck, failed, len(paths))
	}
	fmt.Fprintf(out, "%d fragments are valid\n", len(paths))
	return nil
}

// unreleased prints the Unreleased section, and the changes to shipped
// files that have no fragment.
func unreleased(dir, since string, args []string, out, log io.Writer) error {
	fs := flag.NewFlagSet("unreleased", flag.ContinueOnError)
	fs.SetOutput(log)
	base := fs.String("base", "", "count the commits after this ref as one pull request")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}
	releases, err := changelog.Releases(dir, changelog.Options{Since: since, Unreleased: true, Base: *base})
	if err != nil {
		return err
	}
	if len(releases) == 0 || releases[0].Version != "" {
		fmt.Fprintln(out, "No unreleased changes.")
		return nil
	}
	r := releases[0]
	fmt.Fprint(out, changelog.Section("", "", r.Notes))
	if len(r.StandIns) > 0 {
		fmt.Fprintf(out, "\nThese changes have no fragment in %s/, so their title stands in:\n", changelog.FragmentDir)
		for _, s := range r.StandIns {
			fmt.Fprintf(out, "- %s\n", s)
		}
	}
	return nil
}

// write writes the whole changelog to a file, creating its directory.
func write(dir, since string, args []string, log io.Writer) error {
	fs := flag.NewFlagSet("write", flag.ContinueOnError)
	fs.SetOutput(log)
	withUnreleased := fs.Bool("unreleased", false, "add the notes not released yet")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}
	if fs.NArg() != 1 {
		return errors.New("write needs one file name")
	}
	data, err := changelog.Generate(dir, changelog.Options{Since: since, Unreleased: *withUnreleased})
	if err != nil {
		return err
	}
	file := fs.Arg(0)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o644)
}

// notes prints one release's headings and entries, as a GitHub release
// shows them.
func notes(dir, since, version string, out io.Writer) error {
	version = strings.TrimPrefix(version, "v")
	releases, err := changelog.Releases(dir, changelog.Options{Since: since})
	if err != nil {
		return err
	}
	i := slices.IndexFunc(releases, func(r changelog.Release) bool { return r.Version == version })
	if i < 0 {
		return fmt.Errorf("no release v%s after %s", version, since)
	}
	fmt.Fprint(out, strings.TrimLeft(changelog.Body(releases[i].Notes), "\n"))
	return nil
}

// checkCommits lists the commits in a range whose subject does not follow
// Conventional Commits.
func checkCommits(dir, rangeArg string, out io.Writer) error {
	bad, err := changelog.CheckSubjects(dir, rangeArg)
	if err != nil {
		return err
	}
	for _, b := range bad {
		fmt.Fprintf(out, "%s: %v\n", b.Hash, b.Err)
	}
	if len(bad) > 0 {
		return fmt.Errorf("%w: %d commits in %s break the format; reword them with git rebase", errCheck, len(bad), rangeArg)
	}
	return nil
}

// skippedPrefixes start subjects that git writes itself, for merges and
// for commits that a later rebase folds into another.
var skippedPrefixes = []string{"Merge ", "fixup! ", "squash! ", "amend! "}

// checkMessage checks the subject of a commit message: its first line
// that is neither empty nor a git comment.
func checkMessage(args []string, stdin io.Reader) error {
	in := stdin
	if len(args) > 0 && args[0] != "-" {
		f, err := os.Open(args[0])
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		for _, p := range skippedPrefixes {
			if strings.HasPrefix(line, p) {
				return nil
			}
		}
		_, err := changelog.ParseSubject(line)
		return err
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return errors.New("the commit message is empty")
}
