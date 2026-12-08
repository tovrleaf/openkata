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
