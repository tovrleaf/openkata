package changelog

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const testArchive = "# Changelog\n\nThe preamble.\n\n## Earlier releases\n\nSee GitHub.\n"

// testRepo is a temporary git repository with commits at fixed dates.
type testRepo struct {
	t   *testing.T
	dir string
	n   int // pull requests merged so far, for their numbers
}

func newRepo(t *testing.T) *testRepo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	// Stop git from finding a repository above the temporary directory.
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	r := &testRepo{t: t, dir: dir}
	r.git("", "init", "-q", "-b", "main")
	r.commit("2026-01-01", "chore: start", map[string]string{
		"CHANGELOG.md": testArchive,
		"web/a.txt":    "a",
	})
	return r
}

// git runs a git command. A non-empty date sets the author, committer
// and tagger date of what it makes, at noon UTC.
func (r *testRepo) git(date string, args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", append([]string{
		"-c", "user.name=Test", "-c", "user.email=test@example.com",
		"-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false",
	}, args...)...)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if date != "" {
		stamp := date + "T12:00:00+0000"
		cmd.Env = append(cmd.Env, "GIT_AUTHOR_DATE="+stamp, "GIT_COMMITTER_DATE="+stamp)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// write writes the files, and deletes those whose content is "".
func (r *testRepo) write(files map[string]string) {
	r.t.Helper()
	for path, content := range files {
		full := filepath.Join(r.dir, path)
		if content == "" {
			if err := os.Remove(full); err != nil {
				r.t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			r.t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			r.t.Fatal(err)
		}
	}
}

// commit writes the files and commits on the current branch.
func (r *testRepo) commit(date, subject string, files map[string]string) {
	r.t.Helper()
	r.write(files)
	r.git(date, "add", "-A")
	r.git(date, "commit", "-q", "--allow-empty", "-m", subject)
}

// merge makes a pull request branch with one commit holding the files,
// and merges it into main as GitHub does, with the title in the body.
func (r *testRepo) merge(date, title string, files map[string]string) {
	r.t.Helper()
	r.n++
	branch := "feature/pr" + string(rune('a'+r.n))
	r.git(date, "switch", "-q", "-c", branch)
	r.commit(date, "feat: work for "+title, files)
	r.git(date, "switch", "-q", "main")
	r.git(date, "merge", "-q", "--no-ff",
		"-m", "Merge pull request #"+string(rune('0'+r.n))+" from o/"+branch, "-m", title, branch)
}

// tag tags HEAD, annotated when a message is given.
func (r *testRepo) tag(date, name string, annotated bool) {
	r.t.Helper()
	if annotated {
		r.git(date, "tag", "-a", name, "-m", "Release "+name)
		return
	}
	r.git(date, "tag", name)
}

// entries flattens a release's notes into "Heading: entry" lines.
func entries(n Notes) []string {
	var out []string
	for _, h := range Headings {
		for _, e := range n.Entries(h) {
			out = append(out, h+": "+e)
		}
	}
	return out
}

type wantRelease struct {
	version string
	date    string
	entries []string
}

func checkReleases(t *testing.T, got []Release, want []wantRelease) {
	t.Helper()
	if len(got) != len(want) {
		var names []string
		for _, r := range got {
			names = append(names, cmpOr(r.Version, "Unreleased"))
		}
		t.Fatalf("Releases() = %v, want %d releases", names, len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.Version != w.version || g.Date != w.date {
			t.Errorf("release %d = %q dated %q, want %q dated %q", i, g.Version, g.Date, w.version, w.date)
		}
		if e := entries(g.Notes); !slices.Equal(e, w.entries) {
			t.Errorf("release %q entries = %q, want %q", w.version, e, w.entries)
		}
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func TestReleasesAssignsFragments(t *testing.T) {
	r := newRepo(t)
	r.tag("2026-01-01", "v0.1.0", false)

	r.merge("2026-01-02", "Add the A page", map[string]string{
		".changes/a.md": "### Added\n- The A page\n",
		"web/a.txt":     "a2",
	})
	r.tag("2026-01-03", "v0.2.0", true)

	r.merge("2026-01-04", "fix: the footer link", map[string]string{"web/footer.txt": "f"})
	r.merge("2026-01-05", "Plan the C feature", map[string]string{"specs/c.md": "plan"})
	r.merge("2026-01-06", "Add C", map[string]string{
		".changes/c.md": "### Added\n- C\n\n### Fixed\n- An old bug\n",
		"cmd/c.go":      "package c",
	})
	r.commit("2026-01-07", "refactor(web): tidy the footer", map[string]string{"web/footer.txt": "f2"})
	r.tag("2026-01-08", "v0.3.0", false)

	r.merge("2026-01-09", "Add D", map[string]string{
		".changes/d.md": "### Changed\n- D\n",
		"web/d.txt":     "d",
	})

	got, err := Releases(r.dir, Options{Since: "v0.1.0", Unreleased: true})
	if err != nil {
		t.Fatalf("Releases() error = %v", err)
	}
	checkReleases(t, got, []wantRelease{
		{"", "", []string{"Changed: D"}},
		// A lightweight tag has no date of its own: it is its commit's.
		{"0.3.0", "2026-01-07", []string{
			"Added: C",
			// A merge without a fragment, by its title without the type.
			"Changed: The footer link",
			// A commit straight on main, by its subject without the type.
			"Changed: Tidy the footer",
			"Fixed: An old bug",
		}},
		// The annotated tag's date is the tag's own.
		{"0.2.0", "2026-01-03", []string{"Added: The A page"}},
	})

	t.Run("stand-ins are recorded", func(t *testing.T) {
		want := []string{"The footer link", "Tidy the footer"}
		if !slices.Equal(got[1].StandIns, want) {
			t.Errorf("release 0.3.0 StandIns = %q, want %q", got[1].StandIns, want)
		}
		if len(got[0].StandIns) != 0 {
			t.Errorf("Unreleased StandIns = %q, want none", got[0].StandIns)
		}
	})

	t.Run("without unreleased", func(t *testing.T) {
		got, err := Releases(r.dir, Options{Since: "v0.1.0"})
		if err != nil {
			t.Fatalf("Releases() error = %v", err)
		}
		if len(got) != 2 || got[0].Version != "0.3.0" {
			t.Errorf("Releases() without Unreleased = %d releases, newest %q, want 2 with 0.3.0", len(got), got[0].Version)
		}
	})

	t.Run("since a newer release", func(t *testing.T) {
		got, err := Releases(r.dir, Options{Since: "v0.2.0"})
		if err != nil {
			t.Fatalf("Releases() error = %v", err)
		}
		if len(got) != 1 || got[0].Version != "0.3.0" {
			t.Errorf("Releases(Since v0.2.0) = %v, want only 0.3.0", got)
		}
	})

	t.Run("at an older commit", func(t *testing.T) {
		got, err := Releases(r.dir, Options{Commit: "v0.2.0", Since: "v0.1.0", Unreleased: true})
		if err != nil {
			t.Fatalf("Releases() error = %v", err)
		}
		checkReleases(t, got, []wantRelease{{"0.2.0", "2026-01-03", []string{"Added: The A page"}}})
	})
}

func TestReleasesUsesFragmentTextAtCommit(t *testing.T) {
	r := newRepo(t)
	r.tag("2026-01-01", "v0.1.0", false)
	r.merge("2026-01-02", "Add A", map[string]string{".changes/a.md": "### Fixed\n- Fixd a typo\n", "web/a.txt": "2"})
	r.tag("2026-01-03", "v0.2.0", false)
	r.merge("2026-01-04", "Fix the note", map[string]string{".changes/a.md": "### Fixed\n- Fixed a typo\n"})
	r.merge("2026-01-05", "Add B", map[string]string{".changes/b.md": "### Added\n- B\n", "web/b.txt": "b"})
	r.tag("2026-01-06", "v0.3.0", false)

	got, err := Releases(r.dir, Options{Since: "v0.1.0"})
	if err != nil {
		t.Fatalf("Releases() error = %v", err)
	}
	checkReleases(t, got, []wantRelease{
		{"0.3.0", "2026-01-05", []string{"Added: B"}},
		{"0.2.0", "2026-01-02", []string{"Fixed: Fixed a typo"}},
	})

	t.Run("old text at the old commit", func(t *testing.T) {
		got, err := Releases(r.dir, Options{Commit: "v0.2.0", Since: "v0.1.0"})
		if err != nil {
			t.Fatalf("Releases() error = %v", err)
		}
		checkReleases(t, got, []wantRelease{{"0.2.0", "2026-01-02", []string{"Fixed: Fixd a typo"}}})
	})
}

func TestReleasesCountsTheLastAdd(t *testing.T) {
	r := newRepo(t)
	r.tag("2026-01-01", "v0.1.0", false)
	r.merge("2026-01-02", "Add A", map[string]string{".changes/a.md": "### Added\n- A\n", "web/a.txt": "2"})
	r.tag("2026-01-03", "v0.2.0", false)
	r.merge("2026-01-04", "Drop A", map[string]string{".changes/a.md": "", "web/a.txt": "3"})
	r.tag("2026-01-05", "v0.3.0", false)
	r.merge("2026-01-06", "Add A again", map[string]string{".changes/a.md": "### Added\n- A again\n", "web/a.txt": "4"})
	r.tag("2026-01-07", "v0.4.0", false)

	got, err := Releases(r.dir, Options{Since: "v0.1.0"})
	if err != nil {
		t.Fatalf("Releases() error = %v", err)
	}
	checkReleases(t, got, []wantRelease{
		{"0.4.0", "2026-01-06", []string{"Added: A again"}},
		{"0.3.0", "2026-01-04", []string{"Changed: Drop A"}},
		// The fragment moved to 0.4.0, where it was last added. 0.2.0's
		// merge is left without one, so its title stands in.
		{"0.2.0", "2026-01-02", []string{"Changed: Add A"}},
	})
}

func TestReleasesWithoutSince(t *testing.T) {
	r := newRepo(t)
	r.tag("2026-01-01", "v0.1.0", false)
	r.merge("2026-01-02", "Add A", map[string]string{".changes/a.md": "### Added\n- A\n"})
	r.tag("2026-01-03", "v0.2.0", false)

	for _, since := range []string{"", "v9.9.9"} {
		got, err := Releases(r.dir, Options{Since: since})
		if err != nil {
			t.Fatalf("Releases(Since %q) error = %v", since, err)
		}
		checkReleases(t, got, []wantRelease{
			{"0.2.0", "2026-01-02", []string{"Added: A"}},
			// The first commit changes web/, and has no fragment.
			{"0.1.0", "2026-01-01", []string{"Changed: Start"}},
		})
	}
}

func TestReleasesRejectsMalformedFragment(t *testing.T) {
	r := newRepo(t)
	r.merge("2026-01-02", "Add A", map[string]string{".changes/a.md": "### Improved\n- A\n"})

	_, err := Releases(r.dir, Options{Unreleased: true})
	if !errors.Is(err, ErrFragment) {
		t.Errorf("Releases() error = %v, want %v", err, ErrFragment)
	}
}

func TestReleasesRefusesShallowClone(t *testing.T) {
	r := newRepo(t)
	r.commit("2026-01-02", "feat: more", map[string]string{"web/b.txt": "b"})

	shallow := filepath.Join(t.TempDir(), "shallow")
	clone := exec.Command("git", "clone", "-q", "--depth", "1", "file://"+r.dir, shallow)
	if out, err := clone.CombinedOutput(); err != nil {
		t.Fatalf("git clone --depth 1: %v\n%s", err, out)
	}

	if _, err := Generate(shallow, Options{}); !errors.Is(err, ErrShallowClone) {
		t.Errorf("Generate(shallow clone) error = %v, want %v", err, ErrShallowClone)
	}
}

func TestReleasesRejectsTwoTagsOnOneCommit(t *testing.T) {
	r := newRepo(t)
	r.merge("2026-02-01", "Add b", map[string]string{"web/b.txt": "b"})
	r.tag("2026-02-01", "v0.17.0", true)
	r.tag("2026-02-02", "v1.0.0", true)
	_, err := Releases(r.dir, Options{})
	if !errors.Is(err, ErrSharedCommit) {
		t.Fatalf("Releases(v0.17.0 and v1.0.0 on one commit) error = %v, want %v", err, ErrSharedCommit)
	}
	if !strings.Contains(err.Error(), "v0.17.0 and v1.0.0") {
		t.Errorf("Releases() error = %q, want it to name both tags", err)
	}
	if _, err := NextRelease(r.dir, "HEAD"); !errors.Is(err, ErrSharedCommit) {
		t.Errorf("NextRelease(v0.17.0 and v1.0.0 on one commit) error = %v, want %v", err, ErrSharedCommit)
	}
}

func TestGenerate(t *testing.T) {
	r := newRepo(t)
	r.tag("2026-01-01", "v0.1.0", false)
	r.merge("2026-01-02", "Add A", map[string]string{".changes/a.md": "### Added\n- A\n", "web/a.txt": "2"})
	r.tag("2026-01-03", "v0.2.0", false)
	r.merge("2026-01-04", "Add B", map[string]string{".changes/b.md": "### Fixed\n- B\n", "web/b.txt": "b"})

	got, err := Generate(r.dir, Options{Since: "v0.1.0", Unreleased: true})
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	want := "# Changelog\n\nThe preamble.\n\n" +
		"## [Unreleased]\n\n### Fixed\n- B\n\n" +
		"## [0.2.0] - 2026-01-02\n\n### Added\n- A\n\n" +
		"## Earlier releases\n\nSee GitHub.\n"
	if string(got) != want {
		t.Errorf("Generate() =\n%s\nwant\n%s", got, want)
	}

	t.Run("ignores the working tree", func(t *testing.T) {
		r.write(map[string]string{
			"CHANGELOG.md":  "# Edited by hand\n",
			".changes/x.md": "### Added\n- Not committed\n",
		})
		again, err := Generate(r.dir, Options{Since: "v0.1.0", Unreleased: true})
		if err != nil {
			t.Fatalf("Generate() error = %v", err)
		}
		if string(again) != string(got) {
			t.Errorf("Generate() after editing the working tree =\n%s\nwant the same bytes as before:\n%s", again, got)
		}
	})

	t.Run("without CHANGELOG.md", func(t *testing.T) {
		r.commit("2026-01-05", "chore: drop the changelog", map[string]string{"CHANGELOG.md": ""})
		if _, err := Generate(r.dir, Options{}); !errors.Is(err, ErrNoChangelog) {
			t.Errorf("Generate() without CHANGELOG.md error = %v, want %v", err, ErrNoChangelog)
		}
	})
}

func TestRender(t *testing.T) {
	var n Notes
	n.Add("Added", "A")
	releases := []Release{{Version: "0.2.0", Date: "2026-01-03", Notes: n}}

	tests := []struct {
		name    string
		archive string
		want    string
	}{
		{
			"before the first release heading",
			"# Changelog\n\nText.\n\n## Old\n- x\n",
			"# Changelog\n\nText.\n\n## [0.2.0] - 2026-01-03\n\n### Added\n- A\n\n## Old\n- x\n",
		},
		{
			"at the end without a release heading",
			"# Changelog\n\nText.\n",
			"# Changelog\n\nText.\n\n## [0.2.0] - 2026-01-03\n\n### Added\n- A\n",
		},
		{
			"heading on the first line",
			"## Old\n",
			"\n\n## [0.2.0] - 2026-01-03\n\n### Added\n- A\n\n## Old\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(Render([]byte(tt.archive), releases)); got != tt.want {
				t.Errorf("Render(%q) = %q, want %q", tt.archive, got, tt.want)
			}
		})
	}
}

func TestReleasesWithBase(t *testing.T) {
	r := newRepo(t)
	r.tag("2026-01-01", "v0.1.0", false)
	r.merge("2026-01-02", "Add A", map[string]string{"web/a.txt": "2"})

	// A pull request branch with two commits, one of them adding a
	// fragment.
	r.git("2026-01-03", "switch", "-q", "-c", "feature/b")
	r.commit("2026-01-03", "feat(web): add B", map[string]string{"web/b.txt": "b"})
	r.commit("2026-01-04", "docs: describe B", map[string]string{".changes/b.md": "### Added\n- B\n"})

	got, err := Releases(r.dir, Options{Since: "v0.1.0", Unreleased: true, Base: "main"})
	if err != nil {
		t.Fatalf("Releases(Base main) error = %v", err)
	}
	checkReleases(t, got, []wantRelease{{"", "", []string{"Added: B", "Changed: Add A"}}})
	if want := []string{"Add A"}; !slices.Equal(got[0].StandIns, want) {
		t.Errorf("StandIns = %q, want %q: only the merged pull request without a fragment", got[0].StandIns, want)
	}

	t.Run("without base each commit stands alone", func(t *testing.T) {
		got, err := Releases(r.dir, Options{Since: "v0.1.0", Unreleased: true})
		if err != nil {
			t.Fatalf("Releases() error = %v", err)
		}
		if want := []string{"Add A", "Add B"}; !slices.Equal(got[0].StandIns, want) {
			t.Errorf("StandIns without Base = %q, want %q", got[0].StandIns, want)
		}
	})

	t.Run("a branch without a fragment", func(t *testing.T) {
		r.git("2026-01-05", "switch", "-q", "-c", "feature/c", "main")
		r.commit("2026-01-05", "fix(web): mend C", map[string]string{"web/c.txt": "c"})
		got, err := Releases(r.dir, Options{Since: "v0.1.0", Unreleased: true, Base: "main"})
		if err != nil {
			t.Fatalf("Releases(Base main) error = %v", err)
		}
		if want := []string{"Add A", PendingTitle}; !slices.Equal(got[0].StandIns, want) {
			t.Errorf("StandIns = %q, want %q", got[0].StandIns, want)
		}
	})
}

// A merge's patch can hold an earlier commit's hash as a word. That
// commit must not be marked shipped for it.
func TestFirstParentShippedIgnoresPatchText(t *testing.T) {
	r := newRepo(t)
	r.commit("2026-01-02", "docs: notes", map[string]string{"docs/a.md": "a"})
	docs := r.git("", "rev-parse", "HEAD")
	r.merge("2026-01-03", "feat: x", map[string]string{"cmd/x.go": "x " + docs + "\n"})

	g, err := newGitRunner(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	commits, err := g.firstParent("HEAD~2..HEAD")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range commits {
		if want := c.hash != docs; c.shipped != want {
			t.Errorf("%s %q shipped = %v, want %v", c.hash[:7], c.subject, c.shipped, want)
		}
	}
}
