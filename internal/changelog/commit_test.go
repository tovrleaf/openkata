package changelog

import (
	"errors"
	"strings"
	"testing"
)

func TestParseSubject(t *testing.T) {
	tests := []struct {
		in   string
		want Subject
	}{
		{"feat: add a page", Subject{Type: "feat", Description: "add a page"}},
		{"fix(web): mend the footer", Subject{Type: "fix", Scope: "web", Description: "mend the footer"}},
		{"feat!: drop the old API", Subject{Type: "feat", Breaking: true, Description: "drop the old API"}},
		{"refactor(mcp)!: rename tools", Subject{Type: "refactor", Scope: "mcp", Breaking: true, Description: "rename tools"}},
		{"release(site): v0.17.0", Subject{Type: "release", Scope: "site", Description: "v0.17.0"}},
		{"revert: feat: add a page", Subject{Type: "revert", Description: "feat: add a page"}},
		{"feat: call foo() once", Subject{Type: "feat", Description: "call foo() once"}},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseSubject(tt.in)
			if err != nil {
				t.Fatalf("ParseSubject(%q) error = %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("ParseSubject(%q) = %+v, want %+v", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseSubjectErrors(t *testing.T) {
	for _, in := range []string{
		"Fix broken images",          // no type
		"feat add a page",            // no colon
		"feat:add a page",            // no space after the colon
		"Feat: add a page",           // uppercase type
		"feature: add a page",        // unknown type
		"feat(): add a page",         // empty scope
		"feat: ",                     // empty description
		"feat(web) : add a page",     // space before the colon
		"Merge pull request #1 from", // a merge subject
	} {
		t.Run(in, func(t *testing.T) {
			if _, err := ParseSubject(in); !errors.Is(err, ErrSubject) {
				t.Errorf("ParseSubject(%q) error = %v, want %v", in, err, ErrSubject)
			}
		})
	}
}

func TestIsBreaking(t *testing.T) {
	tests := []struct {
		name string
		sub  Subject
		body string
		want bool
	}{
		{"plain", Subject{Type: "feat"}, "Body text.", false},
		{"bang", Subject{Type: "feat", Breaking: true}, "", true},
		{"footer", Subject{Type: "fix"}, "Why.\n\nBREAKING CHANGE: the flag is gone", true},
		{"hyphen footer", Subject{Type: "fix"}, "BREAKING-CHANGE: gone", true},
		{"words in the text", Subject{Type: "fix"}, "This is not a BREAKING CHANGE: really", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsBreaking(tt.sub, tt.body); got != tt.want {
				t.Errorf("IsBreaking(%+v, %q) = %v, want %v", tt.sub, tt.body, got, tt.want)
			}
		})
	}
}

func TestNextRelease(t *testing.T) {
	tests := []struct {
		name    string
		tag     string // the release before, "" for none
		subject string
		body    string
		path    string
		want    Next
	}{
		{"fix raises the patch", "v0.16.0", "fix(web): mend", "", "web/x.txt", Next{"v0.16.1", true}},
		{"docs raises the patch", "v0.16.0", "docs(web): reword", "", "web/docs/x.md", Next{"v0.16.1", true}},
		{"feat raises the minor", "v0.16.2", "feat(web): add", "", "cmd/x.go", Next{"v0.17.0", true}},
		{"bang raises the minor at 0.x", "v0.16.2", "fix!: change", "", "internal/x.go", Next{"v0.17.0", true}},
		{"footer raises the minor at 0.x", "v0.16.2", "fix: change", "BREAKING CHANGE: gone", "go.mod", Next{"v0.17.0", true}},
		{"breaking raises the major at 1.x", "v1.4.2", "feat!: change", "", "web/x.txt", Next{"v2.0.0", true}},
		{"feat at 1.x raises the minor", "v1.4.2", "feat: add", "", "web/x.txt", Next{"v1.5.0", true}},
		{"unparsed subject is a patch", "v0.16.0", "Fix things", "", "web/x.txt", Next{"v0.16.1", true}},
		{"no previous release", "", "feat: start", "", "web/x.txt", Next{"v0.1.0", true}},
		{"feat outside shipped paths", "v0.16.0", "feat(skills): add", "", "skills/x.md", Next{}},
		{"specs only", "v0.16.0", "docs(specs): plan", "", "specs/x.md", Next{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRepo(t)
			// Without a tag, the first commit counts too, from v0.0.0.
			if tt.tag != "" {
				r.tag("2026-01-01", tt.tag, true)
			}
			r.write(map[string]string{tt.path: "changed"})
			r.git("2026-01-02", "add", "-A")
			r.git("2026-01-02", "commit", "-q", "-m", tt.subject, "-m", cmpOr(tt.body, "Body."))

			got, err := NextRelease(r.dir, "")
			if err != nil {
				t.Fatalf("NextRelease() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("NextRelease() after %q on %s = %+v, want %+v", tt.subject, tt.path, got, tt.want)
			}
		})
	}
}

func TestNextReleaseOnMerges(t *testing.T) {
	r := newRepo(t)
	r.tag("2026-01-01", "v0.16.0", false)

	// A merge's own subject is not a type; its branch commit is a feat.
	r.merge("2026-01-02", "Add a page", map[string]string{"web/page.txt": "p"})
	got, err := NextRelease(r.dir, "")
	if err != nil {
		t.Fatalf("NextRelease() error = %v", err)
	}
	if want := (Next{"v0.17.0", true}); got != want {
		t.Errorf("NextRelease() after merging a feat = %+v, want %+v", got, want)
	}

	t.Run("already tagged", func(t *testing.T) {
		r.tag("2026-01-03", "v0.17.0", true)
		got, err := NextRelease(r.dir, "")
		if err != nil {
			t.Fatalf("NextRelease() error = %v", err)
		}
		if want := (Next{"v0.17.0", false}); got != want {
			t.Errorf("NextRelease() on a tagged commit = %+v, want %+v", got, want)
		}
	})

	t.Run("an older commit", func(t *testing.T) {
		got, err := NextRelease(r.dir, "v0.16.0")
		if err != nil {
			t.Fatalf("NextRelease() error = %v", err)
		}
		if want := (Next{"v0.16.0", false}); got != want {
			t.Errorf("NextRelease(v0.16.0) = %+v, want %+v", got, want)
		}
	})
}

func TestCheckSubjects(t *testing.T) {
	r := newRepo(t)
	base := r.git("", "rev-parse", "HEAD")
	r.commit("2026-01-02", "feat(web): add a page", map[string]string{"web/p.txt": "p"})
	r.commit("2026-01-03", "Fix the page", map[string]string{"web/p.txt": "p2"})
	r.merge("2026-01-04", "Add more", map[string]string{"web/m.txt": "m"})
	r.commit("2026-01-05", "feature: more", map[string]string{"web/m.txt": "m2"})

	bad, err := CheckSubjects(r.dir, base+"..HEAD")
	if err != nil {
		t.Fatalf("CheckSubjects() error = %v", err)
	}
	// The merge's own subject is not checked; its branch commit is fine.
	var subjects []string
	for _, b := range bad {
		if !errors.Is(b.Err, ErrSubject) || b.Hash == "" {
			t.Errorf("CheckSubjects() bad entry %+v, want a hash and an %v error", b, ErrSubject)
		}
		subjects = append(subjects, b.Err.Error())
	}
	if len(bad) != 2 || !strings.Contains(subjects[0], "Fix the page") || !strings.Contains(subjects[1], "feature: more") {
		t.Errorf("CheckSubjects() = %q, want the two bad subjects, oldest first", subjects)
	}
}
