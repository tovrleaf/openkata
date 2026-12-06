package main

import (
	"fmt"
	"sort"
	"strings"
)

// Harness is one agent CLI that can run in a sandbox.
type Harness interface {
	Name() string
	// Version is the pinned version of the agent CLI, recorded in reports.
	Version() string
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
	AgentCommand(model string) []string
	// CompleteCommand answers /job/user.md under /job/system.md, with no tools.
	CompleteCommand(model string) []string
	// Domains lists the hosts the harness must reach.
	Domains() []string
	// Secrets returns the secrets the harness needs, with their values.
	Secrets() ([]Secret, error)
	// DefaultJudgeModel is the model used to judge when none is given.
	DefaultJudgeModel() string
}

// The prompt files every harness command reads, so no prompt is an argument.
const (
	jobDir        = "/job"
	jobPromptFile = jobDir + "/prompt.md"
	jobSystemFile = jobDir + "/system.md"
	jobUserFile   = jobDir + "/user.md"
	workDir       = "/work"
)

// harnesses holds a constructor for each known harness, by name.
var harnesses = map[string]func() Harness{
	"claude-code": func() Harness { return newClaudeCode() },
}

// lookupHarness returns the harness with the given name.
func lookupHarness(name string) (Harness, error) {
	if newH, ok := harnesses[name]; ok {
		return newH(), nil
	}
	return nil, fmt.Errorf("unknown harness %q (known: %s)", name, strings.Join(harnessNames(), ", "))
}

// harnessNames lists the known harness names in order.
func harnessNames() []string {
	names := make([]string, 0, len(harnesses))
	for n := range harnesses {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
