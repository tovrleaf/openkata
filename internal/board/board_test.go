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
