// Package board reads a GitHub Projects board and makes one card
// match what it should hold. It knows GitHub Projects and nothing of
// work items.
package board

import (
	"context"
	"errors"
	"fmt"
	"sort"
)

// Card is what a card on the board holds.
type Card struct {
	Title string
	// Body is nil to leave the body alone.
	Body *string
	// Status is the name of a Status option, "" for none.
	Status   string
	Archived bool
	// Fields holds the other fields by name.
	Fields map[string]Value
}

// Value is the value of one field. Exactly one member is set.
type Value struct {
	Text   *string
	Number *float64
	Date   *string // YYYY-MM-DD
	Option *string // a single select option's name
}

// Item is a card with its ID on the board.
type Item struct {
	ID string
	// Linked is true for a card of an issue or a pull request, whose
	// title cannot be changed from the board.
	Linked bool
	Card
}

// Client is a board.
type Client interface {
	Items(ctx context.Context) ([]Item, error)
	Create(ctx context.Context, title, body string) (string, error)
	SetTitle(ctx context.Context, id, title, body string) error
	SetField(ctx context.Context, id, field string, v Value) error
	ClearField(ctx context.Context, id, field string) error
	Archive(ctx context.Context, id string, archived bool) error
}

// Text returns a text Value.
func Text(s string) Value { return Value{Text: &s} }

// Number returns a number Value.
func Number(n float64) Value { return Value{Number: &n} }

// Date returns a date Value.
func Date(s string) Value { return Value{Date: &s} }

// Option returns a single select Value.
func Option(s string) Value { return Value{Option: &s} }

func (v Value) empty() bool {
	return v.Text == nil && v.Number == nil && v.Date == nil && v.Option == nil
}

func (v Value) equal(o Value) bool {
	return eqPtr(v.Text, o.Text) && eqPtr(v.Number, o.Number) &&
		eqPtr(v.Date, o.Date) && eqPtr(v.Option, o.Option)
}

func eqPtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// ErrNoItem says that the board has no item with the ID.
var ErrNoItem = errors.New("board: no item")

// Sync makes the item with the given ID match want and returns the
// number of writes. It writes only what differs. A field that want
// leaves out stays as it is, and so does the body when want.Body is
// nil.
func Sync(ctx context.Context, c Client, id string, want Card) (int, error) {
	items, err := c.Items(ctx)
	if err != nil {
		return 0, err
	}
	var cur *Item
	for i := range items {
		if items[i].ID == id {
			cur = &items[i]
			break
		}
	}
	if cur == nil {
		return 0, fmt.Errorf("%w: %s", ErrNoItem, id)
	}
	wrote := 0
	if want.Title != cur.Title || (want.Body != nil && !eqPtr(want.Body, cur.Body)) {
		body := ""
		if want.Body != nil {
			body = *want.Body
		} else if cur.Body != nil {
			body = *cur.Body
		}
		if err := c.SetTitle(ctx, id, want.Title, body); err != nil {
			return wrote, err
		}
		wrote++
	}
	if want.Status != "" {
		if cur.Status != want.Status {
			if err := c.SetField(ctx, id, "Status", Option(want.Status)); err != nil {
				return wrote, err
			}
			wrote++
		}
	}
	names := make([]string, 0, len(want.Fields))
	for name := range want.Fields {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		v := want.Fields[name]
		have, ok := cur.Fields[name]
		if v.empty() {
			if ok && !have.empty() {
				if err := c.ClearField(ctx, id, name); err != nil {
					return wrote, err
				}
				wrote++
			}
			continue
		}
		if ok && have.equal(v) {
			continue
		}
		if err := c.SetField(ctx, id, name, v); err != nil {
			return wrote, err
		}
		wrote++
	}
	if want.Archived != cur.Archived {
		if err := c.Archive(ctx, id, want.Archived); err != nil {
			return wrote, err
		}
		wrote++
	}
	return wrote, nil
}

// Find returns the item whose Spec field is spec.
func Find(items []Item, spec int) (Item, bool) {
	for _, it := range items {
		if v, ok := it.Fields["Spec"]; ok && v.Number != nil && *v.Number == float64(spec) {
			return it, true
		}
	}
	return Item{}, false
}
