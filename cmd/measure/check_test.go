package main

import (
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/measurements"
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
		"demo 1.1.0: no security scan",
		"make security skills/demo",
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
	fakeScanner(t, staticReport, llmReport("LOW"), 0)
	if err := run([]string{"security", "skills/demo"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := run([]string{"check"}, &out); err != nil {
		t.Fatalf("check failed after measuring: %v", err)
	}
	if !strings.Contains(out.String(), "1 pending") {
		t.Errorf("output %q", out.String())
	}

	// An eval fixture is not shipped, so it leaves the scan current.
	write(t, "skills/demo/evals/scenario-1/inputs/doc.md", "input\n")
	if err := run([]string{"check"}, &strings.Builder{}); err != nil && strings.Contains(err.Error(), "security") {
		t.Errorf("an eval fixture made the security scan stale: %v", err)
	}

	// A new script makes only the security scan stale.
	write(t, "skills/demo/scripts/run.sh", "echo\n")
	err = run([]string{"check"}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "its shipped files changed after its security scan") {
		t.Errorf("check after a new script = %v, want the security scan stale", err)
	} else if strings.Contains(err.Error(), "changed after its review") {
		t.Errorf("a new script made the review stale: %v", err)
	}

	// One changed word makes all three stale.
	write(t, "skills/demo/SKILL.md", strings.Replace(skillMD, "Demo", "Demos", 1))
	err = run([]string{"check"}, &strings.Builder{})
	if err == nil {
		t.Fatal("check passed after SKILL.md changed")
	}
	for _, want := range []string{"changed after its review", "changed after its token count", "changed after its security scan"} {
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
	fakeScanner(t, staticReport, llmReport("LOW"), 0)
	for _, args := range [][]string{
		{"quality", "-at", "v1.1.0", "skills/demo", "97"},
		{"tokens", "-at", "v1.1.0", "skills/demo"},
		{"security", "-at", "v1.1.0", "skills/demo"},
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

// addEvals gives skills/demo one scenario.
func addEvals(t *testing.T) {
	t.Helper()
	write(t, "skills/demo/evals/scenario-1/task.md", "Do the demo.\n")
}

// writeReport writes a current eval report for skills/demo and model.
func writeReport(t *testing.T, model string) {
	t.Helper()
	hash, err := measurements.EvalContentHash("skills/demo")
	if err != nil {
		t.Fatal(err)
	}
	write(t, "skills/demo/evals/results/"+model+"/2026-12-16T000000.json", `{"content_sha256":"`+hash+`"}`)
}

func TestCheckEvalReport(t *testing.T) {
	const want = "demo 1.1.0: no eval report for claude-sonnet-5-5. Run make eval-local skills/demo MODEL=claude-sonnet-5-5"
	tests := []struct {
		name  string
		setup func(t *testing.T)
		want  string // in the error; "" means no eval problem
	}{
		{"without evals the skill is not checked", func(*testing.T) {}, ""},
		{"no report", addEvals, want},
		{"current report", func(t *testing.T) { addEvals(t); writeReport(t, "claude-sonnet-5-5") }, ""},
		{"report for another model", func(t *testing.T) { addEvals(t); writeReport(t, "claude-opus-5-5") }, want},
		{"stale report", func(t *testing.T) {
			addEvals(t)
			writeReport(t, "claude-sonnet-5-5")
			write(t, "skills/demo/SKILL.md", skillMD+"Changed after the eval.\n")
		}, "demo 1.1.0: its newest eval report is not for the files now for claude-sonnet-5-5"},
		{"evals.model from openkata.yaml", func(t *testing.T) {
			addEvals(t)
			write(t, "openkata.yaml", "evals:\n  model: claude-opus-5-5\n")
			writeReport(t, "claude-opus-5-5")
		}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo(t) // 1.1.0 is a pending release
			tt.setup(t)
			err := run([]string{"check"}, &strings.Builder{})
			if err == nil {
				t.Fatal("check passed without quality and tokens")
			}
			if tt.want == "" && strings.Contains(err.Error(), "eval") {
				t.Errorf("error names an eval problem:\n%v", err)
			}
			if tt.want != "" && !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error lacks %q:\n%v", tt.want, err)
			}
		})
	}
}

// A skill that changed since base but is not released gets a note, and
// the check passes.
func TestCheckEvalNoteForUnreleasedChange(t *testing.T) {
	repo(t)
	write(t, "skills/demo/SKILL.md", strings.Replace(skillMD, "1.1.0", "1.0.0", 1))
	addEvals(t)
	git(t, "add", ".")
	git(t, "commit", "-q", "-m", "add evals")
	git(t, "tag", "-f", "skills/demo/v1.0.0")
	git(t, "branch", "base")
	write(t, "skills/demo/SKILL.md", strings.Replace(skillMD, "1.1.0", "1.0.0", 1)+"Edited.\n")

	var out strings.Builder
	if err := run([]string{"check", "-base", "base"}, &out); err != nil {
		t.Fatalf("check failed for an unreleased change: %v", err)
	}
	if !strings.Contains(out.String(), "Note: demo changed since base and has no current eval report for claude-sonnet-5-5") {
		t.Errorf("output %q, want a note", out.String())
	}

	writeReport(t, "claude-sonnet-5-5")
	out.Reset()
	if err := run([]string{"check", "-base", "base"}, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "Note:") {
		t.Errorf("output %q, want no note once the report is current", out.String())
	}
}

// A release tag outside base, on a commit no branch holds, asks for no
// eval when base already has that version. A version bump since base
// does.
func TestCheckEvalWithBase(t *testing.T) {
	repo(t)
	addEvals(t)
	git(t, "add", ".")
	git(t, "commit", "-q", "-m", "release 1.1.0")
	git(t, "branch", "base")
	// The tag sits on a commit that is not in base.
	git(t, "checkout", "-q", "--detach")
	git(t, "commit", "-q", "--allow-empty", "-m", "stray")
	git(t, "tag", "skills/demo/v1.1.0")
	git(t, "checkout", "-q", "base")

	err := run([]string{"check", "-base", "base"}, &strings.Builder{})
	if err != nil && strings.Contains(err.Error(), "eval") {
		t.Errorf("a stray tag asked for an eval:\n%v", err)
	}

	write(t, "skills/demo/SKILL.md", strings.Replace(skillMD, "1.1.0", "1.2.0", 1))
	err = run([]string{"check", "-base", "base"}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "demo 1.2.0: no eval report") {
		t.Errorf("a version bump since base asked for no eval, got %v", err)
	}
}
