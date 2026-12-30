package factory

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const specMD = `---
status: Draft
depth: Standard
---

# Demo

## Requirements

- It works

## Risks

- **The VM** (` + "`vm.md`" + `). It may not start.
  Passed.

## Out of Scope

- Nothing
`

// workItem makes a repository on feature/0007-demo with a spec folder
// holding the files given, relative to specs/0007-demo.
func workItem(t *testing.T, files map[string]string) string {
	t.Helper()
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@t")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@t")
	dir := mainRepo(t)
	git(t, dir, "checkout", "-q", "-b", "feature/0007-demo")
	for rel, data := range files {
		p := filepath.Join(dir, "specs", "0007-demo", rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const grillingMD = `# Grilling: Demo

## Spec

- **Does it work?** Yes.
`

func goodPlan() map[string]string {
	return map[string]string{"spec.md": specMD, "tasks.md": plan, "notes/vm.md": "# The VM\n\nIt started.\n",
		"grilling.md": grillingMD}
}

func TestApprove(t *testing.T) {
	dir := workItem(t, goodPlan())
	var out strings.Builder
	s, err := Approve(dir, &out)
	if err != nil {
		t.Fatal(err)
	}
	if s.Status != "Implementing" || s.Dir != filepath.Join("specs", "0007-demo") {
		t.Errorf("Approve() = %+v", s)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "specs", "0007-demo", "spec.md"))
	if !strings.HasPrefix(string(data), "---\nstatus: Implementing\ndepth: Standard\n") {
		t.Errorf("spec.md starts %q", string(data)[:40])
	}
	if got := git(t, dir, "log", "-1", "--format=%s"); got != "docs(specs): approve the plan of spec 0007" {
		t.Errorf("commit subject = %q", got)
	}
	if got := git(t, dir, "status", "--porcelain"); got != "" {
		t.Errorf("not everything was committed:\n%s", got)
	}
	if _, err := Approve(dir, &out); err == nil || !strings.Contains(err.Error(), "approved already") {
		t.Errorf("Approve() twice = %v", err)
	}
}

// A spec changed after approval is not approved until the user approves
// it again, which adds an empty approval commit.
func TestApproveAgainAfterChange(t *testing.T) {
	dir := workItem(t, goodPlan())
	var out strings.Builder
	s, err := Approve(dir, &out)
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckApproved(Git{dir}, s); err != nil {
		t.Fatalf("CheckApproved() after approval = %v", err)
	}
	specFile := filepath.Join(dir, "specs", "0007-demo", "spec.md")
	data, _ := os.ReadFile(specFile)
	os.WriteFile(specFile, append(data, "- One more thing\n"...), 0o644)
	git(t, dir, "commit", "-q", "-am", "docs(specs): change the spec")
	if err := CheckApproved(Git{dir}, s); !errors.Is(err, ErrNotApproved) {
		t.Fatalf("CheckApproved() after a change = %v, want ErrNotApproved", err)
	}
	head := git(t, dir, "rev-parse", "HEAD")
	if _, err := Approve(dir, &out); err != nil {
		t.Fatalf("Approve() again = %v", err)
	}
	if got := git(t, dir, "log", "-1", "--format=%s"); got != "docs(specs): approve the plan of spec 0007" {
		t.Errorf("commit subject = %q", got)
	}
	if got := git(t, dir, "diff", "--name-only", head, "HEAD"); got != "" {
		t.Errorf("approving again changed files: %s", got)
	}
	if err := CheckApproved(Git{dir}, s); err != nil {
		t.Errorf("CheckApproved() after approving again = %v", err)
	}
	if _, err := Approve(dir, &out); err == nil || !strings.Contains(err.Error(), "approved already") {
		t.Errorf("Approve() a third time = %v", err)
	}
}

// An approved plan edited and not committed is approved again, with its
// edits in the approval commit. Before, approve said it was approved
// already and left the edit out.
func TestApproveAgainUncommitted(t *testing.T) {
	dir := workItem(t, goodPlan())
	var out strings.Builder
	s, err := Approve(dir, &out)
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(dir, "specs", "0007-demo")
	for _, f := range []string{"spec.md", "tasks.md"} {
		data, _ := os.ReadFile(filepath.Join(folder, f))
		os.WriteFile(filepath.Join(folder, f), append(data, "\n<!-- edited -->\n"...), 0o644)
	}
	if _, err := Approve(dir, &out); err != nil {
		t.Fatalf("Approve() with an edit = %v", err)
	}
	if got := git(t, dir, "log", "-1", "--format=%s"); got != "docs(specs): approve the plan of spec 0007" {
		t.Errorf("commit subject = %q", got)
	}
	if got := git(t, dir, "status", "--porcelain"); got != "" {
		t.Errorf("left uncommitted: %s", got)
	}
	if got := git(t, dir, "show", "--name-only", "--format=", "HEAD"); got != "specs/0007-demo/spec.md\nspecs/0007-demo/tasks.md" {
		t.Errorf("approval commit holds %q", got)
	}
	if err := CheckApproved(Git{dir}, s); err != nil {
		t.Errorf("CheckApproved() = %v", err)
	}
}

// Approving while kobo run builds the work item would commit beside it,
// and the run it starts would quit at once.
func TestApproveRefusesDuringRun(t *testing.T) {
	dir := workItem(t, goodPlan())
	state, err := StateDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer holdLock(t, state)()
	if _, err := Approve(dir, io.Discard); err == nil || !strings.Contains(err.Error(), "kobo run is building") {
		t.Fatalf("Approve() during a run = %v", err)
	}
	if got := git(t, dir, "log", "--format=%s"); strings.Contains(got, "approve") {
		t.Errorf("Approve() committed during a run:\n%s", got)
	}
}

func TestApproveRefuses(t *testing.T) {
	tests := []struct {
		name string
		edit func(files map[string]string)
		want string
	}{
		{"no Depends", func(f map[string]string) { f["tasks.md"] = strings.Replace(plan, "- **Depends**: 1\n", "", 1) },
			"task 2 has no Depends line"},
		{"loop", func(f map[string]string) {
			f["tasks.md"] = strings.Replace(plan, "- **Depends**: None", "- **Depends**: 2", 1)
		},
			"loop"},
		{"no tasks.md", func(f map[string]string) { delete(f, "tasks.md") }, "no tasks.md"},
		{"no Risks section", func(f map[string]string) {
			f["spec.md"] = strings.Replace(specMD, "## Risks", "## Notes", 1)
		}, `no "## Risks" section`},
		{"risk without its note", func(f map[string]string) { delete(f, "notes/vm.md") }, "notes/vm.md is missing"},
		{"risk that names no note", func(f map[string]string) {
			f["spec.md"] = strings.Replace(specMD, " (`vm.md`)", "", 1)
		}, "risk 1 (The VM) names no note"},
		{"empty Risks section", func(f map[string]string) {
			f["spec.md"] = strings.Replace(specMD, "- **The VM** (`vm.md`). It may not start.\n  Passed.\n", "", 1)
		}, "lists no risk"},
		{"Deep without design.md", func(f map[string]string) {
			f["spec.md"] = strings.Replace(specMD, "depth: Standard", "depth: Deep", 1)
		}, "a Deep spec needs design.md"},
		{"no grilling.md", func(f map[string]string) { delete(f, "grilling.md") }, "no grilling.md"},
		{"no Spec section", func(f map[string]string) {
			f["grilling.md"] = strings.Replace(grillingMD, "## Spec", "## Notes", 1)
		}, `"## Spec" section is missing`},
		{"empty Spec section", func(f map[string]string) {
			f["grilling.md"] = "# Grilling\n\n## Spec\n\nNothing yet.\n"
		}, `"## Spec" section is missing`},
		{"Deep without Design section", func(f map[string]string) {
			f["spec.md"] = strings.Replace(specMD, "depth: Standard", "depth: Deep", 1)
			f["design.md"] = "# Design\n"
		}, `"## Design" section is missing`},
		{"not a draft", func(f map[string]string) {
			f["spec.md"] = strings.Replace(specMD, "status: Draft", "status: Done", 1)
		}, "approved already"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := goodPlan()
			tt.edit(files)
			dir := workItem(t, files)
			_, err := Approve(dir, &strings.Builder{})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Approve() = %v, want %q", err, tt.want)
			}
			data, _ := os.ReadFile(filepath.Join(dir, "specs", "0007-demo", "spec.md"))
			if strings.Contains(string(data), "Implementing") {
				t.Error("a refused plan was marked Implementing")
			}
		})
	}
}

func TestApproveAcceptsNoneAndQuick(t *testing.T) {
	for name, spec := range map[string]string{
		"None": strings.Replace(specMD, "- **The VM** (`vm.md`). It may not start.\n  Passed.\n", "None.\n", 1),
		"Quick has no Risks": strings.Replace(strings.Replace(specMD, "depth: Standard", "depth: Quick", 1),
			"## Risks", "## Notes", 1),
	} {
		t.Run(name, func(t *testing.T) {
			files := goodPlan()
			files["spec.md"] = spec
			if _, err := Approve(workItem(t, files), &strings.Builder{}); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestApproveGrilling(t *testing.T) {
	t.Run("None passes", func(t *testing.T) {
		files := goodPlan()
		files["grilling.md"] = "# Grilling\n\n## Spec\n\nNone.\n"
		if _, err := Approve(workItem(t, files), &strings.Builder{}); err != nil {
			t.Error(err)
		}
	})
	for name, c := range map[string]struct {
		body string
		want string
	}{
		"open item":                             {"- **Which file?** Open.\n", "Which file?"},
		"open item with a wrapped question":     {"- **Should the cache survive\n  a restart?** Open.\n", "Should the cache survive a restart?"},
		"open item with text after the mark":    {"- **How long?** Open. Recommended: one day\n", "How long?"},
		"open item with a star in the question": {"- **Use `*.json` files?** Open.\n", "Use `*.json` files?"},
		"open item under Risks only":            {"- **Which file?** Assumed: a.json.\n\n## Risks\n\n- **R?** Open.\n", ""},
		"assumptions only":                      {"- **Which file?** Assumed: `a.json`, as the others are.\n", ""},
		"item with no mark":                     {"- **Which file?** The user chose a.json.\n", ""},
		"later bold span that starts with Open": {"- **Which mode?** Assumed: **Open access**, as now.\n", ""},
		"unmarked answer that starts with Open": {"- **Should the port start closed?** Open by default, as the brief asks.\n", ""},
		"Open with a colon is no mark":          {"- **Who?** Open: waiting on the user\n", ""},
		"open item with a bold span after":      {"- **Which mode?** Open. Maybe **Open access**\n", "Which mode?"},
	} {
		t.Run(name, func(t *testing.T) {
			files := goodPlan()
			files["grilling.md"] = "# Grilling\n\n## Spec\n\n" + c.body
			_, err := Approve(workItem(t, files), &strings.Builder{})
			if c.want == "" {
				if err != nil {
					t.Error(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "settle it") {
				t.Errorf("Approve() = %v, want %q", err, c.want)
			}
		})
	}
	t.Run("Deep with Design passes", func(t *testing.T) {
		files := goodPlan()
		files["spec.md"] = strings.Replace(specMD, "depth: Standard", "depth: Deep", 1)
		files["design.md"] = "# Design\n"
		files["grilling.md"] = grillingMD + "\n## Design\n\n- **Why?** Because.\n"
		if _, err := Approve(workItem(t, files), &strings.Builder{}); err != nil {
			t.Error(err)
		}
	})
	t.Run("Quick needs no file", func(t *testing.T) {
		files := goodPlan()
		delete(files, "grilling.md")
		files["spec.md"] = strings.Replace(strings.Replace(specMD, "depth: Standard", "depth: Quick", 1),
			"## Risks", "## Notes", 1)
		if _, err := Approve(workItem(t, files), &strings.Builder{}); err != nil {
			t.Error(err)
		}
	})
	t.Run("approved again without the file", func(t *testing.T) {
		files := goodPlan()
		dir := workItem(t, files)
		if _, err := Approve(dir, &strings.Builder{}); err != nil {
			t.Fatal(err)
		}
		folder := filepath.Join(dir, "specs", "0007-demo")
		git(t, dir, "rm", "-q", "-f", "specs/0007-demo/grilling.md")
		git(t, dir, "commit", "-q", "-m", "docs(specs): drop the record")
		specFile := filepath.Join(folder, "spec.md")
		data, _ := os.ReadFile(specFile)
		os.WriteFile(specFile, append(data, "- One more thing\n"...), 0o644)
		git(t, dir, "commit", "-q", "-am", "docs(specs): change the spec")
		if _, err := Approve(dir, &strings.Builder{}); err != nil {
			t.Errorf("Approve() again = %v", err)
		}
	})
}

func TestApproveNeedsNumber(t *testing.T) {
	dir := workItem(t, goodPlan())
	git(t, dir, "branch", "-m", "feature/demo")
	if _, err := Approve(dir, &strings.Builder{}); err == nil || !strings.Contains(err.Error(), "run kobo number") {
		t.Errorf("Approve() = %v", err)
	}
}

// Spec 0038's own Risks section passes the check its tasks added.
func TestCheckRisksOnSpec0038(t *testing.T) {
	data, err := os.ReadFile("../../specs/0038-kobo/spec.md")
	if err != nil {
		t.Fatal(err)
	}
	if p := checkRisks(string(data), "../../specs/0038-kobo/notes"); p != nil {
		t.Errorf("checkRisks() = %q", p)
	}
}

// The brief kobo new wrote goes on the branch with the plan.
func TestApproveCommitsBrief(t *testing.T) {
	dir := workItem(t, goodPlan())
	state, err := StateDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(state, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state, "brief.md"), []byte("Greet people by name\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Approve(dir, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if got := git(t, dir, "show", "HEAD:specs/0007-demo/brief.md"); got != "Greet people by name" {
		t.Errorf("brief.md on the branch = %q", got)
	}
}

// The status line changes with trailing spaces or CRLF line endings.
func TestApproveStatusLine(t *testing.T) {
	for name, edit := range map[string]func(string) string{
		"trailing spaces": func(s string) string { return strings.Replace(s, "status: Draft\n", "status: Draft  \n", 1) },
		"CRLF":            func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") },
	} {
		t.Run(name, func(t *testing.T) {
			files := goodPlan()
			files["spec.md"] = edit(specMD)
			dir := workItem(t, files)
			if _, err := Approve(dir, &strings.Builder{}); err != nil {
				t.Fatal(err)
			}
			data := git(t, dir, "show", "HEAD:specs/0007-demo/spec.md")
			if !strings.Contains(data, "status: Implementing") || strings.Contains(data, "Draft") {
				t.Errorf("committed spec.md:\n%s", data)
			}
		})
	}
}

// A failed commit leaves spec.md as it was, so approving again works.
func TestApproveFailedCommitKeepsDraft(t *testing.T) {
	dir := workItem(t, goodPlan())
	hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
	os.MkdirAll(filepath.Dir(hook), 0o755)
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Approve(dir, &strings.Builder{}); err == nil {
		t.Fatal("Approve() = nil with a failing commit")
	}
	data, _ := os.ReadFile(filepath.Join(dir, "specs", "0007-demo", "spec.md"))
	if string(data) != specMD {
		t.Errorf("spec.md after a failed commit:\n%s", data)
	}
	os.Remove(hook)
	if _, err := Approve(dir, &strings.Builder{}); err != nil {
		t.Errorf("Approve() again = %v", err)
	}
}

func TestFindSpecTitleAndReason(t *testing.T) {
	text := "---\nstatus: Withdrawn\ndepth: Quick\n---\n\n# Web Page\n\nWithdrawn on 2026-12-19: the agent\nwas removed.\n\n## Story\n"
	dir := workItem(t, map[string]string{"spec.md": text})
	s, err := FindSpec(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Title != "Web Page" || s.Reason != "Withdrawn on 2026-12-19: the agent was removed." {
		t.Errorf("Title = %q, Reason = %q", s.Title, s.Reason)
	}
	dir = workItem(t, map[string]string{"spec.md": specMD})
	if s, _ = FindSpec(dir); s.Title != "Demo" || s.Reason != "" {
		t.Errorf("Title = %q, Reason = %q", s.Title, s.Reason)
	}
}
