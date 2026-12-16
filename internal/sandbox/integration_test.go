package sandbox

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// alpineHarness is a harness with no agent, for testing the sandbox
// itself. Its "agent" edits the workspace, leaves a ._* file, tries to
// read the host's ~/.ssh, writes outside the workspace and tries the
// network.
type alpineHarness struct {
	*ClaudeCode
	// hostHome is the host's home folder, which must not exist in the VM.
	hostHome string
	// escape names the files the agent writes outside the workspace.
	escape string
}

func (alpineHarness) Name() string      { return "itest" }
func (alpineHarness) Image() string     { return "alpine:3" }
func (alpineHarness) User() string      { return "tester" }
func (alpineHarness) Home() string      { return "/home/tester" }
func (alpineHarness) Install() []string { return []string{"adduser -D tester"} }
func (alpineHarness) Domains() []string { return nil }
func (h alpineHarness) AgentCommand(string) []string {
	return []string{"sh", "-c", `cat /job/prompt.md >> in.md
touch ._junk
whoami
if ls "$1/.ssh" >/dev/null 2>&1; then echo SSH_VISIBLE; else echo SSH_HIDDEN; fi
echo escaped > "/tmp/$2"
echo escaped > "$1/$2" 2>/dev/null
echo escaped > "/$2" 2>/dev/null
if wget -T 5 -q -O /dev/null http://example.com; then echo NET_OK; else echo NET_BLOCKED; fi`,
		"sh", h.hostHome, h.escape}
}

func requireIntegration(t *testing.T) {
	t.Helper()
	if os.Getenv("OPENKATA_EVAL_INTEGRATION") != "1" {
		t.Skip("set OPENKATA_EVAL_INTEGRATION=1 to run against real microsandbox VMs")
	}
	if err := CheckMsb(); err != nil {
		t.Fatal(err)
	}
}

// vmExists reports whether msb still lists a sandbox with this name.
func vmExists(t *testing.T, name string) bool {
	t.Helper()
	cmd := exec.Command("msb", "ls")
	cmd.Env = MsbEnv(nil)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("msb ls: %v\n%s", err, out)
	}
	return strings.Contains(string(out), name)
}

func TestIntegrationSandbox(t *testing.T) {
	requireIntegration(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	h := alpineHarness{ClaudeCode: NewClaudeCode(), hostHome: home, escape: UniqueName() + ".txt"}
	snap, err := (&Snapshots{Exec: OSExecutor{}, Out: os.Stderr}).Ensure(context.Background(), h, Toolchain{})
	if err != nil {
		t.Fatal(err)
	}

	name := UniqueName()
	sb := &Msb{exec: OSExecutor{}, timeout: 2 * time.Minute, newName: func() string { return name }}
	res, err := sb.Run(context.Background(), Job{
		Snapshot: snap,
		User:     h.User(),
		Home:     h.Home(),
		Files: map[string]File{
			PromptFile:      Text([]byte("appended\n")),
			"/work/in.md":   Text([]byte("original\n")),
			"/work/sub/a.t": Text([]byte("a")),
			"/work/run.sh":  {Data: []byte("echo hi\n"), Mode: 0o755},
			"/work/link":    {Link: "sub/a.t"},
		},
		CopyWorkspace: true,
		Command:       h.AgentCommand(""),
	})
	if err != nil {
		t.Fatalf("Run() error = %v\nstderr: %s", err, res.Stderr)
	}

	ws := Contents(res.Workspace)
	if got := ws["in.md"]; got != "original\nappended\n" {
		t.Errorf("in.md = %q, want the prompt appended", got)
	}
	if ws["sub/a.t"] != "a" {
		t.Errorf("workspace = %v, want sub/a.t kept", ws)
	}
	if got := res.Workspace["run.sh"].Mode; got != 0o755 {
		t.Errorf("run.sh mode = %o, want 755 kept", got)
	}
	if got := res.Workspace["link"].Link; got != "sub/a.t" {
		t.Errorf("link = %+v, want a link to sub/a.t kept", res.Workspace["link"])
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
	if !strings.Contains(res.Stdout, "SSH_HIDDEN") {
		t.Errorf("stdout = %q, want the host's ~/.ssh not to exist in the VM", res.Stdout)
	}
	// What the agent wrote outside the workspace stays in the VM.
	for _, p := range []string{filepath.Join(os.TempDir(), h.escape), "/tmp/" + h.escape, filepath.Join(home, h.escape)} {
		if _, err := os.Stat(p); err == nil {
			os.Remove(p)
			t.Errorf("%s exists on the host after the agent wrote it in the VM", p)
		}
	}
	if vmExists(t, name) {
		t.Errorf("sandbox %s still exists after the run", name)
	}
}

func TestIntegrationSandboxTimeout(t *testing.T) {
	requireIntegration(t)
	h := alpineHarness{ClaudeCode: NewClaudeCode()}
	snap, err := (&Snapshots{Exec: OSExecutor{}, Out: os.Stderr}).Ensure(context.Background(), h, Toolchain{})
	if err != nil {
		t.Fatal(err)
	}

	name := UniqueName()
	sb := &Msb{exec: OSExecutor{}, timeout: 20 * time.Second, newName: func() string { return name }}
	start := time.Now()
	_, err = sb.Run(context.Background(), Job{
		Snapshot:      snap,
		User:          h.User(),
		Files:         map[string]File{"/work/x": Text([]byte("x"))},
		CopyWorkspace: true,
		Command:       []string{"sleep", "300"},
	})
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("Run() error = %v, want %v", err, ErrTimeout)
	}
	if took := time.Since(start); took > time.Minute {
		t.Errorf("Run() took %v, want it to stop soon after the 20s timeout", took)
	}
	if vmExists(t, name) {
		t.Errorf("sandbox %s still exists after the timeout", name)
	}
}

// TestIntegrationToolchainAndBundle builds a snapshot with a toolchain step,
// then clones a git bundle in a VM of a set size.
func TestIntegrationToolchainAndBundle(t *testing.T) {
	requireIntegration(t)
	repo := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "work"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "first"},
		{"branch", "main"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "second"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	bundle := filepath.Join(t.TempDir(), "repo.bundle")
	if out, err := exec.Command("git", "-C", repo, "bundle", "create", bundle, "--all").CombinedOutput(); err != nil {
		t.Fatalf("git bundle: %v\n%s", err, out)
	}

	h := alpineHarness{ClaudeCode: NewClaudeCode()}
	tc := Toolchain{Install: []string{"apk add --no-cache git"}, Memory: "1G", CPUs: 2}
	snap, err := (&Snapshots{Exec: OSExecutor{}, Out: os.Stderr}).Ensure(context.Background(), h, tc)
	if err != nil {
		t.Fatal(err)
	}
	name := UniqueName()
	sb := &Msb{exec: OSExecutor{}, timeout: 2 * time.Minute, newName: func() string { return name }}
	res, err := sb.Run(context.Background(), Job{
		Snapshot: snap,
		User:     h.User(),
		Home:     h.Home(),
		Bundle:   bundle,
		Memory:   tc.Memory,
		CPUs:     tc.CPUs,
		Command: []string{"sh", "-c", `git log --format=%s HEAD
git rev-list --count main..HEAD
nproc
awk '/MemTotal/ {print ($2 > 900000) ? "MEM_SET" : "MEM_DEFAULT"}' /proc/meminfo`},
	})
	if err != nil {
		t.Fatalf("Run() error = %v\nstderr: %s", err, res.Stderr)
	}
	for _, want := range []string{"second\nfirst", "\n1\n", "\n2\n", "MEM_SET"} {
		if !strings.Contains(res.Stdout, want) {
			t.Errorf("stdout = %q, want %q", res.Stdout, want)
		}
	}
	if vmExists(t, name) {
		t.Errorf("VM %s still exists after Run()", name)
	}
}
