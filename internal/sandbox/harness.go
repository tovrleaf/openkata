// Package sandbox runs agent jobs in microsandbox VMs: the harnesses that
// run an agent CLI, the snapshots they start from, the files sent in and
// out, and the token, which never enters a VM.
package sandbox

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Harness is one agent CLI that can run in a sandbox.
type Harness interface {
	Name() string
	// Image is the OCI base image, pinned to a full version, e.g.
	// "node:22.23.5". A floating tag would stay frozen in the cached
	// snapshot.
	Image() string
	// Install lists shell steps run as root, in order, to build the
	// snapshot. They pin what they install, for the same reason.
	Install() []string
	// User runs the agent, e.g. "node".
	User() string
	// Home is that user's home folder, e.g. "/home/node".
	Home() string
	// SkillDir is where the harness finds the named skill.
	SkillDir(skill string) string
	// AgentCommand runs /job/prompt.md headless with all tools allowed.
	// It prints a result that ParseResult reads.
	AgentCommand(model string) []string
	// ParseResult reads what AgentCommand printed.
	ParseResult(stdout string) (AgentResult, error)
	// UsageLimit reports whether r stopped at the subscription's usage
	// limit, and when the limit resets if r says so. The time is zero when
	// it does not. now is the current time.
	UsageLimit(r AgentResult, now time.Time) (resets time.Time, limited bool)
	// CompleteCommand answers /job/user.md under /job/system.md, with no tools.
	CompleteCommand(model string) []string
	// Domains lists the hosts the harness must reach.
	Domains() []string
	// Secrets returns the secrets the harness needs, with their values.
	Secrets() ([]Secret, error)
	// DefaultJudgeModel is the model used to judge when none is given.
	DefaultJudgeModel() string
}

// AgentResult is what an agent's run reports.
type AgentResult struct {
	// Text is the agent's final message.
	Text string
	// IsError is true when the run failed. Status is the HTTP status of
	// the failed API call, or zero.
	IsError bool
	Status  int
	Tokens  Tokens
	// Cost is what the run's tokens would cost at API list prices, in
	// USD. A subscription is not billed by it. It is zero when the
	// harness reports none.
	Cost float64
	// Models holds the tokens and cost of each model the run used, by
	// the model's name.
	Models map[string]ModelUsage
	// Turns is the number of turns the agent took.
	Turns int
}

// ModelUsage is what one model used in a run.
type ModelUsage struct {
	Tokens Tokens  `json:"tokens"`
	Cost   float64 `json:"cost_usd"`
}

// Tokens counts what a run used. Cached reads cost far less than new
// input, so they are kept apart.
type Tokens struct {
	Input, Output, CacheWrite, CacheRead int
}

// The prompt files every harness command reads, so no prompt is an argument.
const (
	JobDir     = "/job"
	PromptFile = JobDir + "/prompt.md"
	SystemFile = JobDir + "/system.md"
	UserFile   = JobDir + "/user.md"
	WorkDir    = "/work"
)

// harnesses holds a constructor for each known harness, by name.
var harnesses = map[string]func() Harness{
	"claude-code": func() Harness { return NewClaudeCode() },
}

// Lookup returns the harness with the given name.
func Lookup(name string) (Harness, error) {
	if newH, ok := harnesses[name]; ok {
		return newH(), nil
	}
	return nil, fmt.Errorf("unknown harness %q (known: %s)", name, strings.Join(Names(), ", "))
}

// Names lists the known harness names in order.
func Names() []string {
	names := make([]string, 0, len(harnesses))
	for n := range harnesses {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
