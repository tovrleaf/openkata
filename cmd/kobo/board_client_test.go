package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// boardRepo makes a repository whose openkata.yaml sets a board.
func boardRepo(t *testing.T, withBoard bool) string {
	t.Helper()
	dir := gitRepo(t)
	if withBoard {
		yml := "factory:\n  board:\n    owner: acme\n    number: 3\n"
		if err := os.WriteFile(filepath.Join(dir, "openkata.yaml"), []byte(yml), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// fakeGH puts a gh script on PATH that logs its calls to a file and
// fails. It returns the log path.
func fakeGH(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	log := filepath.Join(bin, "calls.log")
	script := "#!/usr/bin/env bash\necho \"$*\" >> " + log + "\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

func TestBoardClientUnset(t *testing.T) {
	var errb bytes.Buffer
	if b := boardClient(boardRepo(t, false), &errb); b != nil {
		t.Errorf("client = %v, want nil", b)
	}
	if errb.Len() != 0 {
		t.Errorf("stderr = %q", errb.String())
	}
}

func TestBoardClientSet(t *testing.T) {
	fakeGH(t)
	var errb bytes.Buffer
	b := boardClient(boardRepo(t, true), &errb)
	if b == nil || b.Owner != "acme" || b.Number != 3 {
		t.Fatalf("client = %+v", b)
	}
}

func TestBoardClientNoGH(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	var errb bytes.Buffer
	if b := boardClient(boardRepo(t, true), &errb); b != nil {
		t.Errorf("client = %v, want nil", b)
	}
	if !strings.HasPrefix(errb.String(), "warning: board: gh is not installed") {
		t.Errorf("stderr = %q", errb.String())
	}
}

func TestSyncBoardWithoutBoardRunsNoGH(t *testing.T) {
	log := fakeGH(t)
	var errb bytes.Buffer
	syncBoard(boardRepo(t, false), true, &errb)
	if _, err := os.Stat(log); err == nil {
		t.Error("gh ran without a board")
	}
}

func TestStatusSyncsBoardAndSurvivesFailure(t *testing.T) {
	log := fakeGH(t)
	dir := boardRepo(t, true)
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	run("checkout", "-q", "-b", "feat/0099-demo")
	spec := filepath.Join(dir, "specs", "0099-demo")
	if err := os.MkdirAll(spec, 0o755); err != nil {
		t.Fatal(err)
	}
	text := "---\nstatus: Draft\n---\n\n# Demo\n"
	if err := os.WriteFile(filepath.Join(spec, "spec.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	var out, errb bytes.Buffer
	if code := runStatus(nil, &out, &errb); code != 0 {
		t.Fatalf("code = %d, stderr %q", code, errb.String())
	}
	if !strings.Contains(errb.String(), "warning: board:") {
		t.Errorf("stderr = %q, want a board warning", errb.String())
	}
	if _, err := os.Stat(log); err != nil {
		t.Errorf("gh did not run: %v", err)
	}
}

func TestSyncBoardWarnsWhenGHFails(t *testing.T) {
	log := fakeGH(t)
	dir := boardRepo(t, true)
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	run("checkout", "-q", "-b", "feat/0099-demo")
	spec := filepath.Join(dir, "specs", "0099-demo")
	if err := os.MkdirAll(spec, 0o755); err != nil {
		t.Fatal(err)
	}
	text := "---\nstatus: Draft\n---\n\n# Demo\n"
	if err := os.WriteFile(filepath.Join(spec, "spec.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	var errb bytes.Buffer
	syncBoard(dir, true, &errb)
	if !strings.HasPrefix(errb.String(), "warning: board:") {
		t.Errorf("stderr = %q", errb.String())
	}
	if _, err := os.Stat(log); err != nil {
		t.Errorf("gh did not run: %v", err)
	}
}
