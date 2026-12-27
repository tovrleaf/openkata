package board

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeGH puts a gh script on PATH. The script fails unless it gets
// `api graphql`, GH_PROMPT_DISABLED=1 and an empty stdin. It logs each
// call to the returned file and answers by the query it gets.
func fakeGH(t *testing.T) (log string) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "log")
	script := `#!/usr/bin/env bash
set -euo pipefail
[[ "$1 $2" == "api graphql" ]] || { echo "bad args: $*" >&2; exit 2; }
[[ "${GH_PROMPT_DISABLED:-}" == 1 ]] || { echo "prompts enabled" >&2; exit 2; }
[[ -z "$(timeout 1 cat || true)" ]] || { echo "stdin not empty" >&2; exit 2; }
printf '%s\n' "$*" | tr '\n' ' ' >> "${FAKE_LOG}"
echo >> "${FAKE_LOG}"
q="$*"
case "${q}" in
  *"sleep-please"*) sleep 5 ;;
  *projectV2\(number*)
    [[ "${q}" == *"owner=tovrleaf"* && "${q}" == *"number=1"* ]] || exit 2
    cat <<'JSON'
{"data":{"repositoryOwner":{"projectV2":{"id":"PVT_1","fields":{"nodes":[
 {"id":"F_title","name":"Title","dataType":"TITLE"},
 {"id":"F_status","name":"Status","dataType":"SINGLE_SELECT","options":[{"id":"o1","name":"Planning"},{"id":"o2","name":"Done"}]},
 {"id":"F_spec","name":"Spec","dataType":"NUMBER"},
 {"id":"F_branch","name":"Branch","dataType":"TEXT"},
 {"id":"F_start","name":"Start date","dataType":"DATE"},
 {}
]}}}}}
JSON
    ;;
  *"items(first:100"*)
    if [[ "${q}" == *"after=CTRL"* || -n "${FAKE_CTRL:-}" ]]; then
      cat <<'JSON'
{"data":{"node":{"items":{"pageInfo":{"hasNextPage":false,"endCursor":""},"nodes":[
 {"id":"PVTI_c","isArchived":false,"content":{"__typename":"DraftIssue","title":"a\u0001b","body":"x\u001fy\nz"},"fieldValues":{"nodes":[]}}
]}}}}
JSON
    elif [[ "${q}" == *"after=CUR1"* ]]; then
      cat <<'JSON'
{"data":{"node":{"items":{"pageInfo":{"hasNextPage":false,"endCursor":"CUR2"},"nodes":[
 {"id":"PVTI_2","isArchived":true,"content":{"__typename":"DraftIssue","title":"second","body":""},"fieldValues":{"nodes":[]}}
]}}}}
JSON
    else
      cat <<'JSON'
{"data":{"node":{"items":{"pageInfo":{"hasNextPage":true,"endCursor":"CUR1"},"nodes":[
 {"id":"PVTI_1","isArchived":false,"content":{"__typename":"DraftIssue","title":"first","body":"b"},
  "fieldValues":{"nodes":[
   {"__typename":"ProjectV2ItemFieldSingleSelectValue","name":"Planning","field":{"name":"Status"}},
   {"__typename":"ProjectV2ItemFieldNumberValue","number":47,"field":{"name":"Spec"}},
   {"__typename":"ProjectV2ItemFieldTextValue","text":"feature/x","field":{"name":"Branch"}},
   {"__typename":"ProjectV2ItemFieldDateValue","date":"2026-12-23","field":{"name":"Start date"}},
   {}]}}
]}}}}
JSON
    fi
    ;;
  *addProjectV2DraftIssue*)
    [[ "${q}" == *"project=PVT_1"* ]] || exit 2
    echo '{"data":{"addProjectV2DraftIssue":{"projectItem":{"id":"PVTI_new"}}}}' ;;
  *"node(id:\$id)"*)
    echo '{"data":{"node":{"content":{"id":"DI_1"}}}}' ;;
  *updateProjectV2DraftIssue*)
    [[ "${q}" == *"draft=DI_1"* ]] || exit 2
    echo '{"data":{"updateProjectV2DraftIssue":{"draftIssue":{"id":"DI_1"}}}}' ;;
  *updateProjectV2ItemFieldValue*|*clearProjectV2ItemFieldValue*|*archiveProjectV2Item*)
    echo '{"data":{}}' ;;
  *) echo "unknown query: ${q}" >&2; exit 2 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_LOG", log)
	return log
}

func readLog(t *testing.T, log string) string {
	t.Helper()
	b, _ := os.ReadFile(log)
	return string(b)
}

func TestGHItems(t *testing.T) {
	log := fakeGH(t)
	g := &GH{Owner: "tovrleaf", Number: 1}
	items, err := g.Items(context.Background())
	if err != nil {
		t.Fatalf("Items() error = %v", err)
	}
	if len(items) != 2 || items[0].ID != "PVTI_1" || items[1].ID != "PVTI_2" {
		t.Fatalf("Items() = %+v, want PVTI_1 and PVTI_2", items)
	}
	a := items[0]
	if a.Title != "first" || a.Status != "Planning" || a.Archived ||
		*a.Fields["Spec"].Number != 47 || *a.Fields["Branch"].Text != "feature/x" ||
		*a.Fields["Start date"].Date != "2026-12-23" {
		t.Errorf("item 1 = %+v, want the canned values", a)
	}
	if !items[1].Archived {
		t.Error("item 2 not archived")
	}
	if _, err := g.Items(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(readLog(t, log), "projectV2(number"); n != 1 {
		t.Errorf("project read %d times, want once", n)
	}
}

func TestGHWrites(t *testing.T) {
	log := fakeGH(t)
	ctx := context.Background()
	g := &GH{Owner: "tovrleaf", Number: 1}
	if id, err := g.Create(ctx, "t", "b"); err != nil || id != "PVTI_new" {
		t.Fatalf("Create() = %q, %v, want PVTI_new", id, err)
	}
	steps := []struct {
		name string
		do   func() error
		want string
	}{
		{"title", func() error { return g.SetTitle(ctx, "PVTI_1", "t2", "b2") }, "updateProjectV2DraftIssue"},
		{"status", func() error { return g.SetField(ctx, "PVTI_1", "Status", Option("Done")) }, "singleSelectOptionId:$v"},
		{"number", func() error { return g.SetField(ctx, "PVTI_1", "Spec", Number(47)) }, "number:47"},
		{"fraction", func() error { return g.SetField(ctx, "PVTI_1", "Spec", Number(0.42)) }, "number:0.42"},
		{"text", func() error { return g.SetField(ctx, "PVTI_1", "Branch", Text("x")) }, "text:$v"},
		{"date", func() error { return g.SetField(ctx, "PVTI_1", "Start date", Date("2026-12-23")) }, "date:$v"},
		{"clear", func() error { return g.ClearField(ctx, "PVTI_1", "Branch") }, "clearProjectV2ItemFieldValue"},
		{"archive", func() error { return g.Archive(ctx, "PVTI_1", true) }, "archiveProjectV2Item("},
		{"unarchive", func() error { return g.Archive(ctx, "PVTI_1", false) }, "unarchiveProjectV2Item("},
	}
	for _, s := range steps {
		if err := s.do(); err != nil {
			t.Errorf("%s: error = %v", s.name, err)
			continue
		}
		if !strings.Contains(readLog(t, log), s.want) {
			t.Errorf("%s: log lacks %q", s.name, s.want)
		}
	}
	l := readLog(t, log)
	for _, want := range []string{"field=F_status", "v=o2", "field=F_spec", "field=F_start"} {
		if !strings.Contains(l, want) {
			t.Errorf("log lacks %q", want)
		}
	}
}

func TestGHMissing(t *testing.T) {
	fakeGH(t)
	ctx := context.Background()
	g := &GH{Owner: "tovrleaf", Number: 1}
	tests := []struct {
		name string
		do   func() error
		want string
	}{
		{"field", func() error { return g.SetField(ctx, "i", "Depth", Option("Deep")) }, `"Depth"`},
		{"option", func() error { return g.SetField(ctx, "i", "Status", Option("Nope")) }, `"Nope"`},
		{"wrong type", func() error { return g.SetField(ctx, "i", "Spec", Text("x")) }, `"Spec"`},
		{"clear field", func() error { return g.ClearField(ctx, "i", "Depth") }, `"Depth"`},
	}
	for _, tt := range tests {
		err := tt.do()
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error = %v, want one naming %s", tt.name, err, tt.want)
		}
	}
}

func TestGHTimeout(t *testing.T) {
	fakeGH(t)
	g := &GH{Owner: "tovrleaf", Number: 1, Timeout: 100 * time.Millisecond}
	start := time.Now()
	_, err := g.gh(context.Background(), "sleep-please")
	if err == nil || !strings.Contains(err.Error(), "deadline") {
		t.Errorf("gh(slow) error = %v, want a timeout", err)
	}
	if time.Since(start) > 3*time.Second {
		t.Errorf("gh(slow) took %s, want about 100ms", time.Since(start))
	}
}

func TestGHCommandFails(t *testing.T) {
	fakeGH(t)
	g := &GH{Owner: "tovrleaf", Number: 1}
	if _, err := g.gh(context.Background(), "nonsense"); err == nil ||
		!strings.Contains(err.Error(), "unknown query") {
		t.Errorf("gh(unknown) error = %v, want gh's message", err)
	}
}

func TestGHItemsControlChars(t *testing.T) {
	fakeGH(t)
	t.Setenv("FAKE_CTRL", "1")
	g := &GH{Owner: "tovrleaf", Number: 1}
	items, err := g.Items(context.Background())
	if err != nil {
		t.Fatalf("Items() error = %v", err)
	}
	if len(items) != 1 || items[0].Title != "a\x01b" || *items[0].Body != "x\x1fy\nz" {
		t.Errorf("Items() = %+v, want the control characters read", items)
	}
}

func TestGHMissingField(t *testing.T) {
	fakeGH(t)
	g := &GH{Owner: "tovrleaf", Number: 1}
	err := g.SetField(context.Background(), "PVTI_1", "Nope", Text("x"))
	if err == nil || !strings.Contains(err.Error(), "kobo board setup") {
		t.Errorf("SetField(Nope) error = %v, want one that names kobo board setup", err)
	}
}
