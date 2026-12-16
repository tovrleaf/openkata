package sandbox

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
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
	if !strings.HasPrefix(base, "okeval-t-") || len(base) != len("okeval-t-")+12 {
		t.Errorf("SnapshotName() = %q, want okeval-t-<12 hex digits>", base)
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
	// Fixed, so an empty toolchain keeps the names of existing snapshots.
	if got := SnapshotName(baseHarness(), Toolchain{}); got != "okeval-t-76276b2d8312" {
		t.Errorf("SnapshotName(empty toolchain) = %q, want %q", got, "okeval-t-76276b2d8312")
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

// snapMsb records msb calls. inspectOK makes the snapshot exist.
type snapMsb struct {
	calls     [][]string
	inspectOK bool
	failOn    string // a substring of the joined args
}

func (s *snapMsb) Run(_ context.Context, _ []string, _ io.Reader, _ string, args ...string) ([]byte, []byte, error) {
	s.calls = append(s.calls, args)
	joined := strings.Join(args, " ")
	if args[0] == "snapshot" && args[1] == "inspect" && !s.inspectOK {
		return nil, []byte("error: io error"), errors.New("exit status 1")
	}
	if s.failOn != "" && strings.Contains(joined, s.failOn) {
		return []byte("step output"), []byte("E: package not found"), errors.New("exit status 100")
	}
	return nil, nil, nil
}

func (s *snapMsb) joined() []string {
	var out []string
	for _, c := range s.calls {
		out = append(out, strings.Join(c, " "))
	}
	return out
}

func TestEnsureReusesSnapshot(t *testing.T) {
	m := &snapMsb{inspectOK: true}
	var out bytes.Buffer
	name, err := (&Snapshots{Exec: m, Out: &out}).Ensure(context.Background(), baseHarness(), Toolchain{})
	if err != nil {
		t.Fatal(err)
	}
	if name != SnapshotName(baseHarness(), Toolchain{}) {
		t.Errorf("Ensure() = %q, want %q", name, SnapshotName(baseHarness(), Toolchain{}))
	}
	if len(m.calls) != 1 || out.Len() != 0 {
		t.Errorf("Ensure() made calls %v and printed %q, want only inspect and no output", m.joined(), out.String())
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
		"snapshot inspect " + name,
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
