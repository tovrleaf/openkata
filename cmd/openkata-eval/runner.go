package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// SandboxRunner runs one scenario in a sandbox and returns its output.
type SandboxRunner func(scenario Scenario, prompt string) (string, error)

// Runner orchestrates scenario execution.
type Runner struct {
	Completer   Completer
	JudgeModel  Completer
	Concurrency int
	SkillPath   string
	Sandbox     SandboxRunner
}

// scenarioOutcome holds one scenario's result.
type scenarioOutcome struct {
	result ScenarioResult
	err    error
}

// Run executes all scenarios with bounded concurrency, printing results in order.
func (r *Runner) Run(scenarios []Scenario) []ScenarioResult {
	outcomes := make([]scenarioOutcome, len(scenarios))
	sem := make(chan struct{}, r.Concurrency)
	var wg sync.WaitGroup

	for i, s := range scenarios {
		wg.Add(1)
		go func(idx int, sc Scenario) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			result, err := r.runScenario(sc)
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
			})
		} else {
			results = append(results, o.result)
		}
		printScenarioResult(results[len(results)-1])
	}
	return results
}

// runScenario executes a single scenario with retry on throttling.
func (r *Runner) runScenario(s Scenario) (ScenarioResult, error) {
	criteria, err := loadCriteria(s.Dir)
	if err != nil {
		return ScenarioResult{}, err
	}

	prompt, err := buildAgentPrompt(r.SkillPath, s)
	if err != nil {
		return ScenarioResult{}, err
	}

	var agentResponse string
	if s.Sandbox && r.Sandbox != nil {
		agentResponse, err = r.Sandbox(s, prompt)
	} else {
		agentResponse, err = completeWithRetry(r.Completer, "", prompt)
	}
	if err != nil {
		return ScenarioResult{}, fmt.Errorf("agent completion: %w", err)
	}

	verdicts, err := judgeEval(r.JudgeModel, agentResponse, criteria)
	if err != nil {
		return ScenarioResult{}, fmt.Errorf("judge: %w", err)
	}

	return scoreScenario(s.Name, s.Description, verdicts, criteria), nil
}

// retryDelay is the wait before the second attempt; it doubles after.
var retryDelay = time.Second

// completeWithRetry retries on throttling errors with exponential backoff.
func completeWithRetry(c Completer, system, prompt string) (string, error) {
	const attempts = 3
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			time.Sleep(retryDelay << (attempt - 1))
		}
		var resp string
		if resp, err = c.Complete(system, prompt); err == nil || !isThrottleError(err) {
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
