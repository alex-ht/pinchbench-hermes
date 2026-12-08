// Package result stores run.json and the append-only trials.jsonl log.
package result

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/alex-ht/pinchbench-hermes/internal/agent"
)

// Trial is one JSON line in trials.jsonl.
type Trial struct {
	TaskID            string             `json:"task_id"`
	Trial             int                `json:"trial"`
	Status            string             `json:"status"`
	Score             *float64           `json:"score"`
	MaxScore          float64            `json:"max_score"`
	Breakdown         map[string]float64 `json:"breakdown,omitempty"`
	Reason            string             `json:"reason,omitempty"`
	Retryable         bool               `json:"retryable"`
	Agent             string             `json:"agent"`
	AgentVersion      string             `json:"agent_version,omitempty"`
	Model             string             `json:"model"`
	Provider          string             `json:"provider"`
	SessionIDs        []string           `json:"session_ids,omitempty"`
	Usage             *agent.Usage       `json:"usage,omitempty"`
	LeftoverProcesses int                `json:"leftover_processes"`
	KilledProcesses   []string           `json:"killed_processes,omitempty"`
	StartedAt         string             `json:"started_at"`
	FinishedAt        string             `json:"finished_at"`
	DurationMS        int64              `json:"duration_ms"`
	ArtifactDir       string             `json:"artifact_dir,omitempty"`
	Error             string             `json:"error,omitempty"`
	RunnerVersion     string             `json:"runner_version"`
	SuiteHash         string             `json:"suite_hash"`
	Category          string             `json:"category,omitempty"`
	AutoScore         *float64           `json:"auto_score,omitempty"`
	JudgeScore        *float64           `json:"judge_score,omitempty"`
	AutoBreakdown     map[string]float64 `json:"auto_breakdown,omitempty"`
	JudgeBreakdown    map[string]float64 `json:"judge_breakdown,omitempty"`
	JudgeModel        string             `json:"judge_model,omitempty"`
	JudgeUsage        *agent.Usage       `json:"judge_usage,omitempty"`
	Turns             []Turn             `json:"turns,omitempty"`
}

// Turn is the classification of one agent invocation inside a trial.
type Turn struct {
	Index     int          `json:"index"`
	ID        string       `json:"id,omitempty"`
	Class     string       `json:"class"`
	Reason    string       `json:"reason,omitempty"`
	ExitCode  int          `json:"exit_code"`
	SessionID string       `json:"session_id,omitempty"`
	Usage     *agent.Usage `json:"usage,omitempty"`
}

// Summary counts terminal trial statuses. MeanScore ignores infra errors.
type Summary struct {
	Scored      int      `json:"scored"`
	AgentFailed int      `json:"agent_failed"`
	InfraError  int      `json:"infra_error"`
	Skipped     int      `json:"skipped"`
	MeanScore   *float64 `json:"mean_score"`
}

// RunInfo is run.json.
type RunInfo struct {
	RunnerVersion       string    `json:"runner_version"`
	SuiteHash           string    `json:"suite_hash"`
	SuiteName           string    `json:"suite_name"`
	SuitePath           string    `json:"suite_path"`
	Agent               Agent     `json:"agent"`
	Model               string    `json:"model"`
	Provider            string    `json:"provider"`
	StartedAt           string    `json:"started_at"`
	ResumedAt           []string  `json:"resumed_at,omitempty"`
	FinishedAt          string    `json:"finished_at,omitempty"`
	WallClockSeconds    float64   `json:"wall_clock_seconds"`
	Segments            []Segment `json:"segments,omitempty"`
	TotalCostUSD        float64   `json:"total_cost_usd"`
	CostStatus          string    `json:"cost_status,omitempty"`
	PreflightCostUSD    float64   `json:"preflight_cost_usd"`
	PreflightCostStatus string    `json:"preflight_cost_status,omitempty"`
	PreflightError      string    `json:"preflight_error,omitempty"`
	StartupError        string    `json:"startup_error,omitempty"`
	JudgeModel          string    `json:"judge_model,omitempty"`
	JudgeProvider       string    `json:"judge_provider,omitempty"`
	Parallelism         int       `json:"parallelism"`
	TimeoutScale        float64   `json:"timeout_scale,omitempty"`
	Shard               Shard     `json:"shard"`
	Hostname            string    `json:"hostname,omitempty"`
	Trials              int       `json:"trials"`
	Summary             Summary   `json:"summary"`
	Sources             []string  `json:"sources,omitempty"`
}

// ReadRun loads run.json. A missing file returns nil, nil.
func ReadRun(path string) (*RunInfo, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var info RunInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// ResumeMismatch reports which identity fields differ from an existing run.
// Empty previous fields are ignored so a partial file does not false-alarm.
func ResumeMismatch(prev RunInfo, model, provider, agentVersion, suiteHash string) []string {
	var bad []string
	if prev.Model != "" && prev.Model != model {
		bad = append(bad, fmt.Sprintf("model %q != %q", prev.Model, model))
	}
	if prev.Provider != "" && prev.Provider != provider {
		bad = append(bad, fmt.Sprintf("provider %q != %q", prev.Provider, provider))
	}
	if prev.Agent.Version != "" && agentVersion != "" && prev.Agent.Version != agentVersion {
		bad = append(bad, fmt.Sprintf("agent version %q != %q", prev.Agent.Version, agentVersion))
	}
	if prev.SuiteHash != "" && prev.SuiteHash != suiteHash {
		bad = append(bad, fmt.Sprintf("suite hash %q != %q", prev.SuiteHash, suiteHash))
	}
	return bad
}

// Agent identifies the program under test.
type Agent struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
}

// Segment is one process invocation. Wall-clock time is the sum of
// segments, so idle time between resumes is not counted.
type Segment struct {
	StartedAt  string  `json:"started_at"`
	FinishedAt string  `json:"finished_at,omitempty"`
	Seconds    float64 `json:"seconds"`
}

// Shard is the --shard i/N slice this process ran.
type Shard struct {
	Index int `json:"index"`
	Count int `json:"count"`
}

// Key identifies a trial across resumes and merges.
func Key(taskID string, trial int) string {
	return fmt.Sprintf("%s#%d", taskID, trial)
}

// AppendJSONL appends one JSON object and flushes it. The write is
// serialized with an exclusive flock so concurrent trials do not tear lines.
func AppendJSONL(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(body, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

// ReadTrials loads every well-formed line. A corrupt line is returned as an error.
func ReadTrials(path string) ([]Trial, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	var out []Trial
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var tr Trial
		if err := json.Unmarshal(line, &tr); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
		out = append(out, tr)
	}
	return out, sc.Err()
}

// Latest keeps the last record for each task/trial key.
func Latest(trials []Trial) map[string]Trial {
	out := map[string]Trial{}
	for _, tr := range trials {
		out[Key(tr.TaskID, tr.Trial)] = tr
	}
	return out
}

// Done reports whether a resumed run should skip this trial.
// Infra errors are re-runnable. Scored and agent-failed trials are kept.
func Done(tr Trial) bool {
	switch tr.Status {
	case agent.StatusScored, agent.StatusAgentFailed, agent.StatusSkipped:
		return true
	default:
		return false
	}
}

// Summarize counts the latest record of each trial.
func Summarize(trials []Trial) Summary {
	latest := Latest(trials)
	var sum Summary
	var total float64
	var n int
	for _, tr := range latest {
		switch tr.Status {
		case agent.StatusScored:
			sum.Scored++
		case agent.StatusAgentFailed:
			sum.AgentFailed++
		case agent.StatusInfraError:
			sum.InfraError++
		case agent.StatusSkipped:
			sum.Skipped++
		}
		if tr.Score != nil && tr.Status != agent.StatusInfraError && tr.Status != agent.StatusSkipped {
			total += *tr.Score
			n++
		}
	}
	if n > 0 {
		mean := total / float64(n)
		sum.MeanScore = &mean
	}
	return sum
}

// RollupCost sums known dollar costs from trials and the preflight turn.
// Turns whose cost_status is unknown are excluded from the sum and make the
// status partial or unknown instead of pretending the cost was zero.
func RollupCost(trials []Trial, pre *agent.Usage) (total float64, status string, preCost float64, preStatus string) {
	known, unknown := 0, 0
	add := func(u *agent.Usage, required bool) {
		if u == nil {
			if required {
				unknown++
			}
			return
		}
		if u.CostStatus == "cached" {
			return
		}
		if u.CostStatus == "unknown" {
			unknown++
			return
		}
		total += u.EstimatedCostUSD
		known++
	}
	for _, tr := range Latest(trials) {
		if tr.Status == agent.StatusSkipped {
			continue
		}
		add(tr.Usage, true)
		add(tr.JudgeUsage, tr.JudgeModel != "")
	}
	if pre != nil {
		if pre.CostStatus == "unknown" {
			preStatus = "unknown"
			unknown++
		} else {
			preStatus = pre.CostStatus
			if preStatus == "" {
				preStatus = "estimated"
			}
			preCost = pre.EstimatedCostUSD
			total += preCost
			known++
		}
	}
	switch {
	case unknown == 0:
		status = "complete"
	case known == 0:
		status = "unknown"
	default:
		status = "partial"
	}
	return total, status, preCost, preStatus
}

// WriteRun writes run.json.
func WriteRun(path string, info RunInfo) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
