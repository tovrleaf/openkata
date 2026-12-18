package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/tovrleaf/openkata/internal/factory"
)

// runApprove runs kobo approve with args.
func runApprove(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("approve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	noRun := fs.Bool("no-run", false, "do not start kobo run")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: kobo approve [--no-run]\n\n"+
			"Records that you approved the work item's plan: checks it, sets\n"+
			"the spec's status to Implementing and commits the spec folder.\n"+
			"Then it starts kobo run in the background. Run it again after\n"+
			"you change an approved spec.md, or edit the spec folder without\n"+
			"committing, to approve and commit the change.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		if err == nil {
			fs.Usage()
		}
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if _, err := factory.Approve(cwd, stdout); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if *noRun {
		fmt.Fprintln(stdout, "Start the build with: kobo run")
		return 0
	}
	log, err := startRun(cwd)
	if err != nil {
		fmt.Fprintf(stderr, "error: starting kobo run: %v\nStart it with: kobo run\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Building in the background. Follow it with kobo status, or:\n  tail -f %s\n", log)
	return 0
}

// startRun starts kobo run in dir as a process of its own session, so it
// goes on when the terminal closes. It returns the log file.
func startRun(dir string) (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	state, err := factory.StateDir(dir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(state, 0o755); err != nil {
		return "", err
	}
	log := filepath.Join(state, "run.log")
	f, err := os.OpenFile(log, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()
	cmd := exec.Command(self, "run")
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = f, f
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	return log, cmd.Process.Release()
}
