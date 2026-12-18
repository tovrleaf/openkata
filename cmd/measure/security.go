package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tovrleaf/openkata/internal/measurements"
)

// scanner is the script that runs SkillSpector on a skill's shipped files,
// replaced in tests.
var scanner = "scripts/skillspector.sh"

// llmProvider is the adapter SkillSpector's LLM stage uses: the Claude Code
// login of the person who runs make security.
const llmProvider = "claude_cli"

// securitySource is one skill version to scan.
type securitySource struct {
	name, dir, tag, version string
}

// recordSecurity scans the given skills, or, with none given, each skill
// whose version has no security file for its shipped files. It writes a
// security file for each.
func recordSecurity(skillDirs []string, tag string, out io.Writer) error {
	var sources []securitySource
	if len(skillDirs) == 0 {
		if tag != "" {
			return errors.New("AT needs a skill: make security skills/<name> AT=<tag>")
		}
		var err error
		if sources, err = unscanned("skills"); err != nil {
			return err
		}
	}
	for _, dir := range skillDirs {
		src, err := securitySkill(dir, tag)
		if err != nil {
			return err
		}
		sources = append(sources, src)
	}
	if len(sources) == 0 {
		fmt.Fprintln(out, "Every skill version has a security scan.")
		return nil
	}
	for _, src := range sources {
		fmt.Fprintf(out, "%s %s: scanning, with the LLM stage...\n", src.name, src.version)
		s, err := scanSecurity(src)
		if err != nil {
			return fmt.Errorf("%s: %w", src.name, err)
		}
		path, err := writeFile(src.dir, measurements.SecurityDir, s)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s %s: risk %d of 100, %s, %d finding(s), %d accepted, %s\n",
			src.name, src.version, s.Score, s.Band, len(s.Findings), len(s.Accepted), path)
	}
	return nil
}

// securitySkill returns the skill to scan, at tag when it is set. Without
// a tag, a skill whose version is tagged must ship the tagged files.
func securitySkill(skillDir, tag string) (securitySource, error) {
	src, err := loadSkill(skillDir, tag)
	if err != nil {
		return securitySource{}, err
	}
	full, err := skillTag(src.name, tag)
	if err != nil {
		return securitySource{}, err
	}
	s := securitySource{name: src.name, dir: src.dir, tag: full, version: src.version}
	released := "skills/" + s.name + "/v" + s.version
	if tag != "" || !tagged(".", released) {
		return s, nil
	}
	now, err := shippedHash(s.dir, "")
	if err != nil {
		return securitySource{}, err
	}
	then, err := shippedHash(s.dir, released)
	if err != nil {
		return securitySource{}, err
	}
	if now != then {
		return securitySource{}, &changedSinceTagError{skill: s.dir, tag: "v" + s.version, what: "its shipped files"}
	}
	return s, nil
}

// unscanned returns the skills under dir whose version has no security
// file for its shipped files. A tagged version is scanned at its tag: it
// may be a release whose tag is not merged yet, which measure check needs
// a scan for.
func unscanned(dir string) ([]securitySource, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*", "SKILL.md"))
	if err != nil {
		return nil, err
	}
	var sources []securitySource
	for _, p := range paths {
		skillDir := filepath.Dir(p)
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		version := measurements.FrontmatterVersion(data)
		if version == "" {
			fmt.Fprintf(os.Stderr, "skipped: %s/SKILL.md: %v\n", skillDir, errNoVersion)
			continue
		}
		name := filepath.Base(skillDir)
		tag := "skills/" + name + "/v" + version
		if !tagged(".", tag) {
			tag = ""
		}
		hash, err := shippedHash(skillDir, tag)
		if err != nil {
			return nil, err
		}
		if s, ok := measurements.SecurityFor(skillDir, version); ok && s.ShippedSHA256 == hash {
			continue
		}
		sources = append(sources, securitySource{name: name, dir: skillDir, tag: tag, version: version})
	}
	return sources, nil
}

// shippedHash returns the hash of the skill's shipped files, at tag when
// it is set.
func shippedHash(skillDir, tag string) (string, error) {
	files, err := measurements.Shipped(skillDir, tag)
	if err != nil {
		return "", err
	}
	return measurements.ShippedHash(files), nil
}

// scanSecurity runs the static scan with the skill's baseline for the
// score, then the LLM stage for its verdicts, and joins them. An LLM-only
// HIGH or CRITICAL finding stops it, so that a person looks at it.
func scanSecurity(src securitySource) (measurements.Security, error) {
	hash, err := shippedHash(src.dir, src.tag)
	if err != nil {
		return measurements.Security{}, err
	}
	static, err := runScanner(src, false)
	if err != nil {
		return measurements.Security{}, fmt.Errorf("static scan: %w", err)
	}
	llm, err := runScanner(src, true)
	if err != nil {
		return measurements.Security{}, fmt.Errorf("LLM stage: %w", err)
	}

	s := measurements.Security{
		SkillVersion:   src.version,
		ShippedSHA256:  hash,
		Scanner:        "SkillSpector",
		ScannerVersion: static.Metadata.Version,
		LLMProvider:    llmProvider,
		Score:          static.Risk.Score,
		Band:           static.Risk.Severity,
		Findings:       []measurements.SecurityFinding{},
		LLMOnly:        []measurements.SecurityFinding{},
		Accepted:       []measurements.SecurityFinding{},
	}
	// The LLM run may drop a static finding's fingerprint, so a finding is
	// also matched by its rule, file and line.
	staticKeys := map[string]bool{}
	for _, i := range append(append([]ssIssue{}, static.Issues...), static.Suppressed...) {
		staticKeys[i.key()] = true
	}
	verdicts := map[string]ssEvidence{}
	var blocking []string
	for _, i := range llm.Issues {
		if i.Fingerprint != nil {
			verdicts[*i.Fingerprint] = i.Evidence
			verdicts[i.key()] = i.Evidence
			continue
		}
		if staticKeys[i.key()] {
			verdicts[i.key()] = i.Evidence
			continue
		}
		s.LLMOnly = append(s.LLMOnly, i.finding(nil))
		if i.Severity == "HIGH" || i.Severity == "CRITICAL" {
			blocking = append(blocking, fmt.Sprintf("%s %s %s line %d: %s", i.Severity, i.ID, i.Location.File, i.Location.StartLine, i.Pattern))
		}
	}
	if len(blocking) > 0 {
		return measurements.Security{}, fmt.Errorf("the LLM stage found what the static rules did not. Look at each one, fix it, then scan again:\n  %s", strings.Join(blocking, "\n  "))
	}
	for _, i := range static.Issues {
		s.Findings = append(s.Findings, i.finding(verdicts))
	}
	for _, i := range static.Suppressed {
		f := i.finding(verdicts)
		f.Reason = i.SuppressionReason
		s.Accepted = append(s.Accepted, f)
	}
	// A rule in the baseline accepts a finding only the LLM reported.
	for _, i := range llm.Suppressed {
		if i.Fingerprint != nil || staticKeys[i.key()] {
			continue
		}
		f := i.finding(nil)
		f.Reason = i.SuppressionReason
		s.Accepted = append(s.Accepted, f)
	}
	return s, nil
}

// ssReport is the part of a SkillSpector JSON report that is recorded.
type ssReport struct {
	Risk struct {
		Score    int    `json:"score"`
		Severity string `json:"severity"`
	} `json:"risk_assessment"`
	Issues     []ssIssue `json:"issues"`
	Suppressed []ssIssue `json:"suppressed"`
	Metadata   struct {
		Version      string `json:"skillspector_version"`
		LLMAvailable bool   `json:"llm_available"`
	} `json:"metadata"`
	ExecutionSuccessful bool `json:"execution_successful"`
}

type ssIssue struct {
	ID          string `json:"id"`
	Category    string `json:"category"`
	Pattern     string `json:"pattern"`
	Severity    string `json:"severity"`
	Explanation string `json:"explanation"`
	Location    struct {
		File      string `json:"file"`
		StartLine int    `json:"start_line"`
	} `json:"location"`
	Evidence          ssEvidence `json:"evidence"`
	Fingerprint       *string    `json:"match_fingerprint"`
	SuppressionReason string     `json:"suppression_reason"`
}

type ssEvidence struct {
	Outcome    string  `json:"llm_review_outcome"`
	Confidence float64 `json:"llm_review_confidence"`
}

// key names a finding by its rule, file and line.
func (i ssIssue) key() string {
	return fmt.Sprintf("%s|%s|%d", i.ID, i.Location.File, i.Location.StartLine)
}

// finding converts an issue. A static issue takes its LLM verdict from
// verdicts, by its fingerprint or else its key; an LLM-only issue carries
// its own.
func (i ssIssue) finding(verdicts map[string]ssEvidence) measurements.SecurityFinding {
	e := i.Evidence
	if verdicts != nil {
		var ok bool
		if i.Fingerprint != nil {
			e, ok = verdicts[*i.Fingerprint]
		}
		if !ok {
			e = verdicts[i.key()]
		}
	}
	return measurements.SecurityFinding{
		Rule:          i.ID,
		Severity:      i.Severity,
		Category:      i.Category,
		Pattern:       i.Pattern,
		File:          i.Location.File,
		Line:          i.Location.StartLine,
		Explanation:   i.Explanation,
		LLMVerdict:    e.Outcome,
		LLMConfidence: e.Confidence,
	}
}

// runScanner runs one scan and reads its report. Both scans use the
// skill's baseline: its rules accept findings that only the LLM reports,
// which have no fingerprint. Exit code 1 only says the risk is high, so it is not an
// error; a report that did not finish is.
func runScanner(src securitySource, llm bool) (ssReport, error) {
	tmp, err := os.MkdirTemp("", "security-")
	if err != nil {
		return ssReport{}, err
	}
	defer os.RemoveAll(tmp)
	report := filepath.Join(tmp, "report.json")

	args := []string{"scan"}
	if src.tag != "" {
		args = append(args, "-at", src.tag)
	}
	args = append(args, src.dir, "--format", "json", "--output", report)
	cmd := exec.Command(scanner, args...)
	cmd.Env = os.Environ()
	if llm {
		cmd.Env = append(cmd.Env, "SKILLSPECTOR_PROVIDER="+llmProvider)
	} else {
		cmd.Args = append(cmd.Args, "--no-llm")
	}
	if b := filepath.Join(src.dir, "evals", "security", "baseline.yaml"); fileExists(b) {
		abs, err := filepath.Abs(b)
		if err != nil {
			return ssReport{}, err
		}
		cmd.Args = append(cmd.Args, "--baseline", abs)
	}
	cmd.Stdout = io.Discard
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 {
			return ssReport{}, fmt.Errorf("%s: %w\n%s", scanner, err, stderr.String())
		}
	}
	data, err := os.ReadFile(report)
	if err != nil {
		return ssReport{}, fmt.Errorf("no report: %w\n%s", err, stderr.String())
	}
	var r ssReport
	if err := json.Unmarshal(data, &r); err != nil {
		return ssReport{}, fmt.Errorf("reading the report: %w", err)
	}
	if !r.ExecutionSuccessful {
		return ssReport{}, errors.New("the scan did not finish")
	}
	if llm && !r.Metadata.LLMAvailable {
		return ssReport{}, errors.New("the LLM was not available. Check that claude is logged in")
	}
	return r, nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
