package main

import (
	"encoding/json"
	"os"

	"github.com/tovrleaf/openkata/internal/measurements"
	"github.com/tovrleaf/openkata/internal/versionindex"
)

// addMeasurements sets the quality score and token counts of a skill
// version from skillDir, the skill's folder in a checkout of main. The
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
