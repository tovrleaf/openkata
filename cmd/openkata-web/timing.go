package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// The Server-Timing header shows where a request spent its time: whether
// the Lambda started cold, each timed S3 or DynamoDB call, and the whole
// handler. curl -D - and the browser's network panel both show it.

// warm is set by the first request this process serves.
var warm atomic.Bool

type timingKey struct{}

// timings collects the spans of one request. Handlers may run calls in
// goroutines, so it locks.
type timings struct {
	mu    sync.Mutex
	spans []string
}

// timed starts a span named name and returns the function that ends it.
// Use it as: defer timed(ctx, "index")(). Without a request's timings in
// ctx, it does nothing.
func timed(ctx context.Context, name string) func() {
	t, ok := ctx.Value(timingKey{}).(*timings)
	if !ok {
		return func() {}
	}
	start := time.Now()
	return func() {
		t.add(name, time.Since(start))
	}
}

func (t *timings) add(name string, d time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.spans = append(t.spans, fmt.Sprintf("%s;dur=%.1f", name, float64(d.Microseconds())/1000))
}

func (t *timings) header(total time.Duration, cold bool) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	parts := append([]string(nil), t.spans...)
	if cold {
		parts = append([]string{"cold"}, parts...)
	}
	parts = append(parts, fmt.Sprintf("app;dur=%.1f", float64(total.Microseconds())/1000))
	return strings.Join(parts, ", ")
}

// serverTiming adds the Server-Timing header to every response, just
// before its status is sent.
func serverTiming(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := &timings{}
		tw := &timingWriter{
			ResponseWriter: w,
			timings:        t,
			start:          time.Now(),
			cold:           warm.CompareAndSwap(false, true),
		}
		next.ServeHTTP(tw, r.WithContext(context.WithValue(r.Context(), timingKey{}, t)))
		if !tw.sent {
			tw.WriteHeader(http.StatusOK)
		}
	})
}

type timingWriter struct {
	http.ResponseWriter
	timings *timings
	start   time.Time
	cold    bool
	sent    bool
}

func (tw *timingWriter) WriteHeader(status int) {
	if !tw.sent {
		tw.sent = true
		tw.Header().Set("Server-Timing", tw.timings.header(time.Since(tw.start), tw.cold))
	}
	tw.ResponseWriter.WriteHeader(status)
}

func (tw *timingWriter) Write(b []byte) (int, error) {
	if !tw.sent {
		tw.WriteHeader(http.StatusOK)
	}
	return tw.ResponseWriter.Write(b)
}
