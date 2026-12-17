package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/tovrleaf/openkata/internal/evals"
	"github.com/tovrleaf/openkata/internal/factory"
	"github.com/tovrleaf/openkata/internal/measurements"
	"github.com/tovrleaf/openkata/internal/sandbox"
	"github.com/tovrleaf/openkata/internal/settings"
)

// evalFlags holds the flags of kobo eval. An empty or zero value keeps
// the setting from openkata.yaml.
type evalFlags struct {
	harness, model, judge, judgeModel string
	threshold                         int
	timeout                           seconds
	output, modelLabel                string
	ifStale                           bool
}

// seconds is a duration flag that also takes a bare number of seconds,
// as the old --timeout flag did.
type seconds time.Duration

func (s *seconds) String() string { return time.Duration(*s).String() }

func (s *seconds) Set(v string) error {
	if n, err := strconv.Atoi(v); err == nil {
		*s = seconds(time.Duration(n) * time.Second)
		return nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fmt.Errorf("want seconds or a duration such as 5m")
	}
	*s = seconds(d)
	return nil
}

// settingsRoot returns the nearest folder at or above dir that holds
// openkata.yaml or .git, or dir itself.
func settingsRoot(dir string) string {
	for d := dir; ; {
		for _, name := range []string{settings.File, ".git"} {
			if _, err := os.Stat(filepath.Join(d, name)); err == nil {
				return d
			}
		}
		parent := filepath.Dir(d)
		if parent == d {
			return dir
		}
		d = parent
	}
}

// runEval runs kobo eval with args. Ctrl-C ends its VMs.
func runEval(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("kobo eval", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var f evalFlags
	fs.StringVar(&f.model, "model", "", "model for the agent (required). Reports are filed by it")
	fs.StringVar(&f.harness, "harness", "", "harness that runs the agent (default: evals.harness)")
	fs.StringVar(&f.judge, "judge", "", "harness that runs the judge (default: evals.judge.harness)")
	fs.StringVar(&f.judgeModel, "judge-model", "", "model for the judge (default: evals.judge.model)")
	fs.IntVar(&f.threshold, "threshold", 0, "pass threshold percentage (default: evals.threshold)")
	fs.Var(&f.timeout, "timeout", "time allowed for each VM, such as 5m or 300 (default: evals.timeout)")
	fs.StringVar(&f.output, "output", "", "report file or folder (default: evals/results/<model>/ for a whole skill)")
	fs.StringVar(&f.modelLabel, "model-label", "", "human-readable label for the model")
	fs.BoolVar(&f.ifStale, "if-stale", false, "run only when the skill's report for the model is not current")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: kobo eval [flags] <skill-path>[/evals/scenario-N]")
		fs.PrintDefaults()
	}
	// Flags may come before or after the path.
	var paths []string
	for rest := args; ; {
		if err := fs.Parse(rest); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			break
		}
		paths = append(paths, fs.Arg(0))
		rest = fs.Args()[1:]
	}
	if len(paths) != 1 {
		fs.Usage()
		return 2
	}
	// The same limits as the settings, which the flags override.
	bad := ""
	fs.Visit(func(fl *flag.Flag) {
		switch {
		case fl.Name == "threshold" && (f.threshold < 1 || f.threshold > 100):
			bad = fmt.Sprintf("--threshold is %d: it must be a percentage from 1 to 100", f.threshold)
		case fl.Name == "timeout" && f.timeout <= 0:
			bad = fmt.Sprintf("--timeout is %s: it must be longer than 0", time.Duration(f.timeout))
		}
	})
	if bad != "" {
		fmt.Fprintf(stderr, "error: %s\n", bad)
		return 2
	}

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	s, warnings, err := settings.Load(settingsRoot(cwd), sandbox.Names())
	for _, w := range warnings {
		fmt.Fprintf(stderr, "warning: %s\n", w)
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	cfg := evalConfig(s.Evals, f)
	if cfg.Model == "" {
		fmt.Fprintln(stderr, "error: no model: pass --model. Reports are filed by model")
		return 2
	}
	skillPath, mode, scenarioName := evals.ParsePath(paths[0])
	e, err := newSkillEval(cfg, skillPath)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	e.mode, e.scenario = mode, scenarioName
	if _, err := os.Stat(filepath.Join(skillPath, "SKILL.md")); err != nil {
		fmt.Fprintf(stderr, "error: SKILL.md not found in %s\n", skillPath)
		return 1
	}
	if f.ifStale {
		if mode != evals.ModeSkill {
			fmt.Fprintln(stderr, "error: --if-stale runs a whole skill, not one scenario")
			return 2
		}
		current, report, err := measurements.EvalCurrent(skillPath, cfg.Model)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		switch {
		case current:
			fmt.Fprintf(stdout, "%s: %s is current for %s, so the eval does not run.\n", skillPath, report, cfg.Model)
			return 0
		case report == "":
			fmt.Fprintf(stdout, "%s: no report for %s, so the eval runs.\n", skillPath, cfg.Model)
		default:
			fmt.Fprintf(stdout, "%s: %s does not match the files now, so the eval runs.\n", skillPath, report)
		}
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	result, err := e.run(ctx, stdout, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return evals.ShouldExit(mode, result)
}

// skillEval is one eval of a skill. kobo eval sets it up from its flags,
// and kobo run from the settings.
type skillEval struct {
	cfg          evals.Config
	agent, judge sandbox.Harness
	path         string     // the skill's folder
	mode         evals.Mode // a whole skill, unless set
	scenario     string     // the one scenario to run, in ModeScenario
	// strict writes no report when a scenario does not finish, and
	// returns why. By hand, such a scenario scores 0 in the report.
	strict bool
	// log, when set, gets each VM job of the eval.
	log func(evals.JobLog)
	// prefix, when set, names the eval's VMs, so the next kobo run
	// removes the ones a killed run left.
	prefix string
}

// newSkillEval sets up the eval of the skill in path with cfg's
// harnesses. The judge's model defaults to its harness's.
func newSkillEval(cfg evals.Config, path string) (skillEval, error) {
	agent, err := sandbox.Lookup(cfg.Harness)
	if err != nil {
		return skillEval{}, fmt.Errorf("the agent's harness: %w", err)
	}
	judge, err := sandbox.Lookup(cfg.Judge)
	if err != nil {
		return skillEval{}, fmt.Errorf("the judge's harness: %w", err)
	}
	if cfg.JudgeModel == "" {
		cfg.JudgeModel = judge.DefaultJudgeModel()
	}
	return skillEval{cfg: cfg, agent: agent, judge: judge, path: path, mode: evals.ModeSkill}, nil
}

// run runs the eval's scenarios and writes the report. It returns the
// overall result, or why the eval stopped. A cancel of ctx ends its VMs.
func (e skillEval) run(ctx context.Context, stdout, stderr io.Writer) (evals.EvalResult, error) {
	cfg := e.cfg
	scenarios, err := evals.DiscoverScenarios(e.path)
	if err != nil || len(scenarios) == 0 {
		return evals.EvalResult{}, fmt.Errorf("no eval scenarios found in %s/evals/", e.path)
	}
	if e.mode == evals.ModeScenario {
		scenarios = slices.DeleteFunc(scenarios, func(s evals.Scenario) bool { return s.Name != e.scenario })
		if len(scenarios) == 0 {
			return evals.EvalResult{}, fmt.Errorf("scenario %s not found", e.scenario)
		}
	}
	for _, sc := range scenarios {
		for _, w := range sc.Warnings {
			fmt.Fprintf(stderr, "warning: %s: %s\n", sc.Name, w)
		}
	}
	if files, err := measurements.Uncommitted(e.path); err != nil {
		fmt.Fprintf(stderr, "warning: %v\n", err)
	} else if len(files) > 0 {
		fmt.Fprintf(stderr, "warning: the eval reads files that are not committed: %s. Commit them with the report, or the PR build finds the report stale.\n", strings.Join(files, ", "))
	}

	if err := sandbox.CheckMsb(); err != nil {
		return evals.EvalResult{}, err
	}
	agentSecrets, err := e.agent.Secrets()
	if err != nil {
		return evals.EvalResult{}, fmt.Errorf("%s: %w", e.agent.Name(), err)
	}
	judgeSecrets := agentSecrets
	if e.judge.Name() != e.agent.Name() {
		if judgeSecrets, err = e.judge.Secrets(); err != nil {
			return evals.EvalResult{}, fmt.Errorf("%s: %w", e.judge.Name(), err)
		}
	}

	// Build snapshots before scenarios run in parallel. Evals need no
	// toolchain, so their snapshots keep their names. A cancel stops a
	// snapshot build too.
	snaps := &sandbox.Snapshots{Exec: sandbox.OSExecutor{}, Out: stderr}
	agentSnap, err := snaps.Ensure(ctx, e.agent, sandbox.Toolchain{})
	if err != nil {
		return evals.EvalResult{}, fmt.Errorf("snapshot for %s: %w", e.agent.Name(), err)
	}
	judgeSnap, err := snaps.Ensure(ctx, e.judge, sandbox.Toolchain{})
	if err != nil {
		return evals.EvalResult{}, fmt.Errorf("snapshot for %s: %w", e.judge.Name(), err)
	}

	var sb sandbox.Sandbox = sandbox.NewMsb(cfg.Timeout)
	if e.prefix != "" {
		sb = sandbox.NewNamedMsb(cfg.Timeout, e.prefix)
	}
	runner := &evals.Runner{
		Sandbox:     sb,
		Agent:       e.agent,
		Snapshot:    agentSnap,
		Model:       cfg.Model,
		Secrets:     agentSecrets,
		Judge:       evals.NewJudge(sb, e.judge, judgeSnap, cfg.JudgeModel, judgeSecrets),
		Concurrency: cfg.Concurrency,
		SkillPath:   e.path,
		Log:         e.log,
	}

	fmt.Fprintf(stdout, "%s (%s %s, judged by %s %s)\n", e.path, e.agent.Name(), cfg.Model, e.judge.Name(), cfg.JudgeModel)
	results := runner.Run(ctx, scenarios)
	unfinished := evals.Errors(results)
	if unfinished != nil && e.strict {
		return evals.EvalResult{}, fmt.Errorf("some scenarios did not finish, so no report is written:\n%w", unfinished)
	}
	result := evals.ComputeOverall(results, cfg.Threshold)
	evals.PrintOverall(result)

	direct := false
	if cfg.Output == "" && e.mode == evals.ModeSkill {
		cfg.Output = evals.AutoResolvePath(e.path, cfg.Model, time.Now())
		direct = true
	}
	if cfg.Output != "" {
		if err := evals.WriteJSONOutput(cfg.Output, evals.SkillName(e.path), e.path, cfg, result, direct); err != nil {
			return result, fmt.Errorf("writing the report: %w", err)
		}
		if unfinished != nil {
			fmt.Fprintln(stderr, "Some scenarios did not finish, so the report does not count as current. Run the eval again.")
		}
	}
	return result, nil
}

// evalPassed reads what an eval that kobo run started ended with: a
// pass, a low score, or an error that stops the run. A usage limit
// wraps factory.ErrLimit.
func evalPassed(result evals.EvalResult, err error) (bool, error) {
	var limit *evals.LimitError
	switch {
	case errors.As(err, &limit):
		return false, fmt.Errorf("%w: %v", factory.ErrLimit, err)
	case err != nil:
		return false, err
	}
	return result.Pass, nil
}

// evalConfig puts the flags over the evals settings.
func evalConfig(s settings.Evals, f evalFlags) evals.Config {
	cfg := evals.Config{
		Harness:     s.Harness,
		Judge:       s.Judge.Harness,
		JudgeModel:  s.Judge.Model,
		Threshold:   s.Threshold,
		Timeout:     time.Duration(s.Timeout),
		Concurrency: s.Concurrency,
	}
	set := func(dst *string, v string) {
		if v != "" {
			*dst = v
		}
	}
	set(&cfg.Harness, f.harness)
	set(&cfg.Judge, f.judge)
	set(&cfg.Model, f.model)
	set(&cfg.JudgeModel, f.judgeModel)
	set(&cfg.Output, f.output)
	set(&cfg.ModelLabel, f.modelLabel)
	if f.threshold > 0 {
		cfg.Threshold = f.threshold
	}
	if f.timeout > 0 {
		cfg.Timeout = time.Duration(f.timeout)
	}
	return cfg
}
