// Package cli is the pinch command line.
package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/alex-ht/pinchbench-hermes/internal/convert"
	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
	"github.com/alex-ht/pinchbench-hermes/internal/report"
	"github.com/alex-ht/pinchbench-hermes/internal/result"
	"github.com/alex-ht/pinchbench-hermes/internal/runner"
	"github.com/alex-ht/pinchbench-hermes/internal/version"
)

// Main runs the CLI and returns a process exit code.
func Main(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return 2
	}
	switch args[0] {
	case "run":
		return cmdRun(args[1:], stdout, stderr)
	case "convert":
		return cmdConvert(args[1:], stdout, stderr)
	case "merge":
		return cmdMerge(args[1:], stdout, stderr)
	case "report":
		return cmdReport(args[1:], stdout, stderr)
	case "version", "--version", "-version":
		fmt.Fprintln(stdout, version.Version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n%s", args[0], usageText)
		return 2
	}
}

func cmdRun(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	agentName := fs.String("agent", "hermes", "agent adapter (only hermes in M1)")
	model := fs.String("model", "", "model id passed to the agent")
	provider := fs.String("provider", "openrouter", "model provider")
	suiteDir := fs.String("suite", "", "path to a suite directory")
	jobs := fs.Int("j", 1, "parallel trials")
	trials := fs.Int("trials", 1, "trials per task")
	shard := fs.String("shard", "0/1", "shard i/N of the expanded trial list")
	outDir := fs.String("out", "", "results directory (default pinch-results/<timestamp>)")
	tmpDir := fs.String("tmp", "", "node-local temp root (default $TMPDIR/pinch)")
	hermesBin := fs.String("hermes-bin", "hermes", "hermes executable")
	gwsBin := fs.String("gws-bin", "", "gws executable for mocked Workspace tasks (default: gws on PATH)")
	ghBin := fs.String("gh-bin", "", "gh executable for mocked GitHub tasks (default: gh on PATH)")
	taskList := fs.String("tasks", "", "comma-separated task ids")
	resume := fs.Bool("resume", true, "skip scored and agent-failed trials already in trials.jsonl; re-run infra errors")
	force := fs.Bool("force", false, "resume even when model, provider, agent version, or suite hash differ")
	skipPreflight := fs.Bool("skip-preflight", false, "do not run the cheap provider check before the suite")
	preflightTimeout := fs.Duration("preflight-timeout", 120*time.Second, "deadline for the preflight turn")
	timeoutScale := fs.Float64("timeout-scale", 1, "multiply task, grader, preflight, judge, and host deadlines (version, export, gateway stop)")
	judgeModel := fs.String("judge-model", "", "LLM judge model (required for hybrid and llm_judge tasks)")
	judgeProvider := fs.String("judge-provider", "", "judge provider: openrouter, azure, or openai")
	judgeJobs := fs.Int("judge-j", 2, "parallel judge calls")
	judgeTimeout := fs.Duration("judge-timeout", 300*time.Second, "HTTP deadline for one judge completion")
	python := fs.String("python", "python3", "python used for graders")
	keepTmp := fs.Bool("keep-tmp", false, "leave trial directories in the temp root")
	idle := fs.Int("idle-exit", 30, "gateway.unmanaged_idle_exit_seconds written into the trial config")
	baseURL := fs.String("base-url", "", "OpenAI-compatible base URL for --provider custom (env PINCH_BASE_URL, then OPENAI_BASE_URL)")
	apiKey := fs.String("api-key", "", "API key for --provider custom; forwarded via the environment, never written to config or logs")
	apiKeyEnv := fs.String("api-key-env", "", "environment variable holding the custom provider API key (default PINCH_API_KEY or OPENAI_API_KEY when set)")
	overlayPath := fs.String("config-overlay", "", "YAML or JSON file deep-merged into each trial config.yaml")
	rlimitAS := fs.Uint64("rlimit-as", 8<<30, "RLIMIT_AS in bytes (0 disables)")
	rlimitNoFile := fs.Uint64("rlimit-nofile", 4096, "RLIMIT_NOFILE (0 disables)")
	rlimitNProc := fs.Uint64("rlimit-nproc", 0, "RLIMIT_NPROC (0 leaves the limit unset; a low cap counts every thread of this uid)")
	rlimitCPU := fs.Uint64("rlimit-cpu", 0, "RLIMIT_CPU seconds (0 disables)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *timeoutScale <= 0 || math.IsNaN(*timeoutScale) || math.IsInf(*timeoutScale, 0) {
		fmt.Fprintln(stderr, "--timeout-scale must be a positive number")
		return 2
	}
	if *model == "" || *suiteDir == "" {
		fmt.Fprintln(stderr, "run requires --model and --suite")
		fs.Usage()
		return 2
	}
	if *agentName != "hermes" {
		fmt.Fprintf(stderr, "agent %q is not implemented (M1 supports hermes only)\n", *agentName)
		return 2
	}
	shardIndex, shardCount, err := runner.ParseShard(*shard)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	out := *outDir
	if out == "" {
		out = filepath.Join("pinch-results", "run")
	}
	var tasks []string
	if strings.TrimSpace(*taskList) != "" {
		for _, id := range strings.Split(*taskList, ",") {
			if id = strings.TrimSpace(id); id != "" {
				tasks = append(tasks, id)
			}
		}
	}
	cfg := runner.Config{
		AgentName:        *agentName,
		Model:            *model,
		Provider:         *provider,
		SuiteDir:         *suiteDir,
		OutDir:           out,
		TmpDir:           *tmpDir,
		Jobs:             *jobs,
		Trials:           *trials,
		ShardIndex:       shardIndex,
		ShardCount:       shardCount,
		HermesBin:        *hermesBin,
		GWSBin:           *gwsBin,
		GHBin:            *ghBin,
		TaskIDs:          tasks,
		Resume:           *resume,
		Force:            *force,
		SkipPreflight:    *skipPreflight,
		JudgeModel:       *judgeModel,
		JudgeProvider:    *judgeProvider,
		JudgeJobs:        *judgeJobs,
		JudgeTimeout:     *judgeTimeout,
		PreflightTimeout: *preflightTimeout,
		TimeoutScale:     *timeoutScale,
		Limits: isolate.Limits{
			AddressSpace: *rlimitAS,
			CPUSeconds:   *rlimitCPU,
			NoFile:       *rlimitNoFile,
			NProc:        *rlimitNProc,
		},
		Python:        *python,
		KeepTmp:       *keepTmp,
		IdleExit:      *idle,
		BaseURL:       *baseURL,
		APIKey:        *apiKey,
		APIKeyEnv:     *apiKeyEnv,
		ConfigOverlay: *overlayPath,
		Logf: func(format string, args ...any) {
			fmt.Fprintf(stderr, format+"\n", args...)
		},
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	info, err := runner.Run(ctx, cfg)
	if err != nil {
		// Run redacts the API key. Do not print cfg.APIKey on this path.
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "suite %s\nagent %s %s\nmodel %s provider %s\nscored %d  agent_failed %d  infra_error %d\n",
		info.SuiteHash, info.Agent.Name, info.Agent.Version, info.Model, info.Provider,
		info.Summary.Scored, info.Summary.AgentFailed, info.Summary.InfraError)
	if info.Summary.MeanScore != nil {
		fmt.Fprintf(stdout, "mean_score %.4f\n", *info.Summary.MeanScore)
	}
	fmt.Fprintf(stdout, "wall_clock_seconds %.1f  total_cost_usd %.6f (%s)  preflight_cost_usd %.6f\n",
		info.WallClockSeconds, info.TotalCostUSD, info.CostStatus, info.PreflightCostUSD)
	fmt.Fprintf(stdout, "results %s\n", out)
	if info.Summary.InfraError > 0 {
		return 1
	}
	return 0
}

func cmdConvert(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	fs.SetOutput(stderr)
	upstream := fs.String("from", "", "upstream PinchBench checkout (the repo root that contains tasks/)")
	out := fs.String("out", "suite/automated", "destination suite directory")
	only := fs.String("only", "automated", "automated or all")
	commit := fs.String("commit", "819384ae830492365b8363fc26bc2602e73f216d", "upstream commit recorded in task.toml")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *upstream == "" {
		fmt.Fprintln(stderr, "convert requires --from")
		return 2
	}
	rep, err := convert.Run(convert.Options{
		UpstreamDir: *upstream,
		OutDir:      *out,
		Only:        *only,
		Commit:      *commit,
	})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "converted %d tasks into %s\n", len(rep.Converted), *out)
	for _, n := range rep.Notes {
		fmt.Fprintf(stdout, "  %s: %s\n", n.Task, n.Change)
	}
	return 0
}

func cmdReport(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "report requires a results directory")
		return 2
	}
	text, err := report.Markdown(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprint(stdout, text)
	return 0
}

func cmdMerge(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("merge", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "directory for the merged run.json and trials.jsonl")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *out == "" || fs.NArg() < 1 {
		fmt.Fprintln(stderr, "merge requires --out and at least one run directory")
		return 2
	}
	info, err := result.Merge(*out, fs.Args())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "merged %d directories into %s\nscored %d  agent_failed %d  infra_error %d\n",
		len(info.Sources), *out, info.Summary.Scored, info.Summary.AgentFailed, info.Summary.InfraError)
	return 0
}

const usageText = `pinchbench-hermes — benchmark Hermes Agent

Usage:
  pinch run --agent hermes --model <model> --suite <dir> [-j N] [--judge-model <model>] [--judge-j N] [--judge-timeout 300s] [--preflight-timeout 120s] [--timeout-scale 1]
  pinch run --provider custom --base-url http://127.0.0.1:8000/v1 --api-key-env OPENAI_API_KEY --config-overlay overlay.yaml --model <model> --suite <dir> --tasks <id> -j 1
  pinch convert --from <upstream checkout> --out suite/full --only all
  pinch report <results-dir>
  pinch merge --out <dir> <run-dir>...
  pinch version

Results are run.json plus append-only trials.jsonl.
Status is scored, agent_failed, infra_error, or skipped. Infra errors are
not scores and are re-run on the next pinch run --resume. Skipped tasks
are recorded with a reason and are not scored as zero.

The judge is an OpenAI-compatible client (OpenRouter or Azure). It never
sends a temperature parameter.

--provider custom (or custom:<name>) talks to an OpenAI-compatible server.
Pass --base-url, or set PINCH_BASE_URL / OPENAI_BASE_URL. Pass --api-key-env
(or PINCH_API_KEY / OPENAI_API_KEY) so the key stays in the environment and
out of config.yaml, logs, and trials.jsonl. --config-overlay deep-merges a
YAML or JSON file into each trial config.yaml.

--timeout-scale multiplies the task wall clock, the grader deadline, the
preflight deadline, the judge HTTP deadline, and the host limits around
hermes --version, sessions export, and gateway stop. 1 leaves them unchanged.
`
