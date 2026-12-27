package board_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tovrleaf/openkata/internal/board"
	"github.com/tovrleaf/openkata/internal/board/boardtest"
)

func ptr[T any](v T) *T { return &v }

func newFake() (*boardtest.Fake, string) {
	f := &boardtest.Fake{}
	id, _ := f.Create(context.Background(), "old", "user body")
	f.Writes = 0
	return f, id
}

func TestSync(t *testing.T) {
	ctx := context.Background()
	want := board.Card{
		Title:  "0047 · board",
		Status: "Planning",
		Fields: map[string]board.Value{
			"Spec":   board.Number(47),
			"Branch": board.Text("feature/0047-x"),
		},
	}
	t.Run("writes what differs and then nothing", func(t *testing.T) {
		f, id := newFake()
		n, err := board.Sync(ctx, f, id, want)
		if err != nil || n != 4 {
			t.Fatalf("Sync() = %d, %v, want 4 writes", n, err)
		}
		f.Writes = 0
		n, err = board.Sync(ctx, f, id, want)
		if err != nil || n != 0 || f.Writes != 0 {
			t.Errorf("second Sync() = %d, %v, writes %d, want none", n, err, f.Writes)
		}
	})
	t.Run("nil body leaves the body", func(t *testing.T) {
		f, id := newFake()
		if _, err := board.Sync(ctx, f, id, want); err != nil {
			t.Fatal(err)
		}
		if got := *f.Cards[0].Body; got != "user body" {
			t.Errorf("body = %q, want %q", got, "user body")
		}
	})
	t.Run("body set is written", func(t *testing.T) {
		f, id := newFake()
		c := want
		c.Body = ptr("reason")
		if _, err := board.Sync(ctx, f, id, c); err != nil {
			t.Fatal(err)
		}
		if got := *f.Cards[0].Body; got != "reason" {
			t.Errorf("body = %q, want reason", got)
		}
	})
	t.Run("never clears a field want leaves out", func(t *testing.T) {
		f, id := newFake()
		f.Cards[0].Fields["Models"] = board.Text("typed by hand")
		f.Cards[0].Status = "Building"
		if _, err := board.Sync(ctx, f, id, board.Card{Title: "old"}); err != nil {
			t.Fatal(err)
		}
		if f.Writes != 0 || f.Cards[0].Fields["Models"].Text == nil || f.Cards[0].Status != "Building" {
			t.Errorf("writes %d, card %+v, want nothing changed", f.Writes, f.Cards[0])
		}
	})
	t.Run("archives and restores", func(t *testing.T) {
		f, id := newFake()
		if _, err := board.Sync(ctx, f, id, board.Card{Title: "old", Archived: true}); err != nil {
			t.Fatal(err)
		}
		if !f.Cards[0].Archived {
			t.Error("card not archived")
		}
		if _, err := board.Sync(ctx, f, id, board.Card{Title: "old"}); err != nil {
			t.Fatal(err)
		}
		if f.Cards[0].Archived {
			t.Error("card still archived")
		}
	})
	t.Run("empty value clears", func(t *testing.T) {
		f, id := newFake()
		f.Cards[0].Fields["Merged"] = board.Date("2026-01-01")
		c := board.Card{Title: "old", Fields: map[string]board.Value{"Merged": {}}}
		if _, err := board.Sync(ctx, f, id, c); err != nil {
			t.Fatal(err)
		}
		if _, ok := f.Cards[0].Fields["Merged"]; ok {
			t.Error("Merged not cleared")
		}
	})
	t.Run("errors", func(t *testing.T) {
		f, _ := newFake()
		if _, err := board.Sync(ctx, f, "nope", want); err == nil {
			t.Error("Sync(unknown id) = nil, want error")
		}
		f.Err = errors.New("down")
		if _, err := board.Sync(ctx, f, "item1", want); err == nil {
			t.Error("Sync(down) = nil, want error")
		}
	})
}

func TestFind(t *testing.T) {
	items := []board.Item{
		{ID: "a", Card: board.Card{Fields: map[string]board.Value{"Spec": board.Number(46)}}},
		{ID: "b", Card: board.Card{Fields: map[string]board.Value{"Spec": board.Number(47)}}},
		{ID: "c"},
	}
	tests := []struct {
		spec int
		want string
	}{{47, "b"}, {46, "a"}, {1, ""}}
	for _, tt := range tests {
		got, ok := board.Find(items, tt.spec)
		if got.ID != tt.want || ok != (tt.want != "") {
			t.Errorf("Find(items, %d) = %q, %v, want %q", tt.spec, got.ID, ok, tt.want)
		}
	}
}

// order records the fields written, in order.
type order struct {
	*boardtest.Fake
	log []string
}

func (o *order) SetField(ctx context.Context, id, field string, v board.Value) error {
	o.log = append(o.log, field)
	return o.Fake.SetField(ctx, id, field, v)
}

func TestFill(t *testing.T) {
	ctx := context.Background()
	want := board.Card{
		Title:  "0047 · x",
		Body:   ptr("b"),
		Status: "Planning",
		Fields: map[string]board.Value{
			"Branch": board.Text("feature/x"),
			"Spec":   board.Number(47),
			"Tokens": board.Number(3),
		},
	}
	t.Run("writes every field without reading", func(t *testing.T) {
		o := &order{Fake: &boardtest.Fake{HideReads: 5}}
		id, _ := o.Create(ctx, want.Title, *want.Body)
		o.Writes = 0
		n, err := board.Fill(ctx, o, id, want)
		if err != nil {
			t.Fatalf("Fill() error = %v", err)
		}
		if n != 4 || o.Writes != 4 || o.Reads != 0 {
			t.Errorf("Fill() = %d writes, fake %d writes %d reads, want 4, 4, 0", n, o.Writes, o.Reads)
		}
		if o.log[0] != "Spec" || o.log[1] != "Status" {
			t.Errorf("order = %v, want Spec then Status first", o.log)
		}
		if got := o.Cards[0].Fields["Branch"]; got.Text == nil || *got.Text != "feature/x" {
			t.Errorf("Branch = %+v, want feature/x", got)
		}
	})
	t.Run("Sync writes Spec first", func(t *testing.T) {
		o := &order{Fake: &boardtest.Fake{}}
		id, _ := o.Create(ctx, "old", "b")
		if _, err := board.Sync(ctx, o, id, want); err != nil {
			t.Fatal(err)
		}
		if o.log[0] != "Spec" || o.log[1] != "Status" {
			t.Errorf("order = %v, want Spec then Status first", o.log)
		}
	})
	t.Run("hidden item", func(t *testing.T) {
		f := &boardtest.Fake{HideReads: 1}
		f.Create(ctx, "t", "b")
		if items, _ := f.Items(ctx); len(items) != 0 {
			t.Errorf("first read = %d items, want 0", len(items))
		}
		if items, _ := f.Items(ctx); len(items) != 1 {
			t.Errorf("second read = %d items, want 1", len(items))
		}
	})
}

func TestFindByTitle(t *testing.T) {
	spec := func(n float64) map[string]board.Value {
		return map[string]board.Value{"Spec": board.Number(n)}
	}
	items := []board.Item{
		{ID: "linked", Linked: true, Card: board.Card{Title: "0047 · a"}},
		{ID: "other", Card: board.Card{Title: "0047 · b", Fields: spec(9)}},
		{ID: "bare", Card: board.Card{Title: "0047 · c"}},
		{ID: "num", Card: board.Card{Title: "x", Fields: spec(47)}},
	}
	if got, _ := board.Find(items, 47); got.ID != "num" {
		t.Errorf("Find() = %q, want num (a Spec value wins)", got.ID)
	}
	if got, _ := board.Find(items[:3], 47); got.ID != "bare" {
		t.Errorf("Find() = %q, want bare", got.ID)
	}
	if got, ok := board.Find(items[:2], 47); ok {
		t.Errorf("Find() = %q, want no match for linked or valued cards", got.ID)
	}
	if _, ok := board.Find(items[2:3], 470); ok {
		t.Error("Find(470) matched 0047")
	}
}
