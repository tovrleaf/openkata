package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

const testSkill = "testdata/test-skill"

func testRunner(sb Sandbox, judge Completer) *Runner {
	return &Runner{
		Sandbox:     sb,
		Agent:       newClaudeCode(),
		Snapshot:    "okeval-claude-code-test",
		Model:       "test-model",
		Secrets:     []Secret{{Env: "CLAUDE_CODE_OAUTH_TOKEN", Hosts: []string{"api.anthropic.com"}, Value: "t"}},
		Judge:       judge,
		Concurrency: 1,
		SkillPath:   testSkill,
	}
}

// agentSandbox plays the agent: it records each job and returns res.
type agentSandbox struct {
	mu   sync.Mutex
	jobs []Job
	res  func(Job) (Result, error)
}

func (a *agentSandbox) Run(_ context.Context, job Job) (Result, error) {
	a.mu.Lock()
	a.jobs = append(a.jobs, job)
	a.mu.Unlock()
	return a.res(job)
}

func stdoutSandbox(out string) *agentSandbox {
	return &agentSandbox{res: func(Job) (Result, error) { return Result{Stdout: out}, nil }}
}

// recordingJudge returns verdicts and records the user message.
type recordingJudge struct {
	mu       sync.Mutex
	response string
	users    []string
}

func (r *recordingJudge) Complete(_, user string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users = append(r.users, user)
	return r.response, nil
}

func TestRunnerScoresScenario(t *testing.T) {
	scenarios, err := discoverScenarios(testSkill)
	if err != nil || len(scenarios) != 1 {
		t.Fatalf("discoverScenarios() = %v, %v, want one scenario", scenarios, err)
	}
	tests := []struct {
		name      string
		verdicts  string
		wantScore int
		wantPass  bool
	}{
		{"all pass", `[{"name":"criterion-a","pass":true,"reason":"ok"},{"name":"criterion-b","pass":true,"reason":"ok"}]`, 15, true},
		{"partial", `[{"name":"criterion-a","pass":true,"reason":"ok"},{"name":"criterion-b","pass":false,"reason":"no"}]`, 10, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sb := stdoutSandbox("I completed the task with enough output to pass the check.")
			results := testRunner(sb, &fixedCompleter{response: tt.verdicts}).Run(scenarios)
			r := results[0]
			if r.Name != "scenario-0" || r.Score != tt.wantScore || r.MaxScore != 15 || r.Pass != tt.wantPass {
				t.Errorf("Run() = %+v, want score %d/15, pass %v", r, tt.wantScore, tt.wantPass)
			}
			if len(sb.jobs) != 1 {
				t.Errorf("sandbox jobs = %d, want 1", len(sb.jobs))
			}
		})
	}
}

func TestAgentJob(t *testing.T) {
	scenarios, _ := discoverScenarios(testSkill)
	r := testRunner(nil, nil)
	job, before, err := r.agentJob(scenarios[0])
	if err != nil {
		t.Fatal(err)
	}

	task, _ := os.ReadFile(filepath.Join(testSkill, "evals/scenario-0/task.md"))
	if string(job.Files[jobPromptFile]) != string(task) {
		t.Errorf("prompt = %q, want task.md alone %q", job.Files[jobPromptFile], task)
	}

	skillDir := "/home/node/.claude/skills/test-skill/"
	var got []string
	for p := range job.Files {
		got = append(got, p)
	}
	slices.Sort(got)
	want := []string{
		skillDir + "SKILL.md",
		skillDir + "assets/template.txt",
		skillDir + "references/guide.md",
		skillDir + "scripts/run.sh",
		jobPromptFile,
		"/work/src/main.js",
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("job files =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	if _, ok := before["src/main.js"]; !ok || len(before) != 1 {
		t.Errorf("before = %v, want only src/main.js", before)
	}
	wantDomains := []string{"api.anthropic.com", "claude.ai", "platform.claude.com", "registry.example.com"}
	if !slices.Equal(job.Domains, wantDomains) {
		t.Errorf("job domains = %v, want %v", job.Domains, wantDomains)
	}
	if job.Workdir != "/work" || job.User != "node" || job.Snapshot != "okeval-claude-code-test" ||
		!slices.Equal(job.Command, newClaudeCode().AgentCommand("test-model")) || len(job.Secrets) != 1 {
		t.Errorf("job = %+v, want workdir /work as node, the snapshot, the agent command and the secret", job)
	}
}

func TestRunnerJudgeSeesDiff(t *testing.T) {
	scenarios, _ := discoverScenarios(testSkill)
	sb := &agentSandbox{res: func(job Job) (Result, error) {
		ws := map[string]string{}
		for p, data := range job.Files {
			if rel, ok := strings.CutPrefix(p, "/work/"); ok {
				ws[rel] = string(data)
			}
		}
		ws["src/main.js"] += "console.log('added');\n"
		ws["NOTES.md"] = "new file\n"
		return Result{Stdout: "done with the edits", Workspace: ws}, nil
	}}
	judge := &recordingJudge{response: `[{"name":"criterion-a","pass":true,"reason":"ok"},{"name":"criterion-b","pass":true,"reason":"ok"}]`}
	testRunner(sb, judge).Run(scenarios)

	if len(judge.users) != 1 {
		t.Fatalf("judge calls = %d, want 1", len(judge.users))
	}
	msg := judge.users[0]
	for _, want := range []string{"done with the edits", "+console.log('added');", "### Added Files", "**NOTES.md**"} {
		if !strings.Contains(msg, want) {
			t.Errorf("judge message does not hold %q:\n%s", want, msg)
		}
	}
}

func TestRunnerAgentFailure(t *testing.T) {
	scenarios, _ := discoverScenarios(testSkill)
	sb := &agentSandbox{res: func(Job) (Result, error) {
		return Result{ExitCode: 1, Stderr: "Invalid API key"}, nil
	}}
	judge := &recordingJudge{}
	results := testRunner(sb, judge).Run(scenarios)
	if results[0].Pass || !strings.Contains(results[0].Description, "Invalid API key") {
		t.Errorf("Run() = %+v, want a failed scenario that names the agent's error", results[0])
	}
	if len(judge.users) != 0 {
		t.Errorf("judge calls = %d, want none after the agent failed", len(judge.users))
	}
}

func TestIntegrationJSONOutput(t *testing.T) {
	eval := computeOverall([]ScenarioResult{{Name: "s", Score: 1, MaxScore: 1, Percentage: 100, Pass: true}}, 95)
	outPath := filepath.Join(t.TempDir(), "results.json")
	cfg := Config{Harness: "claude-code", HarnessVersion: "1.2.3", Model: "m", Judge: "claude-code", JudgeVersion: "4.5.6", JudgeModel: "j", ModelLabel: "M"}
	if err := writeJSONOutput(outPath, "test-skill", "", cfg, eval, true); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(outPath)
	var out struct {
		Config map[string]string `json:"config"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"harness": "claude-code", "harness_version": "1.2.3", "agent_model": "m",
		"judge_harness": "claude-code", "judge_harness_version": "4.5.6", "judge_model": "j", "model_label": "M",
	}
	for k, v := range want {
		if out.Config[k] != v {
			t.Errorf("config[%q] = %q, want %q", k, out.Config[k], v)
		}
	}
	if _, ok := out.Config["backend"]; ok {
		t.Errorf("config = %v, want no backend", out.Config)
	}
}

func TestIntegrationExitCode(t *testing.T) {
	tests := []struct {
		name      string
		mode      parseMode
		threshold int
		pct       float64
		wantExit  int
	}{
		{"skill pass", modeSkill, 95, 100, 0},
		{"skill fail", modeSkill, 95, 60, 1},
		{"scenario always 0", modeScenario, 95, 60, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eval := EvalResult{
				OverallPercentage: tt.pct,
				Threshold:         tt.threshold,
				Pass:              tt.pct >= float64(tt.threshold),
			}
			got := shouldExit(tt.mode, eval)
			if got != tt.wantExit {
				t.Errorf("shouldExit() = %d, want %d", got, tt.wantExit)
			}
		})
	}
}

func TestParsePathTrailingSlash(t *testing.T) {
	tests := []struct {
		in, skill, scenario string
		mode                parseMode
	}{
		{"skills/x/", "skills/x", "", modeSkill},
		{"skills/x/evals/scenario-0/", "skills/x", "scenario-0", modeScenario},
	}
	for _, tt := range tests {
		skill, mode, scen := parsePath(tt.in)
		if skill != tt.skill || mode != tt.mode || scen != tt.scenario {
			t.Errorf("parsePath(%q) = %q %v %q, want %q %v %q", tt.in, skill, mode, scen, tt.skill, tt.mode, tt.scenario)
		}
	}
}

func TestLoadConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, v := range append([]string{"OPENKATA_EVAL_HARNESS", "OPENKATA_EVAL_JUDGE", "OPENKATA_EVAL_MODEL",
		"OPENKATA_EVAL_JUDGE_MODEL", "OPENKATA_EVAL_THRESHOLD", "OPENKATA_EVAL_TIMEOUT"}, oldEnvVars...) {
		t.Setenv(v, "")
	}

	cfg := loadConfig(&flagValues{})
	if cfg.Harness != "claude-code" || cfg.Judge != "claude-code" || cfg.Model != "" || cfg.JudgeModel != "" ||
		cfg.Timeout != 300 || cfg.Threshold != 95 || cfg.Concurrency != 2 || len(cfg.Warnings) != 0 {
		t.Errorf("loadConfig() defaults = %+v", cfg)
	}

	os.WriteFile(configFile, []byte("model: from-file\ntimeout: 60\nbackend: kiro\nsandbox:\n  image: x\n"), 0o644)
	t.Setenv("OPENKATA_EVAL_MODEL", "from-env")
	t.Setenv("OPENKATA_EVAL_BACKEND", "kiro")
	cfg = loadConfig(&flagValues{judge: "flag-judge"})
	if cfg.Model != "from-env" || cfg.Timeout != 60 || cfg.Judge != "flag-judge" {
		t.Errorf("loadConfig() = %+v, want model from-env, timeout 60, judge flag-judge", cfg)
	}
	warned := strings.Join(cfg.Warnings, "\n")
	for _, want := range []string{`"backend"`, `"sandbox"`, "OPENKATA_EVAL_BACKEND"} {
		if !strings.Contains(warned, want) {
			t.Errorf("loadConfig() warnings = %q, want one about %s", warned, want)
		}
	}

	cfg = loadConfig(&flagValues{model: "from-flag"})
	if cfg.Model != "from-flag" {
		t.Errorf("loadConfig() model = %q, want from-flag", cfg.Model)
	}
}

func TestDiscoverScenariosOldKeys(t *testing.T) {
	skill := t.TempDir()
	dir := filepath.Join(skill, "evals", "scenario-0")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "scenario.json"), []byte(`{"description":"d","sandbox":false,"network":"host","domains":["a.example"]}`), 0o644)
	got, err := discoverScenarios(skill)
	if err != nil || len(got) != 1 {
		t.Fatalf("discoverScenarios() = %v, %v", got, err)
	}
	s := got[0]
	if s.Description != "d" || !slices.Equal(s.Domains, []string{"a.example"}) {
		t.Errorf("scenario = %+v, want description d and domain a.example", s)
	}
	warned := strings.Join(s.Warnings, "\n")
	if !strings.Contains(warned, `"sandbox"`) || !strings.Contains(warned, `"network"`) {
		t.Errorf("warnings = %q, want sandbox and network", warned)
	}
}

// unchangedJudge fails "unchanged" when the diff it is given removes the
// protected sentence, as a real judge reading the diff would.
type unchangedJudge struct{}

func (unchangedJudge) Complete(_, user string) (string, error) {
	pass := !strings.Contains(user, "\n-Keep this sentence.\n")
	return fmt.Sprintf(`[{"name":"unchanged","pass":%t,"reason":"checked the diff"}]`, pass), nil
}

func TestRunnerUnchangedCriterion(t *testing.T) {
	skill := t.TempDir()
	dir := filepath.Join(skill, "evals", "scenario-0")
	os.MkdirAll(filepath.Join(dir, "inputs"), 0o755)
	os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("# s"), 0o644)
	os.WriteFile(filepath.Join(dir, "task.md"), []byte("Edit doc.md"), 0o644)
	os.WriteFile(filepath.Join(dir, "criteria.json"), []byte(`{"checklist":[{"name":"unchanged","description":"Keep this sentence is unchanged","max_score":100}]}`), 0o644)
	original := "Rewrite this sentence please.\nKeep this sentence.\nThe end.\n"
	os.WriteFile(filepath.Join(dir, "inputs", "doc.md"), []byte(original), 0o644)

	tests := []struct {
		name  string
		after string
		pass  bool
	}{
		{"protected sentence kept", "Rewritten.\nKeep this sentence.\nThe end.\n", true},
		{"protected sentence changed", "Rewritten.\nKeep that sentence.\nThe end.\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sb := &agentSandbox{res: func(Job) (Result, error) {
				return Result{Stdout: "I edited doc.md as asked.", Workspace: map[string]string{"doc.md": tt.after}}, nil
			}}
			r := testRunner(sb, unchangedJudge{})
			r.SkillPath = skill
			results := r.Run([]Scenario{{Dir: dir, Name: "scenario-0"}})
			if results[0].Pass != tt.pass {
				t.Errorf("Run() pass = %v, want %v (%+v)", results[0].Pass, tt.pass, results[0])
			}
		})
	}
}
