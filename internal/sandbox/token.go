package sandbox

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
)

// Secret is sent to the given hosts only. Value never enters the VM.
type Secret struct {
	// Env is the variable the harness reads, e.g. CLAUDE_CODE_OAUTH_TOKEN.
	Env string
	// Hosts are the only hosts whose requests get the value.
	Hosts []string
	Value string
}

var (
	// ErrNoToken means neither the variable nor the file holds a token.
	ErrNoToken = errors.New("no token found")
	// ErrNotIgnored means the token file is in a git repository that does not ignore it.
	ErrNotIgnored = errors.New("token file is not ignored by git")
)

// ReadToken returns the token from the variable env, or else from file,
// with all whitespace removed. A token pasted from a terminal can wrap.
// Whenever file exists, it is checked with guardIgnored, even when the
// token comes from the variable, so a token file is never left tracked.
func ReadToken(env, file string) (string, error) {
	data, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("reading %s: %w", file, err)
	}
	if err == nil {
		if err := guardIgnored(file, os.Stderr); err != nil {
			return "", err
		}
	}
	if v := stripSpace(os.Getenv(env)); v != "" {
		return v, nil
	}
	v := stripSpace(string(data))
	if v == "" {
		return "", fmt.Errorf("%w: run `claude setup-token`, then save the token it prints "+
			"in %s with mode 600, or set %s", ErrNoToken, file, env)
	}
	return v, nil
}

func stripSpace(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}

// guardIgnored makes sure git does not track file. If file is in a git
// repository that does not ignore it, the file's folder is added to the
// repository's .gitignore, and w is told. If that fails, it returns an
// error that holds the command to run.
func guardIgnored(file string, w io.Writer) error {
	abs, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	dir := filepath.Dir(abs)
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	abs = filepath.Join(dir, filepath.Base(abs))

	out, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil // not in a repository
	}
	top := strings.TrimSpace(out)
	if isIgnored(top, abs) {
		return nil
	}
	// git never ignores a tracked file, so .gitignore cannot help.
	if _, err := git(top, "ls-files", "--error-unmatch", abs); err == nil {
		return fmt.Errorf("%w: git tracks %s in %s, so the token may already be in its history. Stop tracking it, ignore it, and replace the token if the repository was ever pushed:\n  git -C %s rm --cached %s",
			ErrNotIgnored, abs, top, top, abs)
	}

	rel, err := filepath.Rel(top, dir)
	if err != nil {
		return err
	}
	entry := filepath.ToSlash(rel) + "/"
	if rel == "." {
		entry = filepath.Base(abs)
	}
	gitignore := filepath.Join(top, ".gitignore")
	fix := fmt.Sprintf("echo '%s' >> %s", entry, gitignore)

	if err := appendLine(gitignore, entry); err != nil {
		return fmt.Errorf("%w: %s is in the git repository %s, and adding it to .gitignore failed (%v). Run:\n  %s",
			ErrNotIgnored, abs, top, err, fix)
	}
	fmt.Fprintf(w, "Added %s to %s, so git does not track the token.\n", entry, gitignore)

	if !isIgnored(top, abs) {
		return fmt.Errorf("%w: %s is still not ignored in %s. Make git ignore it, for example:\n  %s",
			ErrNotIgnored, abs, top, fix)
	}
	return nil
}

func isIgnored(top, file string) bool {
	_, err := git(top, "check-ignore", "-q", file)
	return err == nil
}

// appendLine adds line to the end of path, starting a new line if needed.
func appendLine(path, line string) error {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	prefix := ""
	if len(data) > 0 && !strings.HasSuffix(string(data), "\n") {
		prefix = "\n"
	}
	if _, err := f.WriteString(prefix + line + "\n"); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// git runs git in dir with the GIT_* variables cleared, so a hook or a
// rebase in another repository cannot point it elsewhere.
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = withoutGitEnv(os.Environ())
	out, err := cmd.Output()
	return string(out), err
}

func withoutGitEnv(env []string) []string {
	var kept []string
	for _, kv := range env {
		if !strings.HasPrefix(kv, "GIT_") {
			kept = append(kept, kv)
		}
	}
	return kept
}

// Redact replaces the value of each secret in s with [redacted].
func Redact(s string, secrets []Secret) string {
	for _, sec := range secrets {
		if sec.Value != "" {
			s = strings.ReplaceAll(s, sec.Value, "[redacted]")
		}
	}
	return s
}
