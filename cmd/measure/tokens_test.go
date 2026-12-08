package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/measurements"
)

// fakeClaude puts a claude on PATH that reports 1000 input tokens plus
// one per byte of the prompt. FAKE_MODE makes it fail: "exit", "error",
// "nojson" or "drift" (the overhead grows by one on every call). Its
// arguments are appended to the returned log file, one call per line.
const fakeClaude = `#!/usr/bin/env bash
set -euo pipefail
if [[ "${1:-}" == "--version" ]]; then echo "9.9.9 (Claude Code)"; exit 0; fi
echo "$*" >> "${FAKE_LOG}"
bytes=$(wc -c | tr -d ' ')
n=$(( 1000 + bytes ))
case "${FAKE_MODE:-}" in
  exit) echo "boom" >&2; exit 1 ;;
  error) echo '{"is_error":true,"result":"rate limited"}'; exit 0 ;;
  nojson) echo "hello"; exit 0 ;;
  drift)
    calls=$(wc -l < "${FAKE_LOG}")
    n=$(( n + calls )) ;;
esac
printf '{"is_error":false,"result":"OK","usage":{"input_tokens":3,"cache_creation_input_tokens":%d,"cache_read_input_tokens":0}}\n' $(( n - 3 ))
`

func installFake(t *testing.T, mode string) string {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(fakeClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "calls.log")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_LOG", log)
	t.Setenv("FAKE_MODE", mode)
	return log
}

func TestTokens(t *testing.T) {
	repo(t)
	fixClock(t)
	log := installFake(t, "")
	var out strings.Builder
	if err := run([]string{"tokens", "skills/demo"}, &out); err != nil {
		t.Fatal(err)
	}

	got, ok := measurements.TokensFor("skills/demo", "1.1.0")
	if !ok {
		t.Fatal("no token file for 1.1.0")
	}
	// The overhead prompt "x" is one byte, so a count is the text's
	// length minus one.
	startup := len("name: demo\ndescription: Does a demo.") - 1
	activation := len(skillMD) - 1
	want := measurements.Tokens{
		SkillVersion:      "1.1.0",
		Startup:           startup,
		Activation:        activation,
		Model:             "claude-sonnet-5-5",
		ClaudeCodeVersion: "9.9.9",
		SkillSHA256:       measurements.Hash([]byte(skillMD)),
	}
	if got != want {
		t.Errorf("got %+v\nwant %+v", got, want)
	}

	calls, _ := os.ReadFile(log)
	lines := strings.Split(strings.TrimSpace(string(calls)), "\n")
	if len(lines) != 4 {
		t.Errorf("%d calls, want 2 for the overhead and 2 counts", len(lines))
	}
	for _, l := range lines {
		for _, arg := range []string{"-p", "--model claude-sonnet-5-5", "--output-format json", "--disable-slash-commands"} {
			if !strings.Contains(l, arg) {
				t.Errorf("call %q lacks %q", l, arg)
			}
		}
	}
}

func TestTokensAtTag(t *testing.T) {
	repo(t)
	fixClock(t)
	installFake(t, "")
	if err := run([]string{"tokens", "-at", "skills/demo/v1.0.0", "skills/demo"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	old := strings.Replace(skillMD, "1.1.0", "1.0.0", 1)
	got, ok := measurements.TokensFor("skills/demo", "1.0.0")
	if !ok || got.SkillSHA256 != measurements.Hash([]byte(old)) {
		t.Errorf("got %+v, %v", got, ok)
	}
}

func TestTokensAllCountsOnlyUncounted(t *testing.T) {
	repo(t)
	fixClock(t)
	write(t, "skills/other/SKILL.md", strings.Replace(skillMD, "demo", "other", -1))
	installFake(t, "")

	if err := run([]string{"tokens"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"demo", "other"} {
		if n := len(measurements.ReadDir("skills/"+name, measurements.TokensDir)); n != 1 {
			t.Errorf("%s has %d token files, want 1", name, n)
		}
	}

	// A second run finds nothing to count.
	var out strings.Builder
	if err := run([]string{"tokens"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Every skill has a count") {
		t.Errorf("second run printed %q", out.String())
	}

	// A changed SKILL.md is counted again.
	write(t, "skills/other/SKILL.md", strings.Replace(skillMD, "demo", "other", -1)+"More.\n")
	if err := run([]string{"tokens"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if n := len(measurements.ReadDir("skills/other", measurements.TokensDir)); n != 2 {
		t.Errorf("other has %d token files after a change, want 2", n)
	}
	if n := len(measurements.ReadDir("skills/demo", measurements.TokensDir)); n != 1 {
		t.Errorf("demo was counted again without a change")
	}
}

func TestTokensFailures(t *testing.T) {
	for _, mode := range []string{"exit", "error", "nojson", "drift"} {
		t.Run(mode, func(t *testing.T) {
			repo(t)
			fixClock(t)
			installFake(t, mode)
			if err := run([]string{"tokens", "skills/demo"}, &strings.Builder{}); err == nil {
				t.Fatal("succeeded, want an error")
			}
			if n := len(measurements.ReadDir("skills/demo", measurements.TokensDir)); n != 0 {
				t.Errorf("wrote %d token files after a failure", n)
			}
		})
	}
}

func TestTokensAtNeedsSkill(t *testing.T) {
	repo(t)
	installFake(t, "")
	if err := run([]string{"tokens", "-at", "v1.0.0"}, &strings.Builder{}); err == nil {
		t.Error("AT without a skill succeeded")
	}
}

// SKILL.md changed after v1.0.0 but still says 1.0.0: the released text
// must be measured, never the edit.
func TestChangedSinceTag(t *testing.T) {
	repo(t)
	fixClock(t)
	installFake(t, "")
	released := strings.Replace(skillMD, "1.1.0", "1.0.0", 1)
	write(t, "skills/demo/SKILL.md", released+"Edited after the release.\n")

	for _, args := range [][]string{
		{"tokens", "skills/demo"},
		{"quality", "skills/demo", "90"},
	} {
		err := run(args, &strings.Builder{})
		if err == nil || !strings.Contains(err.Error(), "AT=v1.0.0") {
			t.Errorf("run(%q) error = %v, want one that names AT=v1.0.0", args, err)
		}
	}

	// With no skill named, the released text is counted.
	if err := run([]string{"tokens"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	got, ok := measurements.TokensFor("skills/demo", "1.0.0")
	if !ok || got.SkillSHA256 != measurements.Hash([]byte(released)) {
		t.Errorf("got %+v, %v; want the count of the released SKILL.md", got, ok)
	}
	var out strings.Builder
	if err := run([]string{"tokens"}, &out); err != nil || !strings.Contains(out.String(), "Every skill has a count") {
		t.Errorf("second run: %v, %q", err, out.String())
	}
}

func TestTokensAllSkipsSkillWithoutVersion(t *testing.T) {
	repo(t)
	fixClock(t)
	installFake(t, "")
	write(t, "skills/bare/SKILL.md", "---\nname: bare\ndescription: No version.\n---\n")
	if err := run([]string{"tokens"}, &strings.Builder{}); err != nil {
		t.Fatalf("one skill without a version stopped the run: %v", err)
	}
	if n := len(measurements.ReadDir("skills/demo", measurements.TokensDir)); n != 1 {
		t.Errorf("demo has %d token files, want 1", n)
	}
	if n := len(measurements.ReadDir("skills/bare", measurements.TokensDir)); n != 0 {
		t.Errorf("bare was counted without a version")
	}
	// Named, it is still an error.
	if err := run([]string{"tokens", "skills/bare"}, &strings.Builder{}); err == nil {
		t.Error("counting a named skill without a version succeeded")
	}
}
