package board

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var _ Setup = (*GH)(nil)

var enumRE = regexp.MustCompile(`^[A-Z_]+$`)

const projectQuery = `query($owner:String!,$number:Int!){
repositoryOwner(login:$owner){ ... on ProjectV2Owner { projectV2(number:$number){
id public
repositories(first:50){ nodes{ nameWithOwner } }
fields(first:50){ nodes{
... on ProjectV2Field{ id name dataType }
... on ProjectV2IterationField{ id name dataType }
... on ProjectV2SingleSelectField{ id name dataType options{ id name color description } }
}}
views(first:30){ nodes{ id name layout
fields(first:50){ nodes{ ... on ProjectV2FieldCommon{ name } } }
sortByFields(first:5){ nodes{ field{ ... on ProjectV2FieldCommon{ name } } } }
groupByFields(first:5){ nodes{ ... on ProjectV2FieldCommon{ name } } }
verticalGroupByFields(first:5){ nodes{ ... on ProjectV2FieldCommon{ name } } }
}}
}}}}`

type projectRaw struct {
	ID           string
	Public       bool
	Repositories struct {
		Nodes []struct{ NameWithOwner string }
	}
	Fields struct {
		Nodes []struct {
			ID, Name, DataType string
			Options            []SelectOption
		}
	}
	Views struct {
		Nodes []struct {
			ID, Name, Layout string
			Fields           struct{ Nodes []struct{ Name string } }
			SortByFields     struct {
				Nodes []struct{ Field struct{ Name string } }
			}
			GroupByFields struct{ Nodes []struct{ Name string } }
			VerticalGroup struct{ Nodes []struct{ Name string } } `json:"verticalGroupByFields"`
		}
	}
}

func (g *GH) readProject(ctx context.Context) (*projectRaw, error) {
	out, err := g.gh(ctx, projectQuery, "-f", "owner="+g.Owner, "-F", "number="+strconv.Itoa(g.Number))
	if err != nil {
		return nil, err
	}
	var r struct {
		Data struct {
			RepositoryOwner struct{ ProjectV2 *projectRaw }
		}
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return nil, fmt.Errorf("board: read project: %w", err)
	}
	p := r.Data.RepositoryOwner.ProjectV2
	if p == nil {
		return nil, fmt.Errorf("board: no project %d for %s", g.Number, g.Owner)
	}
	return p, nil
}

// Project reads the fields, views and settings of the project. It
// reads again on every call, as setup changes them.
func (g *GH) Project(ctx context.Context) (Project, error) {
	raw, err := g.readProject(ctx)
	if err != nil {
		return Project{}, err
	}
	p := Project{Public: raw.Public}
	for _, r := range raw.Repositories.Nodes {
		p.Repos = append(p.Repos, r.NameWithOwner)
	}
	for _, n := range raw.Fields.Nodes {
		if n.Name == "" {
			continue
		}
		p.Fields = append(p.Fields, Field{ID: n.ID, Name: n.Name, Type: n.DataType, Options: n.Options})
	}
	for _, n := range raw.Views.Nodes {
		v := View{ID: n.ID, Name: n.Name, Layout: n.Layout}
		for _, f := range n.Fields.Nodes {
			if f.Name != "" {
				v.Fields = append(v.Fields, f.Name)
			}
		}
		for _, f := range n.SortByFields.Nodes {
			if f.Field.Name != "" {
				v.Sort = append(v.Sort, f.Field.Name)
			}
		}
		for _, f := range n.GroupByFields.Nodes {
			if f.Name != "" {
				v.Group = append(v.Group, f.Name)
			}
		}
		if len(n.VerticalGroup.Nodes) > 0 {
			v.Column = n.VerticalGroup.Nodes[0].Name
		}
		p.Views = append(p.Views, v)
	}
	return p, nil
}

func optionsInput(opts []SelectOption) (string, error) {
	parts := make([]string, 0, len(opts))
	for _, o := range opts {
		if !enumRE.MatchString(o.Color) {
			return "", fmt.Errorf("board: option %q has color %q", o.Name, o.Color)
		}
		name, _ := json.Marshal(o.Name)
		desc, _ := json.Marshal(o.Description)
		id := ""
		if o.ID != "" {
			b, _ := json.Marshal(o.ID)
			id = "id:" + string(b) + ","
		}
		parts = append(parts, fmt.Sprintf("{%sname:%s,color:%s,description:%s}", id, name, o.Color, desc))
	}
	return "[" + strings.Join(parts, ",") + "]", nil
}

// CreateField makes a field. A single select gets its options.
func (g *GH) CreateField(ctx context.Context, f FieldSpec) error {
	defer func() { g.meta = nil }()
	if !enumRE.MatchString(f.Type) {
		return fmt.Errorf("board: field %q has type %q", f.Name, f.Type)
	}
	raw, err := g.readProject(ctx)
	if err != nil {
		return err
	}
	extra := ""
	if f.Type == TypeSelect {
		in, err := optionsInput(f.Options)
		if err != nil {
			return err
		}
		extra = ",singleSelectOptions:" + in
	}
	_, err = g.gh(ctx, fmt.Sprintf(`mutation($project:ID!,$name:String!){
createProjectV2Field(input:{projectId:$project,dataType:%s,name:$name%s}){ projectV2Field{ ... on ProjectV2Field{ id } ... on ProjectV2SingleSelectField{ id } } }}`, f.Type, extra),
		"-f", "project="+raw.ID, "-f", "name="+f.Name)
	return err
}

// UpdateField renames a field and sets a single select's options.
func (g *GH) UpdateField(ctx context.Context, id, name string, options []SelectOption) error {
	defer func() { g.meta = nil }()
	input := "fieldId:$field"
	vars := []string{"-f", "field=" + id}
	decl := ""
	if name != "" {
		input += ",name:$name"
		decl = ",$name:String!"
		vars = append(vars, "-f", "name="+name)
	}
	if options != nil {
		in, err := optionsInput(options)
		if err != nil {
			return err
		}
		input += ",singleSelectOptions:" + in
	}
	_, err := g.gh(ctx, fmt.Sprintf(`mutation($field:ID!%s){
updateProjectV2Field(input:{%s}){ projectV2Field{ ... on ProjectV2Field{ id } ... on ProjectV2SingleSelectField{ id } } }}`, decl, input), vars...)
	return err
}

// DeleteField deletes a field.
func (g *GH) DeleteField(ctx context.Context, id string) error {
	defer func() { g.meta = nil }()
	_, err := g.gh(ctx, `mutation($field:ID!){
deleteProjectV2Field(input:{fieldId:$field}){ projectV2Field{ ... on ProjectV2Field{ id } ... on ProjectV2SingleSelectField{ id } } }}`,
		"-f", "field="+id)
	return err
}

// DeleteOption deletes one option by writing the others back with
// their IDs.
func (g *GH) DeleteOption(ctx context.Context, fieldID, optionID string) error {
	p, err := g.Project(ctx)
	if err != nil {
		return err
	}
	for _, f := range p.Fields {
		if f.ID != fieldID {
			continue
		}
		keep := []SelectOption{}
		for _, o := range f.Options {
			if o.ID != optionID {
				keep = append(keep, o)
			}
		}
		return g.UpdateField(ctx, fieldID, "", keep)
	}
	return fmt.Errorf("board: no field %s", fieldID)
}

// viewInput returns the visible field IDs of a view as a GraphQL
// configuration. It is "" for a roadmap, which takes none.
func (g *GH) viewInput(ctx context.Context, v ViewSpec) (string, error) {
	if v.Layout == LayoutRoadmap || len(v.Fields) == 0 {
		return "", nil
	}
	p, err := g.Project(ctx)
	if err != nil {
		return "", err
	}
	ids := map[string]string{}
	for _, f := range p.Fields {
		ids[f.Name] = f.ID
	}
	var list []string
	for _, name := range v.Fields {
		id, ok := ids[name]
		if !ok {
			return "", fmt.Errorf("board: view %q shows field %q, which the project does not have", v.Name, name)
		}
		b, _ := json.Marshal(id)
		list = append(list, string(b))
	}
	return ",configuration:{visibleFieldIds:[" + strings.Join(list, ",") + "]}", nil
}

// CreateView makes a view with its layout and visible fields.
func (g *GH) CreateView(ctx context.Context, v ViewSpec) error {
	if !enumRE.MatchString(v.Layout) {
		return fmt.Errorf("board: view %q has layout %q", v.Name, v.Layout)
	}
	conf, err := g.viewInput(ctx, v)
	if err != nil {
		return err
	}
	raw, err := g.readProject(ctx)
	if err != nil {
		return err
	}
	_, err = g.gh(ctx, fmt.Sprintf(`mutation($project:ID!,$name:String!){
createProjectV2View(input:{projectId:$project,name:$name,layout:%s%s}){ projectV2View{ id } }}`, v.Layout, conf),
		"-f", "project="+raw.ID, "-f", "name="+v.Name)
	return err
}

// UpdateView sets the name, layout and visible fields of a view.
func (g *GH) UpdateView(ctx context.Context, id string, v ViewSpec) error {
	if !enumRE.MatchString(v.Layout) {
		return fmt.Errorf("board: view %q has layout %q", v.Name, v.Layout)
	}
	conf, err := g.viewInput(ctx, v)
	if err != nil {
		return err
	}
	_, err = g.gh(ctx, fmt.Sprintf(`mutation($view:ID!,$name:String!){
updateProjectV2View(input:{viewId:$view,name:$name,layout:%s%s}){ projectV2View{ id } }}`, v.Layout, conf),
		"-f", "view="+id, "-f", "name="+v.Name)
	return err
}

// DeleteView deletes a view.
func (g *GH) DeleteView(ctx context.Context, id string) error {
	_, err := g.gh(ctx, `mutation($view:ID!){
deleteProjectV2View(input:{viewId:$view}){ projectV2View{ id } }}`, "-f", "view="+id)
	return err
}
