package main

import (
	"strings"
	"testing"
)

func TestCheckTaggedVersionIsNotChecked(t *testing.T) {
	repo(t)
	// Edits between releases: the frontmatter still says 1.0.0, which is
	// tagged, and there are no measurements.
	write(t, "skills/demo/SKILL.md", strings.Replace(skillMD, "1.1.0", "1.0.0", 1)+"Edited.\n")
	var out strings.Builder
	if err := run([]string{"check"}, &out); err != nil {
		t.Fatalf("check failed: %v", err)
	}
	if !strings.Contains(out.String(), "0 pending") {
		t.Errorf("output %q", out.String())
	}
}

func TestCheckPendingRelease(t *testing.T) {
	repo(t) // the frontmatter says 1.1.0, which has no tag
	fixClock(t)
	installFake(t, "")

	err := run([]string{"check"}, &strings.Builder{})
	if err == nil {
		t.Fatal("check passed with no measurements")
	}
	for _, want := range []string{
		"demo 1.1.0: no quality score",
		"make quality skills/demo SCORE=<n>",
		"demo 1.1.0: no token count",
		"make tokens skills/demo",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q:\n%v", want, err)
		}
	}

	if err := run([]string{"quality", "skills/demo", "97"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"tokens", "skills/demo"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := run([]string{"check"}, &out); err != nil {
		t.Fatalf("check failed after measuring: %v", err)
	}
	if !strings.Contains(out.String(), "1 pending") {
		t.Errorf("output %q", out.String())
	}

	// One changed word makes both stale.
	write(t, "skills/demo/SKILL.md", strings.Replace(skillMD, "Demo", "Demos", 1))
	err = run([]string{"check"}, &strings.Builder{})
	if err == nil {
		t.Fatal("check passed after SKILL.md changed")
	}
	for _, want := range []string{"changed after its review", "changed after its token count"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q:\n%v", want, err)
		}
	}
}

func TestCheckNoVersion(t *testing.T) {
	repo(t)
	write(t, "skills/bare/SKILL.md", "---\nname: bare\ndescription: x\n---\n")
	err := run([]string{"check"}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "bare: SKILL.md has no metadata.version") {
		t.Errorf("err = %v", err)
	}
}

// A release is tagged on its branch before the merge, so a tag that is
// not in base is still a pending release.
func TestCheckTagNotInBase(t *testing.T) {
	repo(t)
	git(t, "branch", "base")
	// The release commit: version 1.1.0, tagged on the branch.
	git(t, "add", ".")
	git(t, "commit", "-q", "-m", "release")
	git(t, "tag", "skills/demo/v1.1.0")

	if err := run([]string{"check"}, &strings.Builder{}); err != nil {
		t.Errorf("without base the tagged version is not checked, got %v", err)
	}
	err := run([]string{"check", "-base", "base"}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "demo 1.1.0: no quality score") {
		t.Errorf("with base the release is pending, got %v", err)
	}
	git(t, "branch", "-f", "base", "HEAD")
	if err := run([]string{"check", "-base", "base"}, &strings.Builder{}); err != nil {
		t.Errorf("once the tag is in base the skill is not checked, got %v", err)
	}
	if err := run([]string{"check", "-base"}, &strings.Builder{}); err == nil {
		t.Error("-base without a value was accepted")
	}
}

// An edit after a release's tag waits for the next release. The release
// is measured as tagged, so the check must not ask for the edit.
func TestCheckEditAfterTag(t *testing.T) {
	repo(t)
	fixClock(t)
	installFake(t, "")
	git(t, "branch", "base")
	git(t, "add", ".")
	git(t, "commit", "-q", "-m", "release")
	git(t, "tag", "skills/demo/v1.1.0")
	write(t, "skills/demo/SKILL.md", skillMD+"Fixed after the tag.\n")

	// The commands refuse the edit and measure the tag instead.
	for _, args := range [][]string{
		{"quality", "-at", "v1.1.0", "skills/demo", "97"},
		{"tokens", "-at", "v1.1.0", "skills/demo"},
	} {
		if err := run(args, &strings.Builder{}); err != nil {
			t.Fatalf("run(%q): %v", args, err)
		}
	}
	var out strings.Builder
	if err := run([]string{"check", "-base", "base"}, &out); err != nil {
		t.Fatalf("check failed after measuring the tag: %v", err)
	}
	if !strings.Contains(out.String(), "1 pending") {
		t.Errorf("output %q", out.String())
	}
}
