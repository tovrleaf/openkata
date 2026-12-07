package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAcceptsGzip(t *testing.T) {
	tests := []struct {
		header string
		want   bool
	}{
		{"", false},
		{"gzip", true},
		{"br, gzip, deflate", true},
		{"GZIP", true},
		{"gzip;q=0.5", true},
		{"gzip; q=0", false},
		{"gzip;q=0.000", false},
		{"br", false},
		{"x-gzip", false},
	}
	for _, tt := range tests {
		if got := acceptsGzip(tt.header); got != tt.want {
			t.Errorf("acceptsGzip(%q) = %v, want %v", tt.header, got, tt.want)
		}
	}
}

func TestGzipHTML(t *testing.T) {
	page := "<!DOCTYPE html><html><body>" + strings.Repeat("kata ", 200) + "</body></html>"
	tests := []struct {
		name     string
		accept   string
		method   string
		handler  http.HandlerFunc
		wantGzip bool
		wantCode int
		wantBody string
		// wantLocation is the Location header, when there should be one.
		wantLocation string
	}{
		{
			name:   "html without a content type is sniffed and compressed",
			accept: "gzip",
			handler: func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, page)
			},
			wantGzip: true, wantCode: http.StatusOK, wantBody: page,
		},
		{
			name:   "status set before the body is kept",
			accept: "gzip",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusNotFound)
				io.WriteString(w, page)
			},
			wantGzip: true, wantCode: http.StatusNotFound, wantBody: page,
		},
		{
			name: "client without gzip gets plain html",
			handler: func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, page)
			},
			wantCode: http.StatusOK, wantBody: page,
		},
		{
			name:   "json is left alone",
			accept: "gzip",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, `{"ok":true}`)
			},
			wantCode: http.StatusOK, wantBody: `{"ok":true}`,
		},
		{
			name:   "an encoded body is not compressed twice",
			accept: "gzip",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				w.Header().Set("Content-Encoding", "br")
				io.WriteString(w, "already")
			},
			wantCode: http.StatusOK, wantBody: "already",
		},
		{
			name:   "a redirect keeps its status and location",
			accept: "gzip",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, "/skills/", http.StatusMovedPermanently)
			},
			wantGzip: true, wantCode: http.StatusMovedPermanently,
			wantLocation: "/skills/",
		},
		{
			name:   "a status with no body is sent",
			accept: "gzip",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			},
			wantCode: http.StatusNoContent,
		},
		{
			name:   "HEAD is not compressed",
			accept: "gzip",
			method: http.MethodHead,
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html")
			},
			wantCode: http.StatusOK,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			method := tt.method
			if method == "" {
				method = http.MethodGet
			}
			req := httptest.NewRequest(method, "/", nil)
			if tt.accept != "" {
				req.Header.Set("Accept-Encoding", tt.accept)
			}
			rec := httptest.NewRecorder()
			gzipHTML(tt.handler).ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantCode)
			}
			if got := rec.Header().Get("Location"); got != tt.wantLocation {
				t.Errorf("Location = %q, want %q", got, tt.wantLocation)
			}
			if got := rec.Header().Get("Vary"); got != "Accept-Encoding" {
				t.Errorf("Vary = %q, want %q", got, "Accept-Encoding")
			}
			gotGzip := rec.Header().Get("Content-Encoding") == "gzip"
			if gotGzip != tt.wantGzip {
				t.Fatalf("Content-Encoding gzip = %v, want %v", gotGzip, tt.wantGzip)
			}
			body := rec.Body.String()
			if gotGzip {
				zr, err := gzip.NewReader(rec.Body)
				if err != nil {
					t.Fatalf("gzip.NewReader() error = %v", err)
				}
				raw, err := io.ReadAll(zr)
				if err != nil {
					t.Fatalf("reading gzip body: error = %v", err)
				}
				body = string(raw)
				if rec.Body.Len() >= len(body) {
					t.Errorf("compressed size = %d, want less than %d", rec.Body.Len(), len(body))
				}
			}
			if tt.wantBody != "" && body != tt.wantBody {
				t.Errorf("body = %.40q…, want %.40q…", body, tt.wantBody)
			}
		})
	}
}
