package factory

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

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
	// A numbered item with no card gets the hint in every phase.
	for _, status := range []string{"Draft", "Implementing"} {
		dir, b, out := workItem(t, map[string]string{"spec.md": strings.Replace(specMD, "status: Draft", "status: "+status, 1)}), &boardtest.Fake{}, &bytes.Buffer{}
		SyncCard(dir, b, fakeGH{}, false, out)
		if got := out.String(); got != "no card for 0007: run kobo board add 0007\n" || len(b.Cards) != 0 {
			t.Errorf("%s: out = %q, cards = %d", status, got, len(b.Cards))
		}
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

// TestSyncCardEachPhase syncs one card through every phase of the
// table and checks its Status on the fake board.
func TestSyncCardEachPhase(t *testing.T) {
	merged := &PR{Number: 3, State: "MERGED", URL: "https://x/3", MergedAt: "2026-12-20T10:00:00Z"}
	open := &PR{Number: 3, State: "OPEN", URL: "https://x/3"}
	run := func(stage string) func(*testing.T, string, string) {
		return func(t *testing.T, dir, state string) {
			r := &Run{Stage: stage}
			if err := r.Save(state); err != nil {
				t.Fatal(err)
			}
			if stage == StageBuilding || stage == StageVerifying {
				if ok, err := lockRun(state); !ok || err != nil {
					t.Fatalf("lockRun = %v, %v", ok, err)
				}
			}
		}
	}
	cases := []struct {
		name, want string
		pr         *PR
		setup      func(*testing.T, string, string)
	}{
		{"planning", "Planning", nil, func(*testing.T, string, string) {}},
		{"approved", "Planning", nil, func(t *testing.T, dir, _ string) {
			p := filepath.Join(dir, "specs", "0007-demo", "spec.md")
			data, _ := os.ReadFile(p)
			os.WriteFile(p, []byte(strings.Replace(string(data), "status: Draft", "status: Implementing", 1)), 0o644)
		}},
		{"building", "Building", nil, run(StageBuilding)},
		{"verifying", "Verifying", nil, run(StageVerifying)},
		{"verified", "Verifying", nil, run(StageVerified)},
		{"failed", "Failed", nil, run(StageFailed)},
		{"pull request open", "Pull request", open, run(StageDone)},
		{"merged", "Done", merged, run(StageDone)},
		{"closed", "Failed", &PR{Number: 3, State: "CLOSED", URL: "https://x/3"}, run(StageDone)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, b, out := syncDir(t), &boardtest.Fake{}, &bytes.Buffer{}
			state, _ := StateDir(dir)
			gh := fakeGH{}
			if c.pr != nil {
				gh["feature/0007-demo"] = c.pr
			}
			// The card exists in Planning before the phase changes.
			SyncCard(dir, b, fakeGH{}, true, out)
			if len(b.Cards) != 1 || b.Cards[0].Status != "Planning" {
				t.Fatalf("cards = %+v, out = %q", b.Cards, out)
			}
			c.setup(t, dir, state)
			SyncCard(dir, b, gh, false, out)
			if len(b.Cards) != 1 || b.Cards[0].Status != c.want || out.Len() != 0 {
				t.Errorf("Status = %q, want %q, cards = %d, out = %q", b.Cards[0].Status, c.want, len(b.Cards), out)
			}
		})
	}
}

func TestWantedCardRoundsCost(t *testing.T) {
	u := &Usage{Jobs: 1, Cost: 1.23456}
	c := WantedCard(ItemStatus{Phase: PhasePlanning}, Spec{Number: "0007", Dir: "specs/0007-x"}, "", u, "")
	if got := *c.Fields["Token cost (USD)"].Number; got != 1.23 {
		t.Errorf("cost = %v, want 1.23", got)
	}
}

func TestWantedCardNoCost(t *testing.T) {
	u := &Usage{Jobs: 2, Tokens: UsageTokens{Input: 10}}
	c := WantedCard(ItemStatus{Phase: PhasePlanning}, Spec{Number: "0007", Dir: "specs/0007-x"}, "", u, "")
	for _, name := range []string{"Token cost (USD)", "Models"} {
		if _, ok := c.Fields[name]; ok {
			t.Errorf("field %q is set, want it left out when no cost is known", name)
		}
	}
	if _, ok := c.Fields["Tokens"]; !ok {
		t.Error("Tokens is missing")
	}
}

func TestItemStatusClosedPRWithoutRun(t *testing.T) {
	dir := syncDir(t)
	gh := fakeGH{"feature/0007-demo": &PR{State: "CLOSED"}}
	s := itemStatus(dir, "feature/0007-demo", gh)
	if s.Phase != PhaseFailed {
		t.Errorf("Phase = %q, want %q", s.Phase, PhaseFailed)
	}
}

func TestSyncCardDropsGoneCard(t *testing.T) {
	dir, b, out := syncDir(t), &boardtest.Fake{}, &bytes.Buffer{}
	SyncCard(dir, b, fakeGH{}, true, out)
	b.Cards = nil
	cardAge(t, dir, time.Hour)
	SyncCard(dir, b, fakeGH{}, true, out)
	if out.Len() != 0 || len(b.Cards) != 1 {
		t.Errorf("out = %q, cards = %d", out, len(b.Cards))
	}
	// Without create, a card that is back on the board is found by its Spec.
	state, _ := StateDir(dir)
	os.WriteFile(filepath.Join(state, "card"), []byte("gone\n"), 0o644)
	SyncCard(dir, b, fakeGH{}, false, out)
	if out.Len() != 0 || len(b.Cards) != 1 {
		t.Errorf("out = %q, cards = %d", out, len(b.Cards))
	}
}

func cardAge(t *testing.T, dir string, age time.Duration) {
	t.Helper()
	state, _ := StateDir(dir)
	old := time.Now().Add(-age)
	if err := os.Chtimes(filepath.Join(state, "card"), old, old); err != nil {
		t.Fatal(err)
	}
}

func TestSyncCardNewCardFilledAtOnce(t *testing.T) {
	dir, out := syncDir(t), &bytes.Buffer{}
	b := &boardtest.Fake{HideReads: 5}
	SyncCard(dir, b, fakeGH{}, true, out)
	if out.Len() != 0 || b.Reads != 1 {
		t.Errorf("out = %q, reads = %d", out, b.Reads)
	}
	if len(b.Cards) == 1 && b.Cards[0].Fields["Spec"].Number == nil {
		t.Fatalf("card = %+v", b.Cards[0])
	}
	b.Reads = 0
	SyncCard(dir, b, fakeGH{}, true, out)
	if len(b.Cards) != 1 {
		t.Fatalf("cards = %d", len(b.Cards))
	}
	c := b.Cards[0]
	if c.Fields["Spec"].Number == nil || c.Fields["Branch"].Text == nil || c.Status == "" {
		t.Errorf("card = %+v", c)
	}
}

func TestSyncCardFindsDraft(t *testing.T) {
	dir, out := syncDir(t), &bytes.Buffer{}
	b := &boardtest.Fake{Cards: []board.Item{{ID: "d", Card: board.Card{Title: "0007 · draft"}}}}
	SyncCard(dir, b, fakeGH{}, true, out)
	if len(b.Cards) != 1 || b.Cards[0].Fields["Spec"].Number == nil {
		t.Errorf("cards = %+v, out = %q", b.Cards, out)
	}
}

func TestSyncCardGoneID(t *testing.T) {
	dir, out := syncDir(t), &bytes.Buffer{}
	b := &boardtest.Fake{}
	SyncCard(dir, b, fakeGH{}, true, out)
	b.Cards = nil
	SyncCard(dir, b, fakeGH{}, true, out)
	if len(b.Cards) != 0 || !strings.Contains(out.String(), "warning") {
		t.Fatalf("new file: cards = %d, out = %q", len(b.Cards), out)
	}
	cardAge(t, dir, 11*time.Minute)
	SyncCard(dir, b, fakeGH{}, true, out)
	if len(b.Cards) != 1 || b.Cards[0].Fields["Spec"].Number == nil {
		t.Errorf("old file: cards = %+v", b.Cards)
	}
}

func TestSyncCardKeepsFileTime(t *testing.T) {
	dir, out := syncDir(t), &bytes.Buffer{}
	b := &boardtest.Fake{}
	SyncCard(dir, b, fakeGH{}, true, out)
	cardAge(t, dir, time.Hour)
	state, _ := StateDir(dir)
	before, _ := os.Stat(filepath.Join(state, "card"))
	SyncCard(dir, b, fakeGH{}, true, out)
	after, _ := os.Stat(filepath.Join(state, "card"))
	if !after.ModTime().Equal(before.ModTime()) {
		t.Errorf("mtime changed: %v -> %v", before.ModTime(), after.ModTime())
	}
}

func TestWantedCardRunTimeAndControl(t *testing.T) {
	spec := Spec{Dir: "specs/0007-demo", Number: "0007", Title: "A\x00B\x1bC\tD\nE"}
	u := ComputeUsage(7, []Job{{Seconds: 100}, {Seconds: 80}})
	c := WantedCard(ItemStatus{}, spec, "", &u, "")
	if v := c.Fields["Run time (minutes)"]; v.Number == nil || *v.Number != 3 {
		t.Errorf("run time = %+v", v)
	}
	if c.Title != "0007 · ABC\tD\nE" {
		t.Errorf("title = %q", c.Title)
	}
	if _, ok := WantedCard(ItemStatus{}, spec, "", nil, "").Fields["Run time (minutes)"]; ok {
		t.Error("run time without a job")
	}
}
