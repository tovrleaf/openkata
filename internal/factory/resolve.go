package factory

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// resolveTitle is the start of the title of a resolve task.
const resolveTitle = "Resolve the conflicts of the rebase onto "

// resolveDetailsMax is the length, in characters, that the Details of
// a resolve task stop at.
const resolveDetailsMax = 6000

const resolveIntro = "The rebase onto `origin/main` left conflict markers in these files. " +
	"Markers can stack, when two commits changed the same lines: " +
	"remove every `<<<<<<<`, `|||||||`, `=======` and `>>>>>>>` line and keep what both sides meant. " +
	"These `origin/main` commits changed each file since the branch's old base:"

// IsResolveTask reports whether t is a task that resolves the conflicts
// of a rebase.
func IsResolveTask(t *Task) bool {
	return t != nil && strings.HasPrefix(t.Title, resolveTitle)
}

// ResolveTask returns the title and fields of the task that resolves
// the conflicts res found.
func ResolveTask(g Git, res SyncResult) (string, []Field) {
	title := resolveTitle + short(res.Base)
	var names []string
	for _, f := range res.Conflicts {
		names = append(names, "`"+f+"`")
	}
	fields := []Field{
		{"Status", "Pending"},
		{"Goal", "The files the rebase onto `origin/main` left with conflict markers are resolved"},
		{"Boundary", strings.Join(names, ", ")},
		{"Depends", "None"},
		{"Done when", "No line of " + strings.Join(names, ", ") + " starts with `<<<<<<< `, `||||||| ` or `>>>>>>> `, and each file keeps what both sides changed"},
		{"Verify", "The tests of the packages you change"},
		{"Details", resolveDetails(g, res)},
	}
	return title, fields
}

// resolveDetails lists each conflicted file with the origin/main
// commits that changed it since the old base, cut to the limit.
func resolveDetails(g Git, res SyncResult) string {
	var body strings.Builder
	for _, f := range res.Conflicts {
		fmt.Fprintf(&body, "File %s:\n", f)
		out, err := g.Run("log", "-p", "--format=commit %h %s", res.OldBase+".."+res.Base, "--", f)
		switch {
		case err != nil:
			fmt.Fprintf(&body, "(git log failed: %v)\n", err)
		case out == "":
			body.WriteString("(no commit of origin/main changed it)\n")
		default:
			body.WriteString(out + "\n")
		}
		body.WriteString("\n")
	}
	const open, closing = "\n\n```diff\n", "\n```"
	const cut = "\n[cut]"
	text := strings.TrimRight(body.String(), "\n")
	budget := resolveDetailsMax - len([]rune(resolveIntro+open+closing))
	if r := []rune(text); len(r) > budget {
		text = string(r[:budget-len([]rune(cut))]) + cut
	}
	return resolveIntro + open + text + closing
}

// AddResolveTask adds the resolve task for res to the plan at tasksFile
// in the worktree g, and commits the plan. It returns the task's ID.
func AddResolveTask(g Git, tasksFile string, res SyncResult) (string, error) {
	full := filepath.Join(g.Dir, tasksFile)
	data, err := os.ReadFile(full)
	if err != nil {
		return "", err
	}
	p, err := ParseTasks(data)
	if err != nil {
		return "", err
	}
	title, fields := ResolveTask(g, res)
	id, err := p.AddTask(title, fields...)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(full, p.Bytes(), 0o644); err != nil {
		return "", err
	}
	msg := fmt.Sprintf("docs(specs): add the task that resolves the rebase conflicts\n\nThe rebase onto origin/main at %s left conflict markers in %d files.\nThe plan has a task that resolves them.",
		short(res.Base), len(res.Conflicts))
	if err := commitPaths(g, msg, []string{tasksFile}); err != nil {
		return "", err
	}
	return id, nil
}

// markerLines returns each line of r that starts with a start, base
// or end marker, as "number: text".
func markerLines(r *bufio.Reader) []string {
	var found []string
	for n := 1; ; n++ {
		line, err := r.ReadString('\n')
		if strings.HasPrefix(line, "<<<<<<< ") || strings.HasPrefix(line, "||||||| ") || strings.HasPrefix(line, ">>>>>>> ") {
			found = append(found, fmt.Sprintf("%d: %s", n, strings.TrimRight(line, "\r\n")))
		}
		if err != nil {
			return found
		}
	}
}

// leftMarkers checks the files of a resolve task in tree, and returns
// feedback that names each marker line it finds, or "".
func leftMarkers(g Git, tree string, t *Task) string {
	var found []string
	for _, f := range t.Boundary {
		out, err := g.Run("cat-file", "blob", tree+":"+f)
		if err != nil {
			continue // removed, or not a file
		}
		for _, l := range markerLines(bufio.NewReader(strings.NewReader(out + "\n"))) {
			found = append(found, f+":"+l)
		}
	}
	if len(found) == 0 {
		return ""
	}
	return "The task left conflict marker lines. Resolve them and remove every line that starts with `<<<<<<< `, `||||||| ` or `>>>>>>> `:\n" +
		strings.Join(found, "\n")
}
