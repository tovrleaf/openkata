package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	hdr "github.com/tovrleaf/openkata/internal/herdr"
)

func fakeSpaceHerdr(calls *[]string, failRename bool) hdr.Herdr {
	return hdr.Herdr{Run: func(name string, args ...string) ([]byte, error) {
		*calls = append(*calls, name+" "+strings.Join(args, " "))
		if len(args) > 0 && args[0] == "ls" {
			return []byte(`{"spaces":[{"id":"s1","folder":"/w/item"}]}`), nil
		}
		if failRename {
			return nil, errors.New("boom")
		}
		return []byte(`{"ok":true}`), nil
	}}
}

func TestRenameSpaceRenames(t *testing.T) {
	herdrAvailable = func() bool { return true }
	t.Cleanup(func() { herdrAvailable = hdr.Available })
	var calls []string
	var stderr bytes.Buffer
	renameSpace(fakeSpaceHerdr(&calls, false), "/w/item", "feat/0044-x", &stderr)
	if len(calls) != 2 || !strings.Contains(calls[1], "space.rename") ||
		!strings.Contains(calls[1], "feat/0044-x") {
		t.Fatalf("calls = %v", calls)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestRenameSpaceFailureWarns(t *testing.T) {
	herdrAvailable = func() bool { return true }
	t.Cleanup(func() { herdrAvailable = hdr.Available })
	var calls []string
	var stderr bytes.Buffer
	renameSpace(fakeSpaceHerdr(&calls, true), "/w/item", "feat/0044-x", &stderr)
	if !strings.HasPrefix(stderr.String(), "warning: renaming the Herdr space") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestRenameSpaceOutsideHerdr(t *testing.T) {
	herdrAvailable = func() bool { return false }
	t.Cleanup(func() { herdrAvailable = hdr.Available })
	var calls []string
	renameSpace(fakeSpaceHerdr(&calls, false), "/w/item", "b", &bytes.Buffer{})
	if len(calls) != 0 {
		t.Errorf("calls = %v", calls)
	}
}
