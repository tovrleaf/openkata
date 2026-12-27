// Command kobo is the factory of this repository. It runs a work item
// from idea to pull request, and runs skill evals. The method lives in
// the kobo-* skills; kobo handles state, git, VMs and GitHub.
// See specs/0038-kobo/spec.md.
package main

import (
	"fmt"
	"io"
	"os"
)

// commands maps each subcommand to its function. Each gets its own
// arguments and returns the exit code.
var commands = map[string]func(args []string, stdout, stderr io.Writer) int{
	"eval":      runEval,
	"new":       runNew,
	"number":    runNumber,
	"approve":   runApprove,
	"status":    runStatus,
	"watch":     runWatch,
	"run":       runRun,
	"push":      runPush,
	"snapshots": runSnapshots,
	"board":     runBoard,
}

func usage(w io.Writer) {
	fmt.Fprint(w, `Usage: kobo <command> [arguments]

Commands:
  new "<idea>"
        start a work item: a branch and a worktree from main
  number
        reserve the next spec number by pushing the renamed branch
  approve
        check the approved plan, mark the spec Implementing and commit it
  run
        build and verify the approved plan in VMs, then open its pull request
  push
        push the current branch as the GitHub App
  watch
        follow the current run in color, and exit with its result
  status [--watch]
        list every work item with its phase, pull request and totals
  eval <skill-path>[/evals/scenario-N] --model <model>
        run a skill's eval scenarios in microsandbox VMs
  board add [--dry-run] [--pr N] NNNN
        put one spec on the project board
  board setup [--dry-run]
        make the project's fields and views match kobo's layout
  snapshots [--prune]
        list the VM snapshots, and remove the ones the settings no longer use

Run kobo <command> -h for a command's flags. Settings are read from
openkata.yaml at the root of the repository.
`)
}

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "-h", "-help", "--help", "help":
		usage(os.Stdout)
		return
	}
	run, ok := commands[os.Args[1]]
	if !ok {
		fmt.Fprintf(os.Stderr, "kobo: unknown command %q\n\n", os.Args[1])
		usage(os.Stderr)
		os.Exit(2)
	}
	os.Exit(run(os.Args[2:], os.Stdout, os.Stderr))
}
