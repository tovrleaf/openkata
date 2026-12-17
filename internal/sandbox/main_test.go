package sandbox

import (
	"os"
	"testing"

	"github.com/tovrleaf/openkata/internal/gittest"
)

// TestMain keeps the git commands of the tests in their own repositories,
// and the snapshot build locks in a folder of their own.
func TestMain(m *testing.M) {
	gittest.Isolate()
	tmp, err := os.MkdirTemp("", "sandbox-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("TMPDIR", tmp)
	code := m.Run()
	os.RemoveAll(tmp)
	os.Exit(code)
}
