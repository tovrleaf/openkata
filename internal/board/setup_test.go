package board_test

import (
	"context"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/board"
	"github.com/tovrleaf/openkata/internal/board/boardtest"
)

func testLayout() board.Layout {
	return board.Layout{
		Repo: "o/r",
		Fields: []board.FieldSpec{
			{Name: "Status", Type: board.TypeSelect, Options: []board.SelectOption{
				{Name: "Backlog", Color: "GRAY", Description: "Not started"},
				{Name: "Todo", Color: "BLUE", Description: "Soon"},
				{Name: "Done", Color: "GREEN", Description: "Merged"},
			}},
			{Name: "Depth", Type: board.TypeSelect, OldName: "Size", Options: []board.SelectOption{
				{Name: "Quick", Color: "GREEN"}, {Name: "Deep", Color: "RED"},
			}},
			{Name: "Merged", Type: board.TypeDate, OldName: "Target date"},
			{Name: "Spec", Type: board.TypeNumber},
		},
		Views: []board.ViewSpec{
			{Name: "Board", Layout: board.LayoutBoard, Fields: []string{"Title", "Status", "Spec"}, Column: "Status"},
			{Name: "Specs", Layout: board.LayoutTable, Fields: []string{"Title", "Spec"}, Sort: "Spec", Group: "Status"},
			{Name: "Roadmap", Layout: board.LayoutRoadmap, Dates: []string{"Start date", "Merged"}},
		},
	}
}

func kanban() *boardtest.FakeSetup {
	return &boardtest.FakeSetup{P: board.Project{
		Public: true,
		Fields: []board.Field{
			{ID: "F_title", Name: "Title", Type: "TITLE"},
			{ID: "F_status", Name: "Status", Type: board.TypeSelect, Options: []board.SelectOption{
				{ID: "o_todo", Name: "Todo", Color: "GREEN", Description: "This is waiting"},
				{ID: "o_prog", Name: "In Progress", Color: "YELLOW"},
				{ID: "o_done", Name: "Done", Color: "PURPLE"},
			}},
			{ID: "F_size", Name: "Size", Type: board.TypeSelect, Options: []board.SelectOption{
				{ID: "o_s", Name: "XS", Color: "GRAY"},
			}},
			{ID: "F_target", Name: "Target date", Type: board.TypeDate},
			{ID: "F_prio", Name: "Priority", Type: board.TypeSelect},
			{ID: "F_est", Name: "Estimate", Type: board.TypeNumber},
		},
		Views: []board.View{
			{ID: "V_pb", Name: "Priority board", Layout: board.LayoutBoard},
			{ID: "V_my", Name: "My items", Layout: board.LayoutTable},
		},
	}}
}

func plan(t *testing.T, s *boardtest.FakeSetup, l board.Layout) board.Plan {
	t.Helper()
	p, err := s.Project(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	pl, err := board.PlanSetup(p, l)
	if err != nil {
		t.Fatalf("PlanSetup() error = %v", err)
	}
	return pl
}

func descs(cs []board.Change) string {
	var b []string
	for _, c := range cs {
		b = append(b, c.Desc)
	}
	return strings.Join(b, "\n")
}

func TestPlanEmptyProject(t *testing.T) {
	s := &boardtest.FakeSetup{}
	pl := plan(t, s, testLayout())
	if len(pl.Changes) != 7 || len(pl.Deletes) != 0 {
		t.Fatalf("plan has %d changes, %d deletes, want 7 and 0:\n%s", len(pl.Changes), len(pl.Deletes), descs(pl.Changes))
	}
	if err := pl.Apply(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	if !plan(t, s, testLayout()).Empty() {
		t.Error("second plan is not empty")
	}
}

func TestPlanKanbanTemplate(t *testing.T) {
	s := kanban()
	pl := plan(t, s, testLayout())
	ch := descs(pl.Changes)
	for _, want := range []string{
		`rename field "Size" to "Depth"`, `rename field "Target date" to "Merged"`,
		`create field "Spec"`, `set the options of field "Status"`, `set the options of field "Depth"`,
		`create view "Board"`, `create view "Specs"`, `create view "Roadmap"`,
	} {
		if !strings.Contains(ch, want) {
			t.Errorf("changes lack %q:\n%s", want, ch)
		}
	}
	dl := descs(pl.Deletes)
	for _, want := range []string{
		`delete field "Priority"`, `delete field "Estimate"`, `delete view "My items"`,
		`delete view "Priority board"`, `delete option "In Progress" of field "Status"`,
	} {
		if !strings.Contains(dl, want) {
			t.Errorf("deletes lack %q:\n%s", want, dl)
		}
	}
	if strings.Contains(dl, `"Title"`) {
		t.Errorf("deletes hold a built-in field:\n%s", dl)
	}
	ctx := context.Background()
	if err := pl.Apply(ctx, s); err != nil {
		t.Fatal(err)
	}
	if s.P.Fields[1].Options[1].ID != "o_todo" {
		t.Errorf("Todo ID = %q, want o_todo", s.P.Fields[1].Options[1].ID)
	}
	if len(s.P.Fields) != 7 {
		t.Errorf("fields = %d, want 7 before deletes", len(s.P.Fields))
	}
	for _, d := range pl.Deletes {
		if err := d.Do(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	if again := plan(t, s, testLayout()); !again.Empty() {
		t.Errorf("second plan has work:\n%s\n%s", descs(again.Changes), descs(again.Deletes))
	}
}

func TestPlanMatchingProjectWritesNothing(t *testing.T) {
	s := &boardtest.FakeSetup{}
	if err := plan(t, s, testLayout()).Apply(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	s.P.Repos = []string{"o/r"}
	s.P.Public = false
	// The API shows the visible fields in another order.
	s.P.Views[0].Fields = []string{"Spec", "Status", "Title"}
	s.P.Views[0].Column = "Status"
	s.P.Views[1].Sort, s.P.Views[1].Group = []string{"Spec"}, []string{"Status"}
	w := s.Writes
	pl := plan(t, s, testLayout())
	if !pl.Empty() {
		t.Fatalf("plan has work:\n%s", descs(pl.Changes))
	}
	if s.Writes != w {
		t.Errorf("writes = %d, want %d", s.Writes, w)
	}
	if got := strings.Join(pl.Web, "\n"); got !=
		"set the dates of Roadmap to Start date and Merged\nmake o/r the default repository" {
		t.Errorf("web steps = %q", got)
	}
}

func TestPlanWebSteps(t *testing.T) {
	pl := plan(t, kanban(), testLayout())
	got := strings.Join(pl.Web, "\n")
	for _, want := range []string{
		"sort Specs by Spec", "group Specs by Status", "set the column field of Board to Status",
		"set the dates of Roadmap", "make the project private", "link o/r to the project",
		"make o/r the default repository",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("web steps lack %q:\n%s", want, got)
		}
	}
}

func TestPlanWrongType(t *testing.T) {
	s := kanban()
	s.P.Fields = append(s.P.Fields, board.Field{ID: "F_spec", Name: "Spec", Type: board.TypeText})
	p, _ := s.Project(context.Background())
	_, err := board.PlanSetup(p, testLayout())
	if err == nil || !strings.Contains(err.Error(), `"Spec"`) ||
		!strings.Contains(err.Error(), "TEXT") || !strings.Contains(err.Error(), "NUMBER") {
		t.Errorf("PlanSetup() error = %v, want the field and both types", err)
	}
}

func TestPlanAddedOptionKeepsIDs(t *testing.T) {
	s := &boardtest.FakeSetup{}
	ctx := context.Background()
	if err := plan(t, s, testLayout()).Apply(ctx, s); err != nil {
		t.Fatal(err)
	}
	var before []board.SelectOption
	for _, f := range s.P.Fields {
		if f.Name == "Status" {
			before = f.Options
		}
	}
	l := testLayout()
	l.Fields[0].Options = []board.SelectOption{
		l.Fields[0].Options[0],
		{Name: "Planning", Color: "BLUE", Description: "New"},
		l.Fields[0].Options[1], l.Fields[0].Options[2],
	}
	pl := plan(t, s, l)
	if len(pl.Changes) != 1 || len(pl.Deletes) != 0 {
		t.Fatalf("plan = %s / %s, want one change", descs(pl.Changes), descs(pl.Deletes))
	}
	if err := pl.Apply(ctx, s); err != nil {
		t.Fatal(err)
	}
	var after []board.SelectOption
	for _, f := range s.P.Fields {
		if f.Name == "Status" {
			after = f.Options
		}
	}
	if len(after) != 4 || after[0].ID != before[0].ID || after[2].ID != before[1].ID ||
		after[3].ID != before[2].ID || after[1].ID == "" {
		t.Errorf("options before %+v, after %+v, want the old IDs kept", before, after)
	}
}

func TestPlanFixesViewAndOptionOrder(t *testing.T) {
	s := &boardtest.FakeSetup{}
	ctx := context.Background()
	if err := plan(t, s, testLayout()).Apply(ctx, s); err != nil {
		t.Fatal(err)
	}
	s.P.Views[0].Fields = []string{"Title"}
	s.P.Views[1].Layout = board.LayoutBoard
	opts := s.P.Fields[0].Options
	opts[0], opts[1] = opts[1], opts[0]
	pl := plan(t, s, testLayout())
	if len(pl.Changes) != 3 {
		t.Fatalf("changes = %s, want 3", descs(pl.Changes))
	}
	if err := pl.Apply(ctx, s); err != nil {
		t.Fatal(err)
	}
	if !plan(t, s, testLayout()).Empty() {
		t.Error("second plan is not empty")
	}
}
