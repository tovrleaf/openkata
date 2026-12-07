package main

import (
	"compress/gzip"
	"net/http"
	"strconv"
	"strings"
)

// gzipHTML compresses HTML responses for clients that accept gzip.
// CloudFront does not compress them: the site's pages use a cache policy
// with caching off, and such a policy leaves compression off too. Other
// content types pass through unchanged, since static files are compressed
// by CloudFront and archives are gzip already.
func gzipHTML(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept-Encoding")
		if r.Method == http.MethodHead || !acceptsGzip(r.Header.Get("Accept-Encoding")) {
			next.ServeHTTP(w, r)
			return
		}
		gw := &gzipWriter{ResponseWriter: w}
		defer gw.close()
		next.ServeHTTP(gw, r)
	})
}

// acceptsGzip reports whether an Accept-Encoding header allows gzip: it
// names gzip with no q value, or with a q value above zero.
func acceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		name, params, _ := strings.Cut(part, ";")
		if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
			continue
		}
		q, ok := strings.CutPrefix(strings.TrimSpace(params), "q=")
		if !ok {
			return true
		}
		v, err := strconv.ParseFloat(q, 64)
		return err == nil && v > 0
	}
	return false
}

// gzipWriter decides on the first write whether to compress, from the
// response's status and headers at that point. It holds the status until
// then, so a handler may set it before the body's type is known.
type gzipWriter struct {
	http.ResponseWriter
	gz      *gzip.Writer
	status  int
	decided bool
}

func (g *gzipWriter) WriteHeader(status int) {
	if g.status == 0 {
		g.status = status
	}
}

func (g *gzipWriter) Write(b []byte) (int, error) {
	if !g.decided {
		if g.Header().Get("Content-Type") == "" {
			g.Header().Set("Content-Type", http.DetectContentType(b))
		}
		g.decide()
	}
	if g.gz != nil {
		return g.gz.Write(b)
	}
	return g.ResponseWriter.Write(b)
}

// decide picks plain or gzip and sends the held status.
func (g *gzipWriter) decide() {
	g.decided = true
	if g.status == 0 {
		g.status = http.StatusOK
	}
	h := g.Header()
	if g.status >= 200 && g.status != http.StatusNoContent &&
		g.status != http.StatusNotModified && h.Get("Content-Encoding") == "" &&
		strings.HasPrefix(h.Get("Content-Type"), "text/html") {
		h.Set("Content-Encoding", "gzip")
		h.Del("Content-Length")
		g.gz = gzip.NewWriter(g.ResponseWriter)
	}
	g.ResponseWriter.WriteHeader(g.status)
}

// close sends a status that no body followed, and ends the gzip stream.
func (g *gzipWriter) close() {
	if !g.decided {
		g.decided = true
		if g.status != 0 {
			g.ResponseWriter.WriteHeader(g.status)
		}
		return
	}
	if g.gz != nil {
		g.gz.Close()
	}
}
