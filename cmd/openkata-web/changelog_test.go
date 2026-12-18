package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testChangelog = `# Changelog

The preamble, with [a link](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added
- Something new

## [0.17.0] - 2026-11-27

### Added
- A [changelog page](https://openkata.dev/changelog/)

### Fixed
- A broken link

## Earlier releases

On GitHub.
`

func TestRenderChangelog(t *testing.T) {
	got, err := renderChangelog([]byte(testChangelog))
	if err != nil {
		t.Fatalf("renderChangelog() error = %v", err)
	}
	for _, want := range []string{
		`<h2 id="unreleased">`,
		`<h2 id="v0.17.0">`,
		`href="#v0.17.0"`,
		`<h3 id="added">`,
		`<h2 id="earlier-releases">`,
		`target="_blank"`,
		`<a href="/changelog/">changelog page</a>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("renderChangelog() = %s\nwant it to contain %q", got, want)
		}
	}
	if strings.Contains(got, "<h1") {
		t.Errorf("renderChangelog() = %s\nwant the file's h1 dropped", got)
	}
}

func TestChangelogHandler(t *testing.T) {
	loads := 0
	load := func() ([]byte, error) {
		loads++
		return []byte(testChangelog), nil
	}

	tests := []struct {
		name     string
		method   string
		path     string
		wantCode int
	}{
		{"page", http.MethodGet, "/changelog/", http.StatusOK},
		{"head", http.MethodHead, "/changelog/", http.StatusOK},
		{"below the page", http.MethodGet, "/changelog/x", http.StatusNotFound},
		{"post", http.MethodPost, "/changelog/", http.StatusMethodNotAllowed},
	}
	h := changelogHandler(load, true)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if rec.Code != tt.wantCode {
				t.Errorf("%s %s = %d, want %d", tt.method, tt.path, rec.Code, tt.wantCode)
			}
		})
	}

	t.Run("renders the page once when cached", func(t *testing.T) {
		if loads != 1 {
			t.Errorf("loaded %d times for two page requests, want 1", loads)
		}
	})

	t.Run("page content", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest(http.MethodGet, "/changelog/", nil))
		body := rec.Body.String()
		for _, want := range []string{"<title>", "<h1>Changelog</h1>", `id="v0.17.0"`, "A broken link", `<main class="docs changelog">`} {
			if !strings.Contains(body, want) {
				t.Errorf("GET /changelog/ body lacks %q", want)
			}
		}
	})

	t.Run("a failed load is an error and not kept", func(t *testing.T) {
		fail := true
		h := changelogHandler(func() ([]byte, error) {
			if fail {
				return nil, errors.New("no file")
			}
			return []byte(testChangelog), nil
		}, true)
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest(http.MethodGet, "/changelog/", nil))
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("GET /changelog/ with a failing load = %d, want 500", rec.Code)
		}
		fail = false
		rec = httptest.NewRecorder()
		h(rec, httptest.NewRequest(http.MethodGet, "/changelog/", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("GET /changelog/ after the load recovers = %d, want 200", rec.Code)
		}
	})
}
