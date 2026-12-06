package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Sandbox runs one job in a fresh VM and removes it.
type Sandbox interface {
	Run(ctx context.Context, job Job) (Result, error)
}

// Job is one command to run in a fresh VM.
type Job struct {
	// Snapshot is the cached snapshot of the harness.
	Snapshot string
	// User runs the command.
	User string
	// Home is the user's home folder, given to the user after unpacking.
	Home string
	// Files maps guest paths to contents. They are packed into one tar.
	Files map[string][]byte
	// Workdir is copied out after the run. "" copies nothing.
	Workdir string
	Command []string
	// Domains the VM may reach, besides DNS.
	Domains []string
	Secrets []Secret
}

// Result is what a job printed and left in its workdir.
type Result struct {
	Stdout, Stderr string
	ExitCode       int
	// Workspace maps paths relative to Workdir to contents.
	Workspace map[string]string
}

// Executor runs a host command. Tests replace it to record calls.
type Executor interface {
	Run(ctx context.Context, env []string, stdin io.Reader, name string, args ...string) (stdout, stderr []byte, err error)
}

type osExecutor struct{}

func (osExecutor) Run(ctx context.Context, env []string, stdin io.Reader, name string, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = env
	cmd.Stdin = stdin
	cmd.WaitDelay = 5 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

// errTimeout means a job ran longer than its timeout.
var errTimeout = errors.New("timed out")

// msbSandbox runs jobs with the microsandbox CLI.
type msbSandbox struct {
	exec    Executor
	timeout time.Duration
	// newName returns a unique sandbox name. Tests replace it.
	newName func() string
}

func newMsbSandbox(timeout time.Duration) *msbSandbox {
	return &msbSandbox{exec: osExecutor{}, timeout: timeout, newName: uniqueSandboxName}
}

func uniqueSandboxName() string {
	b := make([]byte, 6)
	rand.Read(b)
	return "okeval-run-" + hex.EncodeToString(b)
}

// Run starts a VM from the job's snapshot, copies the files in, runs the
// command, copies the workdir out and removes the VM. The VM is removed
// even after an error or a timeout. Secrets reach only the msb run
// process, through its environment, and are redacted from all output.
func (m *msbSandbox) Run(ctx context.Context, job Job) (Result, error) {
	var res Result
	name := m.newName()

	tmp, err := os.MkdirTemp("", "okeval-job-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(tmp)

	jobTar, err := packFiles(job.Files)
	if err != nil {
		return Result{}, err
	}
	inTar := filepath.Join(tmp, "job.tar")
	if err := os.WriteFile(inTar, jobTar, 0o600); err != nil {
		return Result{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()

	// Registered before the VM starts, so a VM that msb run created
	// before failing or timing out is removed too. Removing a VM that
	// does not exist does no harm. A fresh context, so the VM goes even
	// after a timeout.
	defer func() {
		rmCtx, rmCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer rmCancel()
		m.msb(rmCtx, job, msbEnv(nil), "rm", "--force", name)
	}()
	if err := m.msb(ctx, job, msbEnv(job.Secrets), m.runArgs(name, job)...); err != nil {
		return Result{}, fmt.Errorf("starting sandbox: %w", m.timedOut(ctx, err))
	}

	if err := m.msb(ctx, job, msbEnv(nil), "copy", "-q", inTar, name+":/tmp/job.tar"); err != nil {
		return Result{}, fmt.Errorf("copying job files: %w", m.timedOut(ctx, err))
	}
	setup := "tar -C / -xf /tmp/job.tar && rm /tmp/job.tar && mkdir -p " + workDir + " " + jobDir +
		" && chown -R " + job.User + ": " + workDir + " " + jobDir
	if job.Home != "" {
		setup += " " + job.Home
	}
	if err := m.msb(ctx, job, msbEnv(nil), "exec", "--no-tty", "--no-stdin", name, "--", "sh", "-c", setup); err != nil {
		return Result{}, fmt.Errorf("unpacking job files: %w", m.timedOut(ctx, err))
	}

	args := []string{"exec", "--no-tty", "--no-stdin", "-u", job.User, "-w", workDir, name, "--"}
	stdout, stderr, runErr := m.exec.Run(ctx, msbEnv(nil), nil, "msb", append(args, job.Command...)...)
	res.Stdout = redact(string(stdout), job.Secrets)
	res.Stderr = redact(string(stderr), job.Secrets)
	if ctx.Err() != nil {
		return res, fmt.Errorf("%w after %s", errTimeout, m.timeout)
	}
	var exitErr *exec.ExitError
	switch {
	case errors.As(runErr, &exitErr):
		res.ExitCode = exitErr.ExitCode()
	case runErr != nil:
		return res, fmt.Errorf("running command: %w", runErr)
	}

	if job.Workdir == "" {
		return res, nil
	}
	if err := m.msb(ctx, job, msbEnv(nil), "exec", "--no-tty", "--no-stdin", name, "--",
		"tar", "-C", job.Workdir, "-cf", "/tmp/out.tar", "."); err != nil {
		return res, fmt.Errorf("packing workspace: %w", m.timedOut(ctx, err))
	}
	outTar := filepath.Join(tmp, "out.tar")
	if err := m.msb(ctx, job, msbEnv(nil), "copy", "-q", name+":/tmp/out.tar", outTar); err != nil {
		return res, fmt.Errorf("copying workspace out: %w", m.timedOut(ctx, err))
	}
	data, err := os.ReadFile(outTar)
	if err != nil {
		return res, err
	}
	if res.Workspace, err = unpackWorkspace(data); err != nil {
		return res, err
	}
	return res, nil
}

func (m *msbSandbox) runArgs(name string, job Job) []string {
	rules := []string{"allow@dns"}
	for _, d := range job.Domains {
		rules = append(rules, "allow@"+d)
	}
	secs := int(m.timeout.Seconds())
	args := []string{"run", "-q", "-d", "--from-snapshot", job.Snapshot, "--name", name,
		"--net-default", "deny", "--net-rule", strings.Join(rules, ","),
		// A second guard: the VM stops itself shortly after the timeout.
		"--max-duration", fmt.Sprintf("%ds", secs+60)}
	for _, s := range job.Secrets {
		args = append(args, "--secret", s.Env+"@"+strings.Join(s.Hosts, ","))
	}
	return append(args, "--", "sleep", fmt.Sprint(secs+60))
}

// msb runs one msb command and returns its output in the error if it fails.
func (m *msbSandbox) msb(ctx context.Context, job Job, env []string, args ...string) error {
	stdout, stderr, err := m.exec.Run(ctx, env, nil, "msb", args...)
	if err != nil {
		out := strings.TrimSpace(string(stderr) + "\n" + string(stdout))
		return fmt.Errorf("msb %s: %w: %s", args[0], err, redact(out, job.Secrets))
	}
	return nil
}

// timedOut reports a timeout instead of the error it caused.
func (m *msbSandbox) timedOut(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%w after %s", errTimeout, m.timeout)
	}
	return err
}

// msbEnv is the environment of an msb process: what msb needs from the
// host, and the value of each secret. Nothing else from the host leaks in.
func msbEnv(secrets []Secret) []string {
	var env []string
	for _, k := range []string{"PATH", "HOME", "USER", "TMPDIR", "MSB_HOME"} {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	for _, s := range secrets {
		env = append(env, s.Env+"="+s.Value)
	}
	return env
}

// checkMsb reports whether the msb CLI is installed.
func checkMsb() error {
	if _, err := exec.LookPath("msb"); err != nil {
		return errors.New("msb not found in PATH. Install microsandbox: " +
			"brew install superradcompany/tap/microsandbox (see https://microsandbox.dev)")
	}
	return nil
}
