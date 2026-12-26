package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/tovrleaf/openkata/internal/factory"
	hd "github.com/tovrleaf/openkata/internal/herdr"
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
	syncBoard(cwd, false, stderr)
	if *noRun {
		fmt.Fprintln(stdout, "Start the build with: kobo run")
		return 0
	}
	return defaultApprover().follow(cwd, stdout, stderr)
}

// approver holds the steps of kobo approve after the approval, so tests
// replace them.
type approver struct {
	build     func(main string) ([]byte, error)
	start     func(dir, bin string) (string, error)
	running   func(state string) bool
	herdr     hd.Herdr
	available func() bool
	wait      time.Duration
	poll      time.Duration
	pause     time.Duration
}

func defaultApprover() approver {
	return approver{
		build: func(main string) ([]byte, error) {
			cmd := exec.Command("go", "build", "-o", "bin/kobo", "./cmd/kobo/")
			cmd.Dir = main
			return cmd.CombinedOutput()
		},
		start:     startRun,
		running:   factory.Running,
		available: hd.Available,
		wait:      10 * time.Second,
		poll:      100 * time.Millisecond,
		pause:     300 * time.Millisecond,
	}
}

// follow builds kobo in the main checkout, starts the run with that
// binary, waits for its lock and points the watch pane, or else the
// kobo run pane, at kobo watch.
func (a approver) follow(cwd string, stdout, stderr io.Writer) int {
	common, err := factory.Git{Dir: cwd}.Run("rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	main := filepath.Dir(common)
	if out, err := a.build(main); err != nil {
		stderr.Write(out)
		fmt.Fprintf(stderr, "error: building kobo: %v\n"+
			"The plan is approved and committed. Start the build with: kobo run\n", err)
		return 1
	}
	bin := filepath.Join(main, "bin", "kobo")
	var before *factory.Run
	if state, err := factory.StateDir(cwd); err == nil {
		before, _ = factory.LoadRun(state)
	}
	if _, err := a.start(cwd, bin); err != nil {
		fmt.Fprintf(stderr, "error: starting kobo run: %v\n"+
			"The plan is approved and committed. Start it with: kobo run\n", err)
		return 1
	}
	fmt.Fprintln(stdout, "Building in the background.")
	if state, err := factory.StateDir(cwd); err == nil {
		deadline := time.Now().Add(a.wait)
		for !a.running(state) {
			if !time.Now().Before(deadline) {
				if run, err := factory.LoadRun(state); err == nil && run != nil &&
					(before == nil || run.PID != before.PID) {
					return reportEnded(run, stdout, stderr)
				}
				logPath := filepath.Join(state, "run.log")
				fmt.Fprintln(stderr, "error: kobo run did not start. The end of run.log:")
				stderr.Write(logTail(logPath, 2000))
				fmt.Fprintf(stderr, "The log is %s. Start the build with: kobo run\n", logPath)
				return 1
			}
			time.Sleep(a.poll)
		}
	}
	worktree := cwd
	if top, err := (factory.Git{Dir: cwd}).Run("rev-parse", "--show-toplevel"); err == nil && top != "" {
		worktree = top
	}
	if a.available() {
		var term string
		var herr error
		// The watch pane is new. Work items made before it have a kobo-run pane.
		for _, pane := range []string{hd.PaneWatch, hd.PaneRun} {
			if term, herr = a.herdr.Terminal(worktree, pane); herr != nil || term != "" {
				break
			}
		}
		if herr == nil && term != "" {
			if herr = a.herdr.Interrupt(term); herr == nil {
				time.Sleep(a.pause)
				herr = a.herdr.Send(term, shellQuote(bin)+" watch")
			}
			if herr == nil {
				fmt.Fprintln(stdout, "Following the run in the kobo watch pane.")
				return 0
			}
		}
		if herr != nil {
			fmt.Fprintf(stderr, "warning: switching the kobo watch pane: %v\n", herr)
		} else if term == "" {
			fmt.Fprintf(stderr, "warning: no kobo watch pane for %s\n", worktree)
		}
	}
	fmt.Fprintln(stdout, "Follow it with: kobo watch")
	return 0
}

// reportEnded reports a run that took its lock and ended before the
// lock check saw it. run.json holds its process ID and result.
func reportEnded(run *factory.Run, stdout, stderr io.Writer) int {
	fmt.Fprintf(stdout, "kobo run started (process %d) and ended at stage %s.\n", run.PID, run.Stage)
	if run.Stage != factory.StageFailed {
		fmt.Fprintln(stdout, "Follow it with: kobo watch")
		return 0
	}
	if run.Stopped != "" {
		fmt.Fprintf(stderr, "It stopped: %s\n", run.Stopped)
	}
	fmt.Fprintln(stderr, "See run.log, or start the build again with: kobo run")
	return 1
}

// startRun starts kobo run in dir as a process of its own session, so it
// goes on when the terminal closes. It returns the log file. bin is the kobo binary to run.
func startRun(dir, bin string) (string, error) {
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
	cmd := exec.Command(bin, "run")
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = f, f
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	return log, cmd.Process.Release()
}

// logTail returns the last n bytes of the file at path.
func logTail(path string, n int64) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil && info.Size() > n {
		f.Seek(info.Size()-n, io.SeekStart)
	}
	data, _ := io.ReadAll(f)
	return data
}
