// Package changelog reads the changelog fragments in .changes/ and writes
// release notes in the Keep a Changelog format.
package changelog

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Headings are the Keep a Changelog headings a fragment may use, in the
// order a release lists them.
var Headings = []string{"Added", "Changed", "Deprecated", "Removed", "Fixed", "Security"}

// ErrFragment is wrapped by every error about a malformed fragment.
var ErrFragment = errors.New("invalid changelog fragment")

// FragmentError says which fragment, and which line in it, is malformed.
// Line is 0 when the problem is the whole file.
type FragmentError struct {
	File string
	Line int
	Msg  string
}

func (e *FragmentError) Error() string {
	if e.Line == 0 {
		return fmt.Sprintf("%s: %s", e.File, e.Msg)
	}
	return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Msg)
}

func (e *FragmentError) Unwrap() error { return ErrFragment }

// Notes are changelog entries grouped by heading. The zero value is empty
// and ready to use.
type Notes struct {
	entries map[string][]string
}

// Add appends an entry under heading. It panics on a heading that is not
// one of Headings, since callers only pass known ones.
func (n *Notes) Add(heading, entry string) {
	if !slices.Contains(Headings, heading) {
		panic("changelog: unknown heading " + heading)
	}
	if n.entries == nil {
		n.entries = map[string][]string{}
	}
	n.entries[heading] = append(n.entries[heading], entry)
}

// Merge appends the entries of other, heading by heading, after the ones
// already in n.
func (n *Notes) Merge(other Notes) {
	for _, h := range Headings {
		for _, e := range other.entries[h] {
			n.Add(h, e)
		}
	}
}

// Entries returns the entries under heading, in the order they were added.
func (n Notes) Entries(heading string) []string {
	return n.entries[heading]
}

// Empty reports whether n has no entries.
func (n Notes) Empty() bool {
	for _, e := range n.entries {
		if len(e) > 0 {
			return false
		}
	}
	return true
}

// ParseFragment reads one fragment. A fragment holds only level-3
// headings from Headings, each followed by "- " list entries. An entry
// may wrap onto indented lines, which are joined with single spaces.
// Blank lines are ignored. Anything else is a *FragmentError.
func ParseFragment(file string, data []byte) (Notes, error) {
	var notes Notes
	heading := ""     // the heading entries go under, "" before the first
	headingLine := 0  // where heading started, for an empty-heading error
	headingCount := 0 // entries under heading so far
	var entry *string // the entry continuation lines join, nil if none
	fail := func(line int, format string, args ...any) (Notes, error) {
		return Notes{}, &FragmentError{File: file, Line: line, Msg: fmt.Sprintf(format, args...)}
	}
	closeHeading := func() error {
		if heading != "" && headingCount == 0 {
			return &FragmentError{File: file, Line: headingLine, Msg: fmt.Sprintf("heading %q has no entries", heading)}
		}
		return nil
	}

	sc := bufio.NewScanner(bytes.NewReader(data))
	for lineNo := 1; sc.Scan(); lineNo++ {
		line := strings.TrimRight(sc.Text(), " \t\r")
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			entry = nil
		case strings.HasPrefix(line, "#"):
			name, ok := strings.CutPrefix(line, "### ")
			name = strings.TrimSpace(name)
			if !ok || !slices.Contains(Headings, name) {
				return fail(lineNo, "heading %q is not one of ### %s", line, strings.Join(Headings, ", ### "))
			}
			if err := closeHeading(); err != nil {
				return Notes{}, err
			}
			heading, headingLine, headingCount, entry = name, lineNo, 0, nil
		case strings.HasPrefix(line, "- "):
			if heading == "" {
				return fail(lineNo, "entry comes before any heading")
			}
			text := strings.TrimSpace(line[2:])
			if text == "" {
				return fail(lineNo, "entry is empty")
			}
			notes.Add(heading, text)
			headingCount++
			list := notes.entries[heading]
			entry = &list[len(list)-1]
		case line != trimmed && entry != nil:
			// An indented line continues the entry above it.
			*entry += " " + trimmed
		default:
			return fail(lineNo, "text %q is not a heading or a \"- \" entry", trimmed)
		}
	}
	if err := sc.Err(); err != nil {
		return Notes{}, fmt.Errorf("read %s: %w", file, err)
	}
	if err := closeHeading(); err != nil {
		return Notes{}, err
	}
	if notes.Empty() {
		return fail(0, "fragment has no entries")
	}
	return notes, nil
}

// Section renders one release in the Keep a Changelog form:
//
//	## [0.17.0] - 2026-11-27
//
//	### Added
//	- An entry
//
// Only headings with entries are written, in the order of Headings. An
// empty version renders the "## [Unreleased]" section, which has no date.
func Section(version, date string, notes Notes) string {
	var b strings.Builder
	if version == "" {
		b.WriteString("## [Unreleased]\n")
	} else {
		fmt.Fprintf(&b, "## [%s] - %s\n", version, date)
	}
	b.WriteString(Body(notes))
	return b.String()
}

// Body renders the headings and entries of a release without its "## "
// heading, as a GitHub release shows them. Each heading is preceded by a
// blank line.
func Body(notes Notes) string {
	var b strings.Builder
	for _, h := range Headings {
		entries := notes.entries[h]
		if len(entries) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n### %s\n", h)
		for _, e := range entries {
			fmt.Fprintf(&b, "- %s\n", e)
		}
	}
	return b.String()
}
