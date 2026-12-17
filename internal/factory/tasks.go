package factory

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Task is one task of a tasks.md.
type Task struct {
	ID     string // "3", or "0018-01" in the oldest format
	Title  string
	Status string // Pending, Done, Deferred, Dropped
	// Depends holds the IDs the task depends on. HasDepends is false
	// when the task has no Depends line; "None" gives an empty list.
	Depends    []string
	HasDepends bool
	// Boundary holds the paths and globs the task may change, from the
	// backticked names of its Boundary line. "*" means any file.
	Boundary []string
	Fields   map[string]string // every field's text, by name

	statusLine int
}

// Plan is a parsed tasks.md. It keeps every line, so writing it back
// changes only what SetStatus and AddProgress change.
type Plan struct {
	Tasks []*Task
	lines []string
}

var (
	taskHeading    = regexp.MustCompile(`^###\s+(\d+)\.\s+(.*)$`)
	oldTaskHeading = regexp.MustCompile(`^##\s+Task\s+([\w-]+)\s+[—–-]+\s+(.*)$`)
	fieldLine      = regexp.MustCompile(`^- \*\*([^*]+)\*\*:\s*(.*)$`)
	oldFieldLine   = regexp.MustCompile(`^(Status|Files):\s*(.*)$`)
	progressLog    = regexp.MustCompile(`(?i)^##\s+progress\s+log\s*$`)
	backticked     = regexp.MustCompile("`([^`]+)`")
	parenthesized  = regexp.MustCompile(`\([^)]*\)`)
	dependsSplit   = regexp.MustCompile(`\s*(?:,|\band\b)\s*`)
)

// ParseTasks parses a tasks.md. Tasks are "### N. Title" headings with
// "- **Field**: text" lines, or the oldest "## Task ID — Title" headings
// with "Status:" and "Files:" lines. A field's text goes on in the
// indented lines below it. The progress log is not parsed.
func ParseTasks(data []byte) (*Plan, error) {
	p := &Plan{lines: strings.Split(strings.TrimRight(string(data), "\n"), "\n")}
	var t *Task
	field := ""
	for i, line := range p.lines {
		if progressLog.MatchString(line) {
			break
		}
		if m := taskHeading.FindStringSubmatch(line); m != nil {
			t = &Task{ID: m[1], Title: strings.TrimSpace(m[2]), Fields: map[string]string{}, statusLine: -1}
			p.Tasks = append(p.Tasks, t)
			field = ""
			continue
		}
		if m := oldTaskHeading.FindStringSubmatch(line); m != nil {
			t = &Task{ID: m[1], Title: strings.TrimSpace(m[2]), Fields: map[string]string{}, statusLine: -1}
			p.Tasks = append(p.Tasks, t)
			field = ""
			continue
		}
		if t == nil {
			continue
		}
		if strings.HasPrefix(line, "#") {
			// Another heading ends the task.
			t, field = nil, ""
			continue
		}
		m := fieldLine.FindStringSubmatch(line)
		if m == nil {
			m = oldFieldLine.FindStringSubmatch(line)
		}
		switch {
		case m != nil:
			field = m[1]
			if field == "Files" {
				field = "Boundary"
			}
			t.Fields[field] = m[2]
			if field == "Status" {
				t.statusLine = i
			}
		case field != "" && strings.HasPrefix(line, " "):
			t.Fields[field] += "\n" + strings.TrimSpace(line)
		default:
			field = ""
		}
	}
	seen := map[string]bool{}
	for _, t := range p.Tasks {
		if seen[t.ID] {
			return nil, fmt.Errorf("task %s appears twice", t.ID)
		}
		seen[t.ID] = true
		t.Status = strings.TrimSpace(t.Fields["Status"])
		if d, ok := t.Fields["Depends"]; ok {
			t.HasDepends = true
			t.Depends = parseDepends(d)
		}
		if b, ok := t.Fields["Boundary"]; ok {
			t.Boundary = parseBoundary(b)
		}
	}
	return p, nil
}

func parseDepends(s string) []string {
	s = strings.TrimSpace(strings.Join(strings.Fields(s), " "))
	if strings.EqualFold(s, "none") || s == "" {
		return []string{}
	}
	var ids []string
	for _, id := range dependsSplit.Split(s, -1) {
		if id = strings.TrimSpace(id); id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// parseBoundary takes the backticked names of a Boundary text. Names
// in parentheses say which part of a file, so they are left out. The
// oldest format lists bare paths separated by commas.
func parseBoundary(s string) []string {
	flat := strings.Join(strings.Fields(s), " ")
	if strings.TrimSpace(flat) == "*" || strings.TrimSpace(flat) == "`*`" {
		return []string{"*"}
	}
	flat = parenthesized.ReplaceAllString(flat, "")
	var paths []string
	for _, m := range backticked.FindAllStringSubmatch(flat, -1) {
		paths = append(paths, m[1])
	}
	if len(paths) == 0 {
		for _, f := range strings.Split(flat, ",") {
			if f = strings.TrimSpace(f); f != "" {
				paths = append(paths, f)
			}
		}
	}
	return paths
}

// Task returns the task with id, or nil.
func (p *Plan) Task(id string) *Task {
	for _, t := range p.Tasks {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// SetStatus changes the status of task id on its Status line only.
func (p *Plan) SetStatus(id, status string) error {
	t := p.Task(id)
	if t == nil {
		return fmt.Errorf("no task %s", id)
	}
	if t.statusLine < 0 {
		return fmt.Errorf("task %s has no Status line", id)
	}
	line := p.lines[t.statusLine]
	i := strings.Index(line, ":")
	p.lines[t.statusLine] = line[:i+1] + " " + status
	t.Status, t.Fields["Status"] = status, status
	return nil
}

// AddProgress adds entry to the end of the progress log, with a blank
// line before it. It adds the log's heading when there is none.
func (p *Plan) AddProgress(entry string) {
	has := false
	for _, l := range p.lines {
		if progressLog.MatchString(l) {
			has = true
		}
	}
	if !has {
		p.lines = append(p.lines, "", "## Progress Log")
	}
	p.lines = append(p.lines, "")
	p.lines = append(p.lines, strings.Split(strings.TrimRight(entry, "\n"), "\n")...)
}

// Field is one "- **Name**: text" line of a task. Text may hold several
// lines. The lines after the first are indented under it.
type Field struct{ Name, Text string }

// AddTask adds a task after the last one, before the progress log, and
// returns its ID: one more than the highest numbered task.
func (p *Plan) AddTask(title string, fields ...Field) (string, error) {
	next := 1
	for _, t := range p.Tasks {
		var n int
		if _, err := fmt.Sscanf(t.ID, "%d", &n); err == nil && n >= next {
			next = n + 1
		}
	}
	id := fmt.Sprint(next)
	block := []string{"### " + id + ". " + title}
	for _, f := range fields {
		lines := strings.Split(strings.TrimRight(f.Text, "\n"), "\n")
		block = append(block, "- **"+f.Name+"**: "+lines[0])
		// An empty line would end the field, so it stays indented.
		for _, l := range lines[1:] {
			if strings.TrimSpace(l) == "" {
				l = ""
			}
			block = append(block, "  "+l)
		}
	}
	at := len(p.lines)
	for i, l := range p.lines {
		if progressLog.MatchString(l) {
			at = i
			break
		}
	}
	// Blank lines before and after the block; none doubled.
	head := append([]string{}, p.lines[:at]...)
	for len(head) > 0 && head[len(head)-1] == "" {
		head = head[:len(head)-1]
	}
	lines := append(head, "")
	lines = append(lines, block...)
	if at < len(p.lines) {
		lines = append(append(lines, ""), p.lines[at:]...)
	}
	np, err := ParseTasks([]byte(strings.Join(lines, "\n") + "\n"))
	if err != nil {
		return "", err
	}
	*p = *np
	return id, nil
}

// Bytes returns the file, with the changes made.
func (p *Plan) Bytes() []byte { return []byte(strings.Join(p.lines, "\n") + "\n") }

// Check returns what keeps the plan from being approved: a task with no
// Depends or no Boundary, a Depends that names a missing task, and
// tasks that depend on each other in a loop.
func (p *Plan) Check() []string {
	var problems []string
	if len(p.Tasks) == 0 {
		return []string{"tasks.md has no tasks"}
	}
	for _, t := range p.Tasks {
		if _, ok := t.Fields["Status"]; !ok {
			problems = append(problems, fmt.Sprintf("task %s has no Status line. Write Pending", t.ID))
		} else if !slices.Contains([]string{"Pending", "Done", "Deferred", "Dropped"}, t.Status) {
			problems = append(problems, fmt.Sprintf("task %s has the status %q: want Pending, Done, Deferred or Dropped", t.ID, t.Status))
		}
		if !t.HasDepends {
			problems = append(problems, fmt.Sprintf("task %s has no Depends line. Write None when it depends on no task", t.ID))
		}
		if len(t.Boundary) == 0 {
			problems = append(problems, fmt.Sprintf("task %s has no Boundary: name the files it changes in backticks", t.ID))
		}
		for _, d := range t.Depends {
			if p.Task(d) == nil {
				problems = append(problems, fmt.Sprintf("task %s depends on task %s, which does not exist", t.ID, d))
			} else if d == t.ID {
				problems = append(problems, fmt.Sprintf("task %s depends on itself", t.ID))
			}
		}
	}
	if loop := p.loop(); loop != nil {
		problems = append(problems, "tasks depend on each other in a loop: "+strings.Join(loop, " → "))
	}
	return problems
}

// loop returns one dependency loop as a path of task IDs, or nil.
func (p *Plan) loop() []string {
	const (
		unseen = iota
		open
		closed
	)
	state := map[string]int{}
	var path []string
	var visit func(id string) []string
	visit = func(id string) []string {
		switch state[id] {
		case open:
			for i, x := range path {
				if x == id {
					return append(append([]string{}, path[i:]...), id)
				}
			}
		case closed:
			return nil
		}
		t := p.Task(id)
		if t == nil {
			return nil
		}
		state[id] = open
		path = append(path, id)
		deps := append([]string{}, t.Depends...)
		sort.Strings(deps)
		for _, d := range deps {
			if d == id {
				continue // reported on its own
			}
			if l := visit(d); l != nil {
				return l
			}
		}
		path = path[:len(path)-1]
		state[id] = closed
		return nil
	}
	for _, t := range p.Tasks {
		if l := visit(t.ID); l != nil {
			return l
		}
	}
	return nil
}

// Overlaps reports whether two boundaries may share a file. "*"
// overlaps everything. A name covers the files under it, with or
// without a trailing /. A glob is taken as the folder before its first
// wildcard, so it may overlap more than it matches: two tasks that wait
// for each other cost time, but two that change one file clash.
func Overlaps(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if pathsOverlap(x, y) {
				return true
			}
		}
	}
	return false
}

func pathsOverlap(a, b string) bool {
	if a == "*" || b == "*" {
		return true
	}
	ga, gb := strings.ContainsAny(a, "*?["), strings.ContainsAny(b, "*?[")
	a, b = staticPart(a), staticPart(b)
	if a == "" || b == "" {
		return true // a glob at the root, such as *.go
	}
	if a == b {
		return true
	}
	// One covers the other, as a folder or as a glob's folder.
	covers := func(x, y string, glob bool) bool {
		if glob {
			return strings.HasPrefix(y, x)
		}
		return strings.HasPrefix(y, strings.TrimSuffix(x, "/")+"/")
	}
	return covers(a, b, ga) || covers(b, a, gb)
}

// staticPart is a boundary name up to its first wildcard. For a glob
// it ends at the last / before the wildcard, as cmd/** gives cmd/.
func staticPart(p string) string {
	i := strings.IndexAny(p, "*?[")
	if i < 0 {
		return p
	}
	return p[:strings.LastIndex(p[:i], "/")+1]
}
