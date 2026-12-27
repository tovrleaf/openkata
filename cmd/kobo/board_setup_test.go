package main

import (
	"bufio"
	"bytes"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/board"
	"github.com/tovrleaf/openkata/internal/board/boardtest"
	"github.com/tovrleaf/openkata/internal/factory"
)

func kanbanProject() *boardtest.FakeSetup {
	return &boardtest.FakeSetup{P: board.Project{
		Public: true,
		Fields: []board.Field{
			{ID: "F_title", Name: "Title", Type: "TITLE"},
			{ID: "F_status", Name: "Status", Type: board.TypeSelect, Options: []board.SelectOption{
				{ID: "o_todo", Name: "Todo", Color: "GREEN"},
				{ID: "o_prog", Name: "In Progress", Color: "YELLOW"},
			}},
			{ID: "F_prio", Name: "Priority", Type: board.TypeSelect},
		},
		Views: []board.View{{ID: "V_my", Name: "My items", Layout: board.LayoutTable}},
	}}
}

func hasField(s *boardtest.FakeSetup, name string) bool {
	for _, f := range s.P.Fields {
		if f.Name == name {
			return true
		}
	}
	return false
}

func TestBoardSetupYes(t *testing.T) {
	s, out := kanbanProject(), &bytes.Buffer{}
	in := bufio.NewReader(strings.NewReader("y\ny\ny\ny\n"))
	if err := boardSetup(s, factory.BoardLayout, false, in, out); err != nil {
		t.Fatal(err)
	}
	if hasField(s, "Priority") || !hasField(s, "Spec") {
		t.Errorf("fields = %+v", s.P.Fields)
	}
	for _, want := range []string{`Did: create field "Spec"`, `Did: delete field "Priority"`, "Steps left for the web page:"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("out lacks %q:\n%s", want, out)
		}
	}
	// A second run has nothing to change.
	w := s.Writes
	out.Reset()
	if err := boardSetup(s, factory.BoardLayout, false, nil, out); err != nil {
		t.Fatal(err)
	}
	if s.Writes != w || strings.Contains(out.String(), "Did:") {
		t.Errorf("second run wrote: %s", out)
	}
}

func TestBoardSetupNo(t *testing.T) {
	s, out := kanbanProject(), &bytes.Buffer{}
	in := bufio.NewReader(strings.NewReader("n\nn\nn\nn\n"))
	if err := boardSetup(s, factory.BoardLayout, false, in, out); err != nil {
		t.Fatal(err)
	}
	if !hasField(s, "Priority") || len(s.P.Views) == 0 || s.P.Views[0].Name != "My items" {
		t.Errorf("project = %+v", s.P)
	}
	if !strings.Contains(out.String(), "Kept.") {
		t.Errorf("out = %s", out)
	}
}

func TestBoardSetupNoTerminal(t *testing.T) {
	s, out := kanbanProject(), &bytes.Buffer{}
	if err := boardSetup(s, factory.BoardLayout, false, nil, out); err != nil {
		t.Fatal(err)
	}
	if !hasField(s, "Priority") {
		t.Error("deleted without a terminal")
	}
	if !strings.Contains(out.String(), `Not deleted, no terminal to ask on: delete field "Priority"`) {
		t.Errorf("out = %s", out)
	}
}

func TestBoardSetupDryRun(t *testing.T) {
	s, out := kanbanProject(), &bytes.Buffer{}
	if err := boardSetup(s, factory.BoardLayout, true, nil, out); err != nil {
		t.Fatal(err)
	}
	if s.Writes != 0 || !strings.Contains(out.String(), `Would create field "Spec"`) {
		t.Errorf("writes = %d, out = %s", s.Writes, out)
	}
}

func TestBoardSetupMatches(t *testing.T) {
	out := &bytes.Buffer{}
	l := board.Layout{}
	if err := boardSetup(&boardtest.FakeSetup{P: board.Project{}}, l, false, nil, out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "The board matches the layout.") {
		t.Errorf("out = %s", out)
	}
}

func TestRepoOf(t *testing.T) {
	for in, want := range map[string]string{
		"git@github.com:acme/thing.git":     "acme/thing",
		"https://github.com/acme/thing.git": "acme/thing",
		"https://github.com/acme/thing":     "acme/thing",
		"/tmp/local":                        "",
	} {
		if got := repoOf(in); got != want {
			t.Errorf("repoOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBoardAddFillsEveryField(t *testing.T) {
	h := fakeHistory{
		dir:     "specs/0043-thing",
		text:    "---\nstatus: Done\ndepth: Deep\n---\n\n# Thing\n",
		pr:      &factory.PR{Number: 5, State: "MERGED", URL: "https://x/pull/5", MergedAt: "2026-12-01T10:00:00Z"},
		branch:  "feat/0043-thing",
		started: "2026-11-20",
	}
	b := &boardtest.Fake{HideReads: 3}
	if err := boardAdd(b, h, "0043", 0, false, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	c := b.Cards[0]
	for _, name := range []string{"Spec", "Depth", "Merged", "Start date", "Pull request", "Branch"} {
		if _, ok := c.Fields[name]; !ok {
			t.Errorf("field %q missing: %+v", name, c.Fields)
		}
	}
}

func TestBoardAddFindsCardByTitle(t *testing.T) {
	h := fakeHistory{dir: "specs/0050-idea", text: "---\nstatus: Draft\ndepth: Deep\n---\n# Idea\n"}
	b := &boardtest.Fake{Cards: []board.Item{{ID: "i1", Card: board.Card{
		Title: "0050 · Idea", Fields: map[string]board.Value{}}}}}
	if err := boardAdd(b, h, "0050", 0, false, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if len(b.Cards) != 1 || b.Cards[0].Fields["Spec"].Number == nil || b.Cards[0].Status != "Backlog" {
		t.Errorf("cards = %+v", b.Cards)
	}
	if err := boardAdd(b, h, "0050", 0, false, &bytes.Buffer{}, &bytes.Buffer{}); err == nil || len(b.Cards) != 1 {
		t.Errorf("second run: err = %v, cards = %d", err, len(b.Cards))
	}
}
