package sandbox

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"time"
)

// SnapshotName names a harness's snapshot after a hash of what goes into
// it, so changing the image, the user or an install step makes a new one.
func SnapshotName(h Harness) string {
	sum := sha256.New()
	// Each part is prefixed with its length, so parts cannot run together.
	for _, part := range append([]string{h.Image(), h.User()}, h.Install()...) {
		fmt.Fprintf(sum, "%d:%s", len(part), part)
	}
	return "okeval-" + h.Name() + "-" + hex.EncodeToString(sum.Sum(nil))[:12]
}

// Snapshots builds and finds the cached snapshot of a harness.
type Snapshots struct {
	Exec Executor
	// Out is told when a snapshot is built.
	Out io.Writer
}

// snapshotBuildTimeout bounds building one snapshot.
const snapshotBuildTimeout = 20 * time.Minute

// Ensure returns the name of h's snapshot, building it first if it does
// not exist. Call it before scenarios run in parallel, so no two runs
// build the same snapshot at once.
func (s *Snapshots) Ensure(ctx context.Context, h Harness) (string, error) {
	name := SnapshotName(h)
	env := MsbEnv(nil)
	if _, _, err := s.Exec.Run(ctx, env, nil, "msb", "snapshot", "inspect", name); err == nil {
		return name, nil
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

	for _, step := range h.Install() {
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

func (s *Snapshots) msb(ctx context.Context, args ...string) error {
	stdout, stderr, err := s.Exec.Run(ctx, MsbEnv(nil), nil, "msb", args...)
	if err != nil {
		out := strings.TrimSpace(string(stdout) + "\n" + string(stderr))
		return fmt.Errorf("msb %s: %w\n%s", strings.Join(args[:min(2, len(args))], " "), err, out)
	}
	return nil
}
