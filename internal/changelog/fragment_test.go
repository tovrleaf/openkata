package changelog

import (
	"errors"
	"slices"
	"testing"
)

func TestParseFragment(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want map[string][]string
	}{
		{
			"one heading",
			"### Added\n- A changelog page\n",
			map[string][]string{"Added": {"A changelog page"}},
		},
		{
			"two headings with blank lines",
			"### Added\n\n- One\n- Two\n\n### Fixed\n- Three\n",
			map[string][]string{"Added": {"One", "Two"}, "Fixed": {"Three"}},
		},
		{
			"wrapped entry is joined",
			"### Changed\n- The footer links the release\n  to its section\n- Next\n",
			map[string][]string{"Changed": {"The footer links the release to its section", "Next"}},
		},
		{
			"same heading twice is merged",
			"### Fixed\n- One\n### Fixed\n- Two\n",
			map[string][]string{"Fixed": {"One", "Two"}},
		},
		{
			"trailing spaces and CRLF",
			"### Removed  \r\n- Old page \r\n",
			map[string][]string{"Removed": {"Old page"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseFragment("x.md", []byte(tt.in))
			if err != nil {
				t.Fatalf("ParseFragment(%q) error = %v", tt.in, err)
			}
			for _, h := range Headings {
				if !slices.Equal(got.Entries(h), tt.want[h]) {
					t.Errorf("ParseFragment(%q) %s = %q, want %q", tt.in, h, got.Entries(h), tt.want[h])
				}
			}
		})
	}
}

func TestParseFragmentErrors(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		wantLine int
	}{
		{"empty file", "", 0},
		{"blank lines only", "\n\n", 0},
		{"unknown heading", "### Improved\n- x\n", 1},
		{"heading at level 2", "## Added\n- x\n", 1},
		{"title heading", "# Notes\n### Added\n- x\n", 1},
		{"entry before heading", "- x\n### Added\n- y\n", 1},
		{"text under heading", "### Added\nSome text\n", 2},
		{"empty entry", "### Added\n- \n", 2},
		{"heading without entries", "### Added\n### Fixed\n- x\n", 1},
		{"last heading without entries", "### Added\n- x\n### Fixed\n", 3},
		{"indented line after blank", "### Added\n- x\n\n  more\n", 4},
		{"star list", "### Added\n* x\n", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseFragment("x.md", []byte(tt.in))
			if !errors.Is(err, ErrFragment) {
				t.Fatalf("ParseFragment(%q) error = %v, want %v", tt.in, err, ErrFragment)
			}
			var fe *FragmentError
			if !errors.As(err, &fe) {
				t.Fatalf("ParseFragment(%q) error = %T, want *FragmentError", tt.in, err)
			}
			if fe.File != "x.md" || fe.Line != tt.wantLine {
				t.Errorf("ParseFragment(%q) error at %s:%d, want x.md:%d (%v)", tt.in, fe.File, fe.Line, tt.wantLine, err)
			}
		})
	}
}

func TestNotesMerge(t *testing.T) {
	var a, b Notes
	a.Add("Fixed", "a fix")
	a.Add("Added", "a feature")
	b.Add("Added", "b feature")
	b.Add("Security", "b security")

	a.Merge(b)

	want := map[string][]string{
		"Added":    {"a feature", "b feature"},
		"Fixed":    {"a fix"},
		"Security": {"b security"},
	}
	for _, h := range Headings {
		if !slices.Equal(a.Entries(h), want[h]) {
			t.Errorf("after Merge, %s = %q, want %q", h, a.Entries(h), want[h])
		}
	}
	if (Notes{}).Empty() != true || a.Empty() {
		t.Errorf("Empty() = %v for zero Notes and %v for merged, want true and false", (Notes{}).Empty(), a.Empty())
	}
}

func TestSection(t *testing.T) {
	var n Notes
	n.Add("Fixed", "A broken link")
	n.Add("Added", "A changelog page")
	n.Add("Added", "A footer link")

	tests := []struct {
		name    string
		version string
		date    string
		want    string
	}{
		{
			"release",
			"0.17.0", "2026-11-27",
			"## [0.17.0] - 2026-11-27\n\n### Added\n- A changelog page\n- A footer link\n\n### Fixed\n- A broken link\n",
		},
		{
			"unreleased",
			"", "",
			"## [Unreleased]\n\n### Added\n- A changelog page\n- A footer link\n\n### Fixed\n- A broken link\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Section(tt.version, tt.date, n); got != tt.want {
				t.Errorf("Section(%q, %q) = %q, want %q", tt.version, tt.date, got, tt.want)
			}
		})
	}

	t.Run("body has no release heading", func(t *testing.T) {
		want := "\n### Added\n- A changelog page\n- A footer link\n\n### Fixed\n- A broken link\n"
		if got := Body(n); got != want {
			t.Errorf("Body() = %q, want %q", got, want)
		}
	})
}
