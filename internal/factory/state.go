package factory

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// The stages of a run, as run.json records them.
const (
	StageBuilding  = "building"
	StageVerifying = "verifying"
	StageFailed    = "failed"   // stopped on a limit or a failed task
	StageVerified  = "verified" // a verification round passed; the pull request is next
	StageDone      = "done"     // the pull request is open
)

// Run is the state of a work item's run, in run.json in its state
// folder.
type Run struct {
	Stage   string         `json:"stage"`
	Round   int            `json:"round"`
	Tries   map[string]int `json:"tries,omitempty"`   // by task ID
	Running []string       `json:"running,omitempty"` // task IDs
	PID     int            `json:"pid"`
	Started time.Time      `json:"started"`
	// Stopped says why a failed run stopped.
	Stopped string `json:"stopped,omitempty"`
	// Verified is the commit that passed verification. A run that
	// resumes on it goes straight to the pull request.
	Verified string `json:"verified,omitempty"`
}

// ErrLimit is returned when the usage limit stops the run: a build, a
// verification round or the pull request step.
var ErrLimit = errors.New("usage limit reached")

// Job is one VM job, a line of jobs.jsonl.
type Job struct {
	Role    string         `json:"role"`
	Task    string         `json:"task,omitempty"`
	Start   time.Time      `json:"start"`
	Seconds float64        `json:"seconds"`
	Tokens  sandbox.Tokens `json:"tokens"`
	Result  string         `json:"result"`
}

const (
	runFile  = "run.json"
	jobsFile = "jobs.jsonl"
)

// LoadRun reads run.json from state, or returns nil when there is none.
func LoadRun(state string) (*Run, error) {
	data, err := os.ReadFile(filepath.Join(state, runFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var r Run
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Join(state, runFile), err)
	}
	return &r, nil
}

// Save writes run.json to state. It writes a new file and renames it,
// so kobo status never reads half a file.
func (r *Run) Save(state string) error {
	if err := os.MkdirAll(state, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(state, runFile+".tmp")
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(state, runFile))
}

// Alive reports whether the process that owns the run still lives.
func (r *Run) Alive() bool {
	if r == nil || r.PID <= 0 {
		return false
	}
	if r.PID == os.Getpid() {
		return true
	}
	err := syscall.Kill(r.PID, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// Start begins a run in state for this process. It refuses while
// another live process owns a run there. A run left by a process that
// ended is taken over, with its tries kept, so a stopped run resumes.
func Start(state string, now time.Time) (*Run, error) {
	old, err := LoadRun(state)
	if err != nil {
		return nil, err
	}
	if old.Alive() && old.PID != os.Getpid() {
		return nil, fmt.Errorf("a run is in progress for this work item (process %d)", old.PID)
	}
	r := &Run{Stage: StageBuilding, Tries: map[string]int{}, PID: os.Getpid(), Started: now}
	if old != nil {
		r.Round, r.Verified = old.Round, old.Verified
		for id, n := range old.Tries {
			r.Tries[id] = n
		}
	}
	return r, r.Save(state)
}

// AddJob appends one job line to jobs.jsonl in state.
func AddJob(state string, j Job) error {
	if err := os.MkdirAll(state, 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(j)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(state, jobsFile), os.O_RDWR|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	// A line cut off by a crash has no newline: start a new line, or
	// this job would join it and be lost with it.
	if info, err := f.Stat(); err == nil && info.Size() > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, info.Size()-1); err == nil && last[0] != '\n' {
			data = append([]byte{'\n'}, data...)
		}
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Jobs reads every job line from state. A line that does not parse is
// skipped, so a line cut off by a crash loses only itself.
func Jobs(state string) ([]Job, error) {
	f, err := os.Open(filepath.Join(state, jobsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var jobs []Job
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		var j Job
		if json.Unmarshal(sc.Bytes(), &j) == nil {
			jobs = append(jobs, j)
		}
	}
	return jobs, sc.Err()
}
