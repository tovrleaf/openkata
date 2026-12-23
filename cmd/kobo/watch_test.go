package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestWatchUsage(t *testing.T) {
	var out, errb bytes.Buffer
	if code := runWatch([]string{"x"}, &out, &errb); code != 2 {
		t.Errorf("code = %d, want 2", code)
	}
	if !strings.Contains(errb.String(), "Usage: kobo watch") {
		t.Errorf("stderr = %q", errb.String())
	}
}

func TestWatchIsACommand(t *testing.T) {
	if _, ok := commands["watch"]; !ok {
		t.Error("watch is not in commands")
	}
	var b bytes.Buffer
	usage(&b)
	for _, s := range []string{"watch", "status [--watch]"} {
		if !strings.Contains(b.String(), s) {
			t.Errorf("usage lacks %q", s)
		}
	}
}

func TestWatchUsageNamesBothPlaces(t *testing.T) {
	for _, s := range []string{"main checkout", "work item's worktree", "ctrl+c"} {
		if !strings.Contains(watchUsage, s) {
			t.Errorf("usage lacks %q", s)
		}
	}
}
