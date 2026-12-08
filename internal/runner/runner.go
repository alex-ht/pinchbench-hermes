// Package runner schedules trials, grades them, and records results.
package runner

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alex-ht/pinchbench-hermes/internal/agent"
	"github.com/alex-ht/pinchbench-hermes/internal/agent/hermes"
	"github.com/alex-ht/pinchbench-hermes/internal/grade"
	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
	"github.com/alex-ht/pinchbench-hermes/internal/judge"
	"github.com/alex-ht/pinchbench-hermes/internal/mocknet"
	"github.com/alex-ht/pinchbench-hermes/internal/redact"
	"github.com/alex-ht/pinchbench-hermes/internal/result"
	"github.com/alex-ht/pinchbench-hermes/internal/suite"
	"github.com/alex-ht/pinchbench-hermes/internal/task"
	"github.com/alex-ht/pinchbench-hermes/internal/trace"
	"github.com/alex-ht/pinchbench-hermes/internal/version"
)

// Config is one invocation of `pinch run`.
type Config struct {
	AgentName        string
	Model            string
	Provider         string
	SuiteDir         string
	OutDir           string
	TmpDir           string
	Jobs             int
	Trials           int
	ShardIndex       int
	ShardCount       int
	HermesBin        string
	TaskIDs          []string
	Resume           bool
	Force            bool
	SkipPreflight    bool
	JudgeModel       string
	JudgeProvider    string
	JudgeJobs        int
	JudgeTimeout     time.Duration
	PreflightTimeout time.Duration
	// TimeoutScale multiplies task, grader, preflight, and judge deadlines,
	// and the host deadlines around version, export, and gateway stop.
	// 0 means 1. Values that are not positive are rejected.
	TimeoutScale float64
	Limits       isolate.Limits
	Python       string
	ExtraEnv     map[string]string
	KeepTmp      bool
	IdleExit     int
	GWSBin       string
	GHBin        string
	// BaseURL, APIKey, and APIKeyEnv configure --provider custom. The key
	// is forwarded through the environment and is never written to disk.
	BaseURL       string
	APIKey        string
	APIKeyEnv     string
	ConfigOverlay string
	Logf          func(string, ...any)
}

// Run executes the suite. It returns the number of infra errors so the CLI
// can exit non-zero without treating those trials as a score of zero.
func Run(ctx context.Context, cfg Config) (result.RunInfo, error) {
	if cfg.Jobs < 1 {
		cfg.Jobs = 1
	}
	if cfg.Trials < 1 {
		cfg.Trials = 1
	}
	if cfg.ShardCount < 1 {
		cfg.ShardCount = 1
	}
	if cfg.ShardIndex < 0 || cfg.ShardIndex >= cfg.ShardCount {
		return result.RunInfo{}, fmt.Errorf("shard %d/%d is out of range", cfg.ShardIndex, cfg.ShardCount)
	}
	if cfg.Provider == "" {
		cfg.Provider = "openrouter"
	}
	if cfg.Python == "" {
		cfg.Python = "python3"
	}
	if cfg.PreflightTimeout <= 0 {
		cfg.PreflightTimeout = 120 * time.Second
	}
	if cfg.JudgeTimeout <= 0 {
		cfg.JudgeTimeout = judge.DefaultTimeout
	}
	if cfg.TimeoutScale == 0 {
		cfg.TimeoutScale = 1
	}
	if cfg.TimeoutScale <= 0 || math.IsNaN(cfg.TimeoutScale) || math.IsInf(cfg.TimeoutScale, 0) {
		return result.RunInfo{}, fmt.Errorf("timeout scale must be a positive number")
	}
	if cfg.Logf == nil {
		cfg.Logf = func(string, ...any) {}
	}
	overlay, hasOverlay, err := loadOverlay(cfg.ConfigOverlay)
	if err != nil {
		return result.RunInfo{}, err
	}
	cfg, err = prepareEndpoint(cfg, overlay, hasOverlay)
	if err != nil {
		return result.RunInfo{}, err
	}
	if err := hermes.CheckReady(cfg.Provider, cfg.BaseURL); err != nil {
		return result.RunInfo{}, err
	}
	userLog := cfg.Logf
	cfg.Logf = func(format string, args ...any) {
		userLog("%s", cfg.redact(fmt.Sprintf(format, args...)))
	}
	s, err := suite.Load(cfg.SuiteDir)
	if err != nil {
		return result.RunInfo{}, err
	}
	tasks, err := suite.Filter(s.Tasks, cfg.TaskIDs)
	if err != nil {
		return result.RunInfo{}, err
	}
	cfg.GWSBin, cfg.GHBin = resolveMockBins(cfg.GWSBin, cfg.GHBin)
	tasks = markMissingMockBins(tasks, cfg)
	tasks = scaleTaskTimeouts(tasks, cfg.TimeoutScale)
	cfg.PreflightTimeout = hermes.ScaleDuration(cfg.PreflightTimeout, cfg.TimeoutScale)
	cfg.JudgeTimeout = hermes.ScaleDuration(cfg.JudgeTimeout, cfg.TimeoutScale)
	if cfg.TimeoutScale != 1 {
		cfg.Logf("timeout scale %g", cfg.TimeoutScale)
	}
	if len(tasks) == 0 {
		return result.RunInfo{}, fmt.Errorf("suite %s has no tasks", cfg.SuiteDir)
	}
	if err := os.MkdirAll(cfg.OutDir, 0o755); err != nil {
		return result.RunInfo{}, err
	}
	if cfg.TmpDir == "" {
		cfg.TmpDir = filepath.Join(os.TempDir(), "pinch")
	}
	runTmp := filepath.Join(cfg.TmpDir, "run-"+randomID())
	if err := os.MkdirAll(runTmp, 0o700); err != nil {
		return result.RunInfo{}, err
	}
	if !cfg.KeepTmp {
		defer os.RemoveAll(runTmp)
	}

	iso := &isolate.ProcessBackend{}
	ad := &hermes.Adapter{
		Opt: hermes.Options{
			Bin:             cfg.HermesBin,
			Model:           cfg.Model,
			Provider:        cfg.Provider,
			IdleExitSeconds: cfg.IdleExit,
			Limits:          cfg.Limits,
			BaseURL:         cfg.BaseURL,
			APIKeyEnv:       cfg.APIKeyEnv,
			APIKey:          cfg.APIKey,
			Overlay:         overlay,
			HasOverlay:      hasOverlay,
			ExtraEnv:        cfg.ExtraEnv,
			TimeoutScale:    cfg.TimeoutScale,
		},
		Iso: iso,
	}
	if err := ad.ResolveBin(); err != nil {
		return result.RunInfo{}, err
	}
	agentVersion, err := ad.Version(ctx)
	if err != nil {
		info := result.RunInfo{
			RunnerVersion: version.Version,
			SuiteHash:     s.Hash,
			Model:         cfg.Model,
			Provider:      cfg.Provider,
			StartupError:  err.Error(),
			TimeoutScale:  recordedTimeoutScale(cfg.TimeoutScale),
		}
		_ = result.WriteRun(filepath.Join(cfg.OutDir, "run.json"), info)
		return info, fmt.Errorf("agent version probe failed: %w", err)
	}

	host, _ := os.Hostname()
	now := time.Now().UTC()
	runPath := filepath.Join(cfg.OutDir, "run.json")
	prev, err := result.ReadRun(runPath)
	if err != nil {
		return result.RunInfo{}, err
	}
	info := result.RunInfo{
		RunnerVersion: version.Version,
		SuiteHash:     s.Hash,
		SuiteName:     s.Name,
		SuitePath:     cfg.SuiteDir,
		Agent:         result.Agent{Name: ad.Name(), Version: agentVersion},
		Model:         cfg.Model,
		Provider:      cfg.Provider,
		StartedAt:     now.Format(time.RFC3339),
		Parallelism:   cfg.Jobs,
		Shard:         result.Shard{Index: cfg.ShardIndex, Count: cfg.ShardCount},
		Hostname:      host,
		Trials:        cfg.Trials,
		TimeoutScale:  recordedTimeoutScale(cfg.TimeoutScale),
	}
	if prev != nil && cfg.Resume {
		if bad := result.ResumeMismatch(*prev, cfg.Model, cfg.Provider, agentVersion, s.Hash); len(bad) > 0 && !cfg.Force {
			return *prev, fmt.Errorf("refusing to resume %s: %s (pass --force to continue anyway)", cfg.OutDir, strings.Join(bad, "; "))
		}
		if prev.StartedAt != "" {
			info.StartedAt = prev.StartedAt
		}
		info.ResumedAt = append(append([]string{}, prev.ResumedAt...), now.Format(time.RFC3339))
		info.Segments = append([]result.Segment{}, prev.Segments...)
		if len(info.Segments) == 0 && prev.WallClockSeconds > 0 {
			info.Segments = []result.Segment{{
				StartedAt: prev.StartedAt, FinishedAt: prev.FinishedAt, Seconds: prev.WallClockSeconds,
			}}
		}
	}
	info.JudgeModel = cfg.JudgeModel
	info.JudgeProvider = cfg.JudgeProvider
	if err := result.WriteRun(runPath, info); err != nil {
		return info, err
	}

	jsonlPath := filepath.Join(cfg.OutDir, "trials.jsonl")
	var preUsage *agent.Usage
	if !cfg.SkipPreflight {
		preUsage, err = preflight(ctx, cfg, iso, ad, runTmp)
		if err != nil {
			info.PreflightError = cfg.redact(err.Error())
			n := recordPreflightAbort(cfg, tasks, jsonlPath, agentVersion, s, err)
			all, _ := result.ReadTrials(jsonlPath)
			info.Summary = result.Summarize(all)
			info = finishInvocation(info, now, preUsage, all)
			_ = result.WriteRun(runPath, info)
			return info, fmt.Errorf("preflight failed; aborted before any task turn (%d tasks recorded as infra_error/preflight): %s", n, cfg.redact(err.Error()))
		}
	}
	done := map[string]bool{}
	if cfg.Resume {
		existing, err := result.ReadTrials(jsonlPath)
		if err != nil {
			return info, err
		}
		for _, tr := range result.Latest(existing) {
			if result.Done(tr) {
				done[result.Key(tr.TaskID, tr.Trial)] = true
			}
		}
	}

	var jobs []unit
	seq := 0
	for _, t := range tasks {
		for trial := 0; trial < cfg.Trials; trial++ {
			if seq%cfg.ShardCount == cfg.ShardIndex {
				key := result.Key(t.ID, trial)
				if !done[key] {
					jobs = append(jobs, unit{task: t, trial: trial})
				} else {
					cfg.Logf("resume skip %s", key)
				}
			}
			seq++
		}
	}

	if cfg.JudgeJobs < 1 {
		cfg.JudgeJobs = 2
	}
	jclient, err := newJudgeClient(cfg)
	if err != nil {
		return info, err
	}
	if err := requireJudge(tasks, cfg); err != nil {
		return info, err
	}
	var wg sync.WaitGroup
	agentSem := make(chan struct{}, cfg.Jobs)
	judgeSem := make(chan struct{}, cfg.JudgeJobs)
	var mu sync.Mutex
	var runErr error
	for _, job := range jobs {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func(job unit) {
			defer wg.Done()
			rec := executeTrial(ctx, cfg, iso, ad, s, job, runTmp, agentVersion, agentSem, judgeSem, jclient)
			if err := result.AppendJSONL(jsonlPath, rec); err != nil {
				mu.Lock()
				if runErr == nil {
					runErr = err
				}
				mu.Unlock()
				return
			}
			cfg.Logf("%s trial %d %s score=%s reason=%s leftovers=%d",
				rec.TaskID, rec.Trial, rec.Status, fmtScore(rec.Score), rec.Reason, rec.LeftoverProcesses)
		}(job)
	}
	wg.Wait()

	all, err := result.ReadTrials(jsonlPath)
	if err != nil {
		return info, err
	}
	info.Summary = result.Summarize(all)
	info = finishInvocation(info, now, preUsage, all)
	if err := result.WriteRun(filepath.Join(cfg.OutDir, "run.json"), info); err != nil {
		return info, err
	}
	if runErr != nil {
		return info, runErr
	}
	return info, nil
}

// recordPreflightAbort writes one retryable infra_error per task this shard
// would have run, so a preflight timeout shows up in trials.jsonl instead of
// an empty run.
func recordPreflightAbort(cfg Config, tasks []task.Task, jsonlPath, agentVersion string, s suite.Suite, cause error) int {
	done := map[string]bool{}
	if cfg.Resume {
		existing, err := result.ReadTrials(jsonlPath)
		if err == nil {
			for _, tr := range result.Latest(existing) {
				if result.Done(tr) {
					done[result.Key(tr.TaskID, tr.Trial)] = true
				}
			}
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	n := 0
	seq := 0
	trials := cfg.Trials
	if trials < 1 {
		trials = 1
	}
	for _, t := range tasks {
		for trial := 0; trial < trials; trial++ {
			if seq%cfg.ShardCount == cfg.ShardIndex && !done[result.Key(t.ID, trial)] {
				rec := result.Trial{
					TaskID:        t.ID,
					Trial:         trial,
					Status:        agent.StatusInfraError,
					MaxScore:      1,
					Reason:        "preflight",
					Retryable:     true,
					Agent:         "hermes",
					AgentVersion:  agentVersion,
					Model:         cfg.Model,
					Provider:      cfg.Provider,
					StartedAt:     now,
					FinishedAt:    now,
					RunnerVersion: version.Version,
					SuiteHash:     s.Hash,
					Category:      t.Category,
					Error:         cfg.redact(cause.Error()),
				}
				if err := result.AppendJSONL(jsonlPath, rec); err == nil {
					n++
				}
			}
			seq++
		}
	}
	return n
}

type unit struct {
	task  task.Task
	trial int
}

func executeTrial(ctx context.Context, cfg Config, iso isolate.Backend, ad agent.Adapter, s suite.Suite, job unit, runTmp, agentVersion string, agentSem, judgeSem chan struct{}, jclient *judge.Client) result.Trial {
	// The timeout starts when this trial holds an agent slot. Time spent
	// queued on agentSem is not part of the task budget.
	var started time.Time
	rec := result.Trial{
		TaskID:        job.task.ID,
		Trial:         job.trial,
		Status:        agent.StatusInfraError,
		MaxScore:      1,
		Agent:         ad.Name(),
		AgentVersion:  agentVersion,
		Model:         cfg.Model,
		Provider:      cfg.Provider,
		RunnerVersion: version.Version,
		SuiteHash:     s.Hash,
		Category:      job.task.Category,
		Retryable:     true,
	}
	finish := func() result.Trial {
		if started.IsZero() {
			started = time.Now().UTC()
		}
		rec.StartedAt = started.Format(time.RFC3339)
		rec.FinishedAt = time.Now().UTC().Format(time.RFC3339)
		rec.DurationMS = time.Since(started).Milliseconds()
		rec.Error = cfg.redact(rec.Error)
		return rec
	}
	if job.task.Skip {
		rec.Status = agent.StatusSkipped
		rec.Reason = job.task.SkipReason
		rec.Retryable = false
		rec.Score = nil
		return finish()
	}
	if agentSem != nil {
		select {
		case agentSem <- struct{}{}:
		case <-ctx.Done():
			rec.Status = agent.StatusInfraError
			rec.Reason = "interrupted"
			rec.Retryable = true
			return finish()
		}
	}
	started = time.Now().UTC()
	released := false
	releaseAgent := func() {
		if agentSem != nil && !released {
			released = true
			<-agentSem
		}
	}
	defer releaseAgent()
	id := job.task.ID + "-" + fmt.Sprint(job.trial) + "-" + randomID()
	env, err := iso.Prepare(ctx, id, runTmp)
	if err != nil {
		rec.Reason = "prepare"
		rec.Error = err.Error()
		return finish()
	}
	defer func() {
		if !cfg.KeepTmp {
			_ = os.RemoveAll(env.Root)
		}
	}()
	var mock *mocknet.Server
	if job.task.Mock != "" {
		mock, err = mocknet.Start(mocknet.Options{
			Dir: env.Root, TaskID: job.task.ID, GWSBin: cfg.GWSBin, GHBin: cfg.GHBin,
			BypassHosts: mocknet.HostsFromBaseURL(cfg.BaseURL),
		})
		if err != nil {
			rec.Reason = "mock"
			rec.Error = err.Error()
			return finish()
		}
		defer mock.Close()
	}
	if err := installFixtures(job.task, env.Workspace); err != nil {
		rec.Reason = "fixtures"
		rec.Error = err.Error()
		return finish()
	}
	initial := filepath.Join(env.Root, "ws-initial")
	if err := copyTree(env.Workspace, initial); err != nil {
		rec.Reason = "snapshot"
		rec.Error = err.Error()
		return finish()
	}
	tr := &agent.Trial{ID: id, Task: job.task, Env: env, Started: started}
	if mock != nil {
		tr.ShellInit = mock.ShellInitPath()
	}
	if err := ad.Prepare(ctx, tr); err != nil {
		rec.Reason = "agent_prepare"
		rec.Error = err.Error()
		return finish()
	}

	class := "completed"
	reason := "completed"
	doGrade := true
	retryable := false
	var usages []*agent.Usage
	for i, turn := range job.task.Turns {
		if ctx.Err() != nil {
			class = agent.StatusInfraError
			reason = "interrupted"
			doGrade = false
			retryable = true
			break
		}
		if turn.NewSession {
			_ = ad.NewSession(ctx, tr)
		}
		remaining := job.task.Timeout - time.Since(started)
		if job.task.Timeout <= 0 {
			remaining = 120 * time.Second
		}
		if remaining < time.Second {
			class = agent.StatusAgentFailed
			reason = "timeout"
			doGrade = true
			retryable = false
			rec.Turns = append(rec.Turns, result.Turn{Index: i, ID: turn.ID, Class: class, Reason: reason})
			break
		}
		turnRes, err := ad.RunTurn(ctx, tr, turn, i, remaining)
		if err != nil {
			class = agent.StatusInfraError
			reason = "turn_exec"
			doGrade = false
			retryable = true
			if ctx.Err() != nil {
				reason = "interrupted"
			}
			rec.Error = err.Error()
			rec.Turns = append(rec.Turns, result.Turn{Index: i, ID: turn.ID, Class: class, Reason: reason})
			break
		}
		rec.Turns = append(rec.Turns, result.Turn{
			Index: i, ID: turn.ID,
			Class: turnRes.Outcome.Class, Reason: turnRes.Outcome.Reason,
			ExitCode: turnRes.Outcome.ExitCode, SessionID: turnRes.Outcome.SessionID,
			Usage: turnRes.Usage,
		})
		if turnRes.Usage != nil {
			usages = append(usages, turnRes.Usage)
		}
		switch turnRes.Outcome.Class {
		case agent.StatusInfraError:
			class = agent.StatusInfraError
			reason = turnRes.Outcome.Reason
			doGrade = false
			retryable = turnRes.Outcome.Retryable
		case agent.StatusAgentFailed:
			if class != agent.StatusInfraError {
				class = agent.StatusAgentFailed
				reason = turnRes.Outcome.Reason
			}
		}
		if class == agent.StatusInfraError || reason == "timeout" {
			break
		}
	}
	rec.SessionIDs = append([]string{}, tr.Sessions...)
	rec.Usage = sumUsage(usages)

	// Export before teardown on the success path. On failure, stop the
	// gateway first so a hung run cannot keep writing, then export.
	var collected agent.Collected
	var collectErr error
	if class != agent.StatusInfraError {
		collected, collectErr = ad.Collect(ctx, tr)
	}
	// Teardown uses a fresh context so a SIGTERM that cancelled the run
	// still stops the gateway and sweeps leftovers.
	cleanCtx, cleanCancel := context.WithTimeout(context.Background(), hermes.ScaleDuration(20*time.Second, cfg.TimeoutScale))
	cleanup, tearErr := ad.Teardown(cleanCtx, tr)
	cleanCancel()
	rec.LeftoverProcesses = cleanup.LeftoverProcesses
	rec.KilledProcesses = cleanup.Killed
	if tearErr != nil && rec.Error == "" {
		rec.Error = tearErr.Error()
	}
	if class == agent.StatusInfraError || collectErr != nil {
		again, err := ad.Collect(ctx, tr)
		if err == nil {
			collected = again
			collectErr = nil
		} else if collectErr == nil {
			collectErr = err
		}
	}
	// A timed-out agent is still graded from the workspace. An export failure
	// must not replace that with a retryable infra error.
	if doGrade && collectErr != nil && reason != "timeout" {
		class = agent.StatusInfraError
		reason = "export_failed"
		doGrade = false
		retryable = true
		rec.Error = collectErr.Error()
	}
	releaseAgent()
	needAuto := job.task.GradingType == "automated" || job.task.GradingType == "hybrid" || job.task.GradingType == ""
	needJudge := job.task.GradingType == "llm_judge" || job.task.GradingType == "hybrid"
	if doGrade && needJudge && jclient == nil {
		class = agent.StatusInfraError
		reason = "judge_not_configured"
		doGrade = false
		retryable = false
		rec.Error = "task needs an LLM judge; pass --judge-model"
	}

	art := filepath.Join(cfg.OutDir, "artifacts", fmt.Sprintf("%s__t%d", job.task.ID, job.trial))
	if err := os.MkdirAll(art, 0o755); err != nil && rec.Error == "" {
		rec.Error = err.Error()
	}
	rec.ArtifactDir = art

	if len(collected.Events) > 0 || len(collected.Export) > 0 {
		body, _ := json.MarshalIndent(struct {
			Events []trace.Event `json:"events"`
		}{Events: collected.Events}, "", "  ")
		_ = os.WriteFile(filepath.Join(env.Root, "trace.json"), append(body, '\n'), 0o644)
	}
	diffPath := filepath.Join(env.Root, "workspace.diff")
	_ = writeDiff(initial, env.Workspace, diffPath)
	var autoScore *float64
	var judgeScore *float64
	if doGrade && needAuto {
		gctx := map[string]any{
			"run_started_at": started.Format(time.RFC3339),
			"task_id":        job.task.ID,
			"trial_id":       id,
			"agent":          ad.Name(),
			"model":          cfg.Model,
			"private":        privatePaths(job.task),
		}
		if mock != nil {
			statePath := filepath.Join(env.Root, "mock_state.json")
			reqPath := filepath.Join(env.Root, "mock_requests.jsonl")
			if err := mock.Dump(statePath, reqPath); err != nil && rec.Error == "" {
				rec.Error = err.Error()
			}
			gctx["mock_state_path"] = statePath
			gctx["mock_state"] = mock.State()
		}
		transcript := trace.GraderTranscript(collected.Events)
		req := grade.Request{Transcript: transcript, WorkspacePath: env.Workspace, Ctx: gctx}
		_ = grade.WriteInput(filepath.Join(env.Root, "grader_input.json"), req)
		gres, err := grade.Run(ctx, cfg.Python, filepath.Join(job.task.Dir, "grader.py"), env.Workspace, transcript, gctx, job.task.GraderTimeout)
		if err != nil {
			class = agent.StatusInfraError
			reason = "grader"
			retryable = true
			doGrade = false
			msg := err.Error()
			if fail, ok := err.(*grade.Failure); ok {
				msg = fail.Error()
				if fail.Stderr != "" {
					msg += "\n" + fail.Stderr
				}
				if fail.Stdout != "" {
					msg += "\n" + fail.Stdout
				}
			}
			rec.Error = msg
			_ = os.WriteFile(filepath.Join(env.Root, "grader_stderr.txt"), []byte(msg), 0o644)
		} else {
			score := gres.Score
			autoScore = &score
			rec.AutoScore = autoScore
			rec.AutoBreakdown = gres.Scores
			rec.Breakdown = gres.Scores
			_ = os.WriteFile(filepath.Join(env.Root, "grader_stdout.json"), []byte(gres.Stdout), 0o644)
		}
	}
	if doGrade && needJudge {
		if judgeSem != nil {
			select {
			case judgeSem <- struct{}{}:
			case <-ctx.Done():
				class = agent.StatusInfraError
				reason = "interrupted"
				retryable = true
				doGrade = false
			}
			if doGrade {
				defer func() { <-judgeSem }()
			}
		}
		if doGrade {
			js, jb, ju, err := runJudge(ctx, cfg, jclient, job.task, collected.Events, env.Workspace, diffPath, env.Root)
			if err != nil {
				class = agent.StatusInfraError
				reason, retryable = judge.ClassifyError(err)
				doGrade = false
				rec.Error = err.Error()
			} else {
				judgeScore = &js
				rec.JudgeScore = judgeScore
				rec.JudgeBreakdown = jb
				rec.JudgeUsage = ju
				rec.JudgeModel = cfg.JudgeModel
			}
		}
	}
	if doGrade {
		score := combineScores(job.task, autoScore, judgeScore)
		rec.Score = &score
		if class == "completed" {
			class = agent.StatusScored
			reason = "completed"
		}
	}
	if err := redact.Dir(env.Root, cfg.APIKey); err != nil && rec.Error == "" {
		rec.Error = "redact trial files"
	}
	_ = copyArtifacts(env.Root, art)
	rec.Status = class
	rec.Reason = reason
	rec.Retryable = retryable
	if cleanup.Notes != "" && rec.Error == "" && rec.LeftoverProcesses > 0 {
		rec.Error = cleanup.Notes
	}
	return finish()
}

func installFixtures(t task.Task, workspace string) error {
	for _, f := range t.Fixtures {
		src := filepath.Join(t.Dir, filepath.FromSlash(f.Src))
		dest := filepath.Join(workspace, filepath.FromSlash(f.Dest))
		if err := copyFile(src, dest); err != nil {
			return fmt.Errorf("%s: %w", f.Dest, err)
		}
	}
	return nil
}

func privatePaths(t task.Task) map[string]string {
	out := map[string]string{}
	for _, p := range t.Private {
		out[p.ID] = filepath.Join(t.Dir, filepath.FromSlash(p.Src))
	}
	return out
}

func sumUsage(usages []*agent.Usage) *agent.Usage {
	if len(usages) == 0 {
		return nil
	}
	var out agent.Usage
	var calls int
	haveCalls := false
	any := false
	for _, u := range usages {
		if u == nil {
			continue
		}
		any = true
		out.EstimatedCostUSD += u.EstimatedCostUSD
		out.InputTokens += u.InputTokens
		out.OutputTokens += u.OutputTokens
		out.CacheReadTokens += u.CacheReadTokens
		out.CacheWriteTokens += u.CacheWriteTokens
		out.ReasoningTokens += u.ReasoningTokens
		out.TotalTokens += u.TotalTokens
		out.TurnExitReason = u.TurnExitReason
		out.Completed = u.Completed
		out.Failed = out.Failed || u.Failed
		out.Model = u.Model
		out.Provider = u.Provider
		out.SessionID = u.SessionID
		out.CostStatus = u.CostStatus
		if u.APICalls != nil {
			calls += *u.APICalls
			haveCalls = true
		}
	}
	if !any {
		return nil
	}
	if haveCalls {
		out.APICalls = &calls
	}
	return &out
}

func writeDiff(before, after, dest string) error {
	cmd := exec.Command("diff", "-ruN", before, after)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	// diff exits 1 when files differ.
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
			err = nil
		}
	}
	if werr := os.WriteFile(dest, buf.Bytes(), 0o644); werr != nil {
		return werr
	}
	return err
}

func copyArtifacts(root, dest string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		if name == "home" || name == "ws" || name == "ws-initial" || name == "tmp" {
			continue
		}
		src := filepath.Join(root, name)
		dst := filepath.Join(dest, name)
		if e.IsDir() {
			if err := copyTree(src, dst); err != nil {
				return err
			}
			continue
		}
		if err := copyFile(src, dst); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, st.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func copyTree(src, dest string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func randomID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func totalCost(trials []result.Trial) float64 {
	var sum float64
	for _, tr := range result.Latest(trials) {
		if tr.Usage != nil {
			sum += tr.Usage.EstimatedCostUSD
		}
	}
	return sum
}

func finishInvocation(info result.RunInfo, started time.Time, pre *agent.Usage, trials []result.Trial) result.RunInfo {
	finished := time.Now().UTC()
	info.FinishedAt = finished.Format(time.RFC3339)
	seg := result.Segment{
		StartedAt:  started.Format(time.RFC3339),
		FinishedAt: info.FinishedAt,
		Seconds:    finished.Sub(started).Seconds(),
	}
	info.Segments = append(info.Segments, seg)
	info.WallClockSeconds = 0
	for _, s := range info.Segments {
		info.WallClockSeconds += s.Seconds
	}
	total, status, preCost, preStatus := result.RollupCost(trials, pre)
	info.TotalCostUSD = total
	info.CostStatus = status
	info.PreflightCostUSD = preCost
	info.PreflightCostStatus = preStatus
	return info
}

func fmtScore(p *float64) string {
	if p == nil {
		return "-"
	}
	return fmt.Sprintf("%.3f", *p)
}

func resolveMockBins(gws, gh string) (string, string) {
	return resolveOneBin(gws, "gws"), resolveOneBin(gh, "gh")
}

func resolveOneBin(explicit, name string) string {
	if explicit != "" {
		return explicit
	}
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}

func markMissingMockBins(tasks []task.Task, cfg Config) []task.Task {
	for i := range tasks {
		if tasks[i].Skip {
			continue
		}
		switch tasks[i].Mock {
		case "gws":
			if !binExists(cfg.GWSBin) {
				tasks[i].Skip = true
				tasks[i].SkipReason = missingBinReason("gws", cfg.GWSBin)
			}
		case "gh":
			if !binExists(cfg.GHBin) {
				tasks[i].Skip = true
				tasks[i].SkipReason = missingBinReason("gh", cfg.GHBin)
			}
		}
	}
	return tasks
}

func binExists(path string) bool {
	if path == "" {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func missingBinReason(name, path string) string {
	if path == "" {
		return name + " binary not found on PATH; pass --" + name + "-bin or see README for the pinned release"
	}
	return name + " binary not found at " + path
}

// ParseShard parses "i/N".
func ParseShard(s string) (int, int, error) {
	if s == "" {
		return 0, 1, nil
	}
	var i, n int
	if _, err := fmt.Sscanf(s, "%d/%d", &i, &n); err != nil {
		return 0, 0, fmt.Errorf("shard %q: want i/N", s)
	}
	if n < 1 || i < 0 || i >= n {
		return 0, 0, fmt.Errorf("shard %q out of range", s)
	}
	return i, n, nil
}

// SelectUnits is the shard filter in scheduling order.
func SelectUnits(ids []string, trials, shardIndex, shardCount int) []string {
	var out []string
	seq := 0
	for _, id := range ids {
		for trial := 0; trial < trials; trial++ {
			if seq%shardCount == shardIndex {
				out = append(out, fmt.Sprintf("%s#%d", id, trial))
			}
			seq++
		}
	}
	return out
}
