package main

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/mark3labs/mcp-go/mcp"

	"github.com/tovrleaf/openkata/internal/versionindex"
)

// fakeAWS serves the S3 and DynamoDB calls the handlers make: a bucket of
// objects and a download count table.
type fakeAWS struct {
	objects  map[string]string
	counts   map[string]int
	denied   map[string]bool // keys whose reads are refused
	pageSize int             // keys per listing page, 0 for one page
}

func (f *fakeAWS) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if target := r.Header.Get("X-Amz-Target"); target != "" {
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		if !strings.HasSuffix(target, ".Scan") {
			io.WriteString(w, "{}")
			return
		}
		var items []map[string]any
		for name, n := range f.counts {
			items = append(items, map[string]any{
				"artifact":  map[string]string{"S": name},
				"downloads": map[string]string{"N": itoa(n)},
			})
		}
		json.NewEncoder(w).Encode(map[string]any{"Items": items, "Count": len(items)})
		return
	}

	// S3, path style: /<bucket>/<key>
	key := strings.TrimPrefix(r.URL.Path, "/test-bucket")
	key = strings.TrimPrefix(key, "/")
	if r.URL.Query().Get("list-type") == "2" {
		f.list(w, r.URL.Query().Get("prefix"), r.URL.Query().Get("delimiter"), r.URL.Query().Get("continuation-token"))
		return
	}
	if f.denied[key] {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `<Error><Code>AccessDenied</Code></Error>`)
		return
	}
	body, ok := f.objects[key]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `<Error><Code>NoSuchKey</Code></Error>`)
		return
	}
	io.WriteString(w, body)
}

func (f *fakeAWS) list(w http.ResponseWriter, prefix, delim, token string) {
	type obj struct {
		Key string `xml:"Key"`
	}
	type cp struct {
		Prefix string `xml:"Prefix"`
	}
	out := struct {
		XMLName        xml.Name `xml:"ListBucketResult"`
		Name           string   `xml:"Name"`
		Prefix         string   `xml:"Prefix"`
		IsTruncated    bool     `xml:"IsTruncated"`
		NextToken      string   `xml:"NextContinuationToken,omitempty"`
		Contents       []obj    `xml:"Contents"`
		CommonPrefixes []cp     `xml:"CommonPrefixes"`
	}{Name: "test-bucket", Prefix: prefix}
	var keys []string
	for k := range f.objects {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	seen := map[string]bool{}
	for _, k := range keys {
		rest := strings.TrimPrefix(k, prefix)
		if i := strings.Index(rest, delim); delim != "" && i >= 0 {
			p := prefix + rest[:i+1]
			if !seen[p] {
				seen[p] = true
				out.CommonPrefixes = append(out.CommonPrefixes, cp{p})
			}
			continue
		}
		if k <= token {
			continue
		}
		if f.pageSize > 0 && len(out.Contents) == f.pageSize {
			out.IsTruncated, out.NextToken = true, out.Contents[len(out.Contents)-1].Key
			break
		}
		out.Contents = append(out.Contents, obj{k})
	}
	w.Header().Set("Content-Type", "application/xml")
	xml.NewEncoder(w).Encode(out)
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// useFakeAWS points the package clients and the index at a fake.
func useFakeAWS(t *testing.T, f *fakeAWS, idx *versionindex.Index) {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	creds := credentials.NewStaticCredentialsProvider("k", "s", "")
	oldS3, oldDB, oldBucket, oldTable, oldVersions := s3Client, dbClient, bucket, table, versions
	s3Client = s3.New(s3.Options{
		Region: "us-east-1", Credentials: creds,
		BaseEndpoint: aws.String(srv.URL), UsePathStyle: true,
	})
	dbClient = dynamodb.New(dynamodb.Options{
		Region: "us-east-1", Credentials: creds,
		BaseEndpoint: aws.String(srv.URL),
	})
	bucket, table, versions = "test-bucket", "test-table", idx
	t.Cleanup(func() {
		s3Client, dbClient, bucket, table, versions = oldS3, oldDB, oldBucket, oldTable, oldVersions
	})
}

func testIndex() *versionindex.Index {
	idx := versionindex.New()
	idx.Skills["beta"] = versionindex.Artifact{Version: "1.10.0", Description: "Beta.", Tags: "category:review, tool:git"}
	idx.Skills["alpha"] = versionindex.Artifact{Version: "1.0.0", Description: "Alpha."}
	idx.Rules["style"] = versionindex.Artifact{Version: "2.0.0", Description: "Style.", Tags: "category:conventions"}
	idx.Profiles["validator"] = versionindex.Artifact{Version: "0.1.0", Description: "Validator."}
	return idx
}

func call(t *testing.T, h func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error), args map[string]any) (string, bool) {
	t.Helper()
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	res, err := h(context.Background(), req)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	return res.Content[0].(mcp.TextContent).Text, res.IsError
}

type listEntry struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Tags        string `json:"tags"`
	Downloads   int    `json:"downloads"`
}

func TestListHandlers(t *testing.T) {
	useFakeAWS(t, &fakeAWS{counts: map[string]int{
		"skills/beta": 7, "rules/style": 3, "profiles/validator": 1,
	}}, testIndex())

	tests := []struct {
		name    string
		handler func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)
		args    map[string]any
		want    []listEntry
	}{
		{"skills", listSkillsHandler, nil, []listEntry{
			{"alpha", "1.0.0", "Alpha.", "", 0},
			{"beta", "1.10.0", "Beta.", "category:review, tool:git", 7},
		}},
		{"skills by tag", listSkillsHandler, map[string]any{"tag": "tool:git"}, []listEntry{
			{"beta", "1.10.0", "Beta.", "category:review, tool:git", 7},
		}},
		{"rules", listRulesHandler, nil, []listEntry{
			{"style", "2.0.0", "Style.", "category:conventions", 3},
		}},
		{"profiles", listProfilesHandler, nil, []listEntry{
			{"validator", "0.1.0", "Validator.", "", 1},
		}},
		{"no match", listSkillsHandler, map[string]any{"tag": "none"}, []listEntry{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text, isErr := call(t, tt.handler, tt.args)
			if isErr {
				t.Fatalf("error result: %s", text)
			}
			var got []listEntry
			if err := json.Unmarshal([]byte(text), &got); err != nil {
				t.Fatalf("decode %q: %v", text, err)
			}
			if got == nil {
				t.Fatalf("got %s, want a JSON array", text)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("entry %d = %+v, want %+v", i, got[i], tt.want[i])
				}
			}
			if tt.args == nil && strings.Contains(text, `"tags": ""`) {
				t.Errorf("empty tags should be left out: %s", text)
			}
		})
	}
}

func TestInstallHandlers(t *testing.T) {
	useFakeAWS(t, &fakeAWS{objects: map[string]string{
		"skills/beta/1.10.0/SKILL.md":     "# Beta\n",
		"skills/beta/1.10.0/scripts/a.sh": "echo a\n",
		"skills/beta/1.10.0/CHANGELOG.md": "excluded",
		"skills/beta/1.10.0/evals/x.json": "excluded",
		"skills/beta/1.9.0/SKILL.md":      "# Old beta\n",
		"rules/style/2.0.0/RULE.md":       "# Style\n",
	}}, testIndex())

	type response struct {
		Name     string            `json:"name"`
		Version  string            `json:"version"`
		Files    map[string]string `json:"files"`
		Manifest struct {
			Name      string            `json:"name"`
			Version   string            `json:"version"`
			Source    string            `json:"source"`
			Checksums map[string]string `json:"checksums"`
		} `json:"manifest"`
	}
	tests := []struct {
		name    string
		handler func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)
		args    map[string]any
		version string
		files   map[string]string
	}{
		{"skill latest", installSkillHandler, map[string]any{"skill": "beta"}, "1.10.0",
			map[string]string{"SKILL.md": "# Beta\n", "scripts/a.sh": "echo a\n"}},
		{"skill version", installSkillHandler, map[string]any{"skill": "beta", "version": "1.9.0"}, "1.9.0",
			map[string]string{"SKILL.md": "# Old beta\n"}},
		{"rule", installRuleHandler, map[string]any{"rule": "style"}, "2.0.0",
			map[string]string{"RULE.md": "# Style\n"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text, isErr := call(t, tt.handler, tt.args)
			if isErr {
				t.Fatalf("error result: %s", text)
			}
			var got response
			if err := json.Unmarshal([]byte(text), &got); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got.Version != tt.version || got.Manifest.Version != tt.version {
				t.Errorf("version = %q / %q, want %q", got.Version, got.Manifest.Version, tt.version)
			}
			if got.Manifest.Source != source || got.Manifest.Name != got.Name {
				t.Errorf("manifest = %+v", got.Manifest)
			}
			if len(got.Files) != len(tt.files) || len(got.Manifest.Checksums) != len(tt.files) {
				t.Errorf("files = %v, checksums = %v, want %v", got.Files, got.Manifest.Checksums, tt.files)
			}
			for p, body := range tt.files {
				if got.Files[p] != body {
					t.Errorf("file %s = %q, want %q", p, got.Files[p], body)
				}
				if !strings.HasPrefix(got.Manifest.Checksums[p], "sha256:") {
					t.Errorf("checksum %s = %q", p, got.Manifest.Checksums[p])
				}
			}
		})
	}

	for _, args := range []map[string]any{
		{"skill": "missing"},
		{"skill": "beta", "version": "9.9.9"},
		{},
	} {
		if text, isErr := call(t, installSkillHandler, args); !isErr {
			t.Errorf("install %v: want error, got %s", args, text)
		}
	}
	if text, isErr := call(t, installRuleHandler, map[string]any{"rule": "beta"}); !isErr {
		t.Errorf("install_rule of a skill: want error, got %s", text)
	}
}

func TestVersionsHandlers(t *testing.T) {
	useFakeAWS(t, &fakeAWS{objects: map[string]string{
		"skills/beta/1.10.0/SKILL.md": "",
		"skills/beta/1.9.0/SKILL.md":  "",
		"skills/beta/1.2.0/SKILL.md":  "",
		"rules/style/2.0.0/RULE.md":   "",
	}}, testIndex())

	text, isErr := call(t, skillVersionsHandler, map[string]any{"skill": "beta"})
	if isErr {
		t.Fatalf("error: %s", text)
	}
	var got []string
	json.Unmarshal([]byte(text), &got)
	if strings.Join(got, " ") != "1.2.0 1.9.0 1.10.0" {
		t.Errorf("versions = %v", got)
	}
	if _, isErr := call(t, ruleVersionsHandler, map[string]any{"rule": "nope"}); !isErr {
		t.Error("unknown rule: want error")
	}
}

func TestInstallReadsEveryFile(t *testing.T) {
	objects := map[string]string{}
	for _, f := range []string{"SKILL.md", "a.md", "b.md", "c.md", "d.md"} {
		objects["skills/beta/1.10.0/"+f] = f
	}

	t.Run("files over several listing pages", func(t *testing.T) {
		useFakeAWS(t, &fakeAWS{objects: objects, pageSize: 2}, testIndex())
		text, isErr := call(t, installSkillHandler, map[string]any{"skill": "beta"})
		var got struct{ Files map[string]string }
		json.Unmarshal([]byte(text), &got)
		if isErr || len(got.Files) != 5 {
			t.Errorf("files = %v (error %v), want all 5", got.Files, isErr)
		}
	})

	t.Run("a file that cannot be read", func(t *testing.T) {
		useFakeAWS(t, &fakeAWS{objects: objects, denied: map[string]bool{"skills/beta/1.10.0/c.md": true}}, testIndex())
		if text, isErr := call(t, installSkillHandler, map[string]any{"skill": "beta"}); !isErr {
			t.Errorf("want an error, not a partial skill: %.200s", text)
		}
	})
}

// An index that failed to load at start-up is loaded again on the next
// call, instead of leaving the instance empty until it is recycled.
func TestIndexLoadsAgainAfterFailure(t *testing.T) {
	f := &fakeAWS{objects: map[string]string{}}
	useFakeAWS(t, f, nil)

	if text, _ := call(t, listSkillsHandler, nil); strings.Contains(text, "alpha") {
		t.Fatalf("no index yet, got %s", text)
	}
	f.objects["versions.json"] = `{"skills": {"alpha": {"version": "1.0.0"}}}`
	if text, _ := call(t, listSkillsHandler, nil); !strings.Contains(text, `"alpha"`) {
		t.Errorf("after the index appears: %s", text)
	}
}

// The version goes into the S3 prefix and the analytics table, so only a
// version number is accepted.
func TestInstallRejectsBadVersion(t *testing.T) {
	useFakeAWS(t, &fakeAWS{objects: map[string]string{
		"skills/beta/1.10.0/SKILL.md":     "# Beta\n",
		"skills/beta/1.10.0/evals/x.json": "eval fixture",
	}}, testIndex())
	for _, v := range []string{"1.10.0/evals"} {
		if text, isErr := call(t, installSkillHandler, map[string]any{"skill": "beta", "version": v}); !isErr {
			t.Errorf("version %q: want an error, got %.120s", v, text)
		}
	}
}
