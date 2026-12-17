package measurements

import (
	"os"
	"testing"

	"github.com/tovrleaf/openkata/internal/gittest"
)

// The eval files are chosen with git, which must not see the repository
// the tests run in.
func TestMain(m *testing.M) {
	gittest.Isolate()
	os.Exit(m.Run())
}
