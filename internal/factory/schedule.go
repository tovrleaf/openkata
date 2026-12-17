package factory

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Outcome is how one attempt at a task ended.
type Outcome int

const (
	// Committed: the task's work is committed and the task is Done.
	Committed Outcome = iota
	// Failed: a check rejected the work. The next try gets Feedback.
	Failed
	// Conflict: the work did not apply to the new HEAD. The task runs
	// again on it, and that is not a try.
	Conflict
	// Limited: the subscription's usage limit stopped the job, until
	// Until. That is not a try.
	Limited
	// Stopped: the run must stop, as for a changed link. Err says why.
	Stopped
)

// Attempt is one run of a task.
type Attempt struct {
	Task *Task
	Try  int // 1 for the first try; a conflict or a limit keeps it
	// Feedback is the output of the check that failed the last try.
	Feedback string
}

// AttemptResult is what a Worker returns.
type AttemptResult struct {
	Outcome  Outcome
	Feedback string    // for Failed
	Until    time.Time // for Limited; zero when unknown
	Err      error     // for Stopped
}

// Worker runs one attempt: a VM job, then applying its work.
type Worker func(ctx context.Context, a Attempt) AttemptResult

// ErrLimit is returned when the usage limit stops the run.
var ErrLimit = errors.New("usage limit reached")

// Scheduler runs the pending tasks of a plan. A task starts when every
// task it depends on is done and its boundary overlaps no running
// task's, in number order, at most Concurrency at a time.
type Scheduler struct {
	Plan        *Plan
	Concurrency int
	Tries       int // tries a task gets
	Work        Worker
	// Wait is called when the usage limit stops a job, after the other
	// running jobs end. It waits until the limit resets and returns
	// true, or returns false to stop the run.
	Wait func(until time.Time) bool
	// Run and State record tries and running tasks as they change.
	Run   *Run
	State string
	Out   io.Writer
}

type finished struct {
	task *Task
	res  AttemptResult
}

// Schedule runs tasks until all are done, a task fails its last try, a
// worker stops the run, or the usage limit stops it.
func (s *Scheduler) Schedule(ctx context.Context) error {
	if s.Concurrency < 1 {
		s.Concurrency = 1
	}
	if s.Run.Tries == nil {
		s.Run.Tries = map[string]int{}
	}
	done := map[string]bool{}
	var queue []*Task
	for _, t := range s.Plan.Tasks {
		if t.Status == "Pending" || t.Status == "" {
			queue = append(queue, t)
		} else {
			// Done, Deferred and Dropped tasks do not hold others back.
			done[t.ID] = true
		}
	}
	sort.SliceStable(queue, func(i, j int) bool { return taskLess(queue[i].ID, queue[j].ID) })
	// kobo run started again after a task used all its tries: the user
	// chose to try it again, so it starts from its first try.
	for _, t := range queue {
		if n := s.Run.Tries[t.ID]; n >= s.Tries {
			s.printf("task %s used its %d tries in an earlier run, so it starts again from try 1\n", t.ID, n)
			s.Run.Tries[t.ID] = 0
		}
	}
	feedback := map[string]string{}
	running := map[string]*Task{}
	results := make(chan finished)
	var stop error
	var limit *time.Time

	for {
		if stop == nil && ctx.Err() != nil {
			stop = fmt.Errorf("the run was stopped: %w", ctx.Err())
		}
		if stop == nil && limit == nil {
			for _, t := range s.ready(queue, done, running) {
				if len(running) >= s.Concurrency {
					break
				}
				running[t.ID] = t
				queue = remove(queue, t)
				a := Attempt{Task: t, Try: s.Run.Tries[t.ID] + 1, Feedback: feedback[t.ID]}
				s.printf("task %s: try %d of %d: %s\n", t.ID, a.Try, s.Tries, t.Title)
				go func() { results <- finished{t, s.Work(ctx, a)} }()
			}
			s.save(running)
		}
		if len(running) == 0 {
			switch {
			case stop != nil:
				return stop
			case limit != nil:
				until := *limit
				limit = nil
				if s.Wait == nil || !s.Wait(until) {
					return fmt.Errorf("%w%s", ErrLimit, untilText(until))
				}
				continue
			case len(queue) == 0:
				return nil
			default:
				ids := make([]string, len(queue))
				for i, t := range queue {
					ids[i] = t.ID
				}
				return fmt.Errorf("tasks %s cannot start: a task they depend on is not done", strings.Join(ids, ", "))
			}
		}

		f := <-results
		delete(running, f.task.ID)
		id := f.task.ID
		switch f.res.Outcome {
		case Committed:
			done[id] = true
			delete(feedback, id)
			s.printf("task %s: committed\n", id)
		case Failed:
			s.Run.Tries[id]++
			feedback[id] = f.res.Feedback
			if s.Run.Tries[id] >= s.Tries {
				s.printf("task %s: failed its last try\n", id)
				if stop == nil {
					stop = fmt.Errorf("task %s failed %d tries. The last check said:\n%s", id, s.Run.Tries[id], f.res.Feedback)
				}
			} else {
				s.printf("task %s: a check failed; it runs again\n", id)
				queue = requeue(queue, f.task)
			}
		case Conflict:
			s.printf("task %s: did not apply to the new HEAD; it runs again on it\n", id)
			queue = requeue(queue, f.task)
		case Limited:
			s.printf("task %s: stopped by the usage limit%s\n", id, untilText(f.res.Until))
			queue = requeue(queue, f.task)
			if limit == nil || f.res.Until.After(*limit) {
				until := f.res.Until
				limit = &until
			}
		case Stopped:
			s.printf("task %s: %v\n", id, f.res.Err)
			if stop == nil {
				stop = fmt.Errorf("task %s: %w", id, f.res.Err)
			}
		}
		s.save(running)
	}
}

// ready returns the queued tasks that may start now, in number order.
// A task that waits for an earlier ready task's boundary waits, so the
// tasks that start together never overlap.
func (s *Scheduler) ready(queue []*Task, done map[string]bool, running map[string]*Task) []*Task {
	var out []*Task
	busy := []*Task{}
	for _, t := range running {
		busy = append(busy, t)
	}
	for _, t := range queue {
		ok := true
		for _, d := range t.Depends {
			if !done[d] {
				ok = false
				break
			}
		}
		for _, r := range busy {
			if ok && Overlaps(t.Boundary, r.Boundary) {
				ok = false
			}
		}
		if ok {
			out = append(out, t)
			busy = append(busy, t)
		}
	}
	return out
}

func (s *Scheduler) save(running map[string]*Task) {
	if s.State == "" {
		return
	}
	s.Run.Running = s.Run.Running[:0]
	for id := range running {
		s.Run.Running = append(s.Run.Running, id)
	}
	sort.Slice(s.Run.Running, func(i, j int) bool { return taskLess(s.Run.Running[i], s.Run.Running[j]) })
	if err := s.Run.Save(s.State); err != nil {
		s.printf("saving the run state: %v\n", err)
	}
}

func (s *Scheduler) printf(format string, args ...any) {
	if s.Out != nil {
		fmt.Fprintf(s.Out, format, args...)
	}
}

func untilText(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return " until " + t.Local().Format("15:04 Mon")
}

// Overlaps reports whether two boundaries may share a file. "*"
// overlaps everything. A name covers the files under it, with or
// without a trailing /. A glob is taken as the folder before its first
// wildcard, so it may overlap more than it matches: two tasks that wait
// for each other cost time, but two that change one file clash.
func Overlaps(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if pathsOverlap(x, y) {
				return true
			}
		}
	}
	return false
}

func pathsOverlap(a, b string) bool {
	if a == "*" || b == "*" {
		return true
	}
	ga, gb := strings.ContainsAny(a, "*?["), strings.ContainsAny(b, "*?[")
	a, b = staticPart(a), staticPart(b)
	if a == "" || b == "" {
		return true // a glob at the root, such as *.go
	}
	if a == b {
		return true
	}
	// One covers the other, as a folder or as a glob's folder.
	covers := func(x, y string, glob bool) bool {
		if glob {
			return strings.HasPrefix(y, x)
		}
		return strings.HasPrefix(y, strings.TrimSuffix(x, "/")+"/")
	}
	return covers(a, b, ga) || covers(b, a, gb)
}

// staticPart is a boundary name up to its first wildcard. For a glob
// it ends at the last / before the wildcard, as cmd/** gives cmd/.
func staticPart(p string) string {
	i := strings.IndexAny(p, "*?[")
	if i < 0 {
		return p
	}
	return p[:strings.LastIndex(p[:i], "/")+1]
}

// taskLess orders task IDs by number, then as text.
func taskLess(a, b string) bool {
	na, errA := strconv.Atoi(a)
	nb, errB := strconv.Atoi(b)
	if errA == nil && errB == nil {
		return na < nb
	}
	return a < b
}

func remove(queue []*Task, t *Task) []*Task {
	for i, q := range queue {
		if q == t {
			return append(queue[:i:i], queue[i+1:]...)
		}
	}
	return queue
}

// requeue puts t back in number order.
func requeue(queue []*Task, t *Task) []*Task {
	queue = append(queue, t)
	sort.SliceStable(queue, func(i, j int) bool { return taskLess(queue[i].ID, queue[j].ID) })
	return queue
}
