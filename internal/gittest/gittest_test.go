package gittest

import (
	"os"
	"testing"
)

func TestIsolate(t *testing.T) {
	vars := []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY"}
	for _, v := range vars {
		t.Setenv(v, "/elsewhere")
	}
	t.Setenv("GIT_AUTHOR_NAME", "kept")

	Isolate()

	for _, v := range vars {
		if val, ok := os.LookupEnv(v); ok {
			t.Errorf("%s = %q, want it unset", v, val)
		}
	}
	if os.Getenv("GIT_AUTHOR_NAME") != "kept" {
		t.Error("GIT_AUTHOR_NAME was unset; only repository variables should be")
	}
}
