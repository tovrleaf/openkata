package herdr

import (
	"errors"
	"strings"
	"testing"
)

type call struct{ name, args string }

// fake answers by the program and its first arguments.
type fake struct {
	answers map[string]string
	err     map[string]error
	calls   []call
}

func (f *fake) run(name string, args ...string) ([]byte, error) {
	a := strings.Join(args, " ")
	f.calls = append(f.calls, call{name, a})
	key := name + " " + a
	if e, ok := f.err[key]; ok {
		return nil, e
	}
	return []byte(f.answers[key]), nil
}

func (f *fake) sent() []call {
	var out []call
	for _, c := range f.calls {
		if c.name == "hc" && strings.HasPrefix(c.args, "send ") {
			out = append(out, c)
		}
	}
	return out
}

const lsJSON = `[{"id":"t1"},{"id":"t2"},{"id":"t3"}]`

func terminals() *fake {
	return &fake{answers: map[string]string{
		"hc ls --json":     lsJSON,
		"hc get t1 --json": `{"labels":{"openkata.pane":"planner"}}`,
		"hc get t2 --json": `{"labels":{"openkata.worktree":"/w/a"}}`,
		"hc get t3 --json": `{"labels":{"openkata.pane":"planner","openkata.worktree":"/w/a","herdr.space":"s1"}}`,
	}}
}

func TestTerminal(t *testing.T) {
	tests := []struct {
		name, worktree, pane, want string
	}{
		{"both labels", "/w/a", "planner", "t3"},
		{"only the pane label", "/w/b", "planner", ""},
		{"only the worktree label", "/w/a", "kobo-run", ""},
		{"no terminal", "/w/z", "shell", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := terminals()
			got, err := Herdr{Run: f.run}.Terminal(tt.worktree, tt.pane)
			if err != nil || got != tt.want {
				t.Errorf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestTerminalObjectList(t *testing.T) {
	f := &fake{answers: map[string]string{
		"hc ls --json":     `{"terminals":[{"id":"t9"},{"id":"t8","live":false}]}`,
		"hc get t9 --json": `{"labels":{"openkata.pane":"shell","openkata.worktree":"/w"}}`,
	}}
	got, err := Herdr{Run: f.run}.Terminal("/w", "shell")
	if err != nil || got != "t9" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestTerminalErrors(t *testing.T) {
	boom := errors.New("boom")
	f := terminals()
	f.err = map[string]error{"hc ls --json": boom}
	if _, err := (Herdr{Run: f.run}).Terminal("/w/a", "planner"); !errors.Is(err, boom) {
		t.Errorf("ls error: got %v", err)
	}
	f = terminals()
	f.err = map[string]error{"hc get t1 --json": boom}
	if _, err := (Herdr{Run: f.run}).Terminal("/w/a", "planner"); !errors.Is(err, boom) {
		t.Errorf("get error: got %v", err)
	}
}

func TestSendAndInterrupt(t *testing.T) {
	f := &fake{}
	h := Herdr{Run: f.run}
	if err := h.Send("t3", "hello"); err != nil {
		t.Fatal(err)
	}
	if err := h.Interrupt("t3"); err != nil {
		t.Fatal(err)
	}
	want := []call{{"hc", "send t3 hello"}, {"hc", "interrupt t3"}}
	for i, w := range want {
		if f.calls[i] != w {
			t.Errorf("call %d: got %v, want %v", i, f.calls[i], w)
		}
	}
	boom := errors.New("boom")
	f = &fake{err: map[string]error{"hc send t3 x": boom, "hc interrupt t3": boom}}
	h = Herdr{Run: f.run}
	if err := h.Send("t3", "x"); !errors.Is(err, boom) {
		t.Errorf("send: %v", err)
	}
	if err := h.Interrupt("t3"); !errors.Is(err, boom) {
		t.Errorf("interrupt: %v", err)
	}
}

const spacesJSON = `{"spaces":[{"id":"s1","name":"old","folder":"/w/a"},{"id":"s2","folder":"/w/b"}],"recent":[]}`

func TestRenameSpace(t *testing.T) {
	f := &fake{answers: map[string]string{"herdr-app ls": spacesJSON}}
	h := Herdr{Run: f.run}
	if err := h.RenameSpace("/w/a", "feature/0044-x"); err != nil {
		t.Fatal(err)
	}
	last := f.calls[len(f.calls)-1]
	want := call{"herdr-app", `do space.rename {"id":"s1","name":"feature/0044-x"}`}
	if last != want {
		t.Errorf("got %v, want %v", last, want)
	}

	f = &fake{answers: map[string]string{"herdr-app ls": spacesJSON}}
	if err := (Herdr{Run: f.run}).RenameSpace("/w/none", "n"); err != nil {
		t.Errorf("no space: %v", err)
	}
	if len(f.calls) != 1 {
		t.Errorf("no space: want only ls, got %v", f.calls)
	}
}

func TestRenameSpaceError(t *testing.T) {
	boom := errors.New("boom")
	f := &fake{err: map[string]error{"herdr-app ls": boom}}
	if err := (Herdr{Run: f.run}).RenameSpace("/w/a", "n"); !errors.Is(err, boom) {
		t.Errorf("got %v", err)
	}
}

func TestNotify(t *testing.T) {
	f := terminals()
	if err := (Herdr{Run: f.run}).Notify("/w/a", "done"); err != nil {
		t.Fatal(err)
	}
	if s := f.sent(); len(s) != 1 || s[0].args != "send t3 done" {
		t.Errorf("sent %v", s)
	}
}

func TestNotifyNoPlanner(t *testing.T) {
	f := terminals()
	if err := (Herdr{Run: f.run}).Notify("/w/none", "done"); err != nil {
		t.Fatal(err)
	}
	if s := f.sent(); len(s) != 0 {
		t.Errorf("sent %v, want nothing", s)
	}
}

func TestNotifyError(t *testing.T) {
	boom := errors.New("boom")
	f := terminals()
	f.err = map[string]error{"hc send t3 done": boom}
	if err := (Herdr{Run: f.run}).Notify("/w/a", "done"); !errors.Is(err, boom) {
		t.Errorf("got %v", err)
	}
}

func TestAvailableWithoutTerminal(t *testing.T) {
	t.Setenv("HC_TERMINAL_ID", "")
	if Available() {
		t.Error("Available with no HC_TERMINAL_ID")
	}
}
