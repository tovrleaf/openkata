package evals

import "context"

// Completer provides a single-shot chat completion.
type Completer interface {
	Complete(ctx context.Context, system, user string) (string, error)
}
