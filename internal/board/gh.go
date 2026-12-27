package board

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const callTimeout = 20 * time.Second

// GH is a Client that runs `gh api graphql` with the user's login.
// It reads the project, field and option IDs by name on first use
// and keeps them for the life of the value.
type GH struct {
	Owner  string
	Number int

	// Timeout bounds each gh call. Zero means 20 seconds.
	Timeout time.Duration

	meta *meta
}

type fieldMeta struct {
	ID      string
	Type    string // TEXT, NUMBER, DATE, SINGLE_SELECT, ...
	Options map[string]string
}

type meta struct {
	project string
	fields  map[string]fieldMeta
}

var _ Client = (*GH)(nil)

func (g *GH) gh(ctx context.Context, query string, vars ...string) ([]byte, error) {
	d := g.Timeout
	if d == 0 {
		d = callTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel()
	args := []string{"api", "graphql", "-f", "query=" + query}
	args = append(args, vars...)
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1")
	cmd.Stdin = nil
	cmd.WaitDelay = time.Second
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("gh api graphql: %w after %s", ctx.Err(), d)
		}
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = strings.TrimSpace(out.String())
		}
		return nil, fmt.Errorf("gh api graphql: %w: %s", err, msg)
	}
	var e struct {
		Errors []struct{ Message string }
	}
	if json.Unmarshal(out.Bytes(), &e) == nil && len(e.Errors) > 0 {
		return nil, fmt.Errorf("gh api graphql: %s", e.Errors[0].Message)
	}
	return out.Bytes(), nil
}

const metaQuery = `query($owner:String!,$number:Int!){
repositoryOwner(login:$owner){ ... on ProjectV2Owner { projectV2(number:$number){
id fields(first:50){ nodes{
... on ProjectV2Field{ id name dataType }
... on ProjectV2SingleSelectField{ id name dataType options{ id name } }
}}}}}}`

func (g *GH) load(ctx context.Context) (*meta, error) {
	if g.meta != nil {
		return g.meta, nil
	}
	out, err := g.gh(ctx, metaQuery, "-f", "owner="+g.Owner, "-F", "number="+strconv.Itoa(g.Number))
	if err != nil {
		return nil, err
	}
	var r struct {
		Data struct {
			RepositoryOwner struct {
				ProjectV2 *struct {
					ID     string
					Fields struct {
						Nodes []struct {
							ID       string
							Name     string
							DataType string
							Options  []struct{ ID, Name string }
						}
					}
				}
			}
		}
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return nil, fmt.Errorf("board: read project: %w", err)
	}
	p := r.Data.RepositoryOwner.ProjectV2
	if p == nil {
		return nil, fmt.Errorf("board: no project %d for %s", g.Number, g.Owner)
	}
	m := &meta{project: p.ID, fields: map[string]fieldMeta{}}
	for _, n := range p.Fields.Nodes {
		if n.Name == "" {
			continue
		}
		f := fieldMeta{ID: n.ID, Type: n.DataType, Options: map[string]string{}}
		for _, o := range n.Options {
			f.Options[o.Name] = o.ID
		}
		m.fields[n.Name] = f
	}
	g.meta = m
	return m, nil
}

func (m *meta) field(name string) (fieldMeta, error) {
	f, ok := m.fields[name]
	if !ok {
		return f, fmt.Errorf("board: no field %q: run `kobo board setup`", name)
	}
	return f, nil
}

const itemsQuery = `query($project:ID!,$after:String){ node(id:$project){ ... on ProjectV2 {
items(first:100, after:$after){ pageInfo{ hasNextPage endCursor } nodes{
id isArchived
content{ __typename
... on DraftIssue{ title body }
... on Issue{ title body }
... on PullRequest{ title body } }
fieldValues(first:30){ nodes{ __typename
... on ProjectV2ItemFieldTextValue{ text field{ ... on ProjectV2FieldCommon{ name } } }
... on ProjectV2ItemFieldNumberValue{ number field{ ... on ProjectV2FieldCommon{ name } } }
... on ProjectV2ItemFieldDateValue{ date field{ ... on ProjectV2FieldCommon{ name } } }
... on ProjectV2ItemFieldSingleSelectValue{ name field{ ... on ProjectV2FieldCommon{ name } } }
}}}}}}}`

// Items returns every item, 100 to a page.
func (g *GH) Items(ctx context.Context) ([]Item, error) {
	m, err := g.load(ctx)
	if err != nil {
		return nil, err
	}
	var items []Item
	after := ""
	for {
		vars := []string{"-f", "project=" + m.project}
		if after != "" {
			vars = append(vars, "-f", "after="+after)
		}
		out, err := g.gh(ctx, itemsQuery, vars...)
		if err != nil {
			return nil, err
		}
		var r struct {
			Data struct {
				Node struct {
					Items struct {
						PageInfo struct {
							HasNextPage bool
							EndCursor   string
						}
						Nodes []struct {
							ID         string
							IsArchived bool
							Content    struct {
								Typename string `json:"__typename"`
								Title    string
								Body     string
							}
							FieldValues struct {
								Nodes []struct {
									Text   *string
									Number *float64
									Date   *string
									Name   *string
									Field  struct{ Name string }
								}
							}
						}
					}
				}
			}
		}
		if err := json.Unmarshal(out, &r); err != nil {
			return nil, fmt.Errorf("board: read items: %w", err)
		}
		page := r.Data.Node.Items
		for _, n := range page.Nodes {
			body := n.Content.Body
			it := Item{ID: n.ID, Linked: n.Content.Typename == "Issue" || n.Content.Typename == "PullRequest", Card: Card{
				Title: n.Content.Title, Body: &body, Archived: n.IsArchived,
				Fields: map[string]Value{},
			}}
			for _, v := range n.FieldValues.Nodes {
				name := v.Field.Name
				switch {
				case name == "":
				case name == "Status":
					if v.Name != nil {
						it.Status = *v.Name
					}
				default:
					it.Fields[name] = Value{Text: v.Text, Number: v.Number, Date: v.Date, Option: v.Name}
				}
			}
			items = append(items, it)
		}
		if !page.PageInfo.HasNextPage {
			return items, nil
		}
		after = page.PageInfo.EndCursor
	}
}

// Create adds a draft card and returns its item ID.
func (g *GH) Create(ctx context.Context, title, body string) (string, error) {
	m, err := g.load(ctx)
	if err != nil {
		return "", err
	}
	out, err := g.gh(ctx, `mutation($project:ID!,$title:String!,$body:String!){
addProjectV2DraftIssue(input:{projectId:$project,title:$title,body:$body}){ projectItem{ id } }}`,
		"-f", "project="+m.project, "-f", "title="+title, "-f", "body="+body)
	if err != nil {
		return "", err
	}
	var r struct {
		Data struct {
			AddProjectV2DraftIssue struct{ ProjectItem struct{ ID string } }
		}
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return "", fmt.Errorf("board: read new card: %w", err)
	}
	id := r.Data.AddProjectV2DraftIssue.ProjectItem.ID
	if id == "" {
		return "", fmt.Errorf("board: no item ID in the answer")
	}
	return id, nil
}

// SetTitle sets the title and body of a draft card.
func (g *GH) SetTitle(ctx context.Context, id, title, body string) error {
	out, err := g.gh(ctx, `query($id:ID!){ node(id:$id){ ... on ProjectV2Item{ content{ ... on DraftIssue{ id } } } } }`,
		"-f", "id="+id)
	if err != nil {
		return err
	}
	var r struct {
		Data struct {
			Node struct{ Content struct{ ID string } }
		}
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return fmt.Errorf("board: read card: %w", err)
	}
	draft := r.Data.Node.Content.ID
	if draft == "" {
		return fmt.Errorf("board: item %s is not a draft card", id)
	}
	_, err = g.gh(ctx, `mutation($draft:ID!,$title:String!,$body:String!){
updateProjectV2DraftIssue(input:{draftIssueId:$draft,title:$title,body:$body}){ draftIssue{ id } }}`,
		"-f", "draft="+draft, "-f", "title="+title, "-f", "body="+body)
	return err
}

// SetField sets one field, by its name.
func (g *GH) SetField(ctx context.Context, id, field string, v Value) error {
	m, err := g.load(ctx)
	if err != nil {
		return err
	}
	f, err := m.field(field)
	if err != nil {
		return err
	}
	var key, gtype, val, literal string
	switch {
	case v.Text != nil && f.Type == "TEXT":
		key, gtype, val = "text", "String!", *v.Text
	case v.Number != nil && f.Type == "NUMBER":
		// gh -F sends only whole numbers as JSON numbers, so a
		// fraction would go as a string. A literal in the query is
		// always a number.
		if math.IsNaN(*v.Number) || math.IsInf(*v.Number, 0) {
			return fmt.Errorf("board: field %q cannot take %v", field, *v.Number)
		}
		key, literal = "number", strconv.FormatFloat(*v.Number, 'f', -1, 64)
	case v.Date != nil && f.Type == "DATE":
		key, gtype, val = "date", "Date!", *v.Date
	case v.Option != nil && f.Type == "SINGLE_SELECT":
		oid, ok := f.Options[*v.Option]
		if !ok {
			return fmt.Errorf("board: field %q has no option %q", field, *v.Option)
		}
		key, gtype, val = "singleSelectOptionId", "String!", oid
	default:
		return fmt.Errorf("board: field %q is %s and does not take that value", field, f.Type)
	}
	vars := []string{"-f", "project=" + m.project, "-f", "item=" + id, "-f", "field=" + f.ID}
	decl, value := "", "$v"
	if literal != "" {
		value = literal
	} else {
		decl = fmt.Sprintf(",$v:%s", gtype)
		vars = append(vars, "-f", "v="+val)
	}
	q := fmt.Sprintf(`mutation($project:ID!,$item:ID!,$field:ID!%s){
updateProjectV2ItemFieldValue(input:{projectId:$project,itemId:$item,fieldId:$field,value:{%s:%s}}){ projectV2Item{ id } }}`, decl, key, value)
	_, err = g.gh(ctx, q, vars...)
	return err
}

// ClearField removes the value of one field.
func (g *GH) ClearField(ctx context.Context, id, field string) error {
	m, err := g.load(ctx)
	if err != nil {
		return err
	}
	f, err := m.field(field)
	if err != nil {
		return err
	}
	_, err = g.gh(ctx, `mutation($project:ID!,$item:ID!,$field:ID!){
clearProjectV2ItemFieldValue(input:{projectId:$project,itemId:$item,fieldId:$field}){ projectV2Item{ id } }}`,
		"-f", "project="+m.project, "-f", "item="+id, "-f", "field="+f.ID)
	return err
}

// Archive archives or restores an item.
func (g *GH) Archive(ctx context.Context, id string, archived bool) error {
	m, err := g.load(ctx)
	if err != nil {
		return err
	}
	op := "unarchiveProjectV2Item"
	if archived {
		op = "archiveProjectV2Item"
	}
	_, err = g.gh(ctx, fmt.Sprintf(`mutation($project:ID!,$item:ID!){
%s(input:{projectId:$project,itemId:$item}){ item{ id } }}`, op),
		"-f", "project="+m.project, "-f", "item="+id)
	return err
}
