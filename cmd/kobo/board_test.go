package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/board"
	"github.com/tovrleaf/openkata/internal/board/boardtest"
	"github.com/tovrleaf/openkata/internal/factory"
)

type fakeHistory struct {
	dir, text string
	pr        *factory.PR
	branch    string
	started   string
	worktree  string
}

func (f fakeHistory) Worktree(string) string { return f.worktree }
func (f fakeHistory) Spec(string) (string, string, error) {
	if f.text == "" {
		return "", "", errors.New("specs/0009-x has no spec.md")
	}
	return f.dir, f.text, nil
}
func (f fakeHistory) Started(string) string { return f.started }
func (f fakeHistory) MergedPR(string) (*factory.PR, string, error) {
	return f.pr, f.branch, nil
}
func (f fakeHistory) PR(int) (*factory.PR, string, error) { return f.pr, f.branch, nil }

func TestBoardAddDone(t *testing.T) {
	h := fakeHistory{
		dir:     "specs/0043-thing",
		text:    "---\nstatus: Done\ndepth: Shallow\n---\n\n# Thing\n",
		pr:      &factory.PR{Number: 5, State: "MERGED", URL: "https://x/pull/5", MergedAt: "2026-12-01T10:00:00Z"},
		branch:  "feat/0043-thing",
		started: "2026-11-20",
	}
	b, out := &boardtest.Fake{}, &bytes.Buffer{}
	if err := boardAdd(b, h, "0043", 0, false, out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if len(b.Cards) != 1 {
		t.Fatalf("cards = %d", len(b.Cards))
	}
	c := b.Cards[0]
	if c.Title != "0043 · Thing" || c.Status != "Done" ||
		*c.Fields["Depth"].Option != "Quick" ||
		*c.Fields["Merged"].Date != "2026-12-01" ||
		*c.Fields["Start date"].Date != "2026-11-20" ||
		*c.Fields["Pull request"].Text != "https://x/pull/5" ||
		*c.Fields["Branch"].Text != "feat/0043-thing" {
		t.Errorf("card = %+v", c)
	}
}

func TestBoardAddDraftIsBacklog(t *testing.T) {
	h := fakeHistory{dir: "specs/0050-idea", text: "---\nstatus: Draft\ndepth: Standard\n---\n# Idea\n"}
	b := &boardtest.Fake{}
	if err := boardAdd(b, h, "0050", 0, false, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	c := b.Cards[0]
	if c.Status != "Backlog" || c.Fields["Pull request"].Text != nil || c.Fields["Merged"].Date != nil {
		t.Errorf("card = %+v", c)
	}
}

func TestBoardAddWithdrawn(t *testing.T) {
	h := fakeHistory{dir: "specs/0022-old", text: "---\nstatus: Withdrawn\ndepth: Standard\n---\n# Old\n\nWithdrawn 2026-01-01: not needed.\n"}
	b := &boardtest.Fake{}
	if err := boardAdd(b, h, "0022", 0, false, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	c := b.Cards[0]
	if !c.Archived || c.Status != "" || c.Body == nil || *c.Body != "Withdrawn 2026-01-01: not needed." {
		t.Errorf("card = %+v", c)
	}
}

func TestBoardAddDryRun(t *testing.T) {
	h := fakeHistory{dir: "specs/0050-idea", text: "---\nstatus: Draft\ndepth: Deep\n---\n# Idea\n"}
	b, out := &boardtest.Fake{}, &bytes.Buffer{}
	if err := boardAdd(b, h, "0050", 0, true, out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if b.Writes != 0 || len(b.Cards) != 0 {
		t.Errorf("writes = %d", b.Writes)
	}
	for _, want := range []string{"Status: Backlog\n", "Depth: Deep\n", "Spec: 50\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("out = %q, want %q", out, want)
		}
	}
}

func TestBoardAddRefuses(t *testing.T) {
	n := 43.0
	b := &boardtest.Fake{Cards: []board.Item{{ID: "i1", Card: board.Card{
		Fields: map[string]board.Value{"Spec": {Number: &n}}}}}}
	h := fakeHistory{dir: "specs/0043-thing", text: "---\nstatus: Done\n---\n# T\n"}
	err := boardAdd(b, h, "0043", 0, false, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "already has a card") || b.Writes != 0 {
		t.Errorf("err = %v, writes = %d", err, b.Writes)
	}
	err = boardAdd(&boardtest.Fake{}, fakeHistory{}, "0009", 0, false, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "no spec.md") {
		t.Errorf("err = %v", err)
	}
}
