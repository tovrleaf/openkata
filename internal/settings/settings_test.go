package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var known = []string{"claude-code"}

func write(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestLoadRepositoryFile(t *testing.T) {
	// The old runner's variables give warnings, so a shell that still
	// sets them must not fail this test.
	for name := range oldEnv {
		t.Setenv(name, "")
	}
	s, warnings, err := Load("../..", known)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Errorf("Load() warnings = %v, want none", warnings)
	}
	f := s.Factory
	if f.Concurrency != 2 || f.TaskTries != 3 || f.VerificationRounds != 3 || time.Duration(f.JobTimeout) != 30*time.Minute {
		t.Errorf("Load() factory = %+v, want the spec's values", f)
	}
	if f.GitHubApp.AppID != 6324720 {
		t.Errorf("Load() github_app.app_id = %d, want 6324720", f.GitHubApp.AppID)
	}
	if f.Roles.Builder.Model != "claude-sonnet-5-5" || f.Roles.Verifier.Model != "claude-opus-5-5" || !f.Roles.Reviewer.On() {
		t.Errorf("Load() roles = %+v, want the spec's models and the reviewer on", f.Roles)
	}
	if len(f.Toolchain.Install) == 0 || f.Toolchain.Memory != "4G" || f.Toolchain.CPUs != 4 {
		t.Errorf("Load() toolchain = %+v, want install steps, 4G and 4 CPUs", f.Toolchain)
	}
	if s.Evals.Model != "claude-sonnet-5-5" || s.Evals.Threshold != 95 || time.Duration(s.Evals.Timeout) != 5*time.Minute {
		t.Errorf("Load() evals = %+v, want the spec's values", s.Evals)
	}
}

func TestLoadGitHubAppDefaultsToZero(t *testing.T) {
	if got := Defaults().Factory.GitHubApp.AppID; got != 0 {
		t.Errorf("Defaults() app_id = %d, want 0", got)
	}
	s, _, err := Load(write(t, map[string]string{File: "factory:\n  github_app: { app_id: 42 }\n"}), known)
	if err != nil || s.Factory.GitHubApp.AppID != 42 {
		t.Errorf("Load() = %d, %v, want 42", s.Factory.GitHubApp.AppID, err)
	}
}

func TestLoadMissingFileGivesDefaults(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"no file":    nil,
		"empty file": {File: ""},
	} {
		t.Run(name, func(t *testing.T) {
			s, _, err := Load(write(t, files), known)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(s, Defaults()) {
				t.Errorf("Load() = %+v, want the defaults", s)
			}
		})
	}
}

func TestLoadKeepsDefaultsForMissingKeys(t *testing.T) {
	s, _, err := Load(write(t, map[string]string{File: `
factory:
  concurrency: 1
  roles:
    reviewer: { model: other-model, enabled: false }
evals:
  timeout: 10m
`}), known)
	if err != nil {
		t.Fatal(err)
	}
	want := Defaults()
	want.Factory.Concurrency = 1
	want.Factory.Roles.Reviewer.Model = "other-model"
	off := false
	want.Factory.Roles.Reviewer.Enabled = &off
	want.Evals.Timeout = Duration(10 * time.Minute)
	if !reflect.DeepEqual(s, want) {
		t.Errorf("Load() =\n%+v\nwant\n%+v", s, want)
	}
	if s.Factory.Roles.Reviewer.On() {
		t.Error("reviewer On() = true, want false when enabled: false")
	}
}

func TestLoadErrors(t *testing.T) {
	tests := map[string]string{
		"unknown harness":         "evals:\n  judge: { harness: codex }\n",
		"unknown key":             "factory:\n  concurency: 3\n",
		"unknown github_app key":  "factory:\n  github_app: { app_key: 1 }\n",
		"planner harness":         "factory:\n  roles:\n    planner: { harness: codex }\n",
		"reviewer harness":        "factory:\n  roles:\n    reviewer: { harness: claude-code }\n",
		"enabled on the verifier": "factory:\n  roles:\n    verifier: { enabled: false }\n",
		"enabled on the judge":    "evals:\n  judge: { enabled: false }\n",
		"bad duration":            "factory:\n  job_timeout: half an hour\n",
		"not YAML":                "factory: [",
	}
	wants := map[string]string{
		"unknown harness":        `evals.judge.harness names the unknown harness "codex"`,
		"unknown key":            "concurency",
		"unknown github_app key": "app_key",
		"bad duration":           "is not a duration",
		"not YAML":               File,
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			_, _, err := Load(write(t, map[string]string{File: data}), known)
			if err == nil || !strings.Contains(err.Error(), wants[name]) {
				t.Errorf("Load() error = %v, want it to hold %q", err, wants[name])
			}
		})
	}
}

func TestLoadWarnsAboutOldSettings(t *testing.T) {
	t.Setenv("OPENKATA_EVAL_MODEL", "claude-sonnet-5-5")
	t.Setenv("OPENKATA_EVAL_BACKEND", "kiro")
	_, warnings, err := Load(write(t, map[string]string{".openkata-eval.yaml": "threshold: 90\n"}), known)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(warnings, "\n")
	for _, want := range []string{
		".openkata-eval.yaml is no longer read. Move its settings to the evals section of openkata.yaml",
		"OPENKATA_EVAL_MODEL is no longer read. Use the --model flag of kobo eval",
		"OPENKATA_EVAL_BACKEND is no longer read and has no effect",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("warnings =\n%s\nwant %q", all, want)
		}
	}
}

// A number that would hang, break or pass every run is an error that
// names its key.
func TestLoadRefusesBadNumbers(t *testing.T) {
	for data, key := range map[string]string{
		"factory:\n  concurrency: 0\n":         "factory.concurrency",
		"factory:\n  task_tries: -1\n":         "factory.task_tries",
		"factory:\n  verification_rounds: 0\n": "factory.verification_rounds",
		"factory:\n  job_timeout: 0s\n":        "factory.job_timeout",
		"factory:\n  toolchain: { cpus: 0 }\n": "factory.toolchain.cpus",
		"evals:\n  concurrency: 0\n":           "evals.concurrency",
		"evals:\n  timeout: -5m\n":             "evals.timeout",
		"evals:\n  threshold: 0\n":             "evals.threshold",
		"evals:\n  threshold: 101\n":           "evals.threshold",
	} {
		_, _, err := Load(write(t, map[string]string{File: data}), known)
		if err == nil || !strings.Contains(err.Error(), key) {
			t.Errorf("Load(%q) error = %v, want it to name %s", data, err, key)
		}
	}
}

func TestBoard(t *testing.T) {
	if _, err := Defaults().Factory.Board(); err != ErrNoBoard {
		t.Errorf("Board() error = %v, want ErrNoBoard", err)
	}
	s, _, err := Load("../..", known)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := s.Factory.Board(); err != nil || b.Owner != "tovrleaf" || b.Number != 1 {
		t.Errorf("Board() = %+v, %v, want tovrleaf 1", b, err)
	}
	for name, yml := range map[string]string{
		"owner only":  "factory:\n  board: { owner: me }\n",
		"number only": "factory:\n  board: { number: 3 }\n",
		"negative":    "factory:\n  board: { owner: me, number: -1 }\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := Load(write(t, map[string]string{File: yml}), known)
			if err == nil || !strings.Contains(err.Error(), "factory.board") {
				t.Errorf("Load() error = %v, want one naming factory.board", err)
			}
		})
	}
	s, _, err = Load(write(t, map[string]string{File: "factory:\n  board: { owner: me, number: 3 }\n"}), known)
	if b, e := s.Factory.Board(); err != nil || e != nil || b.Number != 3 {
		t.Errorf("Board() = %+v, %v, %v, want number 3", b, e, err)
	}
}
