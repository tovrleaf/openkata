package factory

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/board"
	"github.com/tovrleaf/openkata/internal/board/boardtest"
	"github.com/tovrleaf/openkata/internal/sandbox"
)

func TestWantedCard(t *testing.T) {
	spec := Spec{Dir: "specs/0007-demo", Number: "0007", Depth: "Shallow", Title: "Demo"}
	pr := &PR{Number: 3, State: "MERGED", URL: "https://x/3", MergedAt: "2026-12-20T10:00:00Z"}
	u := ComputeUsage(7, []Job{{Role: "builder", Tokens: sandbox.Tokens{Input: 1, Output: 9}, Cost: 2.5,
		Models: map[string]sandbox.ModelUsage{"claude-opus-5-5": {Cost: 2.5}}}})
	c := WantedCard(ItemStatus{Branch: "feature/0007-demo", Phase: PhaseMerged, PR: pr}, spec, "", &u, "2026-12-01")
	if c.Title != "0007 · Demo" || c.Status != "Done" || c.Archived {
		t.Errorf("card = %+v", c)
	}
	want := map[string]board.Value{
		"Spec": board.Number(7), "Branch": board.Text("feature/0007-demo"),
		"Depth": board.Option("Quick"), "Start date": board.Date("2026-12-01"),
		"Pull request": board.Text("https://x/3"), "Merged": board.Date("2026-12-20"),
		"Tokens": board.Number(10), "Token cost (USD)": board.Number(2.5),
	}
	for k, v := range want {
		if got := c.Fields[k]; !reflect.DeepEqual(got, v) {
			t.Errorf("field %s = %+v, want %+v", k, got, v)
		}
	}
	if c.Fields["Models"].Text == nil {
		t.Error("no Models field")
	}
}

func TestWantedCardStatuses(t *testing.T) {
	spec := Spec{Dir: "specs/0007-demo", Number: "0007"}
	for phase, want := range map[string]string{
		PhasePlanning: "Planning", PhaseApproved: "Planning", PhaseBuilding: "Building",
		PhaseVerifying: "Verifying", PhaseVerified: "Verifying", PhaseFailed: "Failed",
		PhasePROpen: "Pull request", PhaseMerged: "Done",
	} {
		if got := WantedCard(ItemStatus{Phase: phase}, spec, "", nil, "").Status; got != want {
			t.Errorf("phase %s: Status = %q, want %q", phase, got, want)
		}
	}
	c := WantedCard(ItemStatus{Phase: PhasePlanning}, spec, "", nil, "")
	if c.Title != "0007 · demo" {
		t.Errorf("Title = %q, want the slug", c.Title)
	}
	if _, ok := c.Fields["Tokens"]; ok {
		t.Error("Tokens set without usage")
	}
	spec.Status, spec.Reason = "Withdrawn", "Withdrawn: no."
	c = WantedCard(ItemStatus{Phase: PhaseBuilding}, spec, "", nil, "")
	if !c.Archived || c.Status != "" || c.Body == nil || *c.Body != "Withdrawn: no." {
		t.Errorf("withdrawn card = %+v", c)
	}
}

func syncDir(t *testing.T) string {
	return workItem(t, map[string]string{"spec.md": specMD})
}

func TestSyncCardCreates(t *testing.T) {
	dir, b, out := syncDir(t), &boardtest.Fake{}, &bytes.Buffer{}
	SyncCard(dir, b, fakeGH{}, true, out)
	if out.Len() != 0 || len(b.Cards) != 1 {
		t.Fatalf("out = %q, cards = %d", out, len(b.Cards))
	}
	c := b.Cards[0]
	if c.Title != "0007 · Demo" || c.Status != "Planning" || *c.Fields["Spec"].Number != 7 {
		t.Errorf("card = %+v", c)
	}
	state, _ := StateDir(dir)
	if data, _ := os.ReadFile(filepath.Join(state, "card")); strings.TrimSpace(string(data)) != c.ID {
		t.Errorf("card file = %q", data)
	}
	// A second sync finds nothing different.
	w := b.Writes
	SyncCard(dir, b, fakeGH{}, false, out)
	if b.Writes != w || len(b.Cards) != 1 {
		t.Errorf("second sync wrote %d times", b.Writes-w)
	}
}

func TestSyncCardNoCard(t *testing.T) {
	dir, b, out := syncDir(t), &boardtest.Fake{}, &bytes.Buffer{}
	SyncCard(dir, b, fakeGH{}, false, out)
	if got := out.String(); got != "no card for 0007: run kobo board add 0007\n" || len(b.Cards) != 0 {
		t.Errorf("out = %q, cards = %d", got, len(b.Cards))
	}
}

func TestSyncCardFindsBySpecWhenFileMissing(t *testing.T) {
	dir, out := syncDir(t), &bytes.Buffer{}
	b := &boardtest.Fake{}
	SyncCard(dir, b, fakeGH{}, true, out)
	state, _ := StateDir(dir)
	os.Remove(filepath.Join(state, "card"))
	SyncCard(dir, b, fakeGH{}, false, out)
	if len(b.Cards) != 1 || out.Len() != 0 {
		t.Errorf("cards = %d, out = %q", len(b.Cards), out)
	}
	if data, _ := os.ReadFile(filepath.Join(state, "card")); strings.TrimSpace(string(data)) != b.Cards[0].ID {
		t.Errorf("card file = %q", data)
	}
}

func TestSyncCardWarns(t *testing.T) {
	dir, out := syncDir(t), &bytes.Buffer{}
	SyncCard(dir, &boardtest.Fake{Err: errors.New("down\nbadly")}, fakeGH{}, true, out)
	if got := out.String(); got != "warning: board: down badly\n" {
		t.Errorf("out = %q", got)
	}
}

func TestSyncMerged(t *testing.T) {
	url := func(s string) board.Value { return board.Text(s) }
	f := &boardtest.Fake{Cards: []board.Item{
		{ID: "a", Card: board.Card{Title: "A", Status: "Pull request", Fields: map[string]board.Value{"Pull request": url("u1")}}},
		{ID: "b", Card: board.Card{Title: "B", Status: "Pull request", Fields: map[string]board.Value{"Pull request": url("u2")}}},
		{ID: "c", Card: board.Card{Title: "C", Status: "Pull request", Fields: map[string]board.Value{"Pull request": url("u3")}}},
		{ID: "d", Card: board.Card{Title: "D", Status: "Building"}},
	}}
	view := func(u string) (*PR, error) {
		switch u {
		case "u1":
			return &PR{State: "MERGED", MergedAt: "2026-12-21T01:02:03Z"}, nil
		case "u2":
			return &PR{State: "CLOSED"}, nil
		}
		return &PR{State: "OPEN"}, nil
	}
	out := &bytes.Buffer{}
	SyncMerged(f, view, out)
	if f.Cards[0].Status != "Done" || *f.Cards[0].Fields["Merged"].Date != "2026-12-21" {
		t.Errorf("a = %+v", f.Cards[0])
	}
	if f.Cards[1].Status != "Failed" || f.Cards[2].Status != "Pull request" || f.Cards[3].Status != "Building" {
		t.Errorf("cards = %+v", f.Cards)
	}
	if out.Len() != 0 {
		t.Errorf("out = %q", out)
	}
}

func TestSyncCardWithoutSpecFolder(t *testing.T) {
	dir := workItem(t, map[string]string{})
	b, out := &boardtest.Fake{}, &bytes.Buffer{}
	SyncCard(dir, b, fakeGH{}, true, out)
	if out.Len() != 0 || len(b.Cards) != 1 {
		t.Fatalf("out = %q, cards = %d", out, len(b.Cards))
	}
	if c := b.Cards[0]; c.Status != "Planning" || !strings.HasPrefix(c.Title, "0007 · ") {
		t.Errorf("card = %+v", c)
	}
}

func TestWantedCardRoundsCost(t *testing.T) {
	u := &Usage{Jobs: 1, Cost: 1.23456}
	c := WantedCard(ItemStatus{Phase: PhasePlanning}, Spec{Number: "0007", Dir: "specs/0007-x"}, "", u, "")
	if got := *c.Fields["Token cost (USD)"].Number; got != 1.23 {
		t.Errorf("cost = %v, want 1.23", got)
	}
}
