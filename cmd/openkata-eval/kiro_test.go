package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestKiroSkillLinkFailure(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "kiro-cli"), []byte("#!/bin/sh\necho hi\n"), 0o755)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	// A skill path with a NUL byte cannot be linked.
	k := &KiroCompleter{Timeout: 5 * time.Second, AgentMode: true, SkillPath: "bad\x00path"}
	if _, err := k.Complete("s", "u"); err == nil {
		t.Error("Complete ran without the skill linked")
	}
}
