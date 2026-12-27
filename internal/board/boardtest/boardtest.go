// Package boardtest has a fake board for other packages' tests.
package boardtest

import (
	"context"
	"fmt"
	"strconv"

	"github.com/tovrleaf/openkata/internal/board"
)

// Fake keeps items in memory and counts the calls that write.
type Fake struct {
	Cards []board.Item
	// Reads counts Items calls. Writes counts every other call.
	Reads, Writes int
	// Err, when set, is returned by every call.
	Err error
	// HideReads makes a new item missing from the next HideReads
	// Items calls, as GitHub does for 3 to 5 s. Zero shows it at once.
	HideReads int
	n         int
	hidden    map[string]int
}

var _ board.Client = (*Fake)(nil)

func (f *Fake) find(id string) (*board.Item, error) {
	for i := range f.Cards {
		if f.Cards[i].ID == id {
			return &f.Cards[i], nil
		}
	}
	return nil, fmt.Errorf("fake board: no item %s", id)
}

// Items returns a copy of the items.
func (f *Fake) Items(context.Context) ([]board.Item, error) {
	f.Reads++
	if f.Err != nil {
		return nil, f.Err
	}
	out := make([]board.Item, 0, len(f.Cards))
	for _, it := range f.Cards {
		if f.hidden[it.ID] > 0 {
			f.hidden[it.ID]--
			continue
		}
		it.Fields = copyFields(it.Fields)
		out = append(out, it)
	}
	return out, nil
}

func copyFields(m map[string]board.Value) map[string]board.Value {
	c := make(map[string]board.Value, len(m))
	for k, v := range m {
		c[k] = v
	}
	return c
}

// Create adds a card and returns its ID.
func (f *Fake) Create(_ context.Context, title, body string) (string, error) {
	f.Writes++
	if f.Err != nil {
		return "", f.Err
	}
	f.n++
	id := "item" + strconv.Itoa(f.n)
	f.Cards = append(f.Cards, board.Item{ID: id, Card: board.Card{
		Title: title, Body: &body, Fields: map[string]board.Value{},
	}})
	if f.HideReads > 0 {
		if f.hidden == nil {
			f.hidden = map[string]int{}
		}
		f.hidden[id] = f.HideReads
	}
	return id, nil
}

// SetTitle sets the title and the body.
func (f *Fake) SetTitle(_ context.Context, id, title, body string) error {
	f.Writes++
	if f.Err != nil {
		return f.Err
	}
	it, err := f.find(id)
	if err != nil {
		return err
	}
	it.Title, it.Body = title, &body
	return nil
}

// SetField sets a field. Status is kept in Card.Status.
func (f *Fake) SetField(_ context.Context, id, field string, v board.Value) error {
	f.Writes++
	if f.Err != nil {
		return f.Err
	}
	it, err := f.find(id)
	if err != nil {
		return err
	}
	if field == "Status" && v.Option != nil {
		it.Status = *v.Option
		return nil
	}
	if it.Fields == nil {
		it.Fields = map[string]board.Value{}
	}
	it.Fields[field] = v
	return nil
}

// ClearField removes a field's value.
func (f *Fake) ClearField(_ context.Context, id, field string) error {
	f.Writes++
	if f.Err != nil {
		return f.Err
	}
	it, err := f.find(id)
	if err != nil {
		return err
	}
	if field == "Status" {
		it.Status = ""
	}
	delete(it.Fields, field)
	return nil
}

// Archive sets the archived flag.
func (f *Fake) Archive(_ context.Context, id string, archived bool) error {
	f.Writes++
	if f.Err != nil {
		return f.Err
	}
	it, err := f.find(id)
	if err != nil {
		return err
	}
	it.Archived = archived
	return nil
}
