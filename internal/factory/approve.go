package factory

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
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
	// Title is the first "# " line of spec.md, without the "# ".
	Title string
	// Reason is the paragraph that starts with "Withdrawn", if any.
	Reason string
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
	lines := strings.Split(string(data), "\n")
	body := 0
	for i, line := range lines {
		if i > 0 && line == "---" {
			body = i + 1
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
	s.Title, s.Reason = titleAndReason(lines[body:])
	return s, nil
}

// titleAndReason reads the first "# " line of a spec's text, and the
// paragraph under it that starts with "Withdrawn".
func titleAndReason(lines []string) (title, reason string) {
	for i, line := range lines {
		if !strings.HasPrefix(line, "# ") {
			continue
		}
		title = strings.TrimSpace(line[2:])
		var para []string
		for _, l := range lines[i+1:] {
			if strings.TrimSpace(l) == "" {
				if len(para) > 0 {
					break
				}
				continue
			}
			if len(para) == 0 && !strings.HasPrefix(l, "Withdrawn") {
				break
			}
			para = append(para, strings.TrimSpace(l))
		}
		return title, strings.Join(para, " ")
	}
	return "", ""
}

// Approve records the user's approval of the work item's plan in dir.
// It refuses a plan that tasks.md's Check refuses, a Deep spec without
// design.md, and a Standard or Deep spec without a Risks section or
// with a risk whose note is missing. Then it sets the spec's status to
// Implementing and commits the spec folder. An Implementing spec is
// approved again when its spec.md changed in a commit since its
// approval, or its folder has edits not committed yet. The approval
// commit holds those edits, or nothing.
func Approve(dir string, out io.Writer) (Spec, error) {
	s, err := FindSpec(dir)
	if err != nil {
		return s, err
	}
	root, err := Git{dir}.Run("rev-parse", "--show-toplevel")
	if err != nil {
		return s, err
	}
	// A running build commits on this branch too, and the run that
	// approve starts would quit at once.
	if state, err := StateDir(dir); err == nil && Running(state) {
		return s, fmt.Errorf("kobo run is building %s now. Approve once it stops; kobo status shows it", s.Dir)
	}
	again := false
	switch s.Status {
	case "Draft":
	case "Implementing":
		// An edit not committed yet changes the plan too.
		edited, err := Git{root}.Run("status", "--porcelain", "--", s.Dir)
		if err != nil {
			return s, err
		}
		err = CheckApproved(Git{root}, s)
		if err == nil && edited == "" {
			return s, fmt.Errorf("%s is %s: its plan is approved already", s.Dir, s.Status)
		}
		if err != nil && !errors.Is(err, ErrNotApproved) {
			return s, err
		}
		again = true
	case "Done":
		return s, fmt.Errorf("%s is %s: its plan is approved already", s.Dir, s.Status)
	default:
		return s, fmt.Errorf("%s has status %q: want Draft", s.Dir, s.Status)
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
		// Grilling comes before the first approval. A plan approved
		// before grilling.md existed has none, and approving it again
		// must not make one up.
		if !again {
			problems = append(problems, checkGrilling(filepath.Join(folder, "grilling.md"), s.Depth == "Deep")...)
		}
	default:
		problems = append(problems, fmt.Sprintf("spec.md has depth %q: want Quick, Standard or Deep", s.Depth))
	}
	if len(problems) > 0 {
		return s, errors.New("the plan is not ready:\n  " + strings.Join(problems, "\n  "))
	}

	g := Git{root}
	msg := approvalSubject(s.Number)
	if again {
		// The commit records that the user approved the plan as it is
		// now: with the folder's edits, or empty when they are committed.
		if _, err := g.Run("add", "--", s.Dir); err != nil {
			return s, err
		}
		if staged, err := g.Run("diff", "--cached", "--name-only", "--", s.Dir); err != nil {
			return s, err
		} else if staged != "" {
			_, err = g.Run("commit", "-q", "-m", msg, "--", s.Dir)
			if err != nil {
				_, _ = g.Run("reset", "-q", "--", s.Dir)
				return s, err
			}
		} else {
			commit, err := g.Run("commit-tree", "HEAD^{tree}", "-p", "HEAD", "-m", msg)
			if err == nil {
				_, err = g.Run("update-ref", "HEAD", commit)
			}
			if err != nil {
				return s, err
			}
		}
		fmt.Fprintf(out, "Approved %s again, as its plan is now.\n", s.Dir)
		return s, nil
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

// ErrNotApproved is wrapped when spec.md has no approval that matches
// it: no approval commit, or a change since the last one.
var ErrNotApproved = errors.New("the spec is not approved as it is")

// approvalSubject is the subject of the commit that approves the plan of
// spec number.
func approvalSubject(number string) string {
	return "docs(specs): approve the plan of spec " + number
}

// CheckApproved checks that spec.md at HEAD is the one the user approved
// last: that it has not changed since the newest commit whose subject is
// the approval's. The verifier checks the code against spec.md, so a
// spec changed after approval would change what passes.
func CheckApproved(g Git, s Spec) error {
	subject := approvalSubject(s.Number)
	commits, err := g.Run("log", "--format=%H %s", "--fixed-strings", "--grep", subject, "HEAD")
	if err != nil {
		return err
	}
	approval := ""
	for _, line := range strings.Split(commits, "\n") {
		if hash, subj, _ := strings.Cut(line, " "); subj == subject {
			approval = hash
			break
		}
	}
	if approval == "" {
		return fmt.Errorf("%w: %s has no approval commit. Approve the plan with kobo approve", ErrNotApproved, s.Dir)
	}
	file := path.Join(filepath.ToSlash(s.Dir), "spec.md")
	changed, err := g.Run("diff", "--name-only", approval, "HEAD", "--", file)
	if err != nil {
		return err
	}
	if changed != "" {
		return fmt.Errorf("%w: %s changed after its approval in %.7s. Check the change, then run kobo approve to approve it again",
			ErrNotApproved, file, approval)
	}
	return nil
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

// checkGrilling checks the grilling record in file. A Standard spec
// needs a "## Spec" section, and a Deep spec a "## Design" section too.
// A section lists its questions as list items, or says None.
func checkGrilling(file string, deep bool) []string {
	data, err := os.ReadFile(file)
	if err != nil {
		return []string{"no grilling.md: grill the plan, and record each question and its answer under \"## Spec\" (and \"## Design\" for a Deep spec), or write None."}
	}
	sections := []string{"Spec"}
	if deep {
		sections = append(sections, "Design")
	}
	var problems []string
	for _, name := range sections {
		if !grillingSection(string(data), name) {
			problems = append(problems, fmt.Sprintf(`grilling.md: the "## %s" section is missing or empty: list each question and its answer, or write None.`, name))
		}
	}
	for _, q := range openItems(string(data), "Spec") {
		problems = append(problems, fmt.Sprintf(`grilling.md: the item "%s" in "## Spec" is marked Open.: settle it, as the user's answer or as an assumption.`, q))
	}
	return problems
}

// openItems returns the bold question of each list item of the "## name"
// section that is marked open. An item's wrapped lines are joined.
func openItems(text, name string) []string {
	heading := regexp.MustCompile(`^##\s+` + name + `\s*$`)
	var items []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			items = append(items, strings.Join(cur, " "))
			cur = nil
		}
	}
	in := false
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, "\r")
		if heading.MatchString(l) {
			in = true
			continue
		}
		if !in {
			continue
		}
		if m := anyHeading.FindStringSubmatch(l); m != nil && len(m[1]) <= 2 {
			break
		}
		switch {
		case strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* "):
			flush()
			cur = []string{strings.TrimSpace(l)}
		case strings.TrimSpace(l) == "":
			flush()
		case cur != nil:
			cur = append(cur, strings.TrimSpace(l))
		}
	}
	flush()
	var open []string
	for _, it := range items {
		if q, ok := openQuestion(it); ok {
			open = append(open, q)
		}
	}
	return open
}

// openQuestion returns the bold question of item, a list item on one
// line, when the item is marked open. The question ends at the first
// "**" after the opening one, so a later bold span is never part of it.
// The text after it must start with exactly "Open.", followed by a
// space or the end.
func openQuestion(item string) (string, bool) {
	rest := strings.TrimLeft(item[1:], " \t")
	if !strings.HasPrefix(rest, "**") {
		return "", false
	}
	end := strings.Index(rest[2:], "**")
	if end < 0 {
		return "", false
	}
	q := rest[2 : 2+end]
	after := strings.TrimLeft(rest[2+end+2:], " \t")
	if after != "Open." && !strings.HasPrefix(after, "Open. ") {
		return "", false
	}
	return q, true
}

// grillingSection reports whether text has a "## name" section with a
// list item or the line "None.".
func grillingSection(text, name string) bool {
	heading := regexp.MustCompile(`^##\s+` + name + `\s*$`)
	in := false
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, "\r")
		if heading.MatchString(l) {
			in = true
			continue
		}
		if !in {
			continue
		}
		if m := anyHeading.FindStringSubmatch(l); m != nil && len(m[1]) <= 2 {
			return false
		}
		if strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* ") || strings.TrimSpace(l) == "None." {
			return true
		}
	}
	return false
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
