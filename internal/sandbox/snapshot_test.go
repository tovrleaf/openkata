package sandbox

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// fakeHarness is a Harness with fields for the parts snapshots use.
type fakeHarness struct {
	ClaudeCode
	name, image, user string
	install           []string
}

func (f *fakeHarness) Name() string      { return f.name }
func (f *fakeHarness) Image() string     { return f.image }
func (f *fakeHarness) User() string      { return f.user }
func (f *fakeHarness) Install() []string { return f.install }

func baseHarness() *fakeHarness {
	return &fakeHarness{name: "t", image: "alpine", user: "u", install: []string{"apk add a", "apk add b"}}
}

func TestSnapshotName(t *testing.T) {
	base := SnapshotName(baseHarness(), Toolchain{})
	if !strings.HasPrefix(base, "openkata-t-") || len(base) != len("openkata-t-")+12 {
		t.Errorf("SnapshotName() = %q, want openkata-t-<12 hex digits>", base)
	}
	if again := SnapshotName(baseHarness(), Toolchain{}); again != base {
		t.Errorf("SnapshotName() = %q then %q, want the same name", base, again)
	}
	changes := map[string]func(*fakeHarness){
		"image":        func(h *fakeHarness) { h.image = "alpine:3" },
		"user":         func(h *fakeHarness) { h.user = "v" },
		"install step": func(h *fakeHarness) { h.install[1] = "apk add c" },
		"step order":   func(h *fakeHarness) { h.install[0], h.install[1] = h.install[1], h.install[0] },
		"split step":   func(h *fakeHarness) { h.install = []string{"apk add a\nstep=apk add b"} },
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			h := baseHarness()
			change(h)
			if got := SnapshotName(h, Toolchain{}); got == base {
				t.Errorf("SnapshotName() after changing the %s = %q, want a new name", name, got)
			}
		})
	}
}

func TestSnapshotNameToolchain(t *testing.T) {
	// Fixed, so a change to how names are made does not go unseen: it
	// makes every machine build its snapshots again.
	if got := SnapshotName(baseHarness(), Toolchain{}); got != "openkata-t-76276b2d8312" {
		t.Errorf("SnapshotName(empty toolchain) = %q, want %q", got, "openkata-t-76276b2d8312")
	}
	base := SnapshotName(baseHarness(), Toolchain{Install: []string{"install go"}})
	if base == SnapshotName(baseHarness(), Toolchain{}) {
		t.Error("SnapshotName() with a toolchain = the name without one, want a new name")
	}
	other := SnapshotName(baseHarness(), Toolchain{Install: []string{"install go 2"}})
	if other == base {
		t.Error("SnapshotName() after changing a toolchain step = the same name, want a new one")
	}
	// Domains, memory and CPUs are not installed, so they keep the name.
	sized := Toolchain{Install: []string{"install go"}, Domains: []string{"proxy.golang.org"}, Memory: "4G", CPUs: 4}
	if got := SnapshotName(baseHarness(), sized); got != base {
		t.Errorf("SnapshotName() with domains and size = %q, want %q", got, base)
	}
	// A harness step moved into the toolchain changes the name.
	h := baseHarness()
	h.install = []string{"apk add a"}
	if got := SnapshotName(h, Toolchain{Install: []string{"apk add b"}}); got == SnapshotName(baseHarness(), Toolchain{}) {
		t.Error("SnapshotName() with a step moved to the toolchain = the old name, want a new one")
	}
}

func TestEnsureRunsToolchainAfterHarness(t *testing.T) {
	m := &snapMsb{}
	tc := Toolchain{Install: []string{"install go"}}
	name, err := (&Snapshots{Exec: m, Out: io.Discard}).Ensure(context.Background(), baseHarness(), tc)
	if err != nil {
		t.Fatal(err)
	}
	if name != SnapshotName(baseHarness(), tc) {
		t.Errorf("Ensure() = %q, want %q", name, SnapshotName(baseHarness(), tc))
	}
	var steps []string
	for _, c := range m.joined() {
		if _, step, ok := strings.Cut(c, " -- sh -c "); ok {
			steps = append(steps, step)
		}
	}
	if want := []string{"apk add a", "apk add b", "install go"}; !slices.Equal(steps, want) {
		t.Errorf("Ensure() steps = %v, want %v", steps, want)
	}
}

// snapMsb records msb calls. have lists the snapshots that exist, and
// listErr fails the list.
type snapMsb struct {
	mu      sync.Mutex
	calls   [][]string
	have    []string
	listErr bool
	failOn  string // a substring of the joined args
}

func (s *snapMsb) Run(_ context.Context, _ []string, _ io.Reader, _ string, args ...string) ([]byte, []byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, args)
	joined := strings.Join(args, " ")
	if joined == "snapshot list --quiet" {
		if s.listErr {
			return nil, []byte("error: the msb server is not running"), errors.New("exit status 1")
		}
		return []byte(strings.Join(append([]string{"claude-tpl"}, s.have...), "\n") + "\n"), nil, nil
	}
	if s.failOn != "" && strings.Contains(joined, s.failOn) {
		return []byte("step output"), []byte("E: package not found"), errors.New("exit status 100")
	}
	return nil, nil, nil
}

func (s *snapMsb) joined() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, c := range s.calls {
		out = append(out, strings.Join(c, " "))
	}
	return out
}

func TestEnsureReusesSnapshot(t *testing.T) {
	m := &snapMsb{have: []string{SnapshotName(baseHarness(), Toolchain{})}}
	var out bytes.Buffer
	name, err := (&Snapshots{Exec: m, Out: &out}).Ensure(context.Background(), baseHarness(), Toolchain{})
	if err != nil {
		t.Fatal(err)
	}
	if name != SnapshotName(baseHarness(), Toolchain{}) {
		t.Errorf("Ensure() = %q, want %q", name, SnapshotName(baseHarness(), Toolchain{}))
	}
	if len(m.calls) != 1 || out.Len() != 0 {
		t.Errorf("Ensure() made calls %v and printed %q, want only the list and no output", m.joined(), out.String())
	}
}

func TestEnsureBuildsSnapshot(t *testing.T) {
	m := &snapMsb{}
	var out bytes.Buffer
	name, err := (&Snapshots{Exec: m, Out: &out}).Ensure(context.Background(), baseHarness(), Toolchain{})
	if err != nil {
		t.Fatal(err)
	}
	b := name + "-build"
	want := []string{
		"snapshot list --quiet",
		"snapshot list --quiet",
		"create -q --replace --name " + b + " alpine",
		"exec --no-tty --no-stdin " + b + " -- sh -c apk add a",
		"exec --no-tty --no-stdin " + b + " -- sh -c apk add b",
		"stop " + b,
		"snapshot create --sandbox " + b + " --name ready " + name,
		"rm --force " + b,
	}
	if got := m.joined(); !slices.Equal(got, want) {
		t.Errorf("Ensure() calls =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !strings.Contains(out.String(), "Building snapshot "+name) {
		t.Errorf("Ensure() printed %q, want it to say it is building", out.String())
	}
}

func TestEnsureStopsAtFailedStep(t *testing.T) {
	m := &snapMsb{failOn: "apk add a"}
	_, err := (&Snapshots{Exec: m, Out: io.Discard}).Ensure(context.Background(), baseHarness(), Toolchain{})
	if err == nil {
		t.Fatal("Ensure() error = nil, want the failed step")
	}
	for _, want := range []string{"apk add a", "E: package not found"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Ensure() error = %v, want it to hold %q", err, want)
		}
	}
	for _, c := range m.joined() {
		if strings.Contains(c, "apk add b") || strings.HasPrefix(c, "snapshot create") {
			t.Errorf("Ensure() ran %q after the failed step", c)
		}
	}
	if last := m.joined()[len(m.calls)-1]; !strings.HasPrefix(last, "rm --force") {
		t.Errorf("last call = %q, want the build sandbox removed", last)
	}
}

// An msb error is reported as it is. It does not mean the snapshot is
// missing, so nothing is built.
func TestEnsureReportsListError(t *testing.T) {
	m := &snapMsb{listErr: true}
	_, err := (&Snapshots{Exec: m, Out: io.Discard}).Ensure(context.Background(), baseHarness(), Toolchain{})
	if err == nil || !strings.Contains(err.Error(), "not running") {
		t.Fatalf("Ensure() = %v, want msb's error", err)
	}
	if got := m.joined(); len(got) != 1 {
		t.Errorf("Ensure() calls = %v, want only the list", got)
	}
}

// A process that finds another one building the snapshot waits, then
// uses what the other built.
func TestEnsureWaitsForAnotherBuild(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir) // the build locks go in the system's temporary folder
	name := SnapshotName(baseHarness(), Toolchain{})
	f, err := os.OpenFile(filepath.Join(dir, name+".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	m := &snapMsb{}
	var out syncBuffer
	done := make(chan error)
	go func() {
		_, err := (&Snapshots{Exec: m, Out: &out}).Ensure(context.Background(), baseHarness(), Toolchain{})
		done <- err
	}()
	for !strings.Contains(out.String(), "Waiting for another process") {
		time.Sleep(10 * time.Millisecond)
	}
	m.mu.Lock()
	m.have = []string{name} // the other process built it
	m.mu.Unlock()
	f.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	for _, c := range m.joined() {
		if strings.HasPrefix(c, "create") {
			t.Errorf("Ensure() built the snapshot again: %q", c)
		}
	}
}

// A process waiting for the lock stops when its context ends.
func TestEnsureWaitStops(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir) // the build locks go in the system's temporary folder
	name := SnapshotName(baseHarness(), Toolchain{})
	f, _ := os.OpenFile(filepath.Join(dir, name+".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	defer f.Close()
	syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := (&Snapshots{Exec: &snapMsb{}, Out: io.Discard}).Ensure(ctx, baseHarness(), Toolchain{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Ensure() = %v, want the context's error", err)
	}
}

func TestOursAndRemove(t *testing.T) {
	for name, want := range map[string]bool{
		"openkata-claude-code-abc": true, "okeval-claude-code-abc": true, "claude-tpl": false, "openkatax": false,
	} {
		if Ours(name) != want {
			t.Errorf("Ours(%q) = %v, want %v", name, !want, want)
		}
	}
	m := &snapMsb{}
	if err := (&Snapshots{Exec: m}).Remove(context.Background(), "openkata-t-abc"); err != nil {
		t.Fatal(err)
	}
	if got := m.joined(); !slices.Equal(got, []string{"snapshot remove --all --quiet openkata-t-abc"}) {
		t.Errorf("Remove() calls = %v", got)
	}
}

// syncBuffer is a bytes.Buffer that two goroutines may use.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
