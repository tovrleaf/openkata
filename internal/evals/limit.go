package evals

import (
	"errors"
	"fmt"
	"time"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// LimitError means a job stopped at the subscription's usage limit. It
// is not a result of the skill, so it gets no score.
type LimitError struct {
	Until time.Time // when the limit resets; zero when unknown
}

func (e *LimitError) Error() string {
	if e.Until.IsZero() {
		return "usage limit reached"
	}
	return "usage limit reached until " + e.Until.Local().Format("15:04 Mon")
}

// limitIn returns a LimitError when the harness's output shows the usage
// limit. A JSON result is read as such; plain text, as the judge
// prints, is read as an error message.
func limitIn(h sandbox.Harness, res sandbox.Result) error {
	r, err := h.ParseResult(res.Stdout)
	if err != nil {
		r = sandbox.AgentResult{IsError: res.ExitCode != 0, Text: res.Stdout + "\n" + res.Stderr}
	}
	if until, limited := h.UsageLimit(r, time.Now()); limited {
		return &LimitError{Until: until}
	}
	return nil
}

// Errors joins the errors of the scenarios that did not finish, with
// their names. It is nil when every scenario was scored.
func Errors(results []ScenarioResult) error {
	var errs []error
	for _, r := range results {
		if r.Err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", r.Name, r.Err))
		}
	}
	return errors.Join(errs...)
}
