package measurements

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tovrleaf/openkata/internal/exclude"
)

// scenarioFiles are the files of a scenario that change what its eval
// tests. Its results and anything else in its folder do not.
var scenarioFiles = map[string]bool{"task.md": true, "scenario.json": true, "criteria.json": true}

// EvalContentHash returns one SHA-256 over what an eval of the skill in
// dir tests: the skill files the runner copies into the VM, and each
// scenario's task.md, scenario.json, criteria.json and inputs/. Like the
// runner, it reads regular files only and skips ._* files.
func EvalContentHash(dir string) (string, error) {
	var paths []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !d.Type().IsRegular() || strings.HasPrefix(d.Name(), "._") {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !exclude.FromInstall(rel) || isScenarioFile(rel) {
			paths = append(paths, rel)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(paths)

	sum := sha256.New()
	for _, rel := range paths {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return "", err
		}
		// Each part is prefixed with its length, so parts cannot run together.
		fmt.Fprintf(sum, "%d:%s%d:", len(rel), rel, len(data))
		sum.Write(data)
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

// isScenarioFile reports whether rel, relative to the skill, is a file
// of a scenario that the eval uses.
func isScenarioFile(rel string) bool {
	parts := strings.SplitN(rel, "/", 4)
	if len(parts) < 3 || parts[0] != "evals" || !strings.HasPrefix(parts[1], "scenario-") {
		return false
	}
	return (len(parts) == 3 && scenarioFiles[parts[2]]) || (len(parts) == 4 && parts[2] == "inputs")
}

// ResultsFolder is the folder name of a model's eval reports.
func ResultsFolder(model string) string {
	return strings.NewReplacer("/", "_", "\\", "_", "..", "_").Replace(model)
}

// EvalCurrent reports whether the skill in dir has a current eval report
// for model: the newest report in evals/results/<model>/ holds the
// content_sha256 of the skill's files now. A report without the field
// is never current. It also returns the newest report's path, or "".
func EvalCurrent(dir, model string) (bool, string, error) {
	folder := filepath.Join(dir, "evals", "results", ResultsFolder(model))
	entries, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	newest := ""
	for _, e := range entries {
		if !e.IsDir() && path.Ext(e.Name()) == ".json" && e.Name() > newest {
			newest = e.Name()
		}
	}
	if newest == "" {
		return false, "", nil
	}
	report := filepath.Join(folder, newest)
	data, err := os.ReadFile(report)
	if err != nil {
		return false, report, err
	}
	var head struct {
		ContentSHA256 string `json:"content_sha256"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return false, report, fmt.Errorf("%s: %w", report, err)
	}
	if head.ContentSHA256 == "" {
		return false, report, nil
	}
	now, err := EvalContentHash(dir)
	if err != nil {
		return false, report, err
	}
	return head.ContentSHA256 == now, report, nil
}
