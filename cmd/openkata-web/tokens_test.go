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
