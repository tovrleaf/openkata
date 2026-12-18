package evals

import (
	"context"
	"errors"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// JobLog is one VM job of an eval, for a run log.
type JobLog struct {
	Role     string // "eval agent" or "eval judge"
	Scenario string
	Start    time.Time
	Seconds  float64
	Tokens   sandbox.Tokens // zero when the output holds none
	Result   string         // done, usage limit, timed out or error
}

// jobResult names how a job ended.
func jobResult(err error) string {
	var limit *LimitError
	switch {
	case err == nil:
		return "done"
	case errors.As(err, &limit):
		return "usage limit"
	case errors.Is(err, sandbox.ErrTimeout):
		return "timed out"
	}
	return "error"
}

// loggedJudge logs each judge job of one scenario.
type loggedJudge struct {
	Completer
	scenario string
	log      func(JobLog)
}

func (j loggedJudge) Complete(ctx context.Context, system, user string) (string, error) {
	start := time.Now()
	out, err := j.Completer.Complete(ctx, system, user)
	j.log(JobLog{Role: "eval judge", Scenario: j.scenario, Start: start,
		Seconds: time.Since(start).Seconds(), Result: jobResult(err)})
	return out, err
}
