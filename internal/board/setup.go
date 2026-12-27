package board

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// Field types of a Layout, as the GitHub API names them.
const (
	TypeText   = "TEXT"
	TypeNumber = "NUMBER"
	TypeDate   = "DATE"
	TypeSelect = "SINGLE_SELECT"
)

// View layouts of a Layout, as the GitHub API names them.
const (
	LayoutTable   = "TABLE_LAYOUT"
	LayoutBoard   = "BOARD_LAYOUT"
	LayoutRoadmap = "ROADMAP_LAYOUT"
)

// Layout is the board a project should be: its fields, its views and
// the repository to link. It knows nothing of work items.
type Layout struct {
	// Repo is the repository to link, as owner/name. "" for none.
	Repo   string
	Fields []FieldSpec
	Views  []ViewSpec
}

// FieldSpec is a wanted field.
type FieldSpec struct {
	Name string
	Type string
	// Options are the wanted options of a single select, in order.
	Options []SelectOption
	// OldName is a name to rename the field from when Name is missing.
	OldName string
}

// ViewSpec is a wanted view.
type ViewSpec struct {
	Name   string
	Layout string
	// Fields are the visible fields, a set. A roadmap gets none.
	Fields []string
	// Sort, Group and Column name the field to check. The API reads
	// them but cannot set them, so a difference is a web step.
	Sort, Group, Column string
	// Dates are a roadmap's date fields. The API can neither read nor
	// set them, so they are always a web step.
	Dates []string
}

// SelectOption is an option of a single select field. ID is "" for an
// option that does not exist yet.
type SelectOption struct {
	ID, Name, Color, Description string
}

// Project is what the board reads of a project.
type Project struct {
	Public bool
	// Repos are the linked repositories, as owner/name.
	Repos  []string
	Fields []Field
	Views  []View
}

// Field is a field of a project.
type Field struct {
	ID, Name, Type string
	Options        []SelectOption
}

// View is a view of a project.
type View struct {
	ID, Name, Layout string
	// Fields are the visible fields.
	Fields []string
	// Sort and Group are the sort and grouping fields. Column is the
	// field of a board's columns.
	Sort, Group []string
	Column      string
}

// Setup reads a project and changes its fields and views. It never
// makes a project.
type Setup interface {
	Project(ctx context.Context) (Project, error)
	CreateField(ctx context.Context, f FieldSpec) error
	// UpdateField renames the field when name is not "" and sets the
	// options of a single select when options is not nil. An option
	// without an ID is new.
	UpdateField(ctx context.Context, id, name string, options []SelectOption) error
	DeleteField(ctx context.Context, id string) error
	DeleteOption(ctx context.Context, fieldID, optionID string) error
	// CreateView and UpdateView take the visible fields by name.
	CreateView(ctx context.Context, v ViewSpec) error
	UpdateView(ctx context.Context, id string, v ViewSpec) error
	DeleteView(ctx context.Context, id string) error
}

// Change is one step of a Plan.
type Change struct {
	Desc string
	run  func(ctx context.Context, s Setup) error
}

// Do makes the change.
func (c Change) Do(ctx context.Context, s Setup) error { return c.run(ctx, s) }

// Plan is what it takes to make a project match a Layout.
type Plan struct {
	// Changes create, rename and update. They run in order.
	Changes []Change
	// Deletes remove what the layout does not hold. The caller asks
	// about each one.
	Deletes []Change
	// Web are the steps that only the web page can do.
	Web []string
}

// Empty reports that the plan has nothing to change or delete. It
// ignores Web, which always holds steps the API cannot read.
func (p Plan) Empty() bool { return len(p.Changes) == 0 && len(p.Deletes) == 0 }

// Apply makes every change, in order, and stops at the first error.
func (p Plan) Apply(ctx context.Context, s Setup) error {
	for _, c := range p.Changes {
		if err := c.Do(ctx, s); err != nil {
			return fmt.Errorf("%s: %w", c.Desc, err)
		}
	}
	return nil
}

// PlanSetup compares a project with a layout. A field of the wrong
// type is an error.
func PlanSetup(p Project, l Layout) (Plan, error) {
	var plan Plan
	byName := map[string]Field{}
	for _, f := range p.Fields {
		byName[f.Name] = f
	}
	kept := map[string]bool{} // names of fields the layout holds
	for _, w := range l.Fields {
		kept[w.Name] = true
		cur, ok := byName[w.Name]
		renamed := false
		if !ok && w.OldName != "" {
			if old, found := byName[w.OldName]; found {
				cur, ok, renamed = old, true, true
				kept[w.OldName] = true
			}
		}
		if !ok {
			w := w
			plan.Changes = append(plan.Changes, Change{
				Desc: fmt.Sprintf("create field %q", w.Name),
				run:  func(ctx context.Context, s Setup) error { return s.CreateField(ctx, w) },
			})
			continue
		}
		if cur.Type != w.Type {
			return Plan{}, fmt.Errorf("board: field %q is %s, the layout wants %s",
				cur.Name, cur.Type, w.Type)
		}
		id := cur.ID
		if renamed {
			name := w.Name
			plan.Changes = append(plan.Changes, Change{
				Desc: fmt.Sprintf("rename field %q to %q", cur.Name, name),
				run:  func(ctx context.Context, s Setup) error { return s.UpdateField(ctx, id, name, nil) },
			})
		}
		if w.Type != TypeSelect {
			continue
		}
		opts, extra, differs := planOptions(cur.Options, w.Options)
		if differs {
			all := append(opts, extra...)
			plan.Changes = append(plan.Changes, Change{
				Desc: fmt.Sprintf("set the options of field %q", w.Name),
				run:  func(ctx context.Context, s Setup) error { return s.UpdateField(ctx, id, "", all) },
			})
		}
		for _, o := range extra {
			o := o
			plan.Deletes = append(plan.Deletes, Change{
				Desc: fmt.Sprintf("delete option %q of field %q", o.Name, w.Name),
				run:  func(ctx context.Context, s Setup) error { return s.DeleteOption(ctx, id, o.ID) },
			})
		}
	}
	for _, f := range p.Fields {
		if kept[f.Name] || !deletable(f.Type) {
			continue
		}
		id := f.ID
		plan.Deletes = append(plan.Deletes, Change{
			Desc: fmt.Sprintf("delete field %q", f.Name),
			run:  func(ctx context.Context, s Setup) error { return s.DeleteField(ctx, id) },
		})
	}
	planViews(&plan, p, l)
	planWeb(&plan, p, l)
	return plan, nil
}

// deletable is true for the types of fields a user makes. The others
// are GitHub's own, such as Title and Assignees.
func deletable(t string) bool {
	switch t {
	case TypeText, TypeNumber, TypeDate, TypeSelect, "ITERATION":
		return true
	}
	return false
}

// planOptions returns the options to write, each with the ID of the
// option that exists, and the existing options the layout does not
// hold. differs is true when a write is needed.
func planOptions(have, want []SelectOption) (opts, extra []SelectOption, differs bool) {
	ids := map[string]SelectOption{}
	for _, o := range have {
		ids[o.Name] = o
	}
	wanted := map[string]bool{}
	for _, o := range want {
		wanted[o.Name] = true
		if h, ok := ids[o.Name]; ok {
			o.ID = h.ID
		}
		opts = append(opts, o)
	}
	// present are the existing options the layout holds, in the order
	// they have now.
	var present []SelectOption
	for _, h := range have {
		if wanted[h.Name] {
			present = append(present, h)
		} else {
			extra = append(extra, h)
		}
	}
	if len(present) != len(want) {
		return opts, extra, true
	}
	for i, h := range present {
		w := want[i]
		if h.Name != w.Name || h.Color != w.Color || h.Description != w.Description {
			return opts, extra, true
		}
	}
	return opts, extra, false
}

func planViews(plan *Plan, p Project, l Layout) {
	byName := map[string]View{}
	for _, v := range p.Views {
		byName[v.Name] = v
	}
	kept := map[string]bool{}
	for _, w := range l.Views {
		w := w
		kept[w.Name] = true
		cur, ok := byName[w.Name]
		if !ok {
			plan.Changes = append(plan.Changes, Change{
				Desc: fmt.Sprintf("create view %q", w.Name),
				run:  func(ctx context.Context, s Setup) error { return s.CreateView(ctx, w) },
			})
			continue
		}
		id := cur.ID
		if cur.Layout != w.Layout || (w.Layout != LayoutRoadmap && !sameSet(cur.Fields, w.Fields)) {
			plan.Changes = append(plan.Changes, Change{
				Desc: fmt.Sprintf("update view %q", w.Name),
				run:  func(ctx context.Context, s Setup) error { return s.UpdateView(ctx, id, w) },
			})
		}
	}
	for _, v := range p.Views {
		if kept[v.Name] {
			continue
		}
		id := v.ID
		plan.Deletes = append(plan.Deletes, Change{
			Desc: fmt.Sprintf("delete view %q", v.Name),
			run:  func(ctx context.Context, s Setup) error { return s.DeleteView(ctx, id) },
		})
	}
}

func sameSet(a, b []string) bool {
	x, y := append([]string(nil), a...), append([]string(nil), b...)
	sort.Strings(x)
	sort.Strings(y)
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

func planWeb(plan *Plan, p Project, l Layout) {
	byName := map[string]View{}
	for _, v := range p.Views {
		byName[v.Name] = v
	}
	for _, w := range l.Views {
		cur := byName[w.Name] // zero when the view is new
		if w.Sort != "" && (len(cur.Sort) == 0 || cur.Sort[0] != w.Sort) {
			plan.Web = append(plan.Web, fmt.Sprintf("sort %s by %s", w.Name, w.Sort))
		}
		if w.Group != "" && (len(cur.Group) == 0 || cur.Group[0] != w.Group) {
			plan.Web = append(plan.Web, fmt.Sprintf("group %s by %s", w.Name, w.Group))
		}
		if w.Column != "" && cur.Column != w.Column {
			plan.Web = append(plan.Web, fmt.Sprintf("set the column field of %s to %s", w.Name, w.Column))
		}
		if len(w.Dates) > 0 {
			plan.Web = append(plan.Web, fmt.Sprintf("set the dates of %s to %s", w.Name, strings.Join(w.Dates, " and ")))
		}
	}
	if p.Public {
		plan.Web = append(plan.Web, "make the project private")
	}
	if l.Repo != "" {
		linked := false
		for _, r := range p.Repos {
			if strings.EqualFold(r, l.Repo) {
				linked = true
			}
		}
		if !linked {
			plan.Web = append(plan.Web, fmt.Sprintf("link %s to the project", l.Repo))
		}
		plan.Web = append(plan.Web, fmt.Sprintf("make %s the default repository", l.Repo))
	}
}
