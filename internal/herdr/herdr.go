// Package herdr makes the calls kobo needs from the Herdr app. It runs
// hc and herdr-app through a Runner, which tests replace.
package herdr

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// The labels kobo sets on a terminal, and the names of the panes.
const (
	LabelPane     = "openkata.pane"
	LabelWorktree = "openkata.worktree"
	PanePlanner   = "planner"
	PaneRun       = "kobo-run"
	PaneShell     = "shell"
)

// Runner runs a program and returns what it printed on stdout.
type Runner func(name string, args ...string) ([]byte, error)

// Herdr makes Herdr calls through Run. A nil Run runs the programs.
type Herdr struct{ Run Runner }

func execRunner(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).Output()
}

func (h Herdr) run(name string, args ...string) ([]byte, error) {
	r := h.Run
	if r == nil {
		r = execRunner
	}
	out, err := r(name, args...)
	if err != nil {
		return out, fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return out, nil
}

// Available reports whether kobo runs inside the Herdr app: HC_TERMINAL_ID
// is set, and hc and herdr-app are on the PATH.
func Available() bool {
	if os.Getenv("HC_TERMINAL_ID") == "" {
		return false
	}
	for _, p := range []string{"hc", "herdr-app"} {
		if _, err := exec.LookPath(p); err != nil {
			return false
		}
	}
	return true
}

// listed is one entry of hc ls --json.
type listed struct {
	ID       string `json:"id"`
	Terminal string `json:"terminal"`
	Live     *bool  `json:"live"`
}

func (l listed) id() string {
	if l.ID != "" {
		return l.ID
	}
	return l.Terminal
}

// parseList reads hc ls --json: a list, or an object with the list under
// "terminals".
func parseList(b []byte) ([]listed, error) {
	var list []listed
	if err := json.Unmarshal(b, &list); err == nil {
		return list, nil
	}
	var obj struct {
		Terminals []listed `json:"terminals"`
	}
	if err := json.Unmarshal(b, &obj); err != nil {
		return nil, fmt.Errorf("reading hc ls: %w", err)
	}
	return obj.Terminals, nil
}

// Terminal returns the terminal whose labels are openkata.pane=pane and
// openkata.worktree=worktree, or "" when there is none.
func (h Herdr) Terminal(worktree, pane string) (string, error) {
	out, err := h.run("hc", "ls", "--json")
	if err != nil {
		return "", err
	}
	list, err := parseList(out)
	if err != nil {
		return "", err
	}
	for _, t := range list {
		id := t.id()
		if id == "" || (t.Live != nil && !*t.Live) {
			continue
		}
		got, err := h.run("hc", "get", id, "--json")
		if err != nil {
			return "", err
		}
		var info struct {
			Labels map[string]string `json:"labels"`
		}
		if err := json.Unmarshal(got, &info); err != nil {
			return "", fmt.Errorf("reading hc get %s: %w", id, err)
		}
		if info.Labels[LabelPane] == pane && info.Labels[LabelWorktree] == worktree {
			return id, nil
		}
	}
	return "", nil
}

// Send pastes text into the terminal and presses Enter (hc send).
func (h Herdr) Send(terminal, text string) error {
	_, err := h.run("hc", "send", terminal, text)
	return err
}

// Interrupt presses ctrl+c in the terminal (hc interrupt). It does not
// read hc's outcome, which says "unknown" even when it worked.
func (h Herdr) Interrupt(terminal string) error {
	_, err := h.run("hc", "interrupt", terminal)
	return err
}

// RenameSpace renames the space whose folder is folder. No such space
// is not an error.
func (h Herdr) RenameSpace(folder, name string) error {
	out, err := h.run("herdr-app", "ls")
	if err != nil {
		return err
	}
	var ls struct {
		Spaces []struct {
			ID     string `json:"id"`
			Folder string `json:"folder"`
		} `json:"spaces"`
	}
	if err := json.Unmarshal(out, &ls); err != nil {
		return fmt.Errorf("reading herdr-app ls: %w", err)
	}
	for _, s := range ls.Spaces {
		if s.Folder != folder {
			continue
		}
		arg, _ := json.Marshal(map[string]string{"id": s.ID, "name": name})
		_, err := h.run("herdr-app", "do", "space.rename", string(arg))
		return err
	}
	return nil
}

// Notify sends text to the work item's planner pane. No planner pane
// is not an error: nothing is sent.
func (h Herdr) Notify(worktree, text string) error {
	t, err := h.Terminal(worktree, PanePlanner)
	if err != nil || t == "" {
		return err
	}
	return h.Send(t, text)
}
