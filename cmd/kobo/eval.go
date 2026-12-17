package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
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

func knownHarness(name string) bool { return slices.Contains(sandbox.Names(), name) }

// loadSettings reads openkata.yaml from root. An unknown harness's
// error lists the known ones.
func loadSettings(root string) (settings.Settings, []string, error) {
	s, warnings, err := settings.Load(root, knownHarness)
	if errors.Is(err, settings.ErrUnknownHarness) {
		err = fmt.Errorf("%w. The known harnesses are: %s", err, strings.Join(sandbox.Names(), ", "))
	}
	return s, warnings, err
}

// runEval runs kobo eval with args.
func runEval(args []string, stdout, stderr io.Writer) int {
	return evalSkill(args, stdout, stderr, &evalHooks{})
}

// evalHooks change kobo eval when kobo run starts it.
type evalHooks struct {
	// Strict writes no report when a scenario does not finish, and sets
	// Err to why. By hand, such a scenario scores 0 in the report.
	Strict bool
	Err    error
	// Report is the report written, if any.
	Report string
	// Log, when set, gets each VM job of the eval.
	Log func(evals.JobLog)
	// Ctx, when set, is the run's context: a cancel ends the eval's VMs.
	Ctx context.Context
	// Prefix, when set, names the eval's VMs, so the next kobo run
	// removes the ones a killed run left.
	Prefix string
}

// boundSandbox runs each job with the run's context. The eval runner
// and the judge start their jobs without one.
type boundSandbox struct {
	sandbox.Sandbox
	ctx context.Context
}

func (b boundSandbox) Run(_ context.Context, job sandbox.Job) (sandbox.Result, error) {
	return b.Sandbox.Run(b.ctx, job)
}

// bindContext gives sb the run's context, when kobo run set one.
func bindContext(sb sandbox.Sandbox, h *evalHooks) sandbox.Sandbox {
	if h.Ctx == nil {
		return sb
	}
	return boundSandbox{Sandbox: sb, ctx: h.Ctx}
}

// evalOutcome reads what an eval that kobo run started ended with: a
// pass, a low score, or an error that stops the run. A usage limit
// wraps factory.ErrLimit.
func evalOutcome(code int, h *evalHooks) (bool, error) {
	var limit *evals.LimitError
	switch {
	case errors.As(h.Err, &limit):
		return false, fmt.Errorf("%w: %v", factory.ErrLimit, h.Err)
	case h.Err != nil:
		return false, h.Err
	case code != 0 && h.Report == "":
		return false, errors.New("kobo eval stopped before it wrote a report. Its output is above")
	}
	return code == 0, nil
}

// evalSkill runs kobo eval with args and hooks.
func evalSkill(args []string, stdout, stderr io.Writer, h *evalHooks) int {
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

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	s, warnings, err := loadSettings(settingsRoot(cwd))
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
	agentH, err := sandbox.Lookup(cfg.Harness)
	if err != nil {
		fmt.Fprintf(stderr, "error: --harness: %v\n", err)
		return 2
	}
	judgeH, err := sandbox.Lookup(cfg.Judge)
	if err != nil {
		fmt.Fprintf(stderr, "error: --judge: %v\n", err)
		return 2
	}
	if cfg.JudgeModel == "" {
		cfg.JudgeModel = judgeH.DefaultJudgeModel()
	}

	skillPath, mode, scenarioName := evals.ParsePath(paths[0])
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

	scenarios, err := evals.DiscoverScenarios(skillPath)
	if err != nil || len(scenarios) == 0 {
		fmt.Fprintf(stderr, "error: no eval scenarios found in %s/evals/\n", skillPath)
		return 1
	}
	if mode == evals.ModeScenario {
		scenarios = slices.DeleteFunc(scenarios, func(s evals.Scenario) bool { return s.Name != scenarioName })
		if len(scenarios) == 0 {
			fmt.Fprintf(stderr, "error: scenario %s not found\n", scenarioName)
			return 1
		}
	}
	for _, sc := range scenarios {
		for _, w := range sc.Warnings {
			fmt.Fprintf(stderr, "warning: %s: %s\n", sc.Name, w)
		}
	}
	if files, err := measurements.Uncommitted(skillPath); err != nil {
		fmt.Fprintf(stderr, "warning: %v\n", err)
	} else if len(files) > 0 {
		fmt.Fprintf(stderr, "warning: the eval reads files that are not committed: %s. Commit them with the report, or the PR build finds the report stale.\n", strings.Join(files, ", "))
	}

	if err := sandbox.CheckMsb(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	agentSecrets, err := agentH.Secrets()
	if err != nil {
		fmt.Fprintf(stderr, "error: %s: %v\n", agentH.Name(), err)
		return 1
	}
	judgeSecrets := agentSecrets
	if judgeH.Name() != agentH.Name() {
		if judgeSecrets, err = judgeH.Secrets(); err != nil {
			fmt.Fprintf(stderr, "error: %s: %v\n", judgeH.Name(), err)
			return 1
		}
	}

	// Build snapshots before scenarios run in parallel. Evals need no
	// toolchain, so their snapshots keep their names.
	// kobo run's context, so a Ctrl-C stops a snapshot build too.
	ctx := context.Background()
	if h.Ctx != nil {
		ctx = h.Ctx
	}
	snaps := &sandbox.Snapshots{Exec: sandbox.OSExecutor{}, Out: stderr}
	agentSnap, err := snaps.Ensure(ctx, agentH, sandbox.Toolchain{})
	if err != nil {
		fmt.Fprintf(stderr, "error: snapshot for %s: %v\n", agentH.Name(), err)
		return 1
	}
	judgeSnap, err := snaps.Ensure(ctx, judgeH, sandbox.Toolchain{})
	if err != nil {
		fmt.Fprintf(stderr, "error: snapshot for %s: %v\n", judgeH.Name(), err)
		return 1
	}

	var sb sandbox.Sandbox = sandbox.NewMsb(time.Duration(cfg.Timeout) * time.Second)
	if h.Prefix != "" {
		sb = sandbox.NewNamedMsb(time.Duration(cfg.Timeout)*time.Second, h.Prefix)
	}
	sb = bindContext(sb, h)
	runner := &evals.Runner{
		Sandbox:     sb,
		Agent:       agentH,
		Snapshot:    agentSnap,
		Model:       cfg.Model,
		Secrets:     agentSecrets,
		Judge:       evals.NewJudge(sb, judgeH, judgeSnap, cfg.JudgeModel, judgeSecrets),
		Concurrency: cfg.Concurrency,
		SkillPath:   skillPath,
		Log:         h.Log,
	}

	fmt.Fprintf(stdout, "%s (%s %s, judged by %s %s)\n", skillPath, agentH.Name(), cfg.Model, judgeH.Name(), cfg.JudgeModel)
	results := runner.Run(scenarios)
	if err := evals.Errors(results); err != nil && h.Strict {
		h.Err = err
		fmt.Fprintf(stderr, "error: some scenarios did not finish, so no report is written:\n%v\n", err)
		return 1
	}
	result := evals.ComputeOverall(results, cfg.Threshold)
	evals.PrintOverall(result)

	direct := false
	if cfg.Output == "" && mode == evals.ModeSkill {
		cfg.Output = evals.AutoResolvePath(skillPath, cfg.Model, time.Now())
		direct = true
	}
	if cfg.Output != "" {
		if err := evals.WriteJSONOutput(cfg.Output, evals.SkillName(skillPath), skillPath, cfg, result, direct); err != nil {
			fmt.Fprintf(stderr, "error writing the report: %v\n", err)
			return 1
		}
		h.Report = cfg.Output
		if evals.Errors(results) != nil {
			fmt.Fprintln(stderr, "Some scenarios did not finish, so the report does not count as current. Run the eval again.")
		}
	}
	return evals.ShouldExit(mode, result)
}

// evalConfig puts the flags over the evals settings.
func evalConfig(s settings.Evals, f evalFlags) evals.Config {
	cfg := evals.Config{
		Harness:     s.Harness,
		Judge:       s.Judge.Harness,
		JudgeModel:  s.Judge.Model,
		Threshold:   s.Threshold,
		Timeout:     int(time.Duration(s.Timeout).Seconds()),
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
		cfg.Timeout = int(time.Duration(f.timeout).Seconds())
	}
	return cfg
}
