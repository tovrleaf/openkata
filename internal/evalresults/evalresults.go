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
// For each model, the newest report that parses and was run against
// version counts. Reports are ordered by file name, which is their time. A
// newer report for another version, such as one for a release still to
// come, does not hide it. This is the rule of internal/measurements. Files
// that are not "<model>/<name>.json" are ignored.
func ForVersion(files []File, version string) map[string]versionindex.Model {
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
			if json.Unmarshal(f.Data, &r) != nil || r.SkillVersion != version {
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

// Newest returns, for each model, the path of its newest report, sorted. Paths that are not "<model>/<name>.json" are ignored.
func Newest(paths []string) []string {
	newest := map[string]string{}
	for _, p := range paths {
		model, name, ok := split(p)
		if !ok {
			continue
		}
		if cur, seen := newest[model]; !seen || name > fileName(cur) {
			newest[model] = p
		}
	}
	out := make([]string, 0, len(newest))
	for _, p := range newest {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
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
