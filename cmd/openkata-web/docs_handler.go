package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/tovrleaf/openkata/cmd/openkata-web/templates"
	"github.com/tovrleaf/openkata/internal/docsdates"
	"github.com/tovrleaf/openkata/web/docs"
)

const docsSearchIndexPath = "/docs/search-index.json"

// docsSiteLoader returns how the docs site is loaded. In Lambda it is the
// docs compiled into the binary, built once. Locally it is web/docs on
// disk, rebuilt on every request so edits show without a rebuild.
func docsSiteLoader(inLambda bool) func() (*docsSite, error) {
	if inLambda {
		return cachedSite(loadEmbeddedSite)
	}
	return loadDiskSite
}

// loadDiskSite builds the site from web/docs on disk, with the dates from
// git.
func loadDiskSite() (*docsSite, error) {
	// Without git, or outside a repository, there are no dates and the
	// pages show the placeholder, so the error is not fatal here.
	dates, _ := docsdates.Lookup("web/docs")
	return buildSite(os.DirFS("web/docs"), withDates(dates))
}

// loadEmbeddedSite builds the site from the docs compiled into the binary,
// with the dates the deploy stamped into it.
func loadEmbeddedSite() (*docsSite, error) {
	return siteFromFS(docs.FS)
}

// cachedSite builds the site on the first request and returns that same
// site afterwards. The embedded docs never change while the binary runs. A
// failed build is not kept, so the next request tries again.
func cachedSite(load func() (*docsSite, error)) func() (*docsSite, error) {
	var mu sync.Mutex
	var site *docsSite
	return func() (*docsSite, error) {
		mu.Lock()
		defer mu.Unlock()
		if site != nil {
			return site, nil
		}
		s, err := load()
		if err != nil {
			return nil, err
		}
		site = s
		return site, nil
	}
}

// movedDocs maps the URL of each removed page to the page that holds
// its content now, so old links keep working.
var movedDocs = map[string]string{
	"/docs/architecture/agent-workflow/": "/docs/architecture/kobo/",
}

// docsHandler serves pages from the site returned by load. Requests are
// resolved only through the site's URL index, so no file path ever
// comes from the request.
func docsHandler(load func() (*docsSite, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		site, err := load()
		if err != nil {
			http.Error(w, "docs failed to load: "+err.Error(), http.StatusInternalServerError)
			return
		}

		switch p := r.URL.Path; {
		case p == docsSearchIndexPath:
			writeDocsSearchIndex(w, site)
		case site.byURL[p] != nil:
			writeDocsPage(w, r, site, site.byURL[p])
		case movedDocs[strings.TrimSuffix(p, "/")+"/"] != "":
			http.Redirect(w, r, movedDocs[strings.TrimSuffix(p, "/")+"/"], http.StatusMovedPermanently)
		case site.byURL[p+"/"] != nil:
			target := p + "/"
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
		default:
			http.NotFound(w, r)
		}
	}
}

// writeDocsPage renders the home page or a docs page through the
// templates. It renders to a buffer first so a template error becomes a
// 500 instead of a half-written page.
func writeDocsPage(w http.ResponseWriter, r *http.Request, site *docsSite, p *docsPage) {
	var buf bytes.Buffer
	var err error
	if p == site.Home {
		err = templates.DocsHome(site.homeModel()).Render(r.Context(), &buf)
	} else {
		err = templates.DocsPage(site.pageModel(p)).Render(r.Context(), &buf)
	}
	if err != nil {
		http.Error(w, "docs render failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

func (s *docsSite) homeModel() templates.DocsHomeModel {
	m := templates.DocsHomeModel{Title: s.Home.Title, Body: s.Home.Body, Updated: formatUpdated(s.newestUpdated(s.Home))}
	for _, sec := range s.Sections {
		m.Sections = append(m.Sections, templates.DocsCard{
			DocsLink:    templates.DocsLink{Title: sec.Title, URL: sec.Index.URL},
			Description: sec.Index.Description,
		})
	}
	return m
}

func (s *docsSite) pageModel(p *docsPage) templates.DocsPageModel {
	m := templates.DocsPageModel{Title: p.Title, Body: p.Body, Crumbs: s.crumbs(p), Nav: s.navFor(p), Updated: formatUpdated(s.newestUpdated(p))}
	m.Prev, m.Next = s.pager(p)
	m.Pages = s.sectionPages(p)
	return m
}

// sectionPages returns a card for each page of the section that p is the
// index of, or nil when p is not a section index.
func (s *docsSite) sectionPages(p *docsPage) []templates.DocsCard {
	for _, sec := range s.Sections {
		if sec.Index != p {
			continue
		}
		var cards []templates.DocsCard
		for _, q := range sec.Pages {
			cards = append(cards, templates.DocsCard{
				DocsLink:    templates.DocsLink{Title: q.Title, URL: q.URL},
				Description: q.Description,
			})
		}
		return cards
	}
	return nil
}

// newestUpdated returns the date shown on p. A page shows its own date.
// A section index shows the newest date of its index and its pages, and
// the home page the newest date of every page. A page with no date yet
// is left out, so the result is empty only when nothing it covers has a
// date.
func (s *docsSite) newestUpdated(p *docsPage) string {
	var pages []*docsPage
	switch {
	case p == s.Home:
		pages = append(pages, s.Home)
		for _, sec := range s.Sections {
			pages = append(pages, sec.Index)
			pages = append(pages, sec.Pages...)
		}
	default:
		pages = []*docsPage{p}
		for _, sec := range s.Sections {
			if sec.Index == p {
				pages = append(pages, sec.Pages...)
			}
		}
	}
	newest := ""
	for _, q := range pages {
		// YYYY-MM-DD dates sort as strings.
		if q.Updated > newest {
			newest = q.Updated
		}
	}
	return newest
}

// formatUpdated formats a YYYY-MM-DD date for display, for example
// "25 October 2026". An empty date gets the zero value, which the footer
// shows as a placeholder.
func formatUpdated(date string) templates.DocsUpdated {
	if date == "" {
		return templates.DocsUpdated{}
	}
	t, err := time.Parse(docsDateLayout, date)
	if err != nil {
		return templates.DocsUpdated{}
	}
	return templates.DocsUpdated{ISO: date, Label: t.Format("2 January 2006")}
}

// crumbs returns the breadcrumb trail for p: Docs, then its section,
// then the page itself. A section index ends at the section.
func (s *docsSite) crumbs(p *docsPage) []templates.DocsLink {
	trail := []templates.DocsLink{{Title: "Docs", URL: s.Home.URL}}
	for _, sec := range s.Sections {
		if sec.Slug != p.Section {
			continue
		}
		trail = append(trail, templates.DocsLink{Title: sec.Title, URL: sec.Index.URL})
		if p != sec.Index {
			trail = append(trail, templates.DocsLink{Title: p.Title, URL: p.URL})
		}
	}
	return trail
}

// navFor lists every section and its pages, marking the current page.
func (s *docsSite) navFor(current *docsPage) []templates.DocsNavSection {
	navPage := func(p *docsPage) templates.DocsNavPage {
		return templates.DocsNavPage{
			DocsLink: templates.DocsLink{Title: p.Title, URL: p.URL},
			Current:  p == current,
		}
	}
	nav := make([]templates.DocsNavSection, 0, len(s.Sections))
	for _, sec := range s.Sections {
		ns := templates.DocsNavSection{DocsNavPage: navPage(sec.Index)}
		for _, p := range sec.Pages {
			ns.Pages = append(ns.Pages, navPage(p))
		}
		nav = append(nav, ns)
	}
	return nav
}

// pager returns the neighbours of p within its section. A section's
// index page comes first, then its pages in order.
func (s *docsSite) pager(p *docsPage) (prev, next *templates.DocsLink) {
	for _, sec := range s.Sections {
		chain := append([]*docsPage{sec.Index}, sec.Pages...)
		for i, c := range chain {
			if c != p {
				continue
			}
			link := func(q *docsPage) *templates.DocsLink {
				return &templates.DocsLink{Title: q.Title, URL: q.URL}
			}
			if i > 0 {
				prev = link(chain[i-1])
			}
			if i < len(chain)-1 {
				next = link(chain[i+1])
			}
			return prev, next
		}
	}
	return nil, nil
}

type docsSearchEntry struct {
	Title       string   `json:"title"`
	Path        string   `json:"path"`
	Section     string   `json:"section"`
	Description string   `json:"description"`
	Headings    []string `json:"headings"`
}

// searchIndex lists every section index and page, in navigation order.
// The home page is left out: it only links to the sections.
func (s *docsSite) searchIndex() []docsSearchEntry {
	entries := []docsSearchEntry{}
	add := func(p *docsPage) {
		headings := p.Headings
		if headings == nil {
			headings = []string{}
		}
		entries = append(entries, docsSearchEntry{
			Title:       p.Title,
			Path:        p.URL,
			Section:     p.Section,
			Description: p.Description,
			Headings:    headings,
		})
	}
	for _, sec := range s.Sections {
		add(sec.Index)
		for _, p := range sec.Pages {
			add(p)
		}
	}
	return entries
}

func writeDocsSearchIndex(w http.ResponseWriter, site *docsSite) {
	data, err := json.Marshal(site.searchIndex())
	if err != nil {
		http.Error(w, "search index failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}
