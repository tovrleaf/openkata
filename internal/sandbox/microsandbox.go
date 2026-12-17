package sandbox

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
	// Files maps guest paths to files. They are packed into one tar.
	Files map[string]File
	// CopyWorkspace copies /work out after the run.
	CopyWorkspace bool
	Command       []string
	// Domains the VM may reach, besides DNS.
	Domains []string
	Secrets []Secret
	// Bundle is a host path to a git bundle. The job's user clones it into
	// /work before the command, with a local main branch. Leave Files
	// under /work empty when it is set.
	Bundle string
	// Memory and CPUs size the VM, as in Toolchain.
	Memory string
	CPUs   int
}

// Result is what a job printed and left in its workdir.
type Result struct {
	Stdout, Stderr string
	ExitCode       int
	// Workspace maps paths relative to /work to files, with their modes
	// and links.
	Workspace map[string]File
}

// Executor runs a host command. Tests replace it to record calls.
type Executor interface {
	Run(ctx context.Context, env []string, stdin io.Reader, name string, args ...string) (stdout, stderr []byte, err error)
}

type OSExecutor struct{}

func (OSExecutor) Run(ctx context.Context, env []string, stdin io.Reader, name string, args ...string) ([]byte, []byte, error) {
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

// ErrTimeout means a job ran longer than its timeout.
var ErrTimeout = errors.New("timed out")

// bundlePath is where a job's git bundle goes in the VM. The clone of it
// names branches origin/<name>, so the job also gets a local main for
// checks that compare with main.
const bundlePath = "/tmp/repo.bundle"

// Msb runs jobs with the microsandbox CLI.
type Msb struct {
	exec    Executor
	timeout time.Duration
	// newName returns a unique sandbox name. Tests replace it.
	newName func() string
}

func NewMsb(timeout time.Duration) *Msb {
	return &Msb{exec: OSExecutor{}, timeout: timeout, newName: UniqueName}
}

// NewNamedMsb is NewMsb with VMs named prefix and a random suffix, so
// RemoveNamed can find the ones a killed process left.
func NewNamedMsb(timeout time.Duration, prefix string) *Msb {
	return &Msb{exec: OSExecutor{}, timeout: timeout, newName: func() string { return prefix + randomSuffix() }}
}

func UniqueName() string {
	return Prefix + "run-" + randomSuffix()
}

func randomSuffix() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// RemoveNamed removes the VMs whose names start with prefix, and
// returns how many it removed.
func RemoveNamed(ctx context.Context, x Executor, prefix string) (int, error) {
	out, stderr, err := x.Run(ctx, MsbEnv(nil), nil, "msb", "list", "--quiet")
	if err != nil {
		return 0, fmt.Errorf("msb list: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	n := 0
	for _, name := range strings.Fields(string(out)) {
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		if _, stderr, err := x.Run(ctx, MsbEnv(nil), nil, "msb", "rm", "--force", name); err != nil {
			return n, fmt.Errorf("msb rm %s: %w: %s", name, err, strings.TrimSpace(string(stderr)))
		}
		n++
	}
	return n, nil
}

// Run starts a VM from the job's snapshot, copies the files in, runs the
// command, copies the workdir out and removes the VM. The VM is removed
// even after an error or a timeout. Secrets reach only the msb run
// process, through its environment, and are redacted from all output.
func (m *Msb) Run(ctx context.Context, job Job) (Result, error) {
	var res Result
	name := m.newName()

	tmp, err := os.MkdirTemp("", Prefix+"job-*")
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
		m.msb(rmCtx, job, MsbEnv(nil), "rm", "--force", name)
	}()
	if err := m.msb(ctx, job, MsbEnv(job.Secrets), m.runArgs(name, job)...); err != nil {
		return Result{}, fmt.Errorf("starting sandbox: %w", m.timedOut(ctx, err))
	}

	if err := m.msb(ctx, job, MsbEnv(nil), "copy", "-q", inTar, name+":/tmp/job.tar"); err != nil {
		return Result{}, fmt.Errorf("copying job files: %w", m.timedOut(ctx, err))
	}
	if job.Bundle != "" {
		if err := m.msb(ctx, job, MsbEnv(nil), "copy", "-q", job.Bundle, name+":"+bundlePath); err != nil {
			return Result{}, fmt.Errorf("copying git bundle: %w", m.timedOut(ctx, err))
		}
	}
	setup := "tar -C / -xf /tmp/job.tar && rm /tmp/job.tar && mkdir -p " + WorkDir + " " + JobDir +
		" && chown -R " + job.User + ": " + WorkDir + " " + JobDir
	if job.Home != "" {
		setup += " " + job.Home
	}
	if job.Bundle != "" {
		setup += " && chmod a+r " + bundlePath
	}
	if err := m.msb(ctx, job, MsbEnv(nil), "exec", "--no-tty", "--no-stdin", name, "--", "sh", "-c", setup); err != nil {
		return Result{}, fmt.Errorf("unpacking job files: %w", m.timedOut(ctx, err))
	}
	if job.Bundle != "" {
		clone := "git clone -q " + bundlePath + " " + WorkDir + " && cd " + WorkDir +
			" && (git show-ref -q --verify refs/heads/main || git branch -q main origin/main)"
		if err := m.msb(ctx, job, MsbEnv(nil), "exec", "--no-tty", "--no-stdin", "-u", job.User, name, "--",
			"sh", "-c", clone); err != nil {
			return Result{}, fmt.Errorf("cloning git bundle: %w", m.timedOut(ctx, err))
		}
	}

	args := []string{"exec", "--no-tty", "--no-stdin", "-u", job.User, "-w", WorkDir, name, "--"}
	stdout, stderr, runErr := m.exec.Run(ctx, MsbEnv(nil), nil, "msb", append(args, job.Command...)...)
	res.Stdout = Redact(string(stdout), job.Secrets)
	res.Stderr = Redact(string(stderr), job.Secrets)
	if ctx.Err() != nil {
		return res, fmt.Errorf("%w after %s", ErrTimeout, m.timeout)
	}
	var exitErr *exec.ExitError
	switch {
	case errors.As(runErr, &exitErr):
		res.ExitCode = exitErr.ExitCode()
	case runErr != nil:
		return res, fmt.Errorf("running command: %w", runErr)
	}

	if !job.CopyWorkspace {
		return res, nil
	}
	if err := m.msb(ctx, job, MsbEnv(nil), "exec", "--no-tty", "--no-stdin", name, "--",
		"tar", "-C", WorkDir, "-cf", "/tmp/out.tar", "."); err != nil {
		return res, fmt.Errorf("packing workspace: %w", m.timedOut(ctx, err))
	}
	outTar := filepath.Join(tmp, "out.tar")
	if err := m.msb(ctx, job, MsbEnv(nil), "copy", "-q", name+":/tmp/out.tar", outTar); err != nil {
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

func (m *Msb) runArgs(name string, job Job) []string {
	rules := []string{"allow@dns"}
	for _, d := range job.Domains {
		rules = append(rules, "allow@"+d)
	}
	secs := int(m.timeout.Seconds())
	args := []string{"run", "-q", "-d", "--from-snapshot", job.Snapshot, "--name", name,
		"--net-default", "deny", "--net-rule", strings.Join(rules, ","),
		// msb 0.8.5 lets an allowed HTTPS domain through only when its TLS
		// proxy is on. A secret turns it on too, but a job may have none.
		"--tls-intercept",
		// A second guard: the VM stops itself shortly after the timeout.
		"--max-duration", fmt.Sprintf("%ds", secs+60)}
	if job.Memory != "" {
		args = append(args, "--memory", job.Memory)
	}
	if job.CPUs > 0 {
		args = append(args, "--cpus", fmt.Sprint(job.CPUs))
	}
	for _, s := range job.Secrets {
		args = append(args, "--secret", s.Env+"@"+strings.Join(s.Hosts, ","))
	}
	return append(args, "--", "sleep", fmt.Sprint(secs+60))
}

// msb runs one msb command and returns its output in the error if it fails.
func (m *Msb) msb(ctx context.Context, job Job, env []string, args ...string) error {
	stdout, stderr, err := m.exec.Run(ctx, env, nil, "msb", args...)
	if err != nil {
		out := strings.TrimSpace(string(stderr) + "\n" + string(stdout))
		return fmt.Errorf("msb %s: %w: %s", args[0], err, Redact(out, job.Secrets))
	}
	return nil
}

// timedOut reports a timeout instead of the error it caused.
func (m *Msb) timedOut(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%w after %s", ErrTimeout, m.timeout)
	}
	return err
}

// MsbEnv is the environment of an msb process: what msb needs from the
// host, and the value of each secret. Nothing else from the host leaks in.
func MsbEnv(secrets []Secret) []string {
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

// CheckMsb reports whether the msb CLI is installed.
func CheckMsb() error {
	if _, err := exec.LookPath("msb"); err != nil {
		return errors.New("msb not found in PATH. Install microsandbox: " +
			"brew install superradcompany/tap/microsandbox (see https://microsandbox.dev)")
	}
	return nil
}
