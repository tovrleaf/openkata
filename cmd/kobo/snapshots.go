package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/tovrleaf/openkata/internal/factory"
	"github.com/tovrleaf/openkata/internal/sandbox"
	"github.com/tovrleaf/openkata/internal/settings"
)

// runSnapshots runs kobo snapshots with args.
func runSnapshots(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("snapshots", flag.ContinueOnError)
	fs.SetOutput(stderr)
	prune := fs.Bool("prune", false, "remove the snapshots that openkata.yaml no longer uses")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: kobo snapshots [--prune]\n\n"+
			"Lists the VM snapshots that kobo built, and whether the settings in\n"+
			"openkata.yaml use each one. A change to a harness or toolchain pin\n"+
			"builds a new snapshot and leaves the old one. --prune removes the\n"+
			"unused ones. A worktree with other pins builds its own again.")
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
	s, _, err := loadSettings(settingsRoot(cwd))
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	used, err := usedSnapshots(s)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if *prune {
		// A build uses its snapshot for each new VM, so a snapshot no VM
		// uses at this moment may still be needed by a running build.
		// shortcut: a kobo eval run by hand holds no run lock and is not
		// seen; give it a lock if pruning during evals becomes common.
		running, err := factory.RunningItems(cwd)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		if len(running) > 0 {
			fmt.Fprintf(stderr, "error: kobo run is running in %s. Prune once it stops.\n", strings.Join(running, ", "))
			return 1
		}
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	snaps := &sandbox.Snapshots{Exec: sandbox.OSExecutor{}, Out: stderr}
	if err := listSnapshots(ctx, snaps, used, *prune, stdout); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

// usedSnapshots returns the names of the snapshots the settings use: each
// role's harness with the toolchain, and the evals' harnesses without it.
func usedSnapshots(s settings.Settings) ([]string, error) {
	t := s.Factory.Toolchain
	tc := sandbox.Toolchain{Install: t.Install, Domains: t.Domains, Memory: t.Memory, CPUs: t.CPUs}
	r := s.Factory.Roles
	var used []string
	add := func(harness string, tc sandbox.Toolchain) error {
		h, err := sandbox.Lookup(harness)
		if err != nil {
			return err
		}
		if name := sandbox.SnapshotName(h, tc); !slices.Contains(used, name) {
			used = append(used, name)
		}
		return nil
	}
	for _, harness := range []string{r.Builder.Harness, r.Verifier.Harness, r.Reviewer.Harness, r.PRWriter.Harness} {
		if err := add(harness, tc); err != nil {
			return nil, err
		}
	}
	for _, harness := range []string{s.Evals.Harness, s.Evals.Judge.Harness} {
		if err := add(harness, sandbox.Toolchain{}); err != nil {
			return nil, err
		}
	}
	return used, nil
}

// listSnapshots prints kobo's snapshots, and with prune removes the
// unused ones. A snapshot msb cannot remove, such as one a running VM
// uses, is reported and kept.
func listSnapshots(ctx context.Context, snaps *sandbox.Snapshots, used []string, prune bool, w io.Writer) error {
	names, err := snaps.List(ctx)
	if err != nil {
		return err
	}
	unused, failed := 0, 0
	for _, name := range names {
		switch {
		case !sandbox.Ours(name):
			continue
		case slices.Contains(used, name):
			fmt.Fprintf(w, "%s  in use\n", name)
		case !prune:
			fmt.Fprintf(w, "%s  unused\n", name)
			unused++
		default:
			if err := snaps.Remove(ctx, name); err != nil {
				fmt.Fprintf(w, "%s  unused, not removed: %v\n", name, err)
				failed++
				continue
			}
			fmt.Fprintf(w, "%s  removed\n", name)
		}
	}
	if unused > 0 {
		fmt.Fprintf(w, "Run kobo snapshots --prune to remove the %d unused.\n", unused)
	}
	if failed > 0 {
		return fmt.Errorf("%d snapshots could not be removed", failed)
	}
	return nil
}
