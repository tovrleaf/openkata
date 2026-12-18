package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tovrleaf/openkata/internal/factory"
	"github.com/tovrleaf/openkata/internal/sandbox"
	"github.com/tovrleaf/openkata/internal/settings"
)

// herdr reports whether kobo runs inside the Herdr app with herdr-app
// on the PATH. kobo works without it.
func herdr() bool {
	if os.Getenv("HC_TERMINAL_ID") == "" {
		return false
	}
	_, err := exec.LookPath("herdr-app")
	return err == nil
}

// runNew runs kobo new with args.
func runNew(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("kobo new", flag.ContinueOnError)
	fs.SetOutput(stderr)
	slug := fs.String("slug", "", "the branch is feature/<slug> (default: the first words of the idea)")
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage: kobo new [--slug s] "<idea>"`)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	idea := strings.Join(fs.Args(), " ")
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	s, warnings, err := settings.Load(settingsRoot(cwd), sandbox.Names())
	for _, w := range warnings {
		fmt.Fprintf(stderr, "warning: %s\n", w)
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	model := s.Factory.Roles.Planner.Model
	w, err := factory.New(cwd, idea, *slug)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Work item %s in %s\n", w.Branch, w.Dir)

	if herdr() {
		root := filepath.Dir(filepath.Dir(w.Dir))
		cmd := exec.Command(filepath.Join(root, "scripts", "worktree.sh"), "open", w.Dir, w.Brief, model)
		cmd.Dir = root
		cmd.Stdout, cmd.Stderr = stdout, stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(stderr, "error: opening the Herdr space: %v\n", err)
			fmt.Fprintf(stderr, "Start planning by hand:\n  %s\n", planCommand(w, model))
			return 1
		}
		return 0
	}
	fmt.Fprintf(stdout, "Brief: %s\n\nStart planning with:\n  %s\n", w.Brief, planCommand(w, model))
	return 0
}

// planCommand is the shell command that starts planning on the brief,
// with the planner's model.
func planCommand(w factory.WorkItem, model string) string {
	flag := ""
	if model != "" {
		flag = "--model " + shellQuote(model) + " "
	}
	return fmt.Sprintf("cd %s && claude %s\"$(cat %s)\"", shellQuote(w.Dir), flag, shellQuote(w.Brief))
}

// shellQuote quotes s for a POSIX shell when it needs it.
func shellQuote(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789/._-") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
