package measurements

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/tovrleaf/openkata/internal/exclude"
)

// scenarioFiles are the files of a scenario that change what its eval
// tests. Its results and anything else in its folder do not.
var scenarioFiles = map[string]bool{"task.md": true, "scenario.json": true, "criteria.json": true}

// EvalFiles returns the slash-separated paths, relative to dir, of the
// files an eval reads from dir: the regular files, apart from ._* files.
// In a git repository it keeps only the files git would commit, tracked
// or not yet added, so a file git ignores, such as .DS_Store, is left
// out. The eval runner sends these files into the VM, and
// EvalContentHash hashes them.
func EvalFiles(dir string) ([]string, error) {
	var keep map[string]bool
	out, err := gitFiles(dir, "--cached", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	if out != nil {
		keep = map[string]bool{}
		for _, p := range out {
			keep[p] = true
		}
	}
	var paths []string
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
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
		if keep == nil || keep[rel] {
			paths = append(paths, rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	return paths, nil
}

// Uncommitted returns the files an eval of the skill in dir reads that
// differ from the last commit, relative to dir: new, changed or staged.
// A report made with them is stale in a checkout without them, such as
// the PR build.
func Uncommitted(dir string) ([]string, error) {
	added, err := gitFiles(dir, "--others", "--exclude-standard")
	if err != nil || added == nil {
		return nil, err
	}
	changed, err := gitOut(dir, "diff", "HEAD", "--name-only", "-z", "--relative", "--", ".")
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, rel := range append(added, changed...) {
		if (!exclude.FromInstall(rel) || isScenarioFile(rel)) && !slices.Contains(paths, rel) {
			paths = append(paths, rel)
		}
	}
	sort.Strings(paths)
	return paths, nil
}

// gitFiles runs git ls-files with args in dir, and returns the paths it
// lists, relative to dir. It returns nil when dir is not in a git
// repository.
func gitFiles(dir string, args ...string) ([]string, error) {
	return gitOut(dir, append(append([]string{"ls-files", "-z"}, args...), "--", ".")...)
}

// gitOut runs git with args in dir and splits its output on NUL. It
// returns nil when dir is not in a git repository.
func gitOut(dir string, args ...string) ([]string, error) {
	if err := exec.Command("git", "-C", dir, "rev-parse", "--is-inside-work-tree").Run(); err != nil {
		return nil, nil
	}
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		return nil, fmt.Errorf("git %s in %s: %w", strings.Join(args, " "), dir, err)
	}
	paths := []string{}
	for _, p := range strings.Split(string(out), "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	return paths, nil
}

// EvalContentHash returns one SHA-256 over what an eval of the skill in
// dir tests: the skill files the runner copies into the VM, and each
// scenario's task.md, scenario.json, criteria.json and inputs/. It
// reads the files EvalFiles returns, as the runner does.
func EvalContentHash(dir string) (string, error) {
	all, err := EvalFiles(dir)
	if err != nil {
		return "", err
	}
	var paths []string
	for _, rel := range all {
		if EvalCovers(rel) {
			paths = append(paths, rel)
		}
	}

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

// EvalCovers reports whether a change to rel, a slash-separated path
// relative to the skill, changes what an eval tests. EvalContentHash
// hashes exactly these files.
func EvalCovers(rel string) bool {
	return !exclude.FromInstall(rel) || isScenarioFile(rel)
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
