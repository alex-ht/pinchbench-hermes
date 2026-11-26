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
	StartedAt         string             `json:"started_at"`
	FinishedAt        string             `json:"finished_at"`
	DurationMS        int64              `json:"duration_ms"`
	ArtifactDir       string             `json:"artifact_dir,omitempty"`
	Error             string             `json:"error,omitempty"`
	RunnerVersion     string             `json:"runner_version"`
	SuiteHash         string             `json:"suite_hash"`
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
	MeanScore   *float64 `json:"mean_score"`
}

// RunInfo is run.json.
type RunInfo struct {
	RunnerVersion string   `json:"runner_version"`
	SuiteHash     string   `json:"suite_hash"`
	SuiteName     string   `json:"suite_name"`
	SuitePath     string   `json:"suite_path"`
	Agent         Agent    `json:"agent"`
	Model         string   `json:"model"`
	Provider      string   `json:"provider"`
	StartedAt     string   `json:"started_at"`
	FinishedAt    string   `json:"finished_at,omitempty"`
	Parallelism   int      `json:"parallelism"`
	Shard         Shard    `json:"shard"`
	Hostname      string   `json:"hostname,omitempty"`
	Trials        int      `json:"trials"`
	Summary       Summary  `json:"summary"`
	Sources       []string `json:"sources,omitempty"`
}

// Agent identifies the program under test.
type Agent struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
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
	case agent.StatusScored, agent.StatusAgentFailed:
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
		}
		if tr.Score != nil && tr.Status != agent.StatusInfraError {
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
