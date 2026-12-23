package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/factory"
)

func TestWatchStatusTwoRounds(t *testing.T) {
	reads, waits := 0, 0
	read := func() ([]factory.ItemStatus, error) {
		reads++
		return nil, nil
	}
	wait := func(_ context.Context, d time.Duration) bool {
		waits++
		if d != 10*time.Second {
			t.Errorf("wait = %v, want 10s", d)
		}
		return waits < 2
	}
	var out, errb bytes.Buffer
	code := watchStatus(context.Background(), &out, &errb, read, false, wait)
	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	if reads != 2 {
		t.Errorf("reads = %d, want 2", reads)
	}
	if n := strings.Count(out.String(), "\033[H\033[2J"); n != 2 {
		t.Errorf("clears = %d, want 2", n)
	}
	if n := strings.Count(out.String(), "kobo status at "); n != 2 {
		t.Errorf("time lines = %d, want 2", n)
	}
}

func TestWatchStatusStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	reads := 0
	read := func() ([]factory.ItemStatus, error) { reads++; return nil, nil }
	wait := func(context.Context, time.Duration) bool {
		t.Error("waited after cancel")
		return true
	}
	var out, errb bytes.Buffer
	if code := watchStatus(ctx, &out, &errb, read, false, wait); code != 0 {
		t.Fatalf("code = %d", code)
	}
	if reads != 1 {
		t.Errorf("reads = %d, want 1", reads)
	}
}

func TestRunStatusUnknownArg(t *testing.T) {
	var out, errb bytes.Buffer
	if code := runStatus([]string{"--bogus"}, &out, &errb); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if !strings.Contains(errb.String(), "Usage: kobo status") {
		t.Errorf("stderr = %q", errb.String())
	}
	if code := runStatus([]string{"--watch", "x"}, &out, &errb); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
}
