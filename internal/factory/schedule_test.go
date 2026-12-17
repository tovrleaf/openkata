package factory

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// planOf makes a plan from tasks written as "id:depends:boundary",
// such as "2:1:a.go" or "3:None:b.go,c/".
func planOf(t *testing.T, specs ...string) *Plan {
	t.Helper()
	var b strings.Builder
	for _, s := range specs {
		f := strings.SplitN(s, ":", 3)
		status := "Pending"
		if strings.HasSuffix(f[0], "!") {
			f[0], status = strings.TrimSuffix(f[0], "!"), "Done"
		}
		var paths []string
		for _, p := range strings.Split(f[2], ",") {
			paths = append(paths, "`"+p+"`")
		}
		fmt.Fprintf(&b, "### %s. Task %s\n- **Status**: %s\n- **Boundary**: %s\n- **Depends**: %s\n\n",
			f[0], f[0], status, strings.Join(paths, ", "), f[1])
	}
	p, err := ParseTasks([]byte(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// recorder is a fake worker. It records when each attempt ran, and
// answers with the outcomes given per task, then Committed.
type recorder struct {
	mu       sync.Mutex
	outcomes map[string][]AttemptResult
	attempts []Attempt
	running  map[string]bool
	overlaps [][2]string // tasks that ran at the same time
	most     int
	doneAt   map[string]int // order in which tasks committed
	startAt  map[string]int
	clock    int
}

func newRecorder() *recorder {
	return &recorder{outcomes: map[string][]AttemptResult{}, running: map[string]bool{},
		doneAt: map[string]int{}, startAt: map[string]int{}}
}

func (r *recorder) work(ctx context.Context, a Attempt) AttemptResult {
	r.mu.Lock()
	r.clock++
	r.attempts = append(r.attempts, a)
	if _, ok := r.startAt[a.Task.ID]; !ok {
		r.startAt[a.Task.ID] = r.clock
	}
	for id := range r.running {
		r.overlaps = append(r.overlaps, [2]string{id, a.Task.ID})
	}
	r.running[a.Task.ID] = true
	if len(r.running) > r.most {
		r.most = len(r.running)
	}
	r.mu.Unlock()

	time.Sleep(15 * time.Millisecond)

	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.running, a.Task.ID)
	r.clock++
	res := AttemptResult{Outcome: Committed}
	if q := r.outcomes[a.Task.ID]; len(q) > 0 {
		res, r.outcomes[a.Task.ID] = q[0], q[1:]
	}
	if res.Outcome == Committed {
		r.doneAt[a.Task.ID] = r.clock
	}
	return res
}

func (r *recorder) ranTogether(a, b string) bool {
	for _, o := range r.overlaps {
		if (o[0] == a && o[1] == b) || (o[0] == b && o[1] == a) {
			return true
		}
	}
	return false
}

func scheduler(p *Plan, r *recorder) *Scheduler {
	return &Scheduler{Plan: p, Concurrency: 2, Tries: 3, Work: r.work, Run: &Run{}}
}

func TestScheduleConcurrency(t *testing.T) {
	r := newRecorder()
	s := scheduler(planOf(t, "1:None:a.go", "2:None:b.go", "3:None:c.go", "4:None:d.go", "5:None:e.go"), r)
	if err := s.Schedule(context.Background()); err != nil {
		t.Fatal(err)
	}
	if r.most != 2 {
		t.Errorf("at most %d tasks ran at once, want 2", r.most)
	}
	if len(r.doneAt) != 5 {
		t.Errorf("%d tasks committed, want 5", len(r.doneAt))
	}
}

func TestScheduleDependsAndBoundary(t *testing.T) {
	r := newRecorder()
	s := scheduler(planOf(t,
		"1:None:internal/x/",
		"2:None:internal/x/a.go", // inside task 1's folder
		"3:1:c.go",               // depends on 1
		"4:None:d.go",
		"5:None:*", // a fix task: alone
	), r)
	s.Concurrency = 3
	if err := s.Schedule(context.Background()); err != nil {
		t.Fatal(err)
	}
	if r.ranTogether("1", "2") {
		t.Error("tasks 1 and 2 share a folder but ran at the same time")
	}
	if r.startAt["3"] < r.doneAt["1"] {
		t.Error("task 3 started before task 1, which it depends on, was done")
	}
	for _, id := range []string{"1", "2", "3", "4"} {
		if r.ranTogether("5", id) {
			t.Errorf("task 5 with boundary * ran together with task %s", id)
		}
	}
	if !r.ranTogether("1", "4") {
		t.Error("tasks 1 and 4 could run together but did not")
	}
}

func TestScheduleTries(t *testing.T) {
	r := newRecorder()
	fail := AttemptResult{Outcome: Failed, Feedback: "a.md:3: long sentence"}
	r.outcomes["1"] = []AttemptResult{fail, fail, fail}
	s := scheduler(planOf(t, "1:None:a.go", "2:1:b.go"), r)
	err := s.Schedule(context.Background())
	if err == nil || !strings.Contains(err.Error(), "task 1 failed 3 tries") || !strings.Contains(err.Error(), "long sentence") {
		t.Fatalf("Schedule() = %v", err)
	}
	if len(r.attempts) != 3 {
		t.Fatalf("%d attempts, want 3", len(r.attempts))
	}
	for i, a := range r.attempts {
		if a.Try != i+1 {
			t.Errorf("attempt %d has Try %d", i+1, a.Try)
		}
		if (i > 0) != (a.Feedback == fail.Feedback) {
			t.Errorf("attempt %d feedback = %q", i+1, a.Feedback)
		}
	}
	if s.Run.Tries["1"] != 3 {
		t.Errorf("Tries = %v", s.Run.Tries)
	}
}

func TestScheduleConflictIsNotATry(t *testing.T) {
	r := newRecorder()
	r.outcomes["1"] = []AttemptResult{{Outcome: Conflict}, {Outcome: Conflict}, {Outcome: Conflict}}
	s := scheduler(planOf(t, "1:None:a.go"), r)
	if err := s.Schedule(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(r.attempts) != 4 || r.attempts[3].Try != 1 || s.Run.Tries["1"] != 0 {
		t.Errorf("attempts %+v, tries %v: want 4 attempts, all try 1", r.attempts, s.Run.Tries)
	}
}

func TestScheduleUsageLimit(t *testing.T) {
	until := time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC)
	t.Run("waits, and it is not a try", func(t *testing.T) {
		r := newRecorder()
		r.outcomes["1"] = []AttemptResult{{Outcome: Limited, Until: until}}
		s := scheduler(planOf(t, "1:None:a.go", "2:None:b.go"), r)
		var waited []time.Time
		s.Wait = func(u time.Time) bool { waited = append(waited, u); return true }
		if err := s.Schedule(context.Background()); err != nil {
			t.Fatal(err)
		}
		if len(waited) != 1 || !waited[0].Equal(until) {
			t.Errorf("waited %v, want once until %v", waited, until)
		}
		if s.Run.Tries["1"] != 0 || len(r.doneAt) != 2 {
			t.Errorf("tries %v, committed %v", s.Run.Tries, r.doneAt)
		}
	})
	t.Run("stops", func(t *testing.T) {
		r := newRecorder()
		r.outcomes["1"] = []AttemptResult{{Outcome: Limited, Until: until}}
		s := scheduler(planOf(t, "1:None:a.go", "2:1:b.go"), r)
		s.Wait = func(time.Time) bool { return false }
		err := s.Schedule(context.Background())
		if !errors.Is(err, ErrLimit) {
			t.Fatalf("Schedule() = %v, want ErrLimit", err)
		}
		if _, ok := r.startAt["2"]; ok {
			t.Error("task 2 started after the limit")
		}
	})
}

func TestScheduleStopped(t *testing.T) {
	r := newRecorder()
	r.outcomes["1"] = []AttemptResult{{Outcome: Stopped, Err: errors.New("the task changed a link: docs/x")}}
	s := scheduler(planOf(t, "1:None:a.go", "2:1:b.go"), r)
	err := s.Schedule(context.Background())
	if err == nil || !strings.Contains(err.Error(), "changed a link") {
		t.Fatalf("Schedule() = %v", err)
	}
	if len(r.attempts) != 1 {
		t.Errorf("%d attempts after a stop, want 1", len(r.attempts))
	}
}

// A resumed run skips Done tasks and keeps the tries it had.
func TestScheduleResume(t *testing.T) {
	r := newRecorder()
	s := scheduler(planOf(t, "1!:None:a.go", "2:1:b.go"), r)
	s.Run.Tries = map[string]int{"2": 1}
	s.State = t.TempDir()
	if err := s.Schedule(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(r.attempts) != 1 || r.attempts[0].Task.ID != "2" || r.attempts[0].Try != 2 {
		t.Errorf("attempts = %+v, want task 2 on its second try", r.attempts)
	}
	saved, _ := LoadRun(s.State)
	if saved == nil || len(saved.Running) != 0 {
		t.Errorf("saved run = %+v, want nothing running", saved)
	}
}

func TestOverlaps(t *testing.T) {
	for _, tt := range []struct {
		a, b []string
		want bool
	}{
		{[]string{"a.go"}, []string{"b.go"}, false},
		{[]string{"a.go"}, []string{"a.go"}, true},
		{[]string{"internal/x/"}, []string{"internal/x/y.go"}, true},
		{[]string{"internal/x/"}, []string{"internal/xy.go"}, false},
		{[]string{"cmd/*.go"}, []string{"cmd/main.go"}, true},
		{[]string{"*"}, []string{"anything"}, true},
		{nil, []string{"a.go"}, false},
		{[]string{"internal/factory"}, []string{"internal/factory/build.go"}, true},
		{[]string{"internal/factory"}, []string{"internal/factoryx/a.go"}, false},
		{[]string{"cmd/**"}, []string{"cmd/kobo/run.go"}, true},
		{[]string{"cmd/**"}, []string{"cmd"}, true},
		{[]string{"cmd/*.go"}, []string{"cmd/kobo/"}, true},
		{[]string{"cmd/*.go"}, []string{"web/a.go"}, false},
		{[]string{"*.md"}, []string{"docs/a.md"}, true},
		{[]string{"skills/x/SKILL.md"}, []string{"skills/x/SKILL.md.bak"}, false},
	} {
		if got := Overlaps(tt.a, tt.b); got != tt.want {
			t.Errorf("Overlaps(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

// Once the run is cancelled, no attempt starts.
func TestScheduleCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := newRecorder()
	s := scheduler(planOf(t, "1:None:a.go", "2:1:b.go"), r)
	s.Work = func(c context.Context, a Attempt) AttemptResult {
		cancel()
		return r.work(c, a)
	}
	err := s.Schedule(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Schedule() = %v, want context.Canceled", err)
	}
	if len(r.attempts) != 1 {
		t.Errorf("%d attempts after a cancel, want 1", len(r.attempts))
	}
}

// A task that used all its tries in an earlier run starts again from
// its first try, and the run says so.
func TestScheduleFreshTriesAfterFailedRun(t *testing.T) {
	r := newRecorder()
	s := scheduler(planOf(t, "1:None:a.go", "2:None:b.go"), r)
	s.Run.Tries = map[string]int{"1": 3, "2": 1}
	var out strings.Builder
	s.Out = &out
	if err := s.Schedule(context.Background()); err != nil {
		t.Fatal(err)
	}
	tries := map[string]int{}
	for _, a := range r.attempts {
		tries[a.Task.ID] = a.Try
	}
	if tries["1"] != 1 || tries["2"] != 2 {
		t.Errorf("tries = %v, want task 1 on try 1 and task 2 on try 2", tries)
	}
	if !strings.Contains(out.String(), "task 1 used its 3 tries") {
		t.Errorf("output = %q", out.String())
	}
}
