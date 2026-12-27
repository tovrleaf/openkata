package boardtest

import (
	"context"
	"fmt"

	"github.com/tovrleaf/openkata/internal/board"
)

// FakeSetup keeps a project in memory and counts the calls that write.
type FakeSetup struct {
	P board.Project
	// Writes counts the calls that write.
	Writes int
	// Err, when set, is returned by every call.
	Err error
	n   int
}

var _ board.Setup = (*FakeSetup)(nil)

func (f *FakeSetup) id(prefix string) string {
	f.n++
	return fmt.Sprintf("%s_%d", prefix, f.n)
}

func (f *FakeSetup) options(in []board.SelectOption) []board.SelectOption {
	out := make([]board.SelectOption, len(in))
	for i, o := range in {
		if o.ID == "" {
			o.ID = f.id("O")
		}
		out[i] = o
	}
	return out
}

func (f *FakeSetup) field(id string) (*board.Field, error) {
	for i := range f.P.Fields {
		if f.P.Fields[i].ID == id {
			return &f.P.Fields[i], nil
		}
	}
	return nil, fmt.Errorf("fake board: no field %s", id)
}

// Project returns a copy of the project.
func (f *FakeSetup) Project(context.Context) (board.Project, error) {
	if f.Err != nil {
		return board.Project{}, f.Err
	}
	p := f.P
	p.Repos = append([]string(nil), p.Repos...)
	p.Fields = nil
	for _, fl := range f.P.Fields {
		fl.Options = append([]board.SelectOption(nil), fl.Options...)
		p.Fields = append(p.Fields, fl)
	}
	p.Views = append([]board.View(nil), f.P.Views...)
	return p, nil
}

// CreateField adds a field, with an ID for each option.
func (f *FakeSetup) CreateField(_ context.Context, s board.FieldSpec) error {
	if f.Err != nil {
		return f.Err
	}
	f.Writes++
	f.P.Fields = append(f.P.Fields, board.Field{
		ID: f.id("F"), Name: s.Name, Type: s.Type, Options: f.options(s.Options),
	})
	return nil
}

// UpdateField renames a field and replaces its options. An option
// without an ID gets a new one.
func (f *FakeSetup) UpdateField(_ context.Context, id, name string, options []board.SelectOption) error {
	if f.Err != nil {
		return f.Err
	}
	fl, err := f.field(id)
	if err != nil {
		return err
	}
	f.Writes++
	if name != "" {
		fl.Name = name
	}
	if options != nil {
		fl.Options = f.options(options)
	}
	return nil
}

// DeleteField removes a field.
func (f *FakeSetup) DeleteField(_ context.Context, id string) error {
	if f.Err != nil {
		return f.Err
	}
	if _, err := f.field(id); err != nil {
		return err
	}
	f.Writes++
	for i := range f.P.Fields {
		if f.P.Fields[i].ID == id {
			f.P.Fields = append(f.P.Fields[:i], f.P.Fields[i+1:]...)
			break
		}
	}
	return nil
}

// DeleteOption removes an option of a field.
func (f *FakeSetup) DeleteOption(_ context.Context, fieldID, optionID string) error {
	if f.Err != nil {
		return f.Err
	}
	fl, err := f.field(fieldID)
	if err != nil {
		return err
	}
	f.Writes++
	var keep []board.SelectOption
	for _, o := range fl.Options {
		if o.ID != optionID {
			keep = append(keep, o)
		}
	}
	fl.Options = keep
	return nil
}

func viewOf(id string, v board.ViewSpec) board.View {
	out := board.View{ID: id, Name: v.Name, Layout: v.Layout}
	if v.Layout != board.LayoutRoadmap {
		out.Fields = append([]string(nil), v.Fields...)
	}
	return out
}

// CreateView adds a view. A roadmap gets no visible fields.
func (f *FakeSetup) CreateView(_ context.Context, v board.ViewSpec) error {
	if f.Err != nil {
		return f.Err
	}
	f.Writes++
	f.P.Views = append(f.P.Views, viewOf(f.id("V"), v))
	return nil
}

// UpdateView sets the name, layout and visible fields of a view. It
// keeps the sort, grouping and column field, as the API does.
func (f *FakeSetup) UpdateView(_ context.Context, id string, v board.ViewSpec) error {
	if f.Err != nil {
		return f.Err
	}
	for i := range f.P.Views {
		if f.P.Views[i].ID == id {
			f.Writes++
			n := viewOf(id, v)
			n.Sort, n.Group, n.Column = f.P.Views[i].Sort, f.P.Views[i].Group, f.P.Views[i].Column
			f.P.Views[i] = n
			return nil
		}
	}
	return fmt.Errorf("fake board: no view %s", id)
}

// DeleteView removes a view.
func (f *FakeSetup) DeleteView(_ context.Context, id string) error {
	if f.Err != nil {
		return f.Err
	}
	for i := range f.P.Views {
		if f.P.Views[i].ID == id {
			f.Writes++
			f.P.Views = append(f.P.Views[:i], f.P.Views[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("fake board: no view %s", id)
}
