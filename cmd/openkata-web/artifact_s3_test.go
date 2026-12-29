package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/tovrleaf/openkata/cmd/openkata-web/templates"
)

// fakeBucket is an in-memory bucket.
type fakeBucket map[string]string

func (f fakeBucket) GetObject(ctx context.Context, in *s3.GetObjectInput, opts ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	body, ok := f[*in.Key]
	if !ok {
		return nil, &types.NoSuchKey{}
	}
	return &s3.GetObjectOutput{Body: io.NopCloser(strings.NewReader(body))}, nil
}

func (f fakeBucket) ListObjectsV2(ctx context.Context, in *s3.ListObjectsV2Input, opts ...func(*s3.Options)) (*s3.ListObjectsV2Output, error) {
	var keys []string
	for k := range f {
		if strings.HasPrefix(k, *in.Prefix) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	out := &s3.ListObjectsV2Output{}
	if in.Delimiter != nil && *in.Delimiter != "" {
		seen := map[string]bool{}
		for _, k := range keys {
			rest := strings.TrimPrefix(k, *in.Prefix)
			if i := strings.Index(rest, *in.Delimiter); i >= 0 {
				p := *in.Prefix + rest[:i+1]
				if !seen[p] {
					seen[p] = true
					out.CommonPrefixes = append(out.CommonPrefixes, types.CommonPrefix{Prefix: aws.String(p)})
				}
			}
		}
		return out, nil
	}
	for _, k := range keys {
		out.Contents = append(out.Contents, types.Object{Key: aws.String(k)})
	}
	return out, nil
}

const testIndex = `{
  "skills": {
    "with-bench": {"version": "1.2.0", "description": "Has results.", "tags": "category:x",
      "tessl_score": 91, "published": true,
      "models": {
        "m-b": {"label": "Model B", "effectiveness": 70, "scenarios": [{"name": "s1", "description": "d", "pass": false, "score": 70}]},
        "m-a": {"label": "Model A", "effectiveness": 95, "scenarios": [{"name": "s1", "description": "d", "pass": true, "score": 95}]}
      }},
    "no-bench": {"version": "1.0.0", "description": "No results."}
  },
  "rules": {}, "profiles": {}
}`

func useFakeBucket(t *testing.T, objects fakeBucket) {
	t.Helper()
	oldClient, oldBucket := s3Client, bucket
	s3Client, bucket = objects, "test-bucket"
	t.Cleanup(func() { s3Client, bucket = oldClient, oldBucket })
}

func testObjects() fakeBucket {
	return fakeBucket{
		"versions.json":                    testIndex,
		"skills/with-bench/1.2.0/SKILL.md": "# With bench\n",
		"skills/with-bench/1.1.0/SKILL.md": "# With bench\n",
		"skills/no-bench/1.0.0/SKILL.md":   "# No bench\n",
	}
}

func TestLoadArtifactDetailS3Benchmarks(t *testing.T) {
	useFakeBucket(t, testObjects())
	ctx := context.Background()

	t.Run("the indexed version shows score and models", func(t *testing.T) {
		d := loadArtifactDetailS3(ctx, "skills", "with-bench", "1.2.0", "SKILL.md")
		if d == nil {
			t.Fatal("loadArtifactDetailS3() = nil, want a detail")
		}
		if d.TesslScore != 91 || !d.Published {
			t.Errorf("score %d published %v, want 91 and true", d.TesslScore, d.Published)
		}
		if len(d.Models) != 2 || d.Models[0].ID != "m-a" || d.Models[1].ID != "m-b" {
			t.Fatalf("Models = %+v, want m-a then m-b, sorted by id", d.Models)
		}
		if d.Models[0].Label != "Model A" || d.Models[0].Effectiveness != 95 ||
			len(d.Models[0].Scenarios) != 1 || !d.Models[0].Scenarios[0].Pass {
			t.Errorf("Models[0] = %+v, want the scenarios and scores of the index", d.Models[0])
		}
	})

	t.Run("no version means the indexed one", func(t *testing.T) {
		d := loadArtifactDetailS3(ctx, "skills", "with-bench", "", "SKILL.md")
		if d == nil || d.Version != "1.2.0" || len(d.Models) != 2 {
			t.Errorf("detail = %+v, want version 1.2.0 with models", d)
		}
	})

	t.Run("an older version shows neither", func(t *testing.T) {
		d := loadArtifactDetailS3(ctx, "skills", "with-bench", "1.1.0", "SKILL.md")
		if d == nil {
			t.Fatal("loadArtifactDetailS3() = nil, want a detail")
		}
		if d.TesslScore != 0 || d.Published || len(d.Models) != 0 {
			t.Errorf("score %d published %v models %v, want none for a version the index does not hold",
				d.TesslScore, d.Published, d.Models)
		}
	})

	t.Run("a skill without results has no tab", func(t *testing.T) {
		d := loadArtifactDetailS3(ctx, "skills", "no-bench", "1.0.0", "SKILL.md")
		if d == nil || d.TesslScore != 0 || len(d.Models) != 0 {
			t.Errorf("detail = %+v, want no score and no models", d)
		}
	})
}

func TestLoadArtifactDetailS3Versions(t *testing.T) {
	objects := testObjects()
	for _, v := range []string{"1.9.0", "1.10.0"} {
		objects["skills/many/"+v+"/SKILL.md"] = "# Many\n"
	}
	objects["skills/many/2.0.0/SKILL.md"] = "# Many\n"
	objects["skills/many/2.0.0/evals/results/m/x.json"] = "{}"
	objects["versions.json"] = `{"skills": {
	  "many": {"version": "2.0.0"}, "with-bench": {"version": "1.2.0"}, "no-bench": {"version": "1.0.0"}},
	  "rules": {"r": {"version": "1.0.0"}}, "profiles": {}}`
	objects["rules/r/1.0.0/RULE.md"] = "# R\n"
	objects["rules/r/0.9.0/RULE.md"] = "# R\n"
	useFakeBucket(t, objects)
	ctx := context.Background()

	tests := []struct {
		name, typ, art, doc string
		want                []string
	}{
		{"several versions, numeric order", "skills", "many", "SKILL.md", []string{"2.0.0", "1.10.0", "1.9.0"}},
		{"two versions", "skills", "with-bench", "SKILL.md", []string{"1.2.0", "1.1.0"}},
		{"one version", "skills", "no-bench", "SKILL.md", []string{"1.0.0"}},
		{"rules get the list too", "rules", "r", "RULE.md", []string{"1.0.0", "0.9.0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := loadArtifactDetailS3(ctx, tt.typ, tt.art, "", tt.doc)
			if d == nil {
				t.Fatal("loadArtifactDetailS3() = nil")
			}
			if strings.Join(d.Versions, " ") != strings.Join(tt.want, " ") {
				t.Errorf("Versions = %v, want %v, newest first", d.Versions, tt.want)
			}
		})
	}

	t.Run("a page for an older version lists all of them", func(t *testing.T) {
		d := loadArtifactDetailS3(ctx, "skills", "many", "1.9.0", "SKILL.md")
		if d == nil || len(d.Versions) != 3 || d.Versions[0] != "2.0.0" || d.Version != "1.9.0" {
			t.Errorf("detail = %+v, want version 1.9.0 among three listed", d)
		}
	})
}

func TestVersionsWith(t *testing.T) {
	if got := versionsWith(nil, "1.0.0"); len(got) != 1 || got[0] != "1.0.0" {
		t.Errorf("versionsWith(nil) = %v, want the shown version", got)
	}
	got := versionsWith([]string{"1.10.0", "1.2.0"}, "1.9.0")
	if strings.Join(got, " ") != "1.10.0 1.9.0 1.2.0" {
		t.Errorf("versionsWith() = %v, want the shown version added in order", got)
	}
}

func TestLoadArtifactDetailS3Missing(t *testing.T) {
	ctx := context.Background()
	useFakeBucket(t, testObjects())
	for _, name := range []string{"unknown", ""} {
		if d := loadArtifactDetailS3(ctx, "skills", name, "", "SKILL.md"); d != nil {
			t.Errorf("name %q: detail = %+v, want nil", name, d)
		}
	}
	if d := loadArtifactDetailS3(ctx, "rules", "with-bench", "", "RULE.md"); d != nil {
		t.Errorf("skill as rule: detail = %+v, want nil", d)
	}

	// A version with no files is not a page: it must be a 404 and must not
	// join the version list.
	if d := loadArtifactDetailS3(ctx, "skills", "with-bench", "9.9.9", "SKILL.md"); d != nil {
		t.Errorf("unknown version: detail = %+v, want nil", d)
	}

	objects := testObjects()
	delete(objects, "versions.json")
	useFakeBucket(t, objects)
	if d := loadArtifactDetailS3(ctx, "skills", "with-bench", "1.2.0", "SKILL.md"); d != nil {
		t.Errorf("no index: detail = %+v, want nil", d)
	}
}

// countingBucket counts the reads of each key.
type countingBucket struct {
	fakeBucket
	reads map[string]int
}

func (c *countingBucket) GetObject(ctx context.Context, in *s3.GetObjectInput, opts ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	c.reads[*in.Key]++
	return c.fakeBucket.GetObject(ctx, in, opts...)
}

func TestSkillPageReadsIndexOnce(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "test")
	useFakeBucket(t, testObjects())
	counting := &countingBucket{fakeBucket: testObjects(), reads: map[string]int{}}
	s3Client = counting
	// The page's links come from a cache that fills once per process.
	oldLinks := artifactLinks
	artifactLinks = map[string]string{"with-bench": "/skills/with-bench/"}
	t.Cleanup(func() { artifactLinks = oldLinks })

	rec := httptest.NewRecorder()
	withSharedIndex(http.HandlerFunc(handleSkills)).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/skills/with-bench/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := counting.reads["versions.json"]; got != 1 {
		t.Errorf("versions.json read %d times, want 1", got)
	}
}

func TestSetPrevNext(t *testing.T) {
	useFakeBucket(t, fakeBucket{"versions.json": `{"skills": {
		"a": {"version": "1.0.0"}, "b": {"version": "0.0.0"},
		"c": {"version": "2.0.0"}, "d": {"version": "1.0.0"}}}`})
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "test")

	tests := []struct {
		name, prev, next string
	}{
		{"a", "", "c"},
		{"c", "a", "d"},
		{"d", "c", ""},
		{"b", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &templates.ArtifactDetail{Type: "skills", Name: tt.name}
			setPrevNext(context.Background(), d)
			if d.Prev != tt.prev || d.Next != tt.next {
				t.Errorf("prev %q next %q, want %q and %q", d.Prev, d.Next, tt.prev, tt.next)
			}
		})
	}
}

// Equally new models: the list and the page put the model that the
// index's eval_model names first.
func TestEvalModelReachesListAndPage(t *testing.T) {
	const index = `{
  "eval_model": "claude-sonnet-5-6",
  "skills": {
    "tie": {"version": "1.0.0", "description": "Two equal models.",
      "models": {
        "claude-opus-5-6": {"label": "Opus", "effectiveness": 80},
        "claude-sonnet-5-6": {"label": "Sonnet", "effectiveness": 90}
      }}
  },
  "rules": {}, "profiles": {}
}`
	useFakeBucket(t, fakeBucket{
		"versions.json":             index,
		"skills/tie/1.0.0/SKILL.md": "# Tie\n",
	})
	ctx := context.Background()

	list := loadArtifactList(ctx, "skills")
	if len(list) != 1 || len(list[0].Models) != 2 || list[0].Models[0].ID != "claude-sonnet-5-6" {
		t.Errorf("list models = %+v, want claude-sonnet-5-6 first", list)
	}
	if len(list) == 1 && list[0].Newest.ID != "claude-sonnet-5-6" {
		t.Errorf("list newest = %q, want claude-sonnet-5-6", list[0].Newest.ID)
	}
	d := loadArtifactDetailS3(ctx, "skills", "tie", "1.0.0", "SKILL.md")
	if d == nil || len(d.Models) != 2 || d.Models[0].ID != "claude-sonnet-5-6" {
		t.Errorf("page detail = %+v, want claude-sonnet-5-6 first", d)
	}
}
