// Package settings reads openkata.yaml, the settings of the factory and
// of evals, from the root of the repository. A missing key gets its
// default, and a flag can override any value for one run.
package settings

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// File is the name of the settings file at the root of the repository.
const File = "openkata.yaml"

// Settings holds both sections of openkata.yaml.
type Settings struct {
	Factory Factory `yaml:"factory"`
	Evals   Evals   `yaml:"evals"`
}

// Factory holds the settings of kobo run.
type Factory struct {
	// Concurrency is how many builder tasks run at once. The verifier,
	// the reviewer and the evals run outside it.
	Concurrency int `yaml:"concurrency"`
	// TaskTries is how many times a task may fail before the run stops.
	TaskTries int `yaml:"task_tries"`
	// VerificationRounds is how many times verification may fail.
	VerificationRounds int       `yaml:"verification_rounds"`
	JobTimeout         Duration  `yaml:"job_timeout"`
	Roles              Roles     `yaml:"roles"`
	Toolchain          Toolchain `yaml:"toolchain"`
	GitHubApp          GitHubApp `yaml:"github_app"`
	// BoardRef is the factory.board key. Read it with Board.
	BoardRef BoardRef `yaml:"board"`
}

// BoardRef is the GitHub Project board that holds a card for each
// work item.
type BoardRef struct {
	// Owner is the user or organization that owns the board.
	Owner string `yaml:"owner"`
	// Number is the board's number in its owner's list of projects.
	Number int `yaml:"number"`
}

// ErrNoBoard says that factory.board is not set.
var ErrNoBoard = errors.New("factory.board is not set in " + File)

// Board returns the board, or ErrNoBoard when none is set. Load has
// already refused a board with only one of its two keys.
func (f Factory) Board() (BoardRef, error) {
	if f.BoardRef.Owner == "" && f.BoardRef.Number == 0 {
		return BoardRef{}, ErrNoBoard
	}
	return f.BoardRef, nil
}

// GitHubApp is the GitHub App that pushes and opens pull requests. Its
// key is read from ~/.config/openkata/github-app.pem.
type GitHubApp struct {
	// AppID is the app's ID. Zero means no app is set up.
	AppID int64 `yaml:"app_id"`
}

// Roles names the harness and model of each agent the factory runs.
type Roles struct {
	Planner  Planner  `yaml:"planner"`
	Builder  Role     `yaml:"builder"`
	Verifier Role     `yaml:"verifier"`
	Reviewer Reviewer `yaml:"reviewer"`
	PRWriter Role     `yaml:"pr_writer"`
}

// Role is one agent: the harness that runs it and its model.
type Role struct {
	Harness string `yaml:"harness"`
	Model   string `yaml:"model"`
}

// Planner is the model kobo new starts Claude Code with. The planner
// runs on the host, so it has no harness to choose.
type Planner struct {
	Model string `yaml:"model"`
}

// Reviewer is the model of the reviewer. It runs in the verifier's VM,
// so it uses the verifier's harness. Enabled turns it off when false.
type Reviewer struct {
	Model   string `yaml:"model"`
	Enabled *bool  `yaml:"enabled"`
}

// On reports whether the reviewer runs. It runs unless turned off.
func (r Reviewer) On() bool { return r.Enabled == nil || *r.Enabled }

// Toolchain is what this repository's builds need in a VM.
type Toolchain struct {
	Install []string `yaml:"install"`
	Domains []string `yaml:"domains"`
	Memory  string   `yaml:"memory"`
	CPUs    int      `yaml:"cpus"`
}

// Evals holds the settings of kobo eval.
type Evals struct {
	Harness string `yaml:"harness"`
	Judge   Role   `yaml:"judge"`
	// Model is the agent model kobo run and make ci use. kobo eval run by
	// hand takes it from --model.
	Model       string   `yaml:"model"`
	Threshold   int      `yaml:"threshold"`
	Timeout     Duration `yaml:"timeout"`
	Concurrency int      `yaml:"concurrency"`
}

// Duration is a time.Duration written as "30m" or "5m".
type Duration time.Duration

func (d *Duration) UnmarshalYAML(n *yaml.Node) error {
	v, err := time.ParseDuration(n.Value)
	if err != nil {
		return fmt.Errorf("line %d: %q is not a duration such as 5m or 30m", n.Line, n.Value)
	}
	*d = Duration(v)
	return nil
}

// Defaults returns the settings used for any key the file leaves out.
func Defaults() Settings {
	opus := Role{Harness: "claude-code", Model: "claude-opus-5-5"}
	sonnet := Role{Harness: "claude-code", Model: "claude-sonnet-5-5"}
	return Settings{
		Factory: Factory{
			Concurrency:        2,
			TaskTries:          3,
			VerificationRounds: 3,
			JobTimeout:         Duration(30 * time.Minute),
			Roles: Roles{Planner: Planner{Model: opus.Model}, Builder: sonnet, Verifier: opus,
				Reviewer: Reviewer{Model: opus.Model}, PRWriter: sonnet},
			Toolchain: Toolchain{Memory: "4G", CPUs: 4},
		},
		Evals: Evals{
			Harness:     "claude-code",
			Judge:       opus,
			Model:       "claude-sonnet-5-5",
			Threshold:   95,
			Timeout:     Duration(5 * time.Minute),
			Concurrency: 2,
		},
	}
}

// oldEnv maps each variable of the old eval runner to what replaces it,
// or to "" when nothing does.
var oldEnv = map[string]string{
	"OPENKATA_EVAL_HARNESS":        "evals.harness in " + File,
	"OPENKATA_EVAL_JUDGE":          "evals.judge.harness in " + File,
	"OPENKATA_EVAL_MODEL":          "the --model flag of kobo eval, or evals.model in " + File,
	"OPENKATA_EVAL_JUDGE_MODEL":    "evals.judge.model in " + File,
	"OPENKATA_EVAL_THRESHOLD":      "evals.threshold in " + File,
	"OPENKATA_EVAL_TIMEOUT":        "evals.timeout in " + File,
	"OPENKATA_EVAL_BACKEND":        "",
	"OPENKATA_EVAL_DIRECT_TIMEOUT": "",
	"OPENKATA_EVAL_HTTP_BASE_URL":  "",
	"OPENKATA_EVAL_HTTP_API_KEY":   "",
}

// oldFile is the old eval runner's settings file.
const oldFile = ".openkata-eval.yaml"

// Load reads openkata.yaml from root over the defaults. A missing file
// gives the defaults. Every harness it names must be one of known, unless
// known is nil. It returns warnings for old settings that are no longer
// read.
func Load(root string, known []string) (Settings, []string, error) {
	s := Defaults()
	var warnings []string

	data, err := os.ReadFile(filepath.Join(root, File))
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return s, nil, err
	default:
		dec := yaml.NewDecoder(strings.NewReader(string(data)))
		dec.KnownFields(true)
		// An empty file holds no settings, and decoding it gives io.EOF.
		if err := dec.Decode(&s); err != nil && !errors.Is(err, io.EOF) {
			return s, nil, fmt.Errorf("%s: %w", File, err)
		}
	}

	if _, err := os.Stat(filepath.Join(root, oldFile)); err == nil {
		warnings = append(warnings, fmt.Sprintf("%s is no longer read. Move its settings to the evals section of %s", oldFile, File))
	}
	names := make([]string, 0, len(oldEnv))
	for name := range oldEnv {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		switch {
		case os.Getenv(name) == "":
		case oldEnv[name] == "":
			warnings = append(warnings, fmt.Sprintf("%s is no longer read and has no effect", name))
		default:
			warnings = append(warnings, fmt.Sprintf("%s is no longer read. Use %s", name, oldEnv[name]))
		}
	}

	for _, h := range s.harnesses() {
		if known != nil && !slices.Contains(known, h.name) {
			return s, warnings, fmt.Errorf("%s: %s names the unknown harness %q. The known harnesses are: %s",
				File, h.key, h.name, strings.Join(known, ", "))
		}
	}
	if err := s.checkNumbers(); err != nil {
		return s, warnings, fmt.Errorf("%s: %w", File, err)
	}
	return s, warnings, nil
}

// checkNumbers refuses a number that would hang a run, break it or let
// every eval pass.
func (s Settings) checkNumbers() error {
	f, e := s.Factory, s.Evals
	for _, n := range []struct {
		key string
		v   int
	}{
		{"factory.concurrency", f.Concurrency},
		{"factory.task_tries", f.TaskTries},
		{"factory.verification_rounds", f.VerificationRounds},
		{"factory.toolchain.cpus", f.Toolchain.CPUs},
		{"evals.concurrency", e.Concurrency},
	} {
		if n.v < 1 {
			return fmt.Errorf("%s is %d: it must be 1 or more", n.key, n.v)
		}
	}
	for _, d := range []struct {
		key string
		v   Duration
	}{
		{"factory.job_timeout", f.JobTimeout},
		{"evals.timeout", e.Timeout},
	} {
		if d.v <= 0 {
			return fmt.Errorf("%s is %s: it must be longer than 0", d.key, time.Duration(d.v))
		}
	}
	if e.Threshold < 1 || e.Threshold > 100 {
		return fmt.Errorf("evals.threshold is %d: it must be a percentage from 1 to 100", e.Threshold)
	}
	if b := f.BoardRef; (b.Owner == "") != (b.Number == 0) {
		return errors.New("factory.board needs both owner and number")
	}
	if f.BoardRef.Number < 0 {
		return fmt.Errorf("factory.board.number is %d: it must be 1 or more", f.BoardRef.Number)
	}
	return nil
}

type namedHarness struct{ key, name string }

// harnesses lists every harness name the settings give, with its key.
func (s Settings) harnesses() []namedHarness {
	r := s.Factory.Roles
	return []namedHarness{
		{"factory.roles.builder.harness", r.Builder.Harness},
		{"factory.roles.verifier.harness", r.Verifier.Harness},
		{"factory.roles.pr_writer.harness", r.PRWriter.Harness},
		{"evals.harness", s.Evals.Harness},
		{"evals.judge.harness", s.Evals.Judge.Harness},
	}
}
