package main

import "github.com/tovrleaf/openkata/internal/sandbox"

// The sandbox moved to internal/sandbox. These names keep the eval code
// unchanged until it moves to internal/evals (spec 0038, task 6).
type (
	Harness   = sandbox.Harness
	Secret    = sandbox.Secret
	Sandbox   = sandbox.Sandbox
	Job       = sandbox.Job
	Result    = sandbox.Result
	Executor  = sandbox.Executor
	snapshots = sandbox.Snapshots
)

const (
	jobPromptFile = sandbox.PromptFile
	jobSystemFile = sandbox.SystemFile
	jobUserFile   = sandbox.UserFile
	workDir       = sandbox.WorkDir
)

var (
	errTimeout    = sandbox.ErrTimeout
	checkMsb      = sandbox.CheckMsb
	lookupHarness = sandbox.Lookup
	newClaudeCode = sandbox.NewClaudeCode
	newMsbSandbox = sandbox.NewMsb
)

type osExecutor = sandbox.OSExecutor
