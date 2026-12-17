package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/settings"
)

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
