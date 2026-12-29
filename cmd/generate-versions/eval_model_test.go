package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/versionindex"
)

func TestSetEvalModelFromSettings(t *testing.T) {
	root := t.TempDir()
	yaml := "evals:\n  model: claude-test-9\n"
	if err := os.WriteFile(filepath.Join(root, "openkata.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	idx := versionindex.New()
	if err := setEvalModel(idx, root); err != nil {
		t.Fatalf("setEvalModel() error = %v", err)
	}
	data, err := idx.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"eval_model": "claude-test-9"`) {
		t.Errorf("index has no eval_model:\n%s", data)
	}
}

func TestSetEvalModelBadSettings(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "openkata.yaml"), []byte("evals: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := setEvalModel(versionindex.New(), root); err == nil {
		t.Error("setEvalModel() error = nil, want an error")
	}
}
