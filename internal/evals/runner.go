// Package evals runs a skill's eval scenarios: an agent does each task in a
// fresh VM, a judge scores the result against its criteria, and the run
// writes a report.
package evals

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/tovrleaf/openkata/internal/exclude"
	"github.com/tovrleaf/openkata/internal/measurements"
	"github.com/tovrleaf/openkata/internal/sandbox"
)

// Runner orchestrates scenario execution.
type Runner struct {
	// Sandbox runs each agent job in a fresh VM.
	Sandbox sandbox.Sandbox
	// Agent is the harness that runs the task, from Snapshot, with Model.
	Agent    sandbox.Harness
	Snapshot string
	Model    string
	Secrets  []sandbox.Secret
	// Judge scores the agent's work.
	Judge       Completer
	Concurrency int
	SkillPath   string
	// Log, when set, gets each VM job of the agent and the judge.
	Log func(JobLog)
}

// scenarioOutcome holds one scenario's result.
type scenarioOutcome struct {
	result ScenarioResult
	err    error
}

// Run executes all scenarios with bounded concurrency, printing results
// in order. A cancel of ctx ends their VMs.
func (r *Runner) Run(ctx context.Context, scenarios []Scenario) []ScenarioResult {
	outcomes := make([]scenarioOutcome, len(scenarios))
	sem := make(chan struct{}, r.Concurrency)
	var wg sync.WaitGroup

	for i, s := range scenarios {
		wg.Add(1)
		go func(idx int, sc Scenario) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			result, err := r.runScenario(ctx, sc)
			outcomes[idx] = scenarioOutcome{result: result, err: err}
		}(i, s)
	}
	wg.Wait()

	// Collect results in order, print each
	var results []ScenarioResult
	for i, o := range outcomes {
		if o.err != nil {
			// Create a failed result for errors
			results = append(results, ScenarioResult{
				Name:        scenarios[i].Name,
				Description: scenarios[i].Description + " (error: " + o.err.Error() + ")",
				Err:         o.err,
			})
		} else {
			results = append(results, o.result)
		}
		printScenarioResult(results[len(results)-1])
	}
	return results
}

// runScenario runs the agent on one scenario in a sandbox and judges the result.
func (r *Runner) runScenario(ctx context.Context, s Scenario) (ScenarioResult, error) {
	criteria, err := loadCriteria(s.Dir)
	if err != nil {
		return ScenarioResult{}, err
	}

	job, before, err := r.agentJob(s)
	if err != nil {
		return ScenarioResult{}, err
	}
	res, err := r.runAgent(ctx, s.Name, job)
	if err != nil {
		return ScenarioResult{}, fmt.Errorf("agent: %w", err)
	}

	agentResponse := formatDiffForJudge(agentText(r.Agent, res.Stdout), computeDiff(before, sandbox.Contents(res.Workspace)))
	judge := r.Judge
	if r.Log != nil {
		judge = loggedJudge{Completer: judge, scenario: s.Name, log: r.Log}
	}
	verdicts, err := judgeEval(ctx, judge, agentResponse, criteria)
	if err != nil {
		return ScenarioResult{}, fmt.Errorf("judge: %w", err)
	}

	return scoreScenario(s.Name, s.Description, verdicts, criteria), nil
}

// agentJob builds the job for one scenario. The prompt is task.md alone.
// The skill goes where the harness finds skills, and inputs/ becomes the
// workspace. It also returns the workspace before the run.
func (r *Runner) agentJob(s Scenario) (sandbox.Job, map[string]string, error) {
	task, err := os.ReadFile(filepath.Join(s.Dir, "task.md"))
	if err != nil {
		return sandbox.Job{}, nil, fmt.Errorf("reading task.md: %w", err)
	}
	files := map[string]sandbox.File{sandbox.PromptFile: sandbox.Text(task)}

	skillDir := r.Agent.SkillDir(SkillName(r.SkillPath))
	err = walkFiles(r.SkillPath, func(rel string, data []byte) {
		if !exclude.FromInstall(rel) {
			files[skillDir+"/"+rel] = sandbox.Text(data)
		}
	})
	if err != nil {
		return sandbox.Job{}, nil, fmt.Errorf("reading skill: %w", err)
	}

	before := map[string]string{}
	inputs := filepath.Join(s.Dir, "inputs")
	if _, err := os.Stat(inputs); err == nil {
		err = walkFiles(inputs, func(rel string, data []byte) {
			files[sandbox.WorkDir+"/"+rel] = sandbox.Text(data)
			before[rel] = string(data)
		})
		if err != nil {
			return sandbox.Job{}, nil, fmt.Errorf("reading inputs: %w", err)
		}
	}

	return sandbox.Job{
		Snapshot:      r.Snapshot,
		User:          r.Agent.User(),
		Home:          r.Agent.Home(),
		Files:         files,
		CopyWorkspace: true,
		Command:       r.Agent.AgentCommand(r.Model),
		Domains:       append(slices.Clone(r.Agent.Domains()), s.Domains...),
		Secrets:       r.Secrets,
	}, before, nil
}

// walkFiles calls fn with the slash-separated path and contents of each
// file under root that measurements.EvalFiles returns, the files the
// eval's content hash covers.
func walkFiles(root string, fn func(rel string, data []byte)) error {
	paths, err := measurements.EvalFiles(root)
	if err != nil {
		return err
	}
	for _, rel := range paths {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		fn(rel, data)
	}
	return nil
}

// agentText returns the agent's final message from what it printed, or
// all it printed when that holds no result the harness can read.
func agentText(h sandbox.Harness, stdout string) string {
	if r, err := h.ParseResult(stdout); err == nil {
		return r.Text
	}
	return stdout
}

// runAgent runs the agent's job, and runs it again in a fresh VM when the
// harness was rate limited. A command that fails is an error.
func (r *Runner) runAgent(ctx context.Context, scenario string, job sandbox.Job) (sandbox.Result, error) {
	const attempts = 3
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			time.Sleep(retryDelay << (attempt - 1))
		}
		var res sandbox.Result
		start := time.Now()
		res, err = r.Sandbox.Run(ctx, job)
		if err == nil {
			err = limitIn(r.Agent, res)
		}
		if err == nil && res.ExitCode != 0 {
			err = fmt.Errorf("%s exited with %d: %s", r.Agent.Name(), res.ExitCode, tail(res.Stderr+"\n"+res.Stdout, 500))
		}
		if r.Log != nil {
			logged := JobLog{Role: "eval agent", Scenario: scenario, Start: start,
				Seconds: time.Since(start).Seconds(), Result: jobResult(err)}
			if parsed, perr := r.Agent.ParseResult(res.Stdout); perr == nil {
				logged.Tokens = parsed.Tokens
			}
			r.Log(logged)
		}
		var limit *LimitError
		if errors.As(err, &limit) {
			return res, err
		}
		if err == nil || !isThrottleError(err) || ctx.Err() != nil {
			return res, err
		}
	}
	return sandbox.Result{}, fmt.Errorf("throttled after %d attempts: %w", attempts, err)
}

// retryDelay is the wait before the second attempt; it doubles after.
var retryDelay = time.Second

// completeWithRetry retries on throttling errors with exponential backoff.
func completeWithRetry(ctx context.Context, c Completer, system, prompt string) (string, error) {
	const attempts = 3
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			time.Sleep(retryDelay << (attempt - 1))
		}
		var resp string
		if resp, err = c.Complete(ctx, system, prompt); err == nil || !isThrottleError(err) || ctx.Err() != nil {
			return resp, err
		}
	}
	return "", fmt.Errorf("throttled after %d attempts: %w", attempts, err)
}

// isThrottleError checks if an error indicates rate limiting.
func isThrottleError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "429") || strings.Contains(msg, "throttl") || strings.Contains(msg, "rate limit")
}
