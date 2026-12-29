package main

import (
	"testing"

	"github.com/tovrleaf/openkata/cmd/openkata-web/templates"
	"github.com/tovrleaf/openkata/internal/versionindex"
)

func TestApplyIndexScoresTokens(t *testing.T) {
	info := versionindex.Artifact{
		Version: "1.2.0",
		Tokens:  &versionindex.Tokens{Startup: 140, Activation: 1900, Model: "claude-sonnet-5-5"},
	}

	latest := templates.ArtifactDetail{Version: "1.2.0"}
	applyIndexScores(&latest, info, "")
	want := templates.TokenCount{Startup: 140, Activation: 1900, Model: "claude-sonnet-5-5"}
	if latest.Tokens == nil || *latest.Tokens != want {
		t.Errorf("latest version Tokens = %+v, want %+v", latest.Tokens, want)
	}

	// The count was made for the latest version only.
	older := templates.ArtifactDetail{Version: "1.1.0"}
	applyIndexScores(&older, info, "")
	if older.Tokens != nil {
		t.Errorf("older version Tokens = %+v, want none", older.Tokens)
	}

	none := templates.ArtifactDetail{Version: "1.2.0"}
	applyIndexScores(&none, versionindex.Artifact{Version: "1.2.0"}, "")
	if none.Tokens != nil {
		t.Errorf("Tokens = %+v without a count, want none", none.Tokens)
	}
}

func TestApplyIndexScoresOlderVersion(t *testing.T) {
	info := versionindex.Artifact{
		Version:    "1.2.0",
		TesslScore: 90,
		Models:     map[string]versionindex.Model{"claude-sonnet-5-6": {Effectiveness: 80}},
		Versions: map[string]versionindex.Version{
			"1.1.0": {Models: map[string]versionindex.Model{
				"claude-sonnet-5-5": {Effectiveness: 70},
				"claude-sonnet-5-6": {Effectiveness: 75},
			}},
		},
	}

	older := templates.ArtifactDetail{Version: "1.1.0"}
	applyIndexScores(&older, info, "")
	if len(older.Models) != 2 || older.Models[0].ID != "claude-sonnet-5-6" || older.Models[0].Effectiveness != 75 {
		t.Errorf("older Models = %+v, want claude-sonnet-5-6 with 75 first", older.Models)
	}
	if older.TesslScore != 0 || older.Tokens != nil || older.Security != nil {
		t.Errorf("older version got latest-only scores: %+v", older)
	}

	unlisted := templates.ArtifactDetail{Version: "1.0.0"}
	applyIndexScores(&unlisted, info, "")
	if len(unlisted.Models) != 0 {
		t.Errorf("unlisted Models = %+v, want none", unlisted.Models)
	}

	latest := templates.ArtifactDetail{Version: "1.2.0"}
	applyIndexScores(&latest, info, "")
	if len(latest.Models) != 1 || latest.TesslScore != 90 {
		t.Errorf("latest = %+v, want its own models and score", latest)
	}
}
