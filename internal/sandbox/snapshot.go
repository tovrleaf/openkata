package sandbox

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// The names of the snapshots openkata builds start with Prefix. Those of
// the old eval runner start with oldPrefix.
const (
	Prefix    = "openkata-"
	oldPrefix = "okeval-"
)

// Ours reports whether openkata, or its old eval runner, built the
// snapshot of that name.
func Ours(name string) bool {
	return strings.HasPrefix(name, Prefix) || strings.HasPrefix(name, oldPrefix)
}

// Toolchain is what a repository's builds need on top of a harness: install
// steps run as root after the harness's, and the domains its builds reach.
// Memory and CPUs size each VM that runs a job.
type Toolchain struct {
	Install []string
	Domains []string
	// Memory is a size such as "4G". Empty keeps msb's default.
	Memory string
	// CPUs is the number of virtual CPUs. Zero keeps msb's default.
	CPUs int
}

// SnapshotName names a snapshot after a hash of what goes into it, so
// changing the image, the user or an install step makes a new one. An
// empty toolchain gives the harness's name alone.
func SnapshotName(h Harness, tc Toolchain) string {
	sum := sha256.New()
	parts := append([]string{h.Image(), h.User()}, h.Install()...)
	if len(tc.Install) > 0 {
		parts = append(append(parts, "toolchain"), tc.Install...)
	}
	// Each part is prefixed with its length, so parts cannot run together.
	for _, part := range parts {
		fmt.Fprintf(sum, "%d:%s", len(part), part)
	}
	return Prefix + h.Name() + "-" + hex.EncodeToString(sum.Sum(nil))[:12]
}

// Snapshots builds, finds and removes the cached snapshots of harnesses.
type Snapshots struct {
	Exec Executor
	// Out is told when a snapshot is built, or when Ensure waits for
	// another process to build it.
	Out io.Writer
	// LockDir holds the build locks. Empty means the system's temporary
	// folder.
	LockDir string
}

// snapshotBuildTimeout bounds building one snapshot.
const snapshotBuildTimeout = 20 * time.Minute

// List returns the names of the local snapshots.
func (s *Snapshots) List(ctx context.Context) ([]string, error) {
	stdout, stderr, err := s.Exec.Run(ctx, MsbEnv(nil), nil, "msb", "snapshot", "list", "--quiet")
	if err != nil {
		return nil, fmt.Errorf("msb snapshot list: %w\n%s", err, strings.TrimSpace(string(stderr)))
	}
	return strings.Fields(string(stdout)), nil
}

// Remove removes a snapshot. msb refuses one that a running VM uses.
func (s *Snapshots) Remove(ctx context.Context, name string) error {
	return s.msb(ctx, "snapshot", "remove", "--all", "--quiet", name)
}

func (s *Snapshots) exists(ctx context.Context, name string) (bool, error) {
	names, err := s.List(ctx)
	return slices.Contains(names, name), err
}

// Ensure returns the name of the snapshot of h with tc, building it first
// if it does not exist. A lock lets one process build it while the others
// wait. Call it before jobs run in parallel.
func (s *Snapshots) Ensure(ctx context.Context, h Harness, tc Toolchain) (string, error) {
	name := SnapshotName(h, tc)
	env := MsbEnv(nil)
	if ok, err := s.exists(ctx, name); err != nil || ok {
		return name, err
	}
	unlock, err := s.lock(ctx, name)
	if err != nil {
		return "", err
	}
	defer unlock()
	// Another process may have built it while this one waited.
	if ok, err := s.exists(ctx, name); err != nil || ok {
		return name, err
	}

	fmt.Fprintf(s.Out, "Building snapshot %s for %s from %s. This happens once.\n", name, h.Name(), h.Image())
	ctx, cancel := context.WithTimeout(ctx, snapshotBuildTimeout)
	defer cancel()

	build := name + "-build"
	if err := s.msb(ctx, "create", "-q", "--replace", "--name", build, h.Image()); err != nil {
		return "", err
	}
	defer func() {
		rmCtx, rmCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer rmCancel()
		s.Exec.Run(rmCtx, env, nil, "msb", "rm", "--force", build)
	}()

	for _, step := range append(slices.Clone(h.Install()), tc.Install...) {
		if err := s.msb(ctx, "exec", "--no-tty", "--no-stdin", build, "--", "sh", "-c", step); err != nil {
			return "", fmt.Errorf("install step %q: %w", step, err)
		}
	}
	if err := s.msb(ctx, "stop", build); err != nil {
		return "", err
	}
	if err := s.msb(ctx, "snapshot", "create", "--sandbox", build, "--name", "ready", name); err != nil {
		return "", err
	}
	fmt.Fprintf(s.Out, "Built snapshot %s.\n", name)
	return name, nil
}

// lock takes the build lock of the snapshot name, waiting until ctx ends.
// The lock is an flock on a file, so the system frees it when a process
// dies.
func (s *Snapshots) lock(ctx context.Context, name string) (func(), error) {
	dir := s.LockDir
	if dir == "" {
		dir = os.TempDir()
	}
	f, err := os.OpenFile(filepath.Join(dir, name+".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	told := false
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() { f.Close() }, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			f.Close()
			return nil, fmt.Errorf("locking the build of snapshot %s: %w", name, err)
		}
		if !told {
			fmt.Fprintf(s.Out, "Waiting for another process to build snapshot %s.\n", name)
			told = true
		}
		select {
		case <-ctx.Done():
			f.Close()
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

func (s *Snapshots) msb(ctx context.Context, args ...string) error {
	stdout, stderr, err := s.Exec.Run(ctx, MsbEnv(nil), nil, "msb", args...)
	if err != nil {
		out := strings.TrimSpace(string(stdout) + "\n" + string(stderr))
		return fmt.Errorf("msb %s: %w\n%s", strings.Join(args[:min(2, len(args))], " "), err, out)
	}
	return nil
}
