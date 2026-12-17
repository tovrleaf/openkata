package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/settings"
)

func TestRunFlags(t *testing.T) {
	f := settings.Factory{Concurrency: 2, TaskTries: 3, VerificationRounds: 3}
	runFlags{concurrency: 1, rounds: 5}.apply(&f)
	if f.Concurrency != 1 || f.TaskTries != 3 || f.VerificationRounds != 5 {
		t.Errorf("apply() = %+v", f)
	}

	tests := []struct {
		args []string
		want string
	}{
		{[]string{"--concurrency", "0"}, "--concurrency must be 1 or more"},
		{[]string{"--task-tries=-1"}, "--task-tries must be 1 or more"},
		{[]string{"extra"}, "Usage: kobo run"},
		{[]string{"--nope"}, "flag provided but not defined"},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		if code := runRun(tt.args, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), tt.want) {
			t.Errorf("runRun(%q) = %d, %q; want 2 and %q", tt.args, code, stderr.String(), tt.want)
		}
	}
}

func TestUnknownHarnessListsKnown(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, settings.File),
		[]byte("factory:\n  roles:\n    builder: { harness: nope, model: m }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := loadSettings(root)
	if err == nil || !strings.Contains(err.Error(), `"nope"`) || !strings.Contains(err.Error(), "known harnesses are: claude-code") {
		t.Errorf("loadSettings() = %v", err)
	}
}
