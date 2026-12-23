package factory

// The symbols that start the lines of kobo run's log. Each is one rune
// and one column wide, with no U+FE0F after it.
const (
	// SymStart starts the line of a task try that begins.
	SymStart = "▶"
	// SymRetry marks a task that runs again, or a check that failed and
	// will be tried again.
	SymRetry = "↻"
	// SymOK marks a task committed or a check that passed.
	SymOK = "✓"
	// SymFail marks a failure: a failed last try, a failed check, or
	// the error that stops the run.
	SymFail = "✗"
	// SymPause marks a wait for a rate limit or the usage limit.
	SymPause = "⏸"
	// SymError marks a task try that stopped with an error.
	SymError = "!"
	// SymRound starts a line that opens a round or a step of work.
	SymRound = "●"
	// SymDone marks a work item built and verified, including the line
	// that says the pull request is next.
	SymDone = "★"
	// SymNext marks a pull request that is open, or that the branch
	// already had.
	SymNext = "→"
	// SymWarn marks a warning that does not stop the run.
	SymWarn = "⚠"
)
