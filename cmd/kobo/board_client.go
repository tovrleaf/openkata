package main

import (
	"fmt"
	"io"
	"os/exec"

	"github.com/tovrleaf/openkata/internal/board"
	"github.com/tovrleaf/openkata/internal/factory"
	"github.com/tovrleaf/openkata/internal/sandbox"
	"github.com/tovrleaf/openkata/internal/settings"
)

// boardClient returns the board of the repository at root, or nil when
// factory.board is not set or the settings cannot be read. It prints
// a warning and returns nil when gh is missing.
func boardClient(root string, stderr io.Writer) *board.GH {
	s, _, err := settings.Load(root, sandbox.Names())
	if err != nil {
		return nil
	}
	ref, err := s.Factory.Board()
	if err != nil {
		return nil
	}
	if _, err := exec.LookPath("gh"); err != nil {
		fmt.Fprintln(stderr, "warning: board: gh is not installed, so the card is not synced")
		return nil
	}
	return &board.GH{Owner: ref.Owner, Number: ref.Number}
}

// syncBoard syncs the card of the work item in dir. create says
// whether it may make the card. It does nothing without a board.
func syncBoard(dir string, create bool, stderr io.Writer) {
	root, err := factory.Git{Dir: dir}.Run("rev-parse", "--show-toplevel")
	if err != nil {
		return
	}
	b := boardClient(root, stderr)
	if b == nil {
		return
	}
	factory.SyncCard(dir, b, factory.GH{Dir: dir}, create, stderr)
}
