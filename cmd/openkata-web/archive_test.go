package main

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"io"
	"maps"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// checkArchive checks the archive of skill "demo" 1.2.0: SKILL.md and
// scripts/run.sh, no excluded files, and a manifest with their checksums.
func checkArchive(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200; body %q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Disposition"); got != "attachment; filename=demo-1.2.0.tar.gz" {
		t.Errorf("Content-Disposition = %q", got)
	}
	gr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for tr := tar.NewReader(gr); ; {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(tr)
		files[h.Name] = string(data)
	}

	var m struct {
		Name      string            `json:"name"`
		Version   string            `json:"version"`
		Checksums map[string]string `json:"checksums"`
	}
	if err := json.Unmarshal([]byte(files["demo/.openkata-manifest.json"]), &m); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	delete(files, "demo/.openkata-manifest.json")

	want := map[string]string{"demo/SKILL.md": "# Demo\n", "demo/scripts/run.sh": "echo hi\n"}
	if !maps.Equal(files, want) {
		t.Errorf("files = %v, want %v", files, want)
	}
	wantSums := map[string]string{
		"SKILL.md":       "sha256:" + sha256Sum([]byte("# Demo\n")),
		"scripts/run.sh": "sha256:" + sha256Sum([]byte("echo hi\n")),
	}
	if m.Name != "demo" || m.Version != "1.2.0" || !maps.Equal(m.Checksums, wantSums) {
		t.Errorf("manifest = %+v, want checksums %v", m, wantSums)
	}
}

func TestHandleArchiveS3(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "test")
	useFakeBucket(t, fakeBucket{
		"versions.json":                     `{"skills": {"demo": {"version": "1.2.0"}}}`,
		"skills/demo/1.2.0/SKILL.md":        "# Demo\n",
		"skills/demo/1.2.0/scripts/run.sh":  "echo hi\n",
		"skills/demo/1.2.0/CHANGELOG.md":    "excluded",
		"skills/demo/1.2.0/evals/case.json": "excluded",
		"skills/demo/1.1.0/SKILL.md":        "old",
	})

	for _, version := range []string{"1.2.0", ""} {
		rec := httptest.NewRecorder()
		handleArchive(rec, httptest.NewRequest("GET", "/x", nil), "skills", "demo", version)
		checkArchive(t, rec)
	}

	rec := httptest.NewRecorder()
	handleArchive(rec, httptest.NewRequest("GET", "/x", nil), "skills", "demo", "9.9.9")
	if rec.Code != 404 {
		t.Errorf("unknown version status = %d, want 404", rec.Code)
	}
}

func TestHandleArchiveLocal(t *testing.T) {
	t.Setenv("AWS_LAMBDA_FUNCTION_NAME", "")
	dir := t.TempDir()
	for path, body := range map[string]string{
		"skills/demo/SKILL.md":        "# Demo\n",
		"skills/demo/scripts/run.sh":  "echo hi\n",
		"skills/demo/CHANGELOG.md":    "excluded",
		"skills/demo/evals/case.json": "excluded",
		"skills/empty/CHANGELOG.md":   "excluded",
	} {
		p := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)

	rec := httptest.NewRecorder()
	handleArchive(rec, httptest.NewRequest("GET", "/x", nil), "skills", "demo", "1.2.0")
	checkArchive(t, rec)

	for _, name := range []string{"missing", "empty"} {
		rec := httptest.NewRecorder()
		handleArchive(rec, httptest.NewRequest("GET", "/x", nil), "skills", name, "1.0.0")
		if rec.Code != 404 {
			t.Errorf("%s status = %d, want 404", name, rec.Code)
		}
	}
}
