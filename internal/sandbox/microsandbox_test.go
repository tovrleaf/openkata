package sandbox

import (
	"context"
	"errors"
	"io"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type msbCall struct {
	env  []string
	args []string
}

// fakeMsb records msb calls and plays a VM.
type fakeMsb struct {
	mu    sync.Mutex
	calls []msbCall
	// stdout and stderr of the job's command.
	stdout, stderr string
	// exitCode of the job's command.
	exitCode int
	// failOn makes the first call whose args start with it fail.
	failOn []string
	// hang makes the job's command wait until its context ends.
	hang bool
	// hangRun makes msb run wait until its context ends.
	hangRun bool
	// workspace is the tar the VM returns for its workdir.
	workspace []byte
}

func (f *fakeMsb) Run(ctx context.Context, env []string, _ io.Reader, name string, args ...string) ([]byte, []byte, error) {
	f.mu.Lock()
	f.calls = append(f.calls, msbCall{env: env, args: args})
	f.mu.Unlock()
	if name != "msb" {
		return nil, nil, errors.New("not msb: " + name)
	}
	if len(f.failOn) > 0 && len(args) >= len(f.failOn) && slices.Equal(args[:len(f.failOn)], f.failOn) {
		return nil, []byte("boom"), errors.New("exit status 1")
	}
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	if f.hangRun && args[0] == "run" {
		<-ctx.Done()
		return nil, nil, ctx.Err()
	}
	switch {
	case args[0] == "exec" && slices.Contains(args, "-u"):
		if f.hang {
			<-ctx.Done()
			return []byte("partial"), nil, ctx.Err()
		}
		var err error
		if f.exitCode != 0 {
			err = exitError(f.exitCode)
		}
		return []byte(f.stdout), []byte(f.stderr), err
	case args[0] == "list":
		return []byte(f.stdout), nil, nil
	case args[0] == "copy" && strings.Contains(args[2], ":"): // copying out
		return nil, nil, os.WriteFile(args[3], f.workspace, 0o600)
	}
	return nil, nil, nil
}

// exitError makes a real *exec.ExitError with the given code.
func exitError(code int) error {
	return exec.Command("sh", "-c", "exit "+string(rune('0'+code))).Run()
}

func (f *fakeMsb) subcommands() []string {
	var subs []string
	for _, c := range f.calls {
		subs = append(subs, c.args[0])
	}
	return subs
}

func testJob() Job {
	return Job{
		Snapshot: "openkata-test-abc",
		User:     "node",
		Home:     "/home/node",
		Files: map[string]File{
			"/job/prompt.md": Text([]byte("SECRET PROMPT TEXT")),
			"/work/in.md":    Text([]byte("input")),
		},
		CopyWorkspace: true,
		Command:       []string{"sh", "-c", "agent < /job/prompt.md"},
		Domains:       []string{"api.example.com", "auth.example.com"},
		Secrets:       []Secret{{Env: "TEST_TOKEN", Hosts: []string{"api.example.com"}, Value: "tok-s3cret"}},
	}
}

func newTestSandbox(f *fakeMsb, timeout time.Duration) *Msb {
	return &Msb{exec: f, timeout: timeout, newName: func() string { return "vm1" }}
}

func TestMsbRunSequence(t *testing.T) {
	ws, err := packFiles(map[string]File{"/x/in.md": Text([]byte("changed"))})
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeMsb{stdout: "done", stderr: "warn", workspace: ws}
	res, err := newTestSandbox(f, time.Minute).Run(context.Background(), testJob())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	want := []string{"run", "copy", "exec", "exec", "exec", "copy", "rm"}
	if got := f.subcommands(); !slices.Equal(got, want) {
		t.Errorf("msb calls = %v, want %v", got, want)
	}
	if res.Stdout != "done" || res.Stderr != "warn" || res.ExitCode != 0 {
		t.Errorf("Run() = %+v, want stdout done, stderr warn, exit 0", res)
	}
	if want := map[string]string{"x/in.md": "changed"}; !maps.Equal(Contents(res.Workspace), want) {
		t.Errorf("Run().Workspace = %v, want %v", res.Workspace, want)
	}

	run := strings.Join(f.calls[0].args, " ")
	for _, part := range []string{
		"--from-snapshot openkata-test-abc", "--name vm1", "--net-default deny",
		"--net-rule allow@dns,allow@api.example.com,allow@auth.example.com",
		"--secret TEST_TOKEN@api.example.com",
	} {
		if !strings.Contains(run, part) {
			t.Errorf("msb run args = %q, want %q", run, part)
		}
	}
	agent := strings.Join(f.calls[3].args, " ")
	if !strings.Contains(agent, "-u node -w /work vm1 -- sh -c agent < /job/prompt.md") {
		t.Errorf("command call = %q, want it as node in /work", agent)
	}
	if rm := f.calls[len(f.calls)-1].args; !slices.Equal(rm, []string{"rm", "--force", "vm1"}) {
		t.Errorf("last call = %v, want rm --force vm1", rm)
	}
}

func TestMsbRunArgsTLSAndSize(t *testing.T) {
	f := &fakeMsb{}
	job := testJob()
	job.CopyWorkspace = false
	job.Secrets = nil
	if _, err := newTestSandbox(f, time.Minute).Run(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	run := strings.Join(f.calls[0].args, " ")
	// Without a secret, only --tls-intercept lets allowed domains through.
	if !strings.Contains(run, "--tls-intercept") {
		t.Errorf("msb run args = %q, want --tls-intercept", run)
	}
	if strings.Contains(run, "--memory") || strings.Contains(run, "--cpus") {
		t.Errorf("msb run args = %q, want msb's default size when none is set", run)
	}

	f = &fakeMsb{}
	job.Memory, job.CPUs = "4G", 4
	if _, err := newTestSandbox(f, time.Minute).Run(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	if run := strings.Join(f.calls[0].args, " "); !strings.Contains(run, "--memory 4G --cpus 4") {
		t.Errorf("msb run args = %q, want --memory 4G --cpus 4", run)
	}
}

func TestMsbClonesBundle(t *testing.T) {
	f := &fakeMsb{}
	job := testJob()
	job.CopyWorkspace = false
	job.Files = map[string]File{"/job/prompt.md": Text([]byte("p"))}
	job.Bundle = "/host/repo.bundle"
	if _, err := newTestSandbox(f, time.Minute).Run(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	var calls []string
	for _, c := range f.calls {
		calls = append(calls, strings.Join(c.args, " "))
	}
	want := []string{"run", "copy", "copy", "exec", "exec", "exec", "rm"}
	if got := f.subcommands(); !slices.Equal(got, want) {
		t.Fatalf("msb calls = %v, want %v", got, want)
	}
	if calls[2] != "copy -q /host/repo.bundle vm1:/tmp/repo.bundle" {
		t.Errorf("call 3 = %q, want the bundle copied in", calls[2])
	}
	if !strings.HasSuffix(calls[3], "&& chmod a+r /tmp/repo.bundle") || strings.Contains(calls[3], "-u ") {
		t.Errorf("setup = %q, want root to make the bundle readable", calls[3])
	}
	clone := calls[4]
	for _, part := range []string{"-u node", "git clone -q /tmp/repo.bundle /work", "git branch -q main origin/main"} {
		if !strings.Contains(clone, part) {
			t.Errorf("clone call = %q, want %q", clone, part)
		}
	}
	if !strings.Contains(calls[5], "agent < /job/prompt.md") {
		t.Errorf("call 6 = %q, want the command after the clone", calls[5])
	}
}

func TestMsbSecretOnlyInRunEnv(t *testing.T) {
	f := &fakeMsb{}
	job := testJob()
	job.CopyWorkspace = false
	if _, err := newTestSandbox(f, time.Minute).Run(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	for i, c := range f.calls {
		for _, a := range c.args {
			if strings.Contains(a, "tok-s3cret") {
				t.Errorf("call %d arg %q holds the secret", i, a)
			}
			if strings.Contains(a, "SECRET PROMPT TEXT") {
				t.Errorf("call %d arg %q holds the prompt", i, a)
			}
		}
		hasSecret := slices.Contains(c.env, "TEST_TOKEN=tok-s3cret")
		if isRun := c.args[0] == "run"; hasSecret != isRun {
			t.Errorf("call %v: secret in env = %v, want %v", c.args[0], hasSecret, isRun)
		}
	}
}

func TestMsbRemovesVMOnFailure(t *testing.T) {
	tests := []struct {
		name    string
		f       *fakeMsb
		timeout time.Duration
		wantErr error
	}{
		{"copy fails", &fakeMsb{failOn: []string{"copy"}}, time.Minute, nil},
		{"unpack fails", &fakeMsb{failOn: []string{"exec", "--no-tty", "--no-stdin", "vm1"}}, time.Minute, nil},
		{"timeout", &fakeMsb{hang: true}, 50 * time.Millisecond, ErrTimeout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newTestSandbox(tt.f, tt.timeout).Run(context.Background(), testJob())
			if err == nil {
				t.Fatal("Run() error = nil, want an error")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("Run() error = %v, want %v", err, tt.wantErr)
			}
			last := tt.f.calls[len(tt.f.calls)-1].args
			if !slices.Equal(last, []string{"rm", "--force", "vm1"}) {
				t.Errorf("last call = %v, want rm --force vm1", last)
			}
		})
	}
}

func TestMsbRemovesVMWhenStartFails(t *testing.T) {
	tests := []struct {
		name    string
		f       *fakeMsb
		wantErr error
	}{
		{"run fails", &fakeMsb{failOn: []string{"run"}}, nil},
		{"run times out", &fakeMsb{hangRun: true}, ErrTimeout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newTestSandbox(tt.f, 50*time.Millisecond).Run(context.Background(), testJob())
			if err == nil {
				t.Fatal("Run() error = nil, want an error")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("Run() error = %v, want %v", err, tt.wantErr)
			}
			if got := tt.f.subcommands(); !slices.Equal(got, []string{"run", "rm"}) {
				t.Errorf("msb calls = %v, want run then rm", got)
			}
		})
	}
}

func TestMsbExitCode(t *testing.T) {
	f := &fakeMsb{exitCode: 3}
	job := testJob()
	job.CopyWorkspace = false
	res, err := newTestSandbox(f, time.Minute).Run(context.Background(), job)
	if err != nil {
		t.Fatalf("Run() error = %v, want nil for a command that fails", err)
	}
	if res.ExitCode != 3 {
		t.Errorf("Run().ExitCode = %d, want 3", res.ExitCode)
	}
}

func TestMsbRedactsOutput(t *testing.T) {
	f := &fakeMsb{stdout: "token is tok-s3cret", stderr: "tok-s3cret!"}
	job := testJob()
	job.CopyWorkspace = false
	res, err := newTestSandbox(f, time.Minute).Run(context.Background(), job)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(res.Stdout+res.Stderr, "tok-s3cret") {
		t.Errorf("Run() output = %q / %q, want the secret redacted", res.Stdout, res.Stderr)
	}

	// An msb error that echoes the secret.
	f2 := &errEchoMsb{secret: "tok-s3cret"}
	_, err = (&Msb{exec: f2, timeout: time.Minute, newName: func() string { return "vm1" }}).Run(context.Background(), job)
	if err == nil || strings.Contains(err.Error(), "tok-s3cret") {
		t.Errorf("Run() error = %v, want an error with the secret redacted", err)
	}
}

// errEchoMsb fails msb run with the secret in its output.
type errEchoMsb struct{ secret string }

func (e *errEchoMsb) Run(_ context.Context, _ []string, _ io.Reader, _ string, args ...string) ([]byte, []byte, error) {
	if args[0] == "run" {
		return nil, []byte("bad value " + e.secret), errors.New("exit status 1")
	}
	return nil, nil, nil
}

func TestMsbEnvKeepsOnlyWhatMsbNeeds(t *testing.T) {
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "from-host")
	t.Setenv("MSB_HOME", "/msb")
	env := MsbEnv([]Secret{{Env: "X", Value: "v"}})
	if slices.Contains(env, "CLAUDE_CODE_OAUTH_TOKEN=from-host") {
		t.Errorf("MsbEnv() = %v, want no host variables beyond what msb needs", env)
	}
	for _, want := range []string{"MSB_HOME=/msb", "X=v"} {
		if !slices.Contains(env, want) {
			t.Errorf("MsbEnv() = %v, want %s", env, want)
		}
	}
}

func TestCheckMsb(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := CheckMsb()
	if err == nil || !strings.Contains(err.Error(), "brew install") {
		t.Errorf("CheckMsb() with no msb = %v, want how to install it", err)
	}
}

func TestMsbSetupMakesFoldersItChowns(t *testing.T) {
	f := &fakeMsb{}
	job := testJob()
	job.Files = map[string]File{"/work/x": Text([]byte("x"))} // nothing under /job
	if _, err := newTestSandbox(f, time.Minute).Run(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	setup := f.calls[2].args[len(f.calls[2].args)-1]
	if !strings.Contains(setup, "mkdir -p /work /job") {
		t.Errorf("setup = %q, want it to make /work and /job before chown", setup)
	}
}

func TestRemoveNamed(t *testing.T) {
	f := &fakeMsb{stdout: "kobo-demo-1a2b\nother\nkobo-demo-3c4d\nkobo-demolition-9\n"}
	n, err := RemoveNamed(context.Background(), f, "kobo-demo-")
	if err != nil || n != 2 {
		t.Fatalf("RemoveNamed() = %d, %v", n, err)
	}
	var removed []string
	for _, c := range f.calls {
		if c.args[0] == "rm" {
			removed = append(removed, c.args[len(c.args)-1])
		}
	}
	if strings.Join(removed, ",") != "kobo-demo-1a2b,kobo-demo-3c4d" {
		t.Errorf("removed %q", removed)
	}
}

func TestNewNamedMsb(t *testing.T) {
	m := NewNamedMsb(time.Minute, "kobo-demo-")
	if a, b := m.newName(), m.newName(); !strings.HasPrefix(a, "kobo-demo-") || a == b {
		t.Errorf("names %q and %q", a, b)
	}
}
