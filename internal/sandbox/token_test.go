package sandbox

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadToken(t *testing.T) {
	const env = "OPENKATA_EVAL_TEST_TOKEN"
	dir := t.TempDir() // not a git repository
	tests := []struct {
		name    string
		envVal  string
		file    string // contents; "" means no file
		want    string
		wantErr error
	}{
		{"variable wins over file", "from-env", "from-file", "from-env", nil},
		{"file when variable unset", "", "from-file", "from-file", nil},
		{"whitespace removed", "", "  abc\ndef \n", "abcdef", nil},
		{"variable whitespace removed", " a b\n", "", "ab", nil},
		{"missing file", "", "", "", ErrNoToken},
		{"blank file", "", " \n\t", "", ErrNoToken},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(env, tt.envVal)
			file := filepath.Join(dir, "tok", string(rune('a'+i)))
			if tt.file != "" {
				writeFile(t, file, tt.file)
			}
			got, err := ReadToken(env, file)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ReadToken() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ReadToken() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReadTokenMissingFileSaysHow(t *testing.T) {
	t.Setenv("OPENKATA_EVAL_TEST_TOKEN", "")
	_, err := ReadToken("OPENKATA_EVAL_TEST_TOKEN", filepath.Join(t.TempDir(), "none"))
	if err == nil || !strings.Contains(err.Error(), "claude setup-token") {
		t.Errorf("ReadToken() error = %v, want it to mention claude setup-token", err)
	}
}

func TestGuardIgnored(t *testing.T) {
	t.Run("not a repository", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "openkata-eval", "claude-token")
		writeFile(t, file, "x")
		if err := guardIgnored(file, &bytes.Buffer{}); err != nil {
			t.Errorf("guardIgnored() = %v, want nil", err)
		}
	})

	t.Run("already ignored", func(t *testing.T) {
		top := gitRepo(t)
		writeFile(t, filepath.Join(top, ".gitignore"), "openkata-eval/\n")
		file := filepath.Join(top, "openkata-eval", "claude-token")
		writeFile(t, file, "x")
		var out bytes.Buffer
		if err := guardIgnored(file, &out); err != nil {
			t.Fatalf("guardIgnored() = %v, want nil", err)
		}
		if out.Len() != 0 {
			t.Errorf("guardIgnored() printed %q, want nothing", out.String())
		}
		if got := readFile(t, filepath.Join(top, ".gitignore")); got != "openkata-eval/\n" {
			t.Errorf(".gitignore = %q, want it unchanged", got)
		}
	})

	t.Run("not ignored gets added", func(t *testing.T) {
		top := gitRepo(t)
		writeFile(t, filepath.Join(top, ".gitignore"), "*.log") // no final line break
		file := filepath.Join(top, "openkata-eval", "claude-token")
		writeFile(t, file, "x")
		var out bytes.Buffer
		if err := guardIgnored(file, &out); err != nil {
			t.Fatalf("guardIgnored() = %v, want nil", err)
		}
		if got, want := readFile(t, filepath.Join(top, ".gitignore")), "*.log\nopenkata-eval/\n"; got != want {
			t.Errorf(".gitignore = %q, want %q", got, want)
		}
		if !strings.Contains(out.String(), "openkata-eval/") {
			t.Errorf("guardIgnored() printed %q, want it to name openkata-eval/", out.String())
		}
		if !isIgnored(top, file) {
			t.Errorf("token file is not ignored after guardIgnored()")
		}
	})

	t.Run("no gitignore yet", func(t *testing.T) {
		top := gitRepo(t)
		file := filepath.Join(top, "a", "openkata-eval", "claude-token")
		writeFile(t, file, "x")
		if err := guardIgnored(file, &bytes.Buffer{}); err != nil {
			t.Fatalf("guardIgnored() = %v, want nil", err)
		}
		if got, want := readFile(t, filepath.Join(top, ".gitignore")), "a/openkata-eval/\n"; got != want {
			t.Errorf(".gitignore = %q, want %q", got, want)
		}
	})

	t.Run("tracked file", func(t *testing.T) {
		top := gitRepo(t)
		file := filepath.Join(top, "openkata-eval", "claude-token")
		writeFile(t, file, "x")
		if _, err := git(top, "add", file); err != nil {
			t.Fatal(err)
		}
		err := guardIgnored(file, &bytes.Buffer{})
		if !errors.Is(err, ErrNotIgnored) || !strings.Contains(err.Error(), "rm --cached") {
			t.Fatalf("guardIgnored() = %v, want %v saying to run git rm --cached", err, ErrNotIgnored)
		}
		if _, err := os.Stat(filepath.Join(top, ".gitignore")); err == nil {
			t.Errorf("guardIgnored() wrote .gitignore, want it untouched for a tracked file")
		}
	})

	t.Run("gitignore cannot be written", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can write a read-only file")
		}
		top := gitRepo(t)
		gi := filepath.Join(top, ".gitignore")
		writeFile(t, gi, "*.log\n")
		if err := os.Chmod(gi, 0o444); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(top, "openkata-eval", "claude-token")
		writeFile(t, file, "x")
		err := guardIgnored(file, &bytes.Buffer{})
		if !errors.Is(err, ErrNotIgnored) {
			t.Fatalf("guardIgnored() = %v, want %v", err, ErrNotIgnored)
		}
		realGI, _ := filepath.EvalSymlinks(gi)
		if !strings.Contains(err.Error(), "echo 'openkata-eval/' >> "+realGI) {
			t.Errorf("guardIgnored() error = %v, want the command that adds the line", err)
		}
	})
}

func TestGitIgnoresGitEnv(t *testing.T) {
	top := gitRepo(t)
	other := gitRepo(t)
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	out, err := git(top, "rev-parse", "--show-toplevel")
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.EvalSymlinks(top)
	if got := strings.TrimSpace(out); got != want {
		t.Errorf("git rev-parse with GIT_DIR set = %q, want %q", got, want)
	}
}

func TestRedact(t *testing.T) {
	secrets := []Secret{{Value: "tok-123"}, {Value: ""}, {Value: "other"}}
	tests := []struct {
		name, in, want string
	}{
		{"none", "nothing here", "nothing here"},
		{"every occurrence", "a tok-123 b tok-123", "a [redacted] b [redacted]"},
		{"each secret", "tok-123 and other", "[redacted] and [redacted]"},
		{"empty secret leaves text", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Redact(tt.in, secrets); got != tt.want {
				t.Errorf("Redact(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// gitRepo makes an empty git repository and returns its top folder.
func gitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q", dir)
	cmd.Env = withoutGitEnv(os.Environ())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestReadTokenGuardsFileWhenVariableSet(t *testing.T) {
	const env = "OPENKATA_EVAL_TEST_TOKEN"
	t.Setenv(env, "from-env")
	top := gitRepo(t)
	file := filepath.Join(top, "openkata-eval", "claude-token")
	writeFile(t, file, "from-file")

	got, err := ReadToken(env, file)
	if err != nil || got != "from-env" {
		t.Fatalf("ReadToken() = %q, %v, want from-env", got, err)
	}
	if !isIgnored(top, file) {
		t.Errorf("token file is not ignored after ReadToken() with the variable set")
	}
}
