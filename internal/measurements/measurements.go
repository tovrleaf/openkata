// Package measurements reads the quality scores, token counts and security
// scans that are recorded for a skill version. Each measurement is a dated
// JSON file in the skill's evals folder, and it names the skill version it
// measured:
//
//	skills/<name>/evals/quality/<time>.json
//	skills/<name>/evals/tokens/<time>.json
//	skills/<name>/evals/security/<time>.json
//
// For a version, the newest file with that skill_version counts. A newer
// file for another version, such as one for a release still to come, does
// not hide it.
package measurements

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The folders under a skill's evals folder that hold each kind.
const (
	QualityDir  = "quality"
	TokensDir   = "tokens"
	SecurityDir = "security"
)

// Quality is the tessl review score of a skill version.
type Quality struct {
	SkillVersion string `json:"skill_version"`
	Score        int    `json:"score"`
	SkillSHA256  string `json:"skill_sha256"`
}

// Tokens is the token count of a skill version. Startup counts the name and
// description of the frontmatter, which the agent sees before the skill is
// used. Activation counts the whole SKILL.md.
type Tokens struct {
	SkillVersion      string `json:"skill_version"`
	Startup           int    `json:"startup"`
	Activation        int    `json:"activation"`
	Model             string `json:"model"`
	ClaudeCodeVersion string `json:"claude_code_version"`
	SkillSHA256       string `json:"skill_sha256"`
}

// Security is a SkillSpector scan of the files a user installs with a skill
// version. Score and Band come from the static scan with the skill's
// baseline, so a release and the pull request check judge the same
// findings. The LLM stage adds its verdict to each finding. LLMOnly holds
// the findings that only the LLM reported: a baseline cannot accept them,
// so they do not count toward the score. Accepted holds the findings the
// baseline accepts, each with its reason. See
// specs/0042-skill-security-score.
type Security struct {
	SkillVersion   string            `json:"skill_version"`
	ShippedSHA256  string            `json:"shipped_sha256"`
	Scanner        string            `json:"scanner"`
	ScannerVersion string            `json:"scanner_version"`
	LLMProvider    string            `json:"llm_provider"`
	Score          int               `json:"score"`
	Band           string            `json:"band"`
	Findings       []SecurityFinding `json:"findings"`
	LLMOnly        []SecurityFinding `json:"llm_only_findings"`
	Accepted       []SecurityFinding `json:"accepted_findings"`
}

// SecurityFinding is one finding of a scan. Rule is SkillSpector's rule ID,
// such as TM1. LLMVerdict is "confirmed" or "disagreed" when the LLM stage
// reviewed it. Reason is set on an accepted finding.
type SecurityFinding struct {
	Rule          string  `json:"rule"`
	Severity      string  `json:"severity"`
	Category      string  `json:"category"`
	Pattern       string  `json:"pattern"`
	File          string  `json:"file"`
	Line          int     `json:"line"`
	Explanation   string  `json:"explanation"`
	LLMVerdict    string  `json:"llm_verdict,omitempty"`
	LLMConfidence float64 `json:"llm_confidence,omitempty"`
	Reason        string  `json:"reason,omitempty"`
}

// File is one measurement file. Name is its base name, such as
// 2026-12-08T101500.json.
type File struct {
	Name string
	Data []byte
}

// FileName returns the name of a file recorded at t, in the format the
// eval runner uses for its reports.
func FileName(t time.Time) string {
	return t.UTC().Format("2006-01-02T150405") + ".json"
}

// ReadDir returns the .json files of one kind for a skill, such as
// ReadDir("skills/create-adr", QualityDir). A missing folder gives none.
func ReadDir(skillDir, kind string) []File {
	dir := filepath.Join(skillDir, "evals", kind)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []File
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		files = append(files, File{Name: e.Name(), Data: data})
	}
	return files
}

// ForVersion returns the newest file for version, decoded into T, and
// whether there was one. Files are ordered by name, which is their time.
// A file that does not parse is skipped.
func ForVersion[T any](files []File, version string) (T, bool) {
	var zero T
	sorted := append([]File(nil), files...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name > sorted[j].Name })
	for _, f := range sorted {
		var head struct {
			SkillVersion string `json:"skill_version"`
		}
		if json.Unmarshal(f.Data, &head) != nil || head.SkillVersion != version {
			continue
		}
		var v T
		if json.Unmarshal(f.Data, &v) != nil {
			continue
		}
		return v, true
	}
	return zero, false
}

// QualityFor returns the quality score of a skill version, read from the
// skill folder.
func QualityFor(skillDir, version string) (Quality, bool) {
	return ForVersion[Quality](ReadDir(skillDir, QualityDir), version)
}

// TokensFor returns the token count of a skill version, read from the
// skill folder.
func TokensFor(skillDir, version string) (Tokens, bool) {
	return ForVersion[Tokens](ReadDir(skillDir, TokensDir), version)
}

// SecurityFor returns the security scan of a skill version, read from the
// skill folder.
func SecurityFor(skillDir, version string) (Security, bool) {
	return ForVersion[Security](ReadDir(skillDir, SecurityDir), version)
}

// Hash returns the SHA-256 of data in hex, as shasum -a 256 prints it.
func Hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// FrontmatterVersion returns metadata.version from the frontmatter of a
// SKILL.md, without quotes, or "" when there is none.
func FrontmatterVersion(skillMD []byte) string {
	s := bufio.NewScanner(bytes.NewReader(skillMD))
	if !s.Scan() || strings.TrimSpace(s.Text()) != "---" {
		return ""
	}
	inMetadata := false
	for s.Scan() {
		line := s.Text()
		if strings.TrimSpace(line) == "---" {
			return ""
		}
		indented := strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
		if !indented {
			inMetadata = strings.TrimSpace(line) == "metadata:"
			continue
		}
		if !inMetadata {
			continue
		}
		key, val, ok := strings.Cut(strings.TrimSpace(line), ":")
		if ok && key == "version" {
			return strings.Trim(strings.TrimSpace(val), `"'`)
		}
	}
	return ""
}

// Frontmatter returns the name and description of a SKILL.md as the agent
// sees them before the skill is used: the two lines "name: ..." and
// "description: ...", with a folded description joined into one line.
func Frontmatter(skillMD []byte) (name, description string) {
	lines := strings.Split(string(skillMD), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return "", ""
	}
	for i := 1; i < len(lines); i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "---" {
			break
		}
		if v, ok := strings.CutPrefix(line, "name:"); ok {
			name = strings.Trim(strings.TrimSpace(v), `"'`)
		}
		if v, ok := strings.CutPrefix(line, "description:"); ok {
			v = strings.TrimSpace(v)
			if v != "" && v != ">" && v != "|" && v != ">-" && v != "|-" {
				description = strings.Trim(v, `"'`)
				continue
			}
			var parts []string
			for j := i + 1; j < len(lines); j++ {
				l := lines[j]
				if !strings.HasPrefix(l, " ") && !strings.HasPrefix(l, "\t") {
					break
				}
				parts = append(parts, strings.TrimSpace(l))
			}
			description = strings.Join(parts, " ")
		}
	}
	return name, description
}
