package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/measurements"
)

// staticReport is a static scan with the baseline: one active finding and
// one accepted.
const staticReport = `{
  "risk_assessment": {"score": 16, "severity": "LOW"},
  "issues": [{"id": "TM1", "category": "Tool Misuse", "pattern": "Tool Parameter Abuse",
    "severity": "MEDIUM", "explanation": "Flags can bypass checks.",
    "location": {"file": "references/hooks.md", "start_line": 11},
    "evidence": {}, "match_fingerprint": "f1"}],
  "suppressed": [{"id": "AST4", "category": "Dangerous Code Execution", "pattern": "subprocess module call",
    "severity": "MEDIUM", "location": {"file": "scripts/check.py", "start_line": 286},
    "evidence": {}, "match_fingerprint": "f2", "suppression_reason": "It runs git with a list."}],
  "metadata": {"skillspector_version": "2.14.0", "llm_available": false},
  "execution_successful": true
}`

// llmReport is the LLM scan of the same skill: a verdict on each static
// finding and one finding of its own.
func llmReport(ownSeverity string) string {
	return `{
  "risk_assessment": {"score": 30, "severity": "MEDIUM"},
  "issues": [
    {"id": "TM1", "severity": "MEDIUM", "location": {"file": "references/hooks.md", "start_line": 11},
      "evidence": {"llm_review_outcome": "disagreed", "llm_review_confidence": 0.9}, "match_fingerprint": "f1"},
    {"id": "AST4", "severity": "MEDIUM", "location": {"file": "scripts/check.py", "start_line": 286},
      "evidence": {"llm_review_outcome": "disagreed", "llm_review_confidence": 0.8}, "match_fingerprint": null},
    {"id": "SDI-1", "category": "Data Exfiltration", "pattern": "Hidden upload", "severity": "` + ownSeverity + `",
      "location": {"file": "SKILL.md", "start_line": 3},
      "evidence": {"llm_review_outcome": "confirmed", "llm_review_confidence": 0.95}, "match_fingerprint": null}],
  "suppressed": [],
  "metadata": {"skillspector_version": "2.14.0", "llm_available": true},
  "execution_successful": true
}`
}

// fakeScanner replaces scripts/skillspector.sh with a script that copies a
// canned report to --output: the static one with --no-llm, else the LLM
// one. It logs each call's arguments and SKILLSPECTOR_PROVIDER.
func fakeScanner(t *testing.T, static, llm string, exit int) string {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "static.json"), static)
	write(t, filepath.Join(dir, "llm.json"), llm)
	log := filepath.Join(dir, "calls.log")
	script := `#!/bin/sh
echo "$SKILLSPECTOR_PROVIDER $*" >> "` + log + `"
out=""; report="` + filepath.Join(dir, "llm.json") + `"; prev=""
for a in "$@"; do
  [ "$prev" = "--output" ] && out="$a"
  [ "$a" = "--no-llm" ] && report="` + filepath.Join(dir, "static.json") + `"
  prev="$a"
done
cp "$report" "$out"
exit ` + string(rune('0'+exit)) + "\n"
	path := filepath.Join(dir, "skillspector.sh")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	old := scanner
	scanner = path
	t.Cleanup(func() { scanner = old })
	return log
}

func securityFiles(t *testing.T) []measurements.File {
	t.Helper()
	return measurements.ReadDir("skills/demo", measurements.SecurityDir)
}

func TestSecurity(t *testing.T) {
	repo(t)
	fixClock(t)
	write(t, "skills/demo/evals/security/baseline.yaml", "version: 2\n")
	log := fakeScanner(t, staticReport, llmReport("LOW"), 1)

	if err := run([]string{"security", "skills/demo"}, io.Discard); err != nil {
		t.Fatalf("security error = %v", err)
	}
	s, ok := measurements.SecurityFor("skills/demo", "1.1.0")
	if !ok {
		t.Fatal("no security file for 1.1.0")
	}
	hash, _ := shippedHash("skills/demo", "")
	if s.ShippedSHA256 != hash || s.ShippedSHA256 == "" {
		t.Errorf("shipped_sha256 = %q, want %q", s.ShippedSHA256, hash)
	}
	if s.Score != 16 || s.Band != "LOW" {
		t.Errorf("score = %d %s, want the static scan's 16 LOW", s.Score, s.Band)
	}
	if s.ScannerVersion != "2.14.0" || s.LLMProvider != "claude_cli" || s.Scanner != "SkillSpector" {
		t.Errorf("scanner = %s %s %s", s.Scanner, s.ScannerVersion, s.LLMProvider)
	}
	if len(s.Findings) != 1 || s.Findings[0].Rule != "TM1" || s.Findings[0].LLMVerdict != "disagreed" || s.Findings[0].Line != 11 {
		t.Errorf("findings = %+v, want TM1 at line 11 with the LLM's verdict", s.Findings)
	}
	// The LLM run dropped AST4's fingerprint: it is matched by rule, file
	// and line, and is not an LLM-only finding.
	if len(s.Accepted) != 1 || s.Accepted[0].Reason != "It runs git with a list." || s.Accepted[0].LLMVerdict != "disagreed" {
		t.Errorf("accepted = %+v, want AST4 with its reason and verdict", s.Accepted)
	}
	if len(s.LLMOnly) != 1 || s.LLMOnly[0].Rule != "SDI-1" || s.LLMOnly[0].LLMVerdict != "confirmed" {
		t.Errorf("llm_only_findings = %+v, want SDI-1", s.LLMOnly)
	}

	calls, _ := os.ReadFile(log)
	lines := strings.Split(strings.TrimSpace(string(calls)), "\n")
	if len(lines) != 2 {
		t.Fatalf("scanner calls = %q, want two", lines)
	}
	if !strings.Contains(lines[0], "--no-llm") || !strings.Contains(lines[0], "--baseline") {
		t.Errorf("static call = %q, want --no-llm and the baseline", lines[0])
	}
	if !strings.HasPrefix(lines[1], "claude_cli ") || !strings.Contains(lines[1], "--baseline") || strings.Contains(lines[1], "--no-llm") {
		t.Errorf("LLM call = %q, want claude_cli and the baseline", lines[1])
	}
}

func TestSecurityStops(t *testing.T) {
	tests := []struct {
		name   string
		static string
		llm    string
		exit   int
		want   string
	}{
		{"an LLM-only HIGH finding", staticReport, llmReport("HIGH"), 0, "SDI-1"},
		{"an LLM-only CRITICAL finding", staticReport, llmReport("CRITICAL"), 0, "SDI-1"},
		{"a failed scan", staticReport, llmReport("LOW"), 2, "static scan"},
		{"a scan that did not finish", strings.Replace(staticReport, `"execution_successful": true`, `"execution_successful": false`, 1), llmReport("LOW"), 0, "did not finish"},
		{"no LLM", staticReport, strings.Replace(llmReport("LOW"), `"llm_available": true`, `"llm_available": false`, 1), 0, "claude is logged in"},
		{"a report that does not parse", "{", llmReport("LOW"), 0, "report"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo(t)
			fakeScanner(t, tt.static, tt.llm, tt.exit)
			err := run([]string{"security", "skills/demo"}, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("security error = %v, want one naming %q", err, tt.want)
			}
			if files := securityFiles(t); len(files) != 0 {
				t.Errorf("wrote %d file(s) after a failure", len(files))
			}
		})
	}
}

func TestSecurityAllScansPendingReleases(t *testing.T) {
	repo(t)
	fixClock(t)
	log := fakeScanner(t, staticReport, llmReport("LOW"), 0)

	if err := run([]string{"security"}, io.Discard); err != nil {
		t.Fatalf("security error = %v", err)
	}
	if n := len(securityFiles(t)); n != 1 {
		t.Fatalf("first run wrote %d file(s), want 1 for the pending 1.1.0", n)
	}
	os.Remove(log)
	if err := run([]string{"security"}, io.Discard); err != nil {
		t.Fatalf("second security error = %v", err)
	}
	if _, err := os.Stat(log); err == nil {
		t.Error("a second run scanned again, with the scan in place")
	}

	write(t, "skills/demo/scripts/new.sh", "echo\n")
	if err := run([]string{"security"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if n := len(securityFiles(t)); n != 2 {
		t.Errorf("a new script gave %d file(s), want a new scan", n)
	}
}

// A release tagged on its branch, with no scan, is still scanned with no
// skill named, at its tag: measure check needs a scan for it until the
// tag is merged.
func TestSecurityAllScansTaggedRelease(t *testing.T) {
	repo(t)
	fixClock(t)
	log := fakeScanner(t, staticReport, llmReport("LOW"), 0)
	git(t, "add", ".")
	git(t, "commit", "-q", "-m", "1.1.0")
	git(t, "tag", "skills/demo/v1.1.0")
	write(t, "skills/demo/scripts/new.sh", "echo\n")

	if err := run([]string{"security"}, io.Discard); err != nil {
		t.Fatalf("security error = %v", err)
	}
	if _, ok := measurements.SecurityFor("skills/demo", "1.1.0"); !ok {
		t.Fatal("no security file for the tagged 1.1.0")
	}
	calls, _ := os.ReadFile(log)
	if !strings.Contains(string(calls), "-at skills/demo/v1.1.0") {
		t.Errorf("scanner calls = %q, want the scan at the tag", calls)
	}
}

func TestSecurityAtTag(t *testing.T) {
	repo(t)
	fixClock(t)
	log := fakeScanner(t, staticReport, llmReport("LOW"), 0)

	if err := run([]string{"security", "-at", "v1.0.0", "skills/demo"}, io.Discard); err != nil {
		t.Fatalf("security -at error = %v", err)
	}
	if _, ok := measurements.SecurityFor("skills/demo", "1.0.0"); !ok {
		t.Error("no security file for 1.0.0")
	}
	calls, _ := os.ReadFile(log)
	if !strings.Contains(string(calls), "-at skills/demo/v1.0.0") {
		t.Errorf("scanner calls = %q, want -at skills/demo/v1.0.0", calls)
	}
	if err := run([]string{"security", "-at", "v1.0.0"}, io.Discard); err == nil {
		t.Error("AT with no skill gave no error")
	}
}

func TestSecurityTaggedVersionChanged(t *testing.T) {
	repo(t)
	fakeScanner(t, staticReport, llmReport("LOW"), 0)
	git(t, "add", ".")
	git(t, "commit", "-q", "-m", "1.1.0")
	git(t, "tag", "skills/demo/v1.1.0")
	write(t, "skills/demo/scripts/new.sh", "echo\n")

	err := run([]string{"security", "skills/demo"}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "shipped files changed since v1.1.0") {
		t.Errorf("security error = %v, want one about the shipped files", err)
	}
}

// A rule in the baseline accepts a HIGH finding only the LLM reported: the
// scan goes on, and the finding is listed as accepted with its reason.
func TestSecurityLLMFindingAcceptedByRule(t *testing.T) {
	repo(t)
	fixClock(t)
	llm := strings.Replace(llmReport("LOW"), `"suppressed": []`, `"suppressed": [
    {"id": "SQP-2", "category": "Tool Misuse", "pattern": "Force push without asking", "severity": "HIGH",
      "location": {"file": "SKILL.md", "start_line": 49},
      "evidence": {"llm_review_outcome": "confirmed"}, "match_fingerprint": null,
      "suppression_reason": "The force push is on purpose."}]`, 1)
	fakeScanner(t, staticReport, llm, 0)

	if err := run([]string{"security", "skills/demo"}, io.Discard); err != nil {
		t.Fatalf("security error = %v", err)
	}
	s, _ := measurements.SecurityFor("skills/demo", "1.1.0")
	var got []string
	for _, f := range s.Accepted {
		got = append(got, f.Rule+": "+f.Reason)
	}
	want := []string{"AST4: It runs git with a list.", "SQP-2: The force push is on purpose."}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("accepted = %q, want %q", got, want)
	}
	if s.Score != 16 {
		t.Errorf("score = %d, want the static 16", s.Score)
	}
}
