// Package gittest keeps tests that run git inside their own repositories.
package gittest

import (
	"os"
	"os/exec"
	"strings"
)

// Isolate unsets the variables that point git at a repository, such as
// GIT_DIR and GIT_INDEX_FILE. Git sets them for hooks and for
// "git rebase --exec". Left set, the git commands of a test act on that
// repository instead of the test's own, and add commits, tags and config
// to it. Call it from TestMain in every package whose tests run git.
func Isolate() {
	// Without git there is nothing to protect.
	out, _ := exec.Command("git", "rev-parse", "--local-env-vars").Output()
	for _, name := range strings.Fields(string(out)) {
		os.Unsetenv(name)
	}
}
