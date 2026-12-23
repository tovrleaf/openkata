package factory

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ANSI codes that Paint uses.
const (
	ansiRed    = "31"
	ansiGreen  = "32"
	ansiYellow = "33"
	ansiBold   = "1"
	ansiReset  = "\x1b[0m"
)

// symbolCodes maps the first rune of a line to its color. A line with
// no symbol is plain.
var symbolCodes = map[rune]string{
	[]rune(SymFail)[0]:  ansiRed,
	[]rune(SymError)[0]: ansiRed,
	[]rune(SymOK)[0]:    ansiGreen,
	[]rune(SymDone)[0]:  ansiGreen,
	[]rune(SymNext)[0]:  ansiGreen,
	[]rune(SymRetry)[0]: ansiYellow,
	[]rune(SymPause)[0]: ansiYellow,
	[]rune(SymWarn)[0]:  ansiYellow,
	[]rune(SymRound)[0]: ansiBold,
	[]rune(SymStart)[0]: "",
}

// Paint returns line in the color of its first symbol, or line itself
// when color is false or the line is plain. A line with no symbol that
// starts with "error:" is red, and one that starts with "warning:" is
// yellow, for the lines of other packages.
func Paint(line string, color bool) string {
	if !color {
		return line
	}
	code := ""
	if r := []rune(line); len(r) > 0 {
		if c, ok := symbolCodes[r[0]]; ok {
			code = c
		} else if strings.HasPrefix(line, "error:") {
			code = ansiRed
		} else if strings.HasPrefix(line, "warning:") {
			code = ansiYellow
		}
	}
	if code == "" {
		return line
	}
	return "\x1b[" + code + "m" + line + ansiReset
}

// Result is the text and exit code of a run that ended.
func Result(run *Run) (text string, code int) {
	switch run.Stage {
	case StageDone:
		return "the pull request is open: " + run.PullRequest, 0
	case StageFailed:
		return "it failed: " + run.Stopped, 1
	}
	return fmt.Sprintf("it stopped without a result (stage %s)", run.Stage), 1
}

// logFollower reads the lines a run adds to run.log in state.
type logFollower struct {
	state  string
	offset int64
	part   []byte
}

// read passes each whole line written since the last read to emit.
func (l *logFollower) read(emit func(string)) error {
	f, err := os.Open(filepath.Join(l.state, RunLog))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil && info.Size() < l.offset {
		l.offset = 0
	}
	if _, err := f.Seek(l.offset, io.SeekStart); err != nil {
		return err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	l.offset += int64(len(data))
	l.part = append(l.part, data...)
	for {
		i := bytes.IndexByte(l.part, '\n')
		if i < 0 {
			return nil
		}
		emit(string(l.part[:i]))
		l.part = l.part[i+1:]
	}
}

// flush passes a last line that has no newline to emit.
func (l *logFollower) flush(emit func(string)) {
	if len(l.part) > 0 {
		emit(string(l.part))
		l.part = nil
	}
}

// endedLine is the line that tells how a run ended, and its exit code.
func endedLine(run *Run, color bool) (string, int) {
	text, code := Result(run)
	line := "The run ended: " + text
	if color {
		c := ansiGreen
		if code != 0 {
			c = ansiRed
		}
		line = "\x1b[" + c + "m" + line + ansiReset
	}
	return line, code
}

// Watch prints the current run's lines of run.log in state to out, then
// each new line, until no process runs the work item. Then it prints the
// result and returns the exit code: 0 for done, 1 otherwise. It reads
// every poll. When ctx ends, it returns 130.
func Watch(ctx context.Context, state string, out io.Writer, color bool, poll time.Duration) (int, error) {
	run, err := LoadRun(state)
	if err != nil {
		return 1, err
	}
	if run == nil {
		fmt.Fprintln(out, "This work item has not run yet.")
		return 1, nil
	}
	l := &logFollower{state: state, offset: run.LogOffset}
	emit := func(s string) { fmt.Fprintln(out, Paint(s, color)) }
	for {
		running := Running(state)
		if err := l.read(emit); err != nil {
			return 1, err
		}
		if !running {
			break
		}
		select {
		case <-ctx.Done():
			return 130, nil
		case <-time.After(poll):
		}
	}
	l.flush(emit)
	run, err = LoadRun(state)
	if err != nil {
		return 1, err
	}
	if run == nil {
		return 1, nil
	}
	line, code := endedLine(run, color)
	fmt.Fprintln(out, line)
	return code, nil
}

// WatchAll follows the run of every work item of the main checkout
// that holds dir, until ctx ends. Each poll it starts to follow each
// run it finds, from the run's LogOffset, and prints each line after
// the item's branch and ": ". When a run ends, it prints the result and
// follows the item's next run. It prints a waiting line when nothing
// runs. It returns 130 when ctx ends.
func WatchAll(ctx context.Context, dir string, out io.Writer, color bool, poll time.Duration) (int, error) {
	followed := map[string]*logFollower{}
	waiting := false
	for {
		trees, err := workTrees(dir)
		if err != nil {
			return 1, err
		}
		for _, w := range trees {
			branch := w[1]
			state, err := StateDir(w[0])
			if err != nil {
				continue
			}
			emit := func(s string) { fmt.Fprintln(out, branch+": "+Paint(s, color)) }
			l := followed[branch]
			running := Running(state)
			if l == nil {
				if !running {
					continue
				}
				run, err := LoadRun(state)
				if err != nil {
					return 1, err
				}
				if run == nil {
					continue
				}
				l = &logFollower{state: state, offset: run.LogOffset}
				followed[branch] = l
			}
			if err := l.read(emit); err != nil {
				return 1, err
			}
			if running {
				continue
			}
			l.flush(emit)
			delete(followed, branch)
			run, err := LoadRun(state)
			if err != nil {
				return 1, err
			}
			if run != nil {
				line, _ := endedLine(run, color)
				fmt.Fprintln(out, branch+": "+line)
			}
		}
		if len(followed) > 0 {
			waiting = false
		} else if !waiting {
			// kobo watch's own line, with no symbol: yellow by hand.
			line := "Waiting for a work item to run."
			if color {
				line = "\x1b[" + ansiYellow + "m" + line + ansiReset
			}
			fmt.Fprintln(out, line)
			waiting = true
		}
		select {
		case <-ctx.Done():
			return 130, nil
		case <-time.After(poll):
		}
	}
}
