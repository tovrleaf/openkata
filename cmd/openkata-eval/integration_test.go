package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// alpineHarness is a harness with no agent, for testing the sandbox
// itself. Its "agent" edits the workspace, leaves a ._* file and tries
// the network.
type alpineHarness struct{ *claudeCode }

func (alpineHarness) Name() string      { return "itest" }
func (alpineHarness) Image() string     { return "alpine:3" }
func (alpineHarness) User() string      { return "tester" }
func (alpineHarness) Home() string      { return "/home/tester" }
func (alpineHarness) Install() []string { return []string{"adduser -D tester"} }
func (alpineHarness) Domains() []string { return nil }
func (alpineHarness) AgentCommand(string) []string {
	return []string{"sh", "-c", `cat /job/prompt.md >> in.md
touch ._junk
whoami
if wget -T 5 -q -O /dev/null http://example.com; then echo NET_OK; else echo NET_BLOCKED; fi`}
}

func requireIntegration(t *testing.T) {
	t.Helper()
	if os.Getenv("OPENKATA_EVAL_INTEGRATION") != "1" {
		t.Skip("set OPENKATA_EVAL_INTEGRATION=1 to run against real microsandbox VMs")
	}
	if err := checkMsb(); err != nil {
		t.Fatal(err)
	}
}

// vmExists reports whether msb still lists a sandbox with this name.
func vmExists(t *testing.T, name string) bool {
	t.Helper()
	cmd := exec.Command("msb", "ls")
	cmd.Env = msbEnv(nil)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("msb ls: %v\n%s", err, out)
	}
	return strings.Contains(string(out), name)
}

func TestIntegrationSandbox(t *testing.T) {
	requireIntegration(t)
	h := alpineHarness{newClaudeCode()}
	snap, err := (&snapshots{exec: osExecutor{}, out: os.Stderr}).Ensure(context.Background(), h)
	if err != nil {
		t.Fatal(err)
	}

	name := uniqueSandboxName()
	sb := &msbSandbox{exec: osExecutor{}, timeout: 2 * time.Minute, newName: func() string { return name }}
	res, err := sb.Run(context.Background(), Job{
		Snapshot: snap,
		User:     h.User(),
		Home:     h.Home(),
		Files: map[string][]byte{
			jobPromptFile:   []byte("appended\n"),
			"/work/in.md":   []byte("original\n"),
			"/work/sub/a.t": []byte("a"),
		},
		Workdir: workDir,
		Command: h.AgentCommand(""),
	})
	if err != nil {
		t.Fatalf("Run() error = %v\nstderr: %s", err, res.Stderr)
	}

	if got := res.Workspace["in.md"]; got != "original\nappended\n" {
		t.Errorf("in.md = %q, want the prompt appended", got)
	}
	if res.Workspace["sub/a.t"] != "a" {
		t.Errorf("workspace = %v, want sub/a.t kept", res.Workspace)
	}
	for p := range res.Workspace {
		if strings.Contains(p, "._") {
			t.Errorf("workspace has %q, want no ._* files", p)
		}
	}
	if !strings.Contains(res.Stdout, "tester") {
		t.Errorf("stdout = %q, want the command run as tester", res.Stdout)
	}
	if !strings.Contains(res.Stdout, "NET_BLOCKED") {
		t.Errorf("stdout = %q, want example.com blocked", res.Stdout)
	}
	if vmExists(t, name) {
		t.Errorf("sandbox %s still exists after the run", name)
	}
}

func TestIntegrationSandboxTimeout(t *testing.T) {
	requireIntegration(t)
	h := alpineHarness{newClaudeCode()}
	snap, err := (&snapshots{exec: osExecutor{}, out: os.Stderr}).Ensure(context.Background(), h)
	if err != nil {
		t.Fatal(err)
	}

	name := uniqueSandboxName()
	sb := &msbSandbox{exec: osExecutor{}, timeout: 20 * time.Second, newName: func() string { return name }}
	start := time.Now()
	_, err = sb.Run(context.Background(), Job{
		Snapshot: snap,
		User:     h.User(),
		Files:    map[string][]byte{"/work/x": []byte("x")},
		Workdir:  workDir,
		Command:  []string{"sleep", "300"},
	})
	if !errors.Is(err, errTimeout) {
		t.Fatalf("Run() error = %v, want %v", err, errTimeout)
	}
	if took := time.Since(start); took > time.Minute {
		t.Errorf("Run() took %v, want it to stop soon after the 20s timeout", took)
	}
	if vmExists(t, name) {
		t.Errorf("sandbox %s still exists after the timeout", name)
	}
}
