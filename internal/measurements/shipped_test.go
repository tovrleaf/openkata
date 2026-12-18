package measurements

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func shippedPaths(files []ShippedFile) []string {
	var paths []string
	for _, f := range files {
		paths = append(paths, f.Path)
	}
	return paths
}

func shippedHash(t *testing.T, dir, tag string) string {
	t.Helper()
	files, err := Shipped(dir, tag)
	if err != nil {
		t.Fatalf("Shipped(%q) error = %v", tag, err)
	}
	return ShippedHash(files)
}

func TestShipped(t *testing.T) {
	root := writeSkill(t, nil)
	skill := filepath.Join(root, "skills", "s")
	for rel, data := range skillFiles {
		p := filepath.Join(skill, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(data), 0o644)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "skill")
	git("tag", "skills/s/v1.0.0")

	files, err := Shipped(skill, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"SKILL.md", "assets/logo.svg", "references/guide.md", "scripts/check.py"}
	if got := shippedPaths(files); !slices.Equal(got, want) {
		t.Errorf("Shipped() paths = %v, want %v", got, want)
	}
	atTag, err := Shipped(skill, "skills/s/v1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if got := shippedPaths(atTag); !slices.Equal(got, want) {
		t.Errorf("Shipped(tag) paths = %v, want %v", got, want)
	}
	committed := ShippedHash(files)
	if got := ShippedHash(atTag); got != committed {
		t.Errorf("the tag hash %s differs from the working tree hash %s for the same files", got, committed)
	}

	tests := []struct {
		name    string
		path    string
		changes bool
	}{
		{"a script", "scripts/check.py", true},
		{"a reference", "references/guide.md", true},
		{"a new reference", "references/new.md", true},
		{"an eval scenario", "evals/scenario-1/task.md", false},
		{"a measurement", "evals/security/2026-01-01T000000.json", false},
		{"the changelog", "CHANGELOG.md", false},
		{"the acknowledgments", "references/ACKNOWLEDGMENTS.md", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := filepath.Join(skill, filepath.FromSlash(tt.path))
			old, had := os.ReadFile(p)
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte("changed"), 0o644)
			t.Cleanup(func() {
				if had == nil {
					os.WriteFile(p, old, 0o644)
				} else {
					os.Remove(p)
				}
			})
			if got := shippedHash(t, skill, "") != committed; got != tt.changes {
				t.Errorf("hash changed = %v, want %v", got, tt.changes)
			}
			if shippedHash(t, skill, "skills/s/v1.0.0") != committed {
				t.Error("an edit after the tag changed the tag's hash")
			}
		})
	}

	if _, err := Shipped(skill, "skills/s/v9.9.9"); err == nil {
		t.Error("Shipped() at a missing tag gave no error")
	}
}

func TestShippedHashRename(t *testing.T) {
	a := ShippedHash([]ShippedFile{{Path: "a.md", Data: []byte("x")}})
	b := ShippedHash([]ShippedFile{{Path: "b.md", Data: []byte("x")}})
	if a == b {
		t.Error("a renamed file gave the same hash")
	}
}
