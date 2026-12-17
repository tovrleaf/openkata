package main

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/sandbox"
	"github.com/tovrleaf/openkata/internal/settings"
)

// snapExec answers msb's snapshot list and remove. busy cannot be
// removed, as when a running VM uses it.
type snapExec struct {
	have    []string
	busy    string
	removed []string
}

func (e *snapExec) Run(_ context.Context, _ []string, _ io.Reader, _ string, args ...string) ([]byte, []byte, error) {
	joined := strings.Join(args, " ")
	if joined == "snapshot list --quiet" {
		return []byte(strings.Join(e.have, "\n") + "\n"), nil, nil
	}
	if name, ok := strings.CutPrefix(joined, "snapshot remove --all --quiet "); ok {
		if name == e.busy {
			return nil, []byte("error: snapshot has active readers"), errors.New("exit status 1")
		}
		e.removed = append(e.removed, name)
		return nil, nil, nil
	}
	return nil, nil, errors.New("unexpected msb " + joined)
}

func TestUsedSnapshots(t *testing.T) {
	s := settings.Defaults()
	s.Factory.Toolchain.Install = []string{"install go"}
	used, err := usedSnapshots(s)
	if err != nil {
		t.Fatal(err)
	}
	h, _ := sandbox.Lookup("claude-code")
	want := []string{
		sandbox.SnapshotName(h, sandbox.Toolchain{Install: []string{"install go"}}),
		sandbox.SnapshotName(h, sandbox.Toolchain{}),
	}
	if !slices.Equal(used, want) {
		t.Errorf("usedSnapshots() = %v, want %v", used, want)
	}
}

func TestListSnapshots(t *testing.T) {
	have := []string{"claude-tpl", "openkata-claude-code-aaa", "openkata-claude-code-old", "okeval-claude-code-old", "okeval-itest-busy"}
	used := []string{"openkata-claude-code-aaa"}

	e := &snapExec{have: have}
	var out strings.Builder
	if err := listSnapshots(context.Background(), &sandbox.Snapshots{Exec: e}, used, false, &out); err != nil {
		t.Fatal(err)
	}
	if len(e.removed) != 0 || strings.Contains(out.String(), "claude-tpl") ||
		!strings.Contains(out.String(), "openkata-claude-code-aaa  in use") ||
		!strings.Contains(out.String(), "remove the 3 unused") {
		t.Errorf("without --prune, removed %v and printed:\n%s", e.removed, out.String())
	}

	e = &snapExec{have: have, busy: "okeval-itest-busy"}
	out.Reset()
	err := listSnapshots(context.Background(), &sandbox.Snapshots{Exec: e}, used, true, &out)
	if err == nil || !strings.Contains(out.String(), "okeval-itest-busy  unused, not removed") {
		t.Errorf("listSnapshots(prune) = %v, printed:\n%s", err, out.String())
	}
	if want := []string{"openkata-claude-code-old", "okeval-claude-code-old"}; !slices.Equal(e.removed, want) {
		t.Errorf("removed %v, want %v", e.removed, want)
	}
}
