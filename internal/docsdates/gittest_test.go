package docsdates

import (
	"os"
	"testing"

	"github.com/tovrleaf/openkata/internal/gittest"
)

func TestMain(m *testing.M) {
	gittest.Isolate()
	os.Exit(m.Run())
}
