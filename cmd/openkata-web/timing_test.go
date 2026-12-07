package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
)

func TestServerTiming(t *testing.T) {
	warm.Store(false)
	handler := serverTiming(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		timed(r.Context(), "s3-index")()
		timed(r.Context(), "dynamodb-downloads")()
		w.Write([]byte("ok"))
	}))

	tests := []struct {
		name string
		want string
	}{
		{"first request is cold", `^cold, s3-index;dur=[0-9.]+, dynamodb-downloads;dur=[0-9.]+, app;dur=[0-9.]+$`},
		{"later requests are warm", `^s3-index;dur=[0-9.]+, dynamodb-downloads;dur=[0-9.]+, app;dur=[0-9.]+$`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/skills/", nil))
			got := rec.Header().Get("Server-Timing")
			if !regexp.MustCompile(tt.want).MatchString(got) {
				t.Errorf("Server-Timing = %q, want match for %s", got, tt.want)
			}
		})
	}
}

func TestServerTimingWithoutBody(t *testing.T) {
	warm.Store(true)
	handler := serverTiming(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := rec.Header().Get("Server-Timing"); !regexp.MustCompile(`^app;dur=[0-9.]+$`).MatchString(got) {
		t.Errorf("Server-Timing = %q, want only app;dur", got)
	}
}
