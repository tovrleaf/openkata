package factory

import (
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/board"
)

func layoutField(name string) (board.FieldSpec, bool) {
	for _, f := range BoardLayout.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return board.FieldSpec{}, false
}

func layoutView(name string) (board.ViewSpec, bool) {
	for _, v := range BoardLayout.Views {
		if v.Name == name {
			return v, true
		}
	}
	return board.ViewSpec{}, false
}

func TestLayoutStatusOptions(t *testing.T) {
	f, ok := layoutField(FieldStatus)
	if !ok {
		t.Fatal("no Status field")
	}
	want := []string{"Backlog", "Planning", "Building", "Verifying", "Pull request", "Done", "Failed"}
	if len(f.Options) != len(want) {
		t.Fatalf("Status has %d options, want %d", len(f.Options), len(want))
	}
	for i, o := range f.Options {
		if o.Name != want[i] || o.Color == "" || o.Description == "" {
			t.Errorf("option %d = %+v, want %s with color and description", i, o, want[i])
		}
	}
}

func TestLayoutDepthAndRenames(t *testing.T) {
	f, _ := layoutField(FieldDepth)
	if f.OldName != "Size" || len(f.Options) != 3 {
		t.Fatalf("Depth = %+v", f)
	}
	colors := map[string]string{"Quick": "GREEN", "Standard": "PURPLE", "Deep": "RED"}
	for _, o := range f.Options {
		if colors[o.Name] != o.Color || o.Description != "" {
			t.Errorf("Depth option %+v", o)
		}
	}
	if m, _ := layoutField(FieldMerged); m.OldName != "Target date" {
		t.Errorf("Merged renames from %q", m.OldName)
	}
}

func TestLayoutViews(t *testing.T) {
	specs, _ := layoutView("Specs")
	if specs.Sort != "Spec" || specs.Group != "Status" || specs.Layout != board.LayoutTable {
		t.Errorf("Specs = %+v", specs)
	}
	b, _ := layoutView("Board")
	if b.Column != "Status" || b.Layout != board.LayoutBoard {
		t.Errorf("Board = %+v", b)
	}
	r, _ := layoutView("Roadmap")
	if r.Layout != board.LayoutRoadmap || len(r.Fields) != 0 {
		t.Errorf("Roadmap = %+v", r)
	}
	for _, v := range []board.ViewSpec{b, specs} {
		found := false
		for _, n := range v.Fields {
			found = found || n == FieldRunTime
		}
		if !found {
			t.Errorf("%s lacks %s", v.Name, FieldRunTime)
		}
	}
	for _, v := range BoardLayout.Views {
		for _, n := range v.Fields {
			if _, ok := layoutField(n); !ok && n != "Title" {
				t.Errorf("%s shows unknown field %q", v.Name, n)
			}
		}
	}
}

func TestLayoutHoldsCardSyncNames(t *testing.T) {
	status, _ := layoutField(FieldStatus)
	has := map[string]bool{}
	for _, o := range status.Options {
		has[o.Name] = true
	}
	for phase, s := range cardStatus {
		if !has[s] {
			t.Errorf("phase %s writes Status %q, not in the layout", phase, s)
		}
	}
	usage := &Usage{Jobs: 1, Cost: 1.5, Models: map[string]ModelFigures{"m": {Cost: 1.5}}}
	usage.Tokens.Input = 5
	spec := Spec{Number: "0053", Dir: "specs/0053-x", Depth: "Standard", Title: "T"}
	item := ItemStatus{
		Branch: "feature/0053-x", Phase: PhaseMerged,
		PR: &PR{URL: "u", State: "MERGED", MergedAt: time.Now().Format(time.RFC3339)},
	}
	card := WantedCard(item, spec, "", usage, "2026-12-27")
	if len(card.Fields) != 10 { // every field the sync writes
		t.Errorf("card writes %d fields: %v", len(card.Fields), card.Fields)
	}
	for name := range card.Fields {
		if _, ok := layoutField(name); !ok {
			t.Errorf("WantedCard writes %q, not in the layout", name)
		}
	}
}
