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
	"regexp"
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

// paintRules are checked in order, and the first match wins, so a
// failure is red even when the line also says "runs again".
var paintRules = []struct {
	code string
	re   *regexp.Regexp
}{
	{ansiRed, regexp.MustCompile(`(?i)error:|failed|stopped|found \d+ problems?`)},
	{ansiGreen, regexp.MustCompile(`committed|passed|found no problem|built and verified|^Opened`)},
	{ansiYellow, regexp.MustCompile(`(?i)warning|^Waiting|rate limit|runs again|did not apply`)},
	{ansiBold, regexp.MustCompile(`^Building |^Round \d+:`)},
}

// Paint returns line in the color of what it says, or line itself when
// color is false or the line says nothing of note.
func Paint(line string, color bool) string {
	if !color {
		return line
	}
	for _, r := range paintRules {
		if r.re.MatchString(line) {
			return "\x1b[" + r.code + "m" + line + ansiReset
		}
	}
	return line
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
	offset := run.LogOffset
	var part []byte
	// read prints the whole lines written since the last read.
	read := func() error {
		f, err := os.Open(filepath.Join(state, RunLog))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer f.Close()
		if info, err := f.Stat(); err == nil && info.Size() < offset {
			offset = 0
		}
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return err
		}
		data, err := io.ReadAll(f)
		if err != nil {
			return err
		}
		offset += int64(len(data))
		part = append(part, data...)
		for {
			i := bytes.IndexByte(part, '\n')
			if i < 0 {
				return nil
			}
			fmt.Fprintln(out, Paint(string(part[:i]), color))
			part = part[i+1:]
		}
	}
	for {
		running := Running(state)
		if err := read(); err != nil {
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
	if len(part) > 0 {
		fmt.Fprintln(out, Paint(string(part), color))
	}
	run, err = LoadRun(state)
	if err != nil {
		return 1, err
	}
	if run == nil {
		return 1, nil
	}
	text, code := Result(run)
	line := "The run ended: " + text
	if color {
		c := ansiGreen
		if code != 0 {
			c = ansiRed
		}
		line = "\x1b[" + c + "m" + line + ansiReset
	}
	fmt.Fprintln(out, line)
	return code, nil
}
