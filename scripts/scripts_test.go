// Package scripts tests the shell scripts by running them against
// throwaway git repositories.
package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/gittest"
)

func TestMain(m *testing.M) {
	gittest.Isolate()
	os.Exit(m.Run())
}

var gitEnv = []string{
	"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
	"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
	"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), gitEnv...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// run runs a script from this folder in dir and returns its output and
// exit code.
func run(t *testing.T, dir, script string, args ...string) (string, int) {
	t.Helper()
	abs, err := filepath.Abs(script)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", append([]string{abs}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), gitEnv...)
	cmd.Env = append(cmd.Env, "OPENKATA_SITE=http://127.0.0.1:1")
	out, err := cmd.CombinedOutput()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return string(out), code
}

// clone makes a bare origin with v0.1.0 pushed and a clone of it on main
// with v0.2.0 tagged only locally. It returns the clone and the origin.
func clone(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	origin := filepath.Join(root, "origin.git")
	work := filepath.Join(root, "work")
	git(t, root, "init", "-q", "--bare", "-b", "main", origin)
	git(t, root, "clone", "-q", origin, work)
	git(t, work, "checkout", "-q", "-b", "main")
	git(t, work, "commit", "-q", "--allow-empty", "-m", "one")
	git(t, work, "tag", "v0.1.0")
	git(t, work, "push", "-q", "origin", "main", "v0.1.0")
	git(t, work, "tag", "v0.2.0")
	return work, origin
}

func TestCheckPublished(t *testing.T) {
	work, origin := clone(t)

	out, code := run(t, work, "check-published.sh")
	if code != 1 || !strings.Contains(out, "v0.2.0") || strings.Contains(out, "v0.1.0") {
		t.Errorf("one tag unpushed: exit %d, output:\n%s", code, out)
	}

	git(t, work, "push", "-q", "origin", "v0.2.0")
	if out, code := run(t, work, "check-published.sh"); code != 0 {
		t.Errorf("all pushed: exit %d, output:\n%s", code, out)
	}

	// An unreachable remote is not "every tag is unpushed".
	os.Rename(origin, origin+".gone")
	if out, code := run(t, work, "check-published.sh"); code != 2 || strings.Contains(out, "never pushed") {
		t.Errorf("remote unreachable: exit %d, want 2, output:\n%s", code, out)
	}
}

func TestPush(t *testing.T) {
	work, origin := clone(t)
	git(t, work, "commit", "-q", "--allow-empty", "-m", "two")

	out, code := run(t, work, "push.sh")
	if code != 0 || !strings.Contains(out, "v0.2.0") || !strings.Contains(out, "Nothing was pushed") {
		t.Errorf("without an answer: exit %d, output:\n%s", code, out)
	}

	out, code = run(t, work, "push.sh", "--yes")
	if code != 0 {
		t.Fatalf("--yes: exit %d, output:\n%s", code, out)
	}
	if got := git(t, origin, "tag", "-l"); got != "v0.1.0\nv0.2.0" {
		t.Errorf("origin tags = %q, want both", got)
	}
	if git(t, origin, "rev-parse", "main") != git(t, work, "rev-parse", "HEAD") {
		t.Error("origin main is not the pushed commit")
	}

	// With the remote unreachable, push.sh must not offer to push every
	// local tag.
	git(t, work, "tag", "v0.3.0")
	os.Rename(origin, origin+".gone")
	out, code = run(t, work, "push.sh", "--yes")
	if code == 0 || strings.Contains(out, "Tags to push") {
		t.Errorf("remote unreachable: exit %d, output:\n%s", code, out)
	}
}

// runIsolated runs a script with a fake herdr-app first on PATH and an
// empty Claude config folder, so nothing outside the test is touched.
func runIsolated(t *testing.T, dir, script string, args ...string) (string, int) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "herdr-app"), []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	return run(t, dir, script, args...)
}

func TestWorktreeRemove(t *testing.T) {
	for _, onMain := range []bool{true, false} {
		root := t.TempDir()
		git(t, root, "init", "-q", "-b", "main")
		git(t, root, "commit", "-q", "--allow-empty", "-m", "one")
		git(t, root, "branch", "other")
		wt := filepath.Join(root, ".worktrees", "x")
		git(t, root, "worktree", "add", "-q", "-b", "feature/x", wt, "main")
		git(t, wt, "commit", "-q", "--allow-empty", "-m", "feature")
		git(t, root, "merge", "-q", "--no-ff", "-m", "merge", "feature/x")
		if !onMain {
			// -d would compare with this branch, which lacks the feature.
			git(t, root, "checkout", "-q", "other")
		}

		out, code := runIsolated(t, root, "worktree.sh", "remove", "feature/x")
		if code != 0 {
			t.Errorf("onMain=%v: exit %d, output:\n%s", onMain, code, out)
		}
		if _, err := os.Stat(wt); !os.IsNotExist(err) {
			t.Errorf("onMain=%v: worktree still there", onMain)
		}
		if got := git(t, root, "branch", "--list", "feature/x"); got != "" {
			t.Errorf("onMain=%v: branch still there: %q", onMain, got)
		}
	}
}

// With branch -D, the merge check is the only guard for unmerged work.
func TestWorktreeRemoveKeepsUnmerged(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "commit", "-q", "--allow-empty", "-m", "one")
	wt := filepath.Join(root, ".worktrees", "x")
	git(t, root, "worktree", "add", "-q", "-b", "feature/x", wt, "main")
	git(t, wt, "commit", "-q", "--allow-empty", "-m", "not merged")

	if out, code := runIsolated(t, root, "worktree.sh", "remove", "feature/x"); code == 0 {
		t.Errorf("unmerged branch removed, output:\n%s", out)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Errorf("worktree gone: %v", err)
	}
	if git(t, root, "branch", "--list", "feature/x") == "" {
		t.Error("branch gone")
	}
}

// writeFiles writes each file under dir, making its folders.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for path, content := range files {
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// A file without a status line is still listed, and so are those after it.
func TestListWithoutStatus(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"docs/adr/0001-a.md":   "# 1. First\n",
		"docs/adr/0002-b.md":   "status: ACCEPTED\n# 2. Second\n",
		"specs/0001-a/spec.md": "# First spec\n",
		"specs/0002-b/spec.md": "status: Done\n# Second spec\n",
	})
	for script, want := range map[string][]string{
		"list-adrs.sh":  {"First", "Second"},
		"list-specs.sh": {"First spec", "Second spec"},
	} {
		out, code := run(t, dir, script)
		for _, w := range want {
			if code != 0 || !strings.Contains(out, w) {
				t.Errorf("%s: exit %d, %q missing from:\n%s", script, code, w, out)
			}
		}
	}
}

// Criteria without scores fail the check by name instead of stopping it.
func TestCheckEvalWeightsNoScores(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"skills/a/evals/s0/criteria.json": `{"checklist": []}`,
		"skills/b/evals/s0/criteria.json": `{"checklist": [{"max_score": 60}, {"max_score": 40}]}`,
		"skills/c/evals/s0/criteria.json": `{"checklist": [{"max_score": 50}]}`,
	})
	out, code := run(t, dir, "check-eval-weights.sh")
	if code != 1 || !strings.Contains(out, "skills/a/evals/s0 — sum=0") ||
		!strings.Contains(out, "skills/c/evals/s0 — sum=50") || strings.Contains(out, "skills/b") {
		t.Errorf("exit %d, output:\n%s", code, out)
	}
}

// A percent sign in a name is printed as it is.
func TestListRulesPercent(t *testing.T) {
	for _, kind := range []string{"rules", "profiles"} {
		dir := t.TempDir()
		git(t, dir, "init", "-q", "-b", "main")
		files := map[string]string{".agents/rules/50%sx/RULE.md": "x"}
		if kind == "profiles" {
			files = map[string]string{".agents/profiles/50%sx.md": "x"}
		}
		writeFiles(t, dir, files)
		git(t, dir, "add", "-A")
		git(t, dir, "commit", "-q", "-m", "one")
		out, code := run(t, dir, "list-"+kind+".sh")
		if code != 0 || !strings.Contains(out, "50%sx") {
			t.Errorf("%s: exit %d, output:\n%q", kind, code, out)
		}
	}
}

// ciRepo makes a repository whose main has one commit, then a feature
// branch with a good commit, and returns it.
func ciRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "chore: start")
	git(t, dir, "checkout", "-q", "-b", "feat/x")
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("# A\n\nShort and clear.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "a.md")
	git(t, dir, "commit", "-q", "-m", "docs: add a\n\nIt says one thing.")
	return dir
}

// long is a sentence the clear-writing check flags for its length.
const long = "This sentence goes on and on with many words that keep adding " +
	"more and more detail until nobody can follow what it is saying at all."

func TestCI(t *testing.T) {
	tests := []struct {
		name   string
		change func(t *testing.T, dir string)
		failed []string
	}{
		{"all pass", func(*testing.T, string) {}, nil},
		{"bad subject", func(t *testing.T, dir string) {
			git(t, dir, "commit", "-q", "--allow-empty", "-m", "fixed stuff")
		}, []string{"subjects"}},
		{"long sentence in a message", func(t *testing.T, dir string) {
			git(t, dir, "commit", "-q", "--allow-empty", "-m", "fix: tidy\n\n"+long)
		}, []string{"messages"}},
		{"long sentence in a merge is not checked", func(t *testing.T, dir string) {
			git(t, dir, "checkout", "-q", "-b", "side", "main")
			git(t, dir, "commit", "-q", "--allow-empty", "-m", "chore: side")
			git(t, dir, "checkout", "-q", "feat/x")
			git(t, dir, "merge", "-q", "--no-ff", "side", "-m", "Merge side\n\n"+long)
		}, nil},
		{"long sentence in a changed file", func(t *testing.T, dir string) {
			os.WriteFile(filepath.Join(dir, "a.md"), []byte("# A\n\n"+long+"\n"), 0o644)
		}, []string{"writing"}},
		{"long sentence in an eval fixture is not checked", func(t *testing.T, dir string) {
			p := filepath.Join(dir, "s", "evals", "scenario-1", "task.md")
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte(long+"\n"), 0o644)
			git(t, dir, "add", "s")
			git(t, dir, "commit", "-q", "-m", "test: add a fixture")
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := ciRepo(t)
			tt.change(t, dir)
			t.Setenv("CI", "")
			t.Setenv("ONLY", "subjects,writing,messages")
			t.Setenv("BASE", "main")
			out, code := run(t, dir, "ci.sh")
			var failed []string
			for _, line := range strings.Split(out, "\n") {
				if f := strings.Fields(line); len(f) == 2 && f[1] == "FAIL" {
					failed = append(failed, f[0])
				}
			}
			if strings.Join(failed, ",") != strings.Join(tt.failed, ",") || (code != 0) != (len(tt.failed) > 0) {
				t.Errorf("ci.sh failed %v with exit %d, want %v\n%s", failed, code, tt.failed, out)
			}
			for _, name := range tt.failed {
				if !strings.Contains(out, "--- "+name+" failed:") {
					t.Errorf("ci.sh output has no section for %s\n%s", name, out)
				}
			}
		})
	}
}

func TestCIRejectsUnknownCheck(t *testing.T) {
	t.Setenv("CI", "")
	t.Setenv("ONLY", "subjects,lint")
	out, code := run(t, ciRepo(t), "ci.sh")
	if code != 2 || !strings.Contains(out, "unknown check lint") {
		t.Errorf("ci.sh = exit %d, %q, want exit 2 naming lint", code, out)
	}
}

// A check whose first command fails is a failed check, even when its
// last command passes. A space after a comma in ONLY is allowed.
func TestCIFailedCommandFailsCheck(t *testing.T) {
	dir := ciRepo(t)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\nexit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("CI", "")
	t.Setenv("ONLY", "templates, badges")
	t.Setenv("BASE", "main")
	out, code := run(t, dir, "ci.sh")
	for _, want := range []string{"templates      FAIL", "badges         FAIL"} {
		if code == 0 || !strings.Contains(out, want) {
			t.Errorf("ci.sh exit %d, output lacks %q:\n%s", code, want, out)
		}
	}
}

// The scripts check fails on a shellcheck warning, is skipped when
// shellcheck is missing, and fails then when CI is set.
func TestCIScripts(t *testing.T) {
	fake := filepath.Join(t.TempDir(), "shellcheck")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, shellcheck, ci string
		want                 string
	}{
		{"warning fails", fake, "", "scripts        FAIL"},
		{"missing is skipped", "/nonexistent/shellcheck", "", "scripts        ok"},
		{"missing fails in CI", "/nonexistent/shellcheck", "true", "scripts        FAIL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := ciRepo(t)
			writeFiles(t, dir, map[string]string{"x.sh": "#!/bin/sh\n"})
			git(t, dir, "add", "x.sh")
			t.Setenv("SHELLCHECK", tt.shellcheck)
			t.Setenv("CI", tt.ci)
			t.Setenv("ONLY", "scripts")
			t.Setenv("BASE", "main")
			out, code := run(t, dir, "ci.sh")
			if !strings.Contains(out, tt.want) || (code != 0) != strings.HasSuffix(tt.want, "FAIL") {
				t.Errorf("ci.sh exit %d, want %q:\n%s", code, tt.want, out)
			}
		})
	}
}

// Opening a worktree twice, as after Herdr failed, keeps the links as
// they are, and adds none inside the main checkout's .local.
func TestWorktreeOpenTwice(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir()) // git names /private/var on macOS
	if err != nil {
		t.Fatal(err)
	}
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "commit", "-q", "--allow-empty", "-m", "one")
	os.WriteFile(filepath.Join(root, "TODO.md"), []byte("todo\n"), 0o644)
	os.MkdirAll(filepath.Join(root, ".local"), 0o755)
	wt := filepath.Join(root, ".worktrees", "x")
	git(t, root, "worktree", "add", "-q", "-b", "feature/x", wt, "main")
	brief := filepath.Join(t.TempDir(), "brief.md")
	os.WriteFile(brief, []byte("Plan it.\n"), 0o644)

	for i := 1; i <= 2; i++ {
		// The fake herdr-app fails, so open stops after the links.
		out, _ := runIsolated(t, root, "worktree.sh", "open", wt, brief)
		if strings.Contains(out, "File exists") {
			t.Errorf("open %d: %s", i, out)
		}
	}
	if _, err := os.Lstat(filepath.Join(root, ".local", ".local")); err == nil {
		t.Error("a link was made inside the main checkout's .local")
	}
	for _, f := range []string{"TODO.md", ".local"} {
		if target, err := os.Readlink(filepath.Join(wt, f)); err != nil || target != filepath.Join(root, f) {
			t.Errorf("%s links to %q (%v)", f, target, err)
		}
	}
}

// open makes four panes, names and labels them, types into the status
// pane only, and sends px to pane.resize, never amount.
func TestWorktreeOpenFourPanes(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "commit", "-q", "--allow-empty", "-m", "one")
	wt := filepath.Join(root, ".worktrees", "x")
	git(t, root, "worktree", "add", "-q", "-b", "feature/x", wt, "main")
	brief := filepath.Join(t.TempDir(), "brief.md")
	os.WriteFile(brief, []byte("Plan it.\n"), 0o644)

	bin, logf := t.TempDir(), filepath.Join(t.TempDir(), "log")
	herdr := `#!/bin/sh
echo "herdr $*" >> "$LOG"
case "$*" in
  "ls") echo '{"spaces":[{"tabs":[{"terminals":[{"terminal":"t1","pane":"p1"}]}]}]}' ;;
  "status") echo '{"space":"s0"}' ;;
  "do space.new"*) echo '{"space":"s1","terminal":"t1"}' ;;
  "do pane.split"*)
    n=$(grep -c pane.split "$LOG")
    echo "{\"terminal\":\"t$((n+1))\",\"pane\":\"p$((n+1))\"}" ;;
esac
exit 0
`
	hc := "#!/bin/sh\necho \"hc $*\" >> \"$LOG\"\necho '{\"cols\":10,\"rows\":10}'\n"
	os.WriteFile(filepath.Join(bin, "herdr-app"), []byte(herdr), 0o755)
	os.WriteFile(filepath.Join(bin, "hc"), []byte(hc), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("LOG", logf)
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	run(t, root, "worktree.sh", "open", wt, brief)

	b, _ := os.ReadFile(logf)
	log := string(b)
	if n := strings.Count(log, "pane.split"); n != 3 {
		t.Errorf("%d splits, want 3:\n%s", n, log)
	}
	for _, want := range []string{
		`"name":"kobo status"`, `"name":"kobo watch"`, `"name":"shell"`, `"name":"planner"`,
		"openkata.pane=status", "openkata.pane=watch", "openkata.pane=shell", "openkata.pane=planner",
		"openkata.worktree=" + wt, `"px":40`,
	} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %q:\n%s", want, log)
		}
	}
	if strings.Contains(log, "amount") {
		t.Errorf("log has amount:\n%s", log)
	}
	if n := strings.Count(log, "hc send"); n != 1 || !strings.Contains(log, "hc send t1 ") {
		t.Errorf("want one hc send, to t1:\n%s", log)
	}
}
