package board

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeSetupGH(t *testing.T) (log string) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "log")
	script := `#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$*" | tr '\n' ' ' >> "${FAKE_LOG}"
echo >> "${FAKE_LOG}"
q="$*"
case "${q}" in
  *projectV2\(number*)
    cat <<'JSON'
{"data":{"repositoryOwner":{"projectV2":{"id":"PVT_1","public":true,
"repositories":{"nodes":[{"nameWithOwner":"o/r"}]},
"fields":{"nodes":[
 {"id":"F_title","name":"Title","dataType":"TITLE"},
 {"id":"F_status","name":"Status","dataType":"SINGLE_SELECT","options":[
  {"id":"o1","name":"Todo","color":"GREEN","description":"d"}]},
 {"id":"F_spec","name":"Spec","dataType":"NUMBER"},
 {}]},
"views":{"nodes":[{"id":"V_1","name":"Board","layout":"BOARD_LAYOUT",
 "fields":{"nodes":[{"name":"Title"},{"name":"Status"},{}]},
 "sortByFields":{"nodes":[{"field":{"name":"Spec"}}]},
 "groupByFields":{"nodes":[{"name":"Status"}]},
 "verticalGroupByFields":{"nodes":[{"name":"Status"}]}}]}
}}}}
JSON
    ;;
  *) echo '{"data":{}}' ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_LOG", log)
	return log
}

func TestGHProject(t *testing.T) {
	fakeSetupGH(t)
	g := &GH{Owner: "tovrleaf", Number: 1}
	p, err := g.Project(context.Background())
	if err != nil {
		t.Fatalf("Project() error = %v", err)
	}
	if !p.Public || len(p.Repos) != 1 || p.Repos[0] != "o/r" {
		t.Errorf("Project() settings = %+v, want public and o/r", p)
	}
	if len(p.Fields) != 3 || p.Fields[1].Options[0].ID != "o1" || p.Fields[1].Options[0].Color != "GREEN" {
		t.Errorf("Project() fields = %+v, want 3 with option IDs", p.Fields)
	}
	v := p.Views[0]
	if len(v.Fields) != 2 || v.Sort[0] != "Spec" || v.Group[0] != "Status" || v.Column != "Status" {
		t.Errorf("Project() view = %+v, want fields, sort, group and column", v)
	}
}

func TestGHSetupWrites(t *testing.T) {
	log := fakeSetupGH(t)
	ctx := context.Background()
	g := &GH{Owner: "tovrleaf", Number: 1}
	opts := []SelectOption{{ID: "o1", Name: "Todo", Color: "GREEN", Description: `a "b"`}, {Name: "New", Color: "RED"}}
	steps := []struct {
		name string
		do   func() error
		want []string
	}{
		{"create", func() error {
			return g.CreateField(ctx, FieldSpec{Name: "Depth", Type: TypeSelect, Options: opts})
		}, []string{"createProjectV2Field", "dataType:SINGLE_SELECT", `id:"o1"`, `description:"a \"b\""`, "name:\"New\",color:RED"}},
		{"create number", func() error { return g.CreateField(ctx, FieldSpec{Name: "Spec", Type: TypeNumber}) },
			[]string{"dataType:NUMBER", "name=Spec"}},
		{"update", func() error { return g.UpdateField(ctx, "F_status", "", opts) },
			[]string{"updateProjectV2Field", "fieldId:$field", "singleSelectOptions:[{id:\"o1\""}},
		{"rename", func() error { return g.UpdateField(ctx, "F_status", "Depth", nil) },
			[]string{"name:$name", "name=Depth"}},
		{"delete field", func() error { return g.DeleteField(ctx, "F_spec") }, []string{"deleteProjectV2Field", "field=F_spec"}},
		{"delete option", func() error { return g.DeleteOption(ctx, "F_status", "o1") },
			[]string{"singleSelectOptions:[]"}},
		{"create view", func() error {
			return g.CreateView(ctx, ViewSpec{Name: "Specs", Layout: LayoutTable, Fields: []string{"Title", "Spec"}})
		}, []string{"createProjectV2View", "layout:TABLE_LAYOUT", `visibleFieldIds:["F_title","F_spec"]`}},
		{"create roadmap", func() error {
			return g.CreateView(ctx, ViewSpec{Name: "Roadmap", Layout: LayoutRoadmap, Fields: []string{"Title"}})
		}, []string{"layout:ROADMAP_LAYOUT"}},
		{"update view", func() error {
			return g.UpdateView(ctx, "V_1", ViewSpec{Name: "Board", Layout: LayoutBoard, Fields: []string{"Title"}})
		}, []string{"updateProjectV2View", "view=V_1", "layout:BOARD_LAYOUT"}},
		{"delete view", func() error { return g.DeleteView(ctx, "V_1") }, []string{"deleteProjectV2View", "view=V_1"}},
	}
	for _, s := range steps {
		before := len(readLog(t, log))
		if err := s.do(); err != nil {
			t.Fatalf("%s: error = %v", s.name, err)
		}
		added := readLog(t, log)[before:]
		for _, w := range s.want {
			if !strings.Contains(added, w) {
				t.Errorf("%s: call lacks %q:\n%s", s.name, w, added)
			}
		}
	}
}

func TestGHSetupRejects(t *testing.T) {
	fakeSetupGH(t)
	ctx := context.Background()
	g := &GH{Owner: "tovrleaf", Number: 1}
	if err := g.CreateView(ctx, ViewSpec{Name: "V", Layout: LayoutTable, Fields: []string{"Nope"}}); err == nil {
		t.Error("CreateView() with an unknown field: error = nil")
	}
	if err := g.CreateField(ctx, FieldSpec{Name: "x", Type: "TEXT) { evil"}); err == nil {
		t.Error("CreateField() with a bad type: error = nil")
	}
	if err := g.UpdateField(ctx, "F", "", []SelectOption{{Name: "a", Color: "RED}"}}); err == nil {
		t.Error("UpdateField() with a bad color: error = nil")
	}
}
