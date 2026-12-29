// Package evalresults turns the reports written by the eval runner into the
// effectiveness figures of a skill. It is given the report files, wherever
// they were read from, so the same rules apply to a working tree and to a
// released version in the bucket.
package evalresults

import (
	"encoding/json"
	"path"
	"sort"
	"strings"

	"github.com/tovrleaf/openkata/internal/versionindex"
)

// File is one report. Path is relative to the skill's evals/results folder,
// in the form "<model>/<time>.json".
type File struct {
	Path string
	Data []byte
}

// report is the part of a runner report that the index needs.
type report struct {
	SkillVersion      string  `json:"skill_version"`
	ContentSHA256     string  `json:"content_sha256"`
	ShippedSHA256     string  `json:"shipped_sha256"`
	OverallPercentage float64 `json:"overall_percentage"`
	Config            struct {
		ModelLabel string `json:"model_label"`
	} `json:"config"`
	Scenarios []struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Pass        bool    `json:"pass"`
		Percentage  float64 `json:"percentage"`
	} `json:"scenarios"`
}

// ForVersion returns the effectiveness of a skill by model, keyed by the
// model folder name, or nil when no report counts.
//
// For each model, the newest report that parses and tested the release
// counts. A report tested the release when its skill_version is version
// and its shipped_sha256 equals shipped, the hash of the version's
// security file. A report without shipped_sha256 never counts, and an
// empty shipped counts no report. Neither does a report without
// content_sha256: the runner leaves it out when a scenario did not
// finish, so its score is partial. Reports are ordered by file name, which
// is their time. A newer report that does not count, such as one for text
// not yet released, does not hide an older one that does. Files that are
// not "<model>/<name>.json" are ignored.
func ForVersion(files []File, version, shipped string) map[string]versionindex.Model {
	if shipped == "" {
		return nil
	}
	// A path given twice is one report: the later copy wins.
	byPath := map[string]File{}
	for _, f := range files {
		byPath[f.Path] = f
	}
	byModel := map[string][]File{}
	for p, f := range byPath {
		if model, _, ok := split(p); ok {
			byModel[model] = append(byModel[model], f)
		}
	}

	models := map[string]versionindex.Model{}
	for model, fs := range byModel {
		sort.Slice(fs, func(i, j int) bool { return fileName(fs[i].Path) > fileName(fs[j].Path) })
		for _, f := range fs {
			var r report
			if json.Unmarshal(f.Data, &r) != nil || r.SkillVersion != version || r.ShippedSHA256 != shipped || r.ContentSHA256 == "" {
				continue
			}
			models[model] = toModel(r)
			break
		}
	}
	if len(models) == 0 {
		return nil
	}
	return models
}

func toModel(r report) versionindex.Model {
	m := versionindex.Model{
		Label:         r.Config.ModelLabel,
		Effectiveness: round(r.OverallPercentage),
	}
	for _, s := range r.Scenarios {
		m.Scenarios = append(m.Scenarios, versionindex.Scenario{
			Name:        s.Name,
			Description: s.Description,
			Pass:        s.Pass,
			Score:       round(s.Percentage),
		})
	}
	return m
}

// split separates "<model>/<name>.json" into its model and file name.
func split(p string) (model, name string, ok bool) {
	p = path.Clean(strings.ReplaceAll(p, "\\", "/"))
	parts := strings.Split(p, "/")
	if len(parts) != 2 || parts[0] == "" || parts[0] == "." || !strings.HasSuffix(parts[1], ".json") {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func fileName(p string) string {
	_, name, _ := split(p)
	return name
}

func round(f float64) int { return int(f + 0.5) }
