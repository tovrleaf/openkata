package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/tovrleaf/openkata/internal/evals"
	"github.com/tovrleaf/openkata/internal/sandbox"
)

func usage() {
	fmt.Fprintf(os.Stderr, "Usage: openkata-eval [flags] <skill-path|scenario-path>\n\n")
	fmt.Fprintf(os.Stderr, "Examples:\n")
	fmt.Fprintf(os.Stderr, "  openkata-eval skills/commit-conventions\n")
	fmt.Fprintf(os.Stderr, "  openkata-eval skills/commit-conventions/evals/scenario-0\n\n")
	fmt.Fprintf(os.Stderr, "Flags:\n")
	flag.PrintDefaults()
}

func main() {
	var flags flagValues
	flag.StringVar(&flags.harness, "harness", "", "harness that runs the agent (default claude-code)")
	flag.StringVar(&flags.model, "model", "", "model for the agent (required)")
	flag.StringVar(&flags.judge, "judge", "", "harness that runs the judge (default claude-code)")
	flag.StringVar(&flags.judgeModel, "judge-model", "", "model for the judge (default: the judge harness's default)")
	flag.IntVar(&flags.threshold, "threshold", 0, "pass threshold percentage (default 95)")
	flag.IntVar(&flags.timeout, "timeout", 0, "seconds allowed for each sandbox run (default 300)")
	flag.StringVar(&flags.output, "output", "", "JSON output file or directory path")
	flag.StringVar(&flags.modelLabel, "model-label", "", "human-readable label for the model")
	flag.Usage = usage
	flag.Parse()

	if flag.NArg() < 1 {
		usage()
		os.Exit(2)
	}

	targetPath := flag.Arg(0)
	cfg := loadConfig(&flags)
	for _, w := range cfg.Warnings {
		fmt.Fprintf(os.Stderr, "warning: %s\n", w)
	}
	if cfg.Model == "" {
		fmt.Fprintf(os.Stderr, "error: no model: pass --model, set model in %s or OPENKATA_EVAL_MODEL\n", configFile)
		os.Exit(2)
	}
	agentH, err := sandbox.Lookup(cfg.Harness)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: --harness: %v\n", err)
		os.Exit(2)
	}
	judgeH, err := sandbox.Lookup(cfg.Judge)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: --judge: %v\n", err)
		os.Exit(2)
	}
	if cfg.JudgeModel == "" {
		cfg.JudgeModel = judgeH.DefaultJudgeModel()
	}

	skillPath, mode, scenarioName := evals.ParsePath(targetPath)

	// Validate skill has SKILL.md
	if _, err := os.Stat(filepath.Join(skillPath, "SKILL.md")); err != nil {
		fmt.Fprintf(os.Stderr, "error: SKILL.md not found in %s\n", skillPath)
		os.Exit(1)
	}

	scenarios, err := evals.DiscoverScenarios(skillPath)
	if err != nil || len(scenarios) == 0 {
		fmt.Fprintf(os.Stderr, "error: no eval scenarios found in %s/evals/\n", skillPath)
		os.Exit(1)
	}
	if mode == evals.ModeScenario {
		scenarios = slices.DeleteFunc(scenarios, func(s evals.Scenario) bool { return s.Name != scenarioName })
		if len(scenarios) == 0 {
			fmt.Fprintf(os.Stderr, "error: scenario %s not found\n", scenarioName)
			os.Exit(1)
		}
	}
	for _, s := range scenarios {
		for _, w := range s.Warnings {
			fmt.Fprintf(os.Stderr, "warning: %s: %s\n", s.Name, w)
		}
	}

	if err := sandbox.CheckMsb(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	agentSecrets, err := agentH.Secrets()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s: %v\n", agentH.Name(), err)
		os.Exit(1)
	}
	judgeSecrets := agentSecrets
	if judgeH.Name() != agentH.Name() {
		if judgeSecrets, err = judgeH.Secrets(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %s: %v\n", judgeH.Name(), err)
			os.Exit(1)
		}
	}

	// Build snapshots before scenarios run in parallel.
	snaps := &sandbox.Snapshots{Exec: sandbox.OSExecutor{}, Out: os.Stderr}
	agentSnap, err := snaps.Ensure(context.Background(), agentH, sandbox.Toolchain{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: snapshot for %s: %v\n", agentH.Name(), err)
		os.Exit(1)
	}
	judgeSnap, err := snaps.Ensure(context.Background(), judgeH, sandbox.Toolchain{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: snapshot for %s: %v\n", judgeH.Name(), err)
		os.Exit(1)
	}

	sb := sandbox.NewMsb(time.Duration(cfg.Timeout) * time.Second)
	runner := &evals.Runner{
		Sandbox:     sb,
		Agent:       agentH,
		Snapshot:    agentSnap,
		Model:       cfg.Model,
		Secrets:     agentSecrets,
		Judge:       evals.NewJudge(sb, judgeH, judgeSnap, cfg.JudgeModel, judgeSecrets),
		Concurrency: cfg.Concurrency,
		SkillPath:   skillPath,
	}

	fmt.Printf("%s (%s %s, judged by %s %s)\n", skillPath, agentH.Name(), cfg.Model, judgeH.Name(), cfg.JudgeModel)
	results := runner.Run(scenarios)

	// Compute overall
	evalResult := evals.ComputeOverall(results, cfg.Threshold)
	evals.PrintOverall(evalResult)

	// Write JSON output
	direct := false
	if cfg.Output == "" && mode == evals.ModeSkill {
		cfg.Output = evals.AutoResolvePath(skillPath, cfg.Model, time.Now())
		direct = true
	}
	if cfg.Output != "" {
		skill := evals.SkillName(skillPath)
		if err := evals.WriteJSONOutput(cfg.Output, skill, skillPath, cfg, evalResult, direct); err != nil {
			fmt.Fprintf(os.Stderr, "error writing output: %v\n", err)
			os.Exit(1)
		}
	}

	os.Exit(evals.ShouldExit(mode, evalResult))
}
