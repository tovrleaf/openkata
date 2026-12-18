package factory

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Every tasks.md in the repository parses, finds tasks, and writes back
// as it was read.
func TestParseTasksRepository(t *testing.T) {
	files, err := filepath.Glob("../../specs/*/tasks.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no tasks.md found: %v", err)
	}
	for _, f := range files {
		t.Run(filepath.Base(filepath.Dir(f)), func(t *testing.T) {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			p, err := ParseTasks(data)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := string(p.Bytes()), strings.TrimRight(string(data), "\n")+"\n"; got != want {
				t.Error("Bytes() differs from the file")
			}
			if len(p.Tasks) == 0 {
				// Specs before kobo used other formats. kobo never builds them.
				t.Skip("no ### N. tasks")
			}
			for _, task := range p.Tasks {
				if task.Status == "" {
					t.Errorf("task %s has no status", task.ID)
				}
			}
			if got, want := string(p.Bytes()), strings.TrimRight(string(data), "\n")+"\n"; got != want {
				t.Error("Bytes() differs from the file")
			}
		})
	}
}

func TestParseTasksFields(t *testing.T) {
	p, err := ParseTasks([]byte(kobo))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Tasks) != 3 {
		t.Errorf("found %d tasks, want 3", len(p.Tasks))
	}
	tests := []struct {
		id       string
		depends  []string
		boundary []string
	}{
		{"1", []string{}, []string{"internal/sandbox/", "cmd/openkata-eval/", "harness.go", "harness_claude.go",
			"token.go", "microsandbox.go", "snapshot.go", "tarball.go", "cmd/openkata-eval/"}},
		// Names in parentheses say which part of a file.
		{"10", []string{}, []string{"scripts/ci.sh", "mk/dev.mk", "Makefile"}},
		{"28", []string{"9", "26"}, nil},
	}
	for _, tt := range tests {
		task := p.Task(tt.id)
		if task == nil {
			t.Fatalf("no task %s", tt.id)
		}
		if !reflect.DeepEqual(task.Depends, tt.depends) || !task.HasDepends {
			t.Errorf("task %s Depends = %q, want %q", tt.id, task.Depends, tt.depends)
		}
		if tt.boundary != nil && !reflect.DeepEqual(task.Boundary, tt.boundary) {
			t.Errorf("task %s Boundary = %q, want %q", tt.id, task.Boundary, tt.boundary)
		}
	}
	if p.Task("1").Title != "Move the sandbox to `internal/sandbox`" {
		t.Errorf("title = %q", p.Task("1").Title)
	}
}

// A Boundary with no name in backticks names no file, so Check stops
// the plan. Words such as "verification only" are not a path.
func TestParseTasksBareBoundary(t *testing.T) {
	p, err := ParseTasks([]byte("### 1. Check\n- **Status**: Pending\n- **Depends**: None\n- **Boundary**: verification only\n"))
	if err != nil {
		t.Fatal(err)
	}
	if b := p.Task("1").Boundary; len(b) != 0 {
		t.Errorf("Boundary = %q, want none", b)
	}
	if problems := p.Check(); len(problems) != 1 || !strings.Contains(problems[0], "no Boundary") {
		t.Errorf("Check() = %q, want the missing Boundary", problems)
	}
}

const plan = `# Tasks

## Tasks

### 1. First
- **Status**: Pending
- **Goal**: Start
- **Boundary**: ` + "`a.go`" + `
- **Depends**: None

### 2. Second
- **Status**: Pending
- **Boundary**: ` + "`b.go`" + ` and its test
- **Depends**: 1
- **Done when**: It works,
  on two lines

## Progress Log

- 2026-12-16, task 0: planned
`

func TestSetStatusAndProgress(t *testing.T) {
	p, err := ParseTasks([]byte(plan))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Task("2").Fields["Done when"]; got != "It works,\non two lines" {
		t.Errorf("Done when = %q", got)
	}
	if err := p.SetStatus("1", "Done"); err != nil {
		t.Fatal(err)
	}
	p.AddProgress("- 2026-12-16, task 1: done")
	want := strings.Replace(plan, "### 1. First\n- **Status**: Pending", "### 1. First\n- **Status**: Done", 1) +
		"\n- 2026-12-16, task 1: done\n"
	if got := string(p.Bytes()); got != want {
		t.Errorf("Bytes() =\n%s\nwant\n%s", got, want)
	}
	if err := p.SetStatus("9", "Done"); err == nil {
		t.Error("SetStatus on a missing task succeeded")
	}

	// A plan with no log gets one.
	p, _ = ParseTasks([]byte("### 1. Only\n- **Status**: Pending\n"))
	p.AddProgress("- a line")
	if got := string(p.Bytes()); got != "### 1. Only\n- **Status**: Pending\n\n## Progress Log\n\n- a line\n" {
		t.Errorf("Bytes() = %q", got)
	}
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name string
		edit func(string) string
		want []string
	}{
		{"good plan", func(s string) string { return s }, nil},
		{"no Depends", func(s string) string { return strings.Replace(s, "- **Depends**: 1\n", "", 1) },
			[]string{"task 2 has no Depends line"}},
		{"no Boundary", func(s string) string { return strings.Replace(s, "- **Boundary**: `a.go`\n", "", 1) },
			[]string{"task 1 has no Boundary"}},
		{"unknown task", func(s string) string { return strings.Replace(s, "- **Depends**: 1\n", "- **Depends**: 1, 7\n", 1) },
			[]string{"task 2 depends on task 7, which does not exist"}},
		{"loop", func(s string) string { return strings.Replace(s, "- **Depends**: None", "- **Depends**: 2", 1) },
			[]string{"loop: 1 → 2 → 1"}},
		{"itself", func(s string) string { return strings.Replace(s, "- **Depends**: None", "- **Depends**: 1", 1) },
			[]string{"task 1 depends on itself"}},
		{"no Status", func(s string) string { return strings.Replace(s, "- **Status**: Pending\n", "", 1) },
			[]string{"task 1 has no Status line"}},
		{"unknown status", func(s string) string { return strings.Replace(s, "- **Status**: Pending", "- **Status**: pending", 1) },
			[]string{`task 1 has the status "pending"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := ParseTasks([]byte(tt.edit(plan)))
			if err != nil {
				t.Fatal(err)
			}
			got := p.Check()
			if len(got) != len(tt.want) {
				t.Fatalf("Check() = %q, want %d problems like %q", got, len(tt.want), tt.want)
			}
			for i, w := range tt.want {
				if !strings.Contains(got[i], w) {
					t.Errorf("Check()[%d] = %q, want %q", i, got[i], w)
				}
			}
		})
	}
	if _, err := ParseTasks([]byte("### 1. A\n- **Status**: Pending\n### 1. B\n")); err == nil {
		t.Error("ParseTasks() accepted a task number twice")
	}
}

// kobo holds tasks 1, 10 and 28 of specs/0038-kobo/tasks.md as planned.
const kobo = `### 1. Move the sandbox to ` + "`" + `internal/sandbox` + "`" + `
- **Status**: Done
- **Goal**: The harness, token, microsandbox, snapshot and tar code
  live in one package that both ` + "`" + `kobo` + "`" + ` and ` + "`" + `openkata-eval` + "`" + ` use
- **Boundary**: ` + "`" + `internal/sandbox/` + "`" + ` (new), moved from
  ` + "`" + `cmd/openkata-eval/` + "`" + `: ` + "`" + `harness.go` + "`" + `, ` + "`" + `harness_claude.go` + "`" + `,
  ` + "`" + `token.go` + "`" + `, ` + "`" + `microsandbox.go` + "`" + `, ` + "`" + `snapshot.go` + "`" + `, ` + "`" + `tarball.go` + "`" + ` and
  their tests. ` + "`" + `cmd/openkata-eval/` + "`" + ` imports them
- **Key files**: ` + "`" + `specs/0038-kobo/design.md` + "`" + ` (Packages)
- **Depends**: None
- **Done when**: The moved code has the same behavior and tests, and
  ` + "`" + `openkata-eval` + "`" + ` runs as before. Exported names are the ones the
  design uses
- **Verify**: ` + "`" + `go build -o bin/openkata-eval ./cmd/openkata-eval/ &&
  go test ./internal/sandbox/... ./cmd/openkata-eval/...` + "`" + `


### 10. ` + "`" + `make ci` + "`" + ` and ` + "`" + `make commit-check` + "`" + `
- **Status**: Done
- **Goal**: One target runs every check that needs no agent
- **Boundary**: ` + "`" + `scripts/ci.sh` + "`" + ` (new) and its test, ` + "`" + `mk/dev.mk` + "`" + `
  (` + "`" + `ci` + "`" + `, ` + "`" + `commit-check` + "`" + `), ` + "`" + `Makefile` + "`" + ` (help lines)
- **Key files**: ` + "`" + `.github/workflows/build.yaml` + "`" + `,
  ` + "`" + `scripts/githook/` + "`" + `, ` + "`" + `.agents/skills/clear-writing/scripts/check.py` + "`" + `
- **Depends**: None
- **Done when**:
  - ` + "`" + `make ci BASE=<ref>` + "`" + ` runs the checks in the order the spec lists.
    It runs every check, then lists each failed one with its output
    and exits non-zero
  - Commit messages are checked with ` + "`" + `--no-merges` + "`" + `
  - The committed ` + "`" + `_templ.go` + "`" + ` files are compared with what
    ` + "`" + `templ generate` + "`" + ` writes, with the version ` + "`" + `go.mod` + "`" + ` names
  - ` + "`" + `make commit-check MSG=<file>` + "`" + ` checks one message
  - A test runs the script on a temporary repository with one bad
    commit and sees exactly that check fail
- **Verify**: ` + "`" + `make ci BASE=main` + "`" + ` passes on this branch


### 28. The evals page, fragment and badges
- **Status**: Pending
- **Goal**: The rest of the docs and the release notes
- **Boundary**: ` + "`" + `web/docs/reference/evals.md` + "`" + `, other docs pages that
  name ` + "`" + `openkata-eval` + "`" + `, ` + "`" + `.changes/0038-kobo.md` + "`" + ` (new), ` + "`" + `README.md` + "`" + `
  (badges)
- **Key files**: ` + "`" + `web/docs/contributing/conventions.md` + "`" + `
- **Depends**: 9, 26
- **Done when**: The evals page describes ` + "`" + `kobo eval` + "`" + `, ` + "`" + `--if-stale` + "`" + `
  and ` + "`" + `openkata.yaml` + "`" + `. The fragment lists the changes, and ` + "`" + `make
  badges` + "`" + ` leaves ` + "`" + `README.md` + "`" + ` unchanged
- **Verify**: ` + "`" + `make ci BASE=main` + "`" + `

`

func TestAddTask(t *testing.T) {
	p, err := ParseTasks([]byte(plan + "\n## Progress Log\n\n- 2026-12-16, task 1: done\n"))
	if err != nil {
		t.Fatal(err)
	}
	id, err := p.AddTask("Fix the review findings of round 1",
		Field{"Status", "Pending"}, Field{"Boundary", "`*`"}, Field{"Depends", "None"},
		Field{"Details", "First line\n```text\nbuild failed\n\nnext\n```"})
	if err != nil || id != "3" {
		t.Fatalf("AddTask() = %q, %v", id, err)
	}
	got := p.Task("3")
	if got == nil || got.Status != "Pending" || !got.HasDepends || len(got.Depends) != 0 ||
		strings.Join(got.Boundary, ",") != "*" || !strings.Contains(got.Fields["Details"], "build failed") {
		t.Fatalf("task 3 = %+v", got)
	}
	out := string(p.Bytes())
	if !strings.Contains(out, "- **Depends**: None\n- **Details**: First line\n  ```text\n  build failed\n  \n  next\n  ```\n\n## Progress Log\n\n- 2026-12-16") {
		t.Errorf("tasks.md =\n%s", out)
	}
	if problems := p.Check(); len(problems) != 0 {
		t.Errorf("Check() = %q", problems)
	}
}

func TestOverlaps(t *testing.T) {
	for _, tt := range []struct {
		a, b []string
		want bool
	}{
		{[]string{"a.go"}, []string{"b.go"}, false},
		{[]string{"a.go"}, []string{"a.go"}, true},
		{[]string{"internal/x/"}, []string{"internal/x/y.go"}, true},
		{[]string{"internal/x/"}, []string{"internal/xy.go"}, false},
		{[]string{"cmd/*.go"}, []string{"cmd/main.go"}, true},
		{[]string{"*"}, []string{"anything"}, true},
		{nil, []string{"a.go"}, false},
		{[]string{"internal/factory"}, []string{"internal/factory/build.go"}, true},
		{[]string{"internal/factory"}, []string{"internal/factoryx/a.go"}, false},
		{[]string{"cmd/**"}, []string{"cmd/kobo/run.go"}, true},
		{[]string{"cmd/**"}, []string{"cmd"}, true},
		{[]string{"cmd/*.go"}, []string{"cmd/kobo/"}, true},
		{[]string{"cmd/*.go"}, []string{"web/a.go"}, false},
		{[]string{"*.md"}, []string{"docs/a.md"}, true},
		{[]string{"skills/x/SKILL.md"}, []string{"skills/x/SKILL.md.bak"}, false},
	} {
		if got := Overlaps(tt.a, tt.b); got != tt.want {
			t.Errorf("Overlaps(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}
