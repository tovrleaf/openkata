package factory

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Spec is a spec folder of the current work item.
type Spec struct {
	Dir    string // the folder, specs/NNNN-slug, from the repository root
	Number string // NNNN
	Status string // Draft, Implementing, Done
	Depth  string // Quick, Standard, Deep
}

var frontmatterField = regexp.MustCompile(`^(status|depth):\s*(.*)$`)

// FindSpec returns the spec of the work item in dir: the specs/NNNN-*
// folder for the number in its branch name.
func FindSpec(dir string) (Spec, error) {
	g := Git{dir}
	branch, err := g.Run("branch", "--show-current")
	if err != nil {
		return Spec{}, err
	}
	m := numberedBranch.FindStringSubmatch(branch)
	if m == nil {
		return Spec{}, fmt.Errorf("branch %q has no spec number: run kobo number", branch)
	}
	root, err := g.Run("rev-parse", "--show-toplevel")
	if err != nil {
		return Spec{}, err
	}
	dirs, _ := filepath.Glob(filepath.Join(root, "specs", m[1]+"-*"))
	if len(dirs) != 1 {
		return Spec{}, fmt.Errorf("want one specs/%s-* folder, found %d", m[1], len(dirs))
	}
	s := Spec{Dir: filepath.Join("specs", filepath.Base(dirs[0])), Number: m[1]}
	data, err := os.ReadFile(filepath.Join(dirs[0], "spec.md"))
	if err != nil {
		return Spec{}, err
	}
	for i, line := range strings.Split(string(data), "\n") {
		if i > 0 && line == "---" {
			break
		}
		if f := frontmatterField.FindStringSubmatch(line); f != nil {
			if f[1] == "status" {
				s.Status = strings.TrimSpace(f[2])
			} else {
				s.Depth = strings.TrimSpace(f[2])
			}
		}
	}
	return s, nil
}

// Approve records the user's approval of the work item's plan in dir.
// It refuses a plan that tasks.md's Check refuses, a Deep spec without
// design.md, and a Standard or Deep spec without a Risks section or
// with a risk whose note is missing. Then it sets the spec's status to
// Implementing and commits the spec folder.
func Approve(dir string, out io.Writer) (Spec, error) {
	s, err := FindSpec(dir)
	if err != nil {
		return s, err
	}
	switch s.Status {
	case "Draft":
	case "Implementing", "Done":
		return s, fmt.Errorf("%s is %s: its plan is approved already", s.Dir, s.Status)
	default:
		return s, fmt.Errorf("%s has status %q: want Draft", s.Dir, s.Status)
	}
	root, err := Git{dir}.Run("rev-parse", "--show-toplevel")
	if err != nil {
		return s, err
	}
	folder := filepath.Join(root, s.Dir)
	var problems []string
	data, err := os.ReadFile(filepath.Join(folder, "tasks.md"))
	if err != nil {
		problems = append(problems, "no tasks.md")
	} else if p, err := ParseTasks(data); err != nil {
		problems = append(problems, "tasks.md: "+err.Error())
	} else {
		problems = append(problems, p.Check()...)
	}
	switch s.Depth {
	case "Quick":
	case "Standard", "Deep":
		if s.Depth == "Deep" {
			if _, err := os.Stat(filepath.Join(folder, "design.md")); err != nil {
				problems = append(problems, "a Deep spec needs design.md")
			}
		}
		spec, err := os.ReadFile(filepath.Join(folder, "spec.md"))
		if err != nil {
			return s, err
		}
		problems = append(problems, checkRisks(string(spec), filepath.Join(folder, "notes"))...)
	default:
		problems = append(problems, fmt.Sprintf("spec.md has depth %q: want Quick, Standard or Deep", s.Depth))
	}
	if len(problems) > 0 {
		return s, errors.New("the plan is not ready:\n  " + strings.Join(problems, "\n  "))
	}

	specFile := filepath.Join(folder, "spec.md")
	spec, err := os.ReadFile(specFile)
	if err != nil {
		return s, err
	}
	loc := draftLine.FindStringSubmatchIndex(string(spec))
	if loc == nil {
		return s, fmt.Errorf("%s: no line reads status: Draft, so its status cannot change", specFile)
	}
	if err := copyBrief(dir, folder); err != nil {
		return s, err
	}
	// Keep the line's own ending, \r\n or \n.
	updated := string(spec[:loc[0]]) + "status: Implementing" + string(spec[loc[2]:])
	if err := os.WriteFile(specFile, []byte(updated), 0o644); err != nil {
		return s, err
	}
	g := Git{root}
	msg := fmt.Sprintf("docs(specs): approve the plan of spec %s", s.Number)
	_, err = g.Run("add", "--", s.Dir)
	if err == nil {
		_, err = g.Run("commit", "-q", "-m", msg, "--", s.Dir)
	}
	if err != nil {
		// Leave the spec Draft, so kobo approve can run again.
		_, _ = g.Run("reset", "-q", "--", s.Dir)
		return s, errors.Join(err, os.WriteFile(specFile, spec, 0o644))
	}
	s.Status = "Implementing"
	fmt.Fprintf(out, "Approved %s: its status is Implementing, and the plan is committed.\n", s.Dir)
	return s, nil
}

var (
	risksHeading = regexp.MustCompile(`^(#{2,3})\s+Risks\s*$`)
	anyHeading   = regexp.MustCompile(`^(#{1,6})\s`)
)

// checkRisks checks the Risks section of spec. Each risk is a top-level
// list item that names its note in backticks, such as (`toolchain.md`),
// and the note must be in notes. A section that lists no risk says
// None.
func checkRisks(spec, notes string) []string {
	lines := strings.Split(spec, "\n")
	start, level := -1, 0
	for i, l := range lines {
		if m := risksHeading.FindStringSubmatch(l); m != nil {
			start, level = i, len(m[1])
			break
		}
	}
	if start < 0 {
		return []string{`spec.md has no "## Risks" section: list what the plan assumes that nobody has seen work, or write None`}
	}
	var risks []string
	var body strings.Builder
	for _, l := range lines[start+1:] {
		if m := anyHeading.FindStringSubmatch(l); m != nil && len(m[1]) <= level {
			break
		}
		body.WriteString(l + "\n")
		switch {
		case strings.HasPrefix(l, "- "):
			risks = append(risks, l)
		case len(risks) > 0 && strings.HasPrefix(l, "  "):
			risks[len(risks)-1] += " " + strings.TrimSpace(l)
		}
	}
	if len(risks) == 0 {
		if regexp.MustCompile(`(?i)\bnone\b`).MatchString(body.String()) {
			return nil
		}
		return []string{"the Risks section lists no risk: list each one, or write None"}
	}
	var problems []string
	for i, r := range risks {
		name := riskName(r)
		var note string
		for _, m := range backticked.FindAllStringSubmatch(r, -1) {
			if f := strings.TrimPrefix(m[1], "notes/"); strings.HasSuffix(f, ".md") && !strings.Contains(f, "/") {
				note = f
				break
			}
		}
		switch {
		case note == "":
			problems = append(problems, fmt.Sprintf("risk %d (%s) names no note: add its note's file name in backticks", i+1, name))
		default:
			if _, err := os.Stat(filepath.Join(notes, note)); err != nil {
				problems = append(problems, fmt.Sprintf("risk %d (%s): notes/%s is missing. Run its risk test and write what happened", i+1, name, note))
			}
		}
	}
	return problems
}

// riskName returns the bold name of a risk, or its first words.
func riskName(item string) string {
	item = strings.TrimPrefix(item, "- ")
	if m := regexp.MustCompile(`^\*\*([^*]+)\*\*`).FindStringSubmatch(item); m != nil {
		return m[1]
	}
	words := strings.Fields(item)
	if len(words) > 6 {
		words = words[:6]
	}
	return strings.Join(words, " ")
}

// copyBrief copies the brief kobo new wrote to the spec folder, so the
// branch holds it. A brief there already, or none to copy, is left.
func copyBrief(dir, folder string) error {
	dest := filepath.Join(folder, "brief.md")
	if _, err := os.Stat(dest); err == nil {
		return nil
	}
	state, err := StateDir(dir)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(state, "brief.md"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

// draftLine finds the status line of a Draft spec, with any spaces
// after it. Its group is the line's end.
var draftLine = regexp.MustCompile(`(?m)^status:[ \t]*Draft[ \t]*(\r?\n|$)`)
