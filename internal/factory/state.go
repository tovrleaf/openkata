package factory

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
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
	Stage string         `json:"stage"`
	Round int            `json:"round"`
	Tries map[string]int `json:"tries,omitempty"` // by task ID
	PID   int            `json:"pid"`
	// Stopped says why a failed run stopped. kobo status shows it.
	Stopped string `json:"stopped,omitempty"`
	// Verified is the commit that passed verification. A run that
	// resumes on it goes straight to the pull request.
	Verified string `json:"verified,omitempty"`
	// Base is the hash of origin/main the last sync rebased onto.
	Base string `json:"base,omitempty"`
	// LogOffset is the size of run.log when this run started. kobo
	// watch reads the run's lines from there.
	LogOffset int64 `json:"log_offset"`
	// PullRequest is the URL of the pull request the run opened.
	PullRequest string `json:"pull_request,omitempty"`
	// Late is set while the rounds run again after the late sync. It
	// changes the message of a run with no round left. It is not saved.
	Late bool `json:"-"`
	// OnSave, when set, is called after each Save. It is not saved.
	OnSave func(*Run) `json:"-"`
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
	// Cost is the list-price cost in USD, and Models the tokens and cost
	// of each model. Lines written before they existed read as zero.
	Cost   float64                       `json:"cost_usd,omitempty"`
	Models map[string]sandbox.ModelUsage `json:"models,omitempty"`
}

const (
	runFile  = "run.json"
	jobsFile = "jobs.jsonl"

	// RunLog is the file in the state folder that holds the output of
	// kobo run.
	RunLog = "run.log"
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
	if err := os.Rename(tmp, filepath.Join(state, runFile)); err != nil {
		return err
	}
	if r.OnSave != nil {
		r.OnSave(r)
	}
	return nil
}

// lockFile is held, with flock, by the process that runs the work item.
// The system frees it when that process ends, however it ends, so a run
// that died never blocks the next one. A process ID could: the system
// may give it to another program.
const lockFile = "run.lock"

// held keeps the run locks of this process open, by state folder.
var (
	heldMu sync.Mutex
	held   = map[string]*os.File{}
)

// lockWait is how long lockRun retries while another process holds the lock.
var lockWait = time.Second

// lockRun takes the run lock of state for this process, and keeps it
// until the process ends. It returns false when another process has it.
func lockRun(state string) (bool, error) {
	heldMu.Lock()
	defer heldMu.Unlock()
	if held[state] != nil {
		return true, nil
	}
	if err := os.MkdirAll(state, 0o755); err != nil {
		return false, err
	}
	f, err := os.OpenFile(filepath.Join(state, lockFile), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return false, err
	}
	// A Running check holds a shared lock for a moment: retry a short
	// time before the lock counts as taken by another run.
	var err2 error
	for end := time.Now().Add(lockWait); ; time.Sleep(10 * time.Millisecond) {
		err2 = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err2 == nil || !errors.Is(err2, syscall.EWOULDBLOCK) || !time.Now().Before(end) {
			break
		}
	}
	if err2 != nil {
		f.Close()
		if errors.Is(err2, syscall.EWOULDBLOCK) {
			return false, nil
		}
		return false, err2
	}
	held[state] = f
	return true, nil
}

// Running reports whether a process runs the work item of state now.
func Running(state string) bool {
	heldMu.Lock()
	defer heldMu.Unlock()
	if held[state] != nil {
		return true
	}
	f, err := os.Open(filepath.Join(state, lockFile))
	if err != nil {
		return false
	}
	defer f.Close()
	return errors.Is(syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB), syscall.EWOULDBLOCK)
}

// Start begins a run in state for this process. It refuses while
// another process runs the work item. A run left by a process that
// ended is taken over, with its tries kept, so a stopped run resumes.
func Start(state string) (*Run, error) {
	old, err := LoadRun(state)
	if err != nil {
		return nil, err
	}
	ok, err := lockRun(state)
	if err != nil {
		return nil, fmt.Errorf("locking the run: %w", err)
	}
	if !ok {
		pid := 0
		if old != nil {
			pid = old.PID
		}
		return nil, fmt.Errorf("a run is in progress for this work item (process %d)", pid)
	}
	r := &Run{Stage: StageBuilding, Tries: map[string]int{}, PID: os.Getpid()}
	if info, err := os.Stat(filepath.Join(state, RunLog)); err == nil {
		r.LogOffset = info.Size()
	}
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
