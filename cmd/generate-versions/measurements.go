package main

import (
	"encoding/json"
	"os"

	"github.com/tovrleaf/openkata/internal/measurements"
	"github.com/tovrleaf/openkata/internal/versionindex"
)

// addMeasurements sets the quality score, token counts and security scan
// of a skill version from skillDir, the skill's folder in a checkout of main. The
// files for the version in info count. public says whether the skill is on
// the Tessl registry; it is recorded only with a score, since the site
// links to the registry from the score.
func addMeasurements(info *versionindex.Artifact, skillDir string, public bool) {
	if q, ok := measurements.QualityFor(skillDir, info.Version); ok && q.Score > 0 {
		info.TesslScore = q.Score
		info.Published = public
	}
	if t, ok := measurements.TokensFor(skillDir, info.Version); ok && t.Activation > 0 {
		info.Tokens = &versionindex.Tokens{
			Startup:    t.Startup,
			Activation: t.Activation,
			Model:      t.Model,
		}
	}
	if s, ok := measurements.SecurityFor(skillDir, info.Version); ok && s.Band != "" {
		info.Security = &versionindex.Security{
			Band:           s.Band,
			Score:          s.Score,
			Scanner:        s.Scanner,
			ScannerVersion: s.ScannerVersion,
			Findings:       securityFindings(s.Findings),
			LLMOnly:        securityFindings(s.LLMOnly),
			Accepted:       securityFindings(s.Accepted),
		}
	}
}

// securityFindings converts the findings of a security file for the index.
func securityFindings(in []measurements.SecurityFinding) []versionindex.SecurityFinding {
	var out []versionindex.SecurityFinding
	for _, f := range in {
		out = append(out, versionindex.SecurityFinding{
			Rule:        f.Rule,
			Severity:    f.Severity,
			Pattern:     f.Pattern,
			File:        f.File,
			Line:        f.Line,
			Explanation: f.Explanation,
			LLMVerdict:  f.LLMVerdict,
			Reason:      f.Reason,
		})
	}
	return out
}

// isPublic reports whether a tessl plugin file leaves the skill public.
// No file, or one that does not parse, means it is not.
func isPublic(pluginJSON []byte) bool {
	if pluginJSON == nil {
		return false
	}
	var plugin struct {
		Private bool `json:"private"`
	}
	if json.Unmarshal(pluginJSON, &plugin) != nil {
		return false
	}
	return !plugin.Private
}

func readFileOrNil(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return data
}
