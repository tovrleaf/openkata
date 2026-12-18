package main

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"

	"github.com/tovrleaf/openkata/cmd/openkata-web/templates"
	"github.com/tovrleaf/openkata/internal/changelog"
	"github.com/tovrleaf/openkata/web/docs"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// generatedChangelog is where the deploy writes the changelog, inside the
// docs tree that the binary embeds.
const generatedChangelog = docsGeneratedDir + "/CHANGELOG.md"

// changelogSince is the newest release that is not in the changelog.
const changelogSince = "v0.16.0"

// changelogLoader returns how the changelog's Markdown is read. In Lambda
// it is the file the deploy generated into the binary. Locally it is built
// from git on every request, with the unreleased changes, so a committed
// fragment shows without a rebuild. Without usable history, such as in a
// shallow clone, it falls back to CHANGELOG.md on disk, and says so in
// the log once.
func changelogLoader(inLambda bool) func() ([]byte, error) {
	if inLambda {
		return func() ([]byte, error) { return fs.ReadFile(docs.FS, generatedChangelog) }
	}
	var warn sync.Once
	return func() ([]byte, error) {
		opt := changelog.Options{Since: changelogSince, Unreleased: true, Base: "origin/main"}
		data, err := changelog.Generate(".", opt)
		if err != nil {
			// A clone without origin/main lists each local commit on its
			// own instead.
			opt.Base = ""
			data, err = changelog.Generate(".", opt)
		}
		if err == nil {
			return data, nil
		}
		warn.Do(func() { log.Printf("changelog: %v; showing CHANGELOG.md as it is", err) })
		return os.ReadFile("CHANGELOG.md")
	}
}

// changelogHandler serves the changelog page at /changelog/ from the
// Markdown that load returns. With cache, the page is rendered once, as
// in Lambda, where the embedded file never changes.
func changelogHandler(load func() ([]byte, error), cache bool) http.HandlerFunc {
	render := func() ([]byte, error) {
		md, err := load()
		if err != nil {
			return nil, err
		}
		body, err := renderChangelog(md)
		if err != nil {
			return nil, err
		}
		var buf bytes.Buffer
		if err := templates.ChangelogPage(body).Render(context.Background(), &buf); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}
	if cache {
		render = cachedPage(render)
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != templates.ChangelogPath {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		page, err := render()
		if err != nil {
			http.Error(w, "changelog failed to load: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	}
}

// cachedPage renders once and serves that page afterwards. A failed
// render is not kept, so the next request tries again.
func cachedPage(render func() ([]byte, error)) func() ([]byte, error) {
	var mu sync.Mutex
	var page []byte
	return func() ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		if page != nil {
			return page, nil
		}
		p, err := render()
		if err != nil {
			return nil, err
		}
		page = p
		return page, nil
	}
}

// siteURL starts a link to this site. Fragments link to the site with
// full URLs, so their links also work in the GitHub release notes.
const siteURL = "https://openkata.dev/"

// releaseHeading matches the text of a release heading, "[0.17.0] -
// 2026-11-27", and "[Unreleased]".
var releaseHeading = regexp.MustCompile(`^\[(\d+\.\d+\.\d+|Unreleased)\]`)

// renderChangelog renders the changelog's Markdown as the docs pages are
// rendered. Each release heading gets the version as its id, such as
// v0.17.0, and the Unreleased heading gets "unreleased", so the footer
// can link to a release. Links to this site become site paths, so they
// open in the same tab. The file's own h1 is dropped, since the page
// has its title.
func renderChangelog(md []byte) (string, error) {
	doc := docsMarkdown.Parser().Parse(text.NewReader(md))
	err := ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !entering || !ok || h.Level != 2 {
			return ast.WalkContinue, nil
		}
		m := releaseHeading.FindStringSubmatch(nodeText(h, md))
		switch {
		case m == nil:
		case m[1] == "Unreleased":
			h.SetAttributeString("id", []byte("unreleased"))
		default:
			h.SetAttributeString("id", []byte("v"+m[1]))
		}
		return ast.WalkSkipChildren, nil
	})
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := docsMarkdown.Renderer().Render(&buf, md, doc); err != nil {
		return "", fmt.Errorf("render changelog: %w", err)
	}
	out := strings.ReplaceAll(buf.String(), `href="`+siteURL, `href="/`)
	out = addTargetBlankToExternalLinks(out)
	out = stripFirstH1(out)
	return addHeadingAnchors(out), nil
}
