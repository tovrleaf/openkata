package sandbox

import (
	"os"
	"testing"

	"github.com/tovrleaf/openkata/internal/gittest"
)

// TestMain keeps the git commands of the tests in their own repositories.
func TestMain(m *testing.M) {
	gittest.Isolate()
	os.Exit(m.Run())
}
