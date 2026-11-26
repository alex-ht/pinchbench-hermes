// Package agent is the interface a benchmarked agent implements.
//
// Hermes is the only implementation in M1. An OpenClaw adapter can be added
// later without changing the runner: prepare a trial, run each turn, open a
// fresh session, collect a transcript, and tear the trial down.
package agent

import (
	"context"
	"time"

	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
	"github.com/alex-ht/pinchbench-hermes/internal/task"
	"github.com/alex-ht/pinchbench-hermes/internal/trace"
)

// Status values stored on a trial. Infra errors are not scores.
const (
	StatusScored      = "scored"
	StatusAgentFailed = "agent_failed"
	StatusInfraError  = "infra_error"
	StatusSkipped     = "skipped"
)

// TurnOutcome is the classification of a single agent turn.
type TurnOutcome struct {
	Class     string // completed, agent_failed, infra_error
	Reason    string
	Retryable bool
	Grade     bool
	ExitCode  int
	SessionID string
	TimedOut  bool
}

// Usage is token and cost accounting for one turn, from the agent's usage file.
type Usage struct {
	EstimatedCostUSD float64 `json:"estimated_cost_usd,omitempty"`
	CostStatus       string  `json:"cost_status,omitempty"`
	InputTokens      int     `json:"input_tokens,omitempty"`
	OutputTokens     int     `json:"output_tokens,omitempty"`
	CacheReadTokens  int     `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens int     `json:"cache_write_tokens,omitempty"`
	ReasoningTokens  int     `json:"reasoning_tokens,omitempty"`
	TotalTokens      int     `json:"total_tokens,omitempty"`
	APICalls         *int    `json:"api_calls,omitempty"`
	Completed        bool    `json:"completed,omitempty"`
	Failed           bool    `json:"failed,omitempty"`
	TurnExitReason   string  `json:"turn_exit_reason,omitempty"`
	Model            string  `json:"model,omitempty"`
	Provider         string  `json:"provider,omitempty"`
	SessionID        string  `json:"session_id,omitempty"`
}

// TurnResult is what the adapter observed for one turn.
type TurnResult struct {
	Outcome TurnOutcome
	Usage   *Usage
	Text    string
}

// Collected is the post-run transcript.
type Collected struct {
	Events []trace.Event
	Export []byte
}

// Cleanup is the teardown report.
type Cleanup struct {
	LeftoverProcesses int
	Killed            []string
	Notes             string
}

// Trial is the per-attempt state the adapter and the runner share.
type Trial struct {
	ID        string
	Task      task.Task
	Env       isolate.Environment
	SessionID string
	Sessions  []string
	Started   time.Time
	// ShellInit is a script Hermes sources for tool shells on mock trials.
	ShellInit string
}

// Adapter drives one agent implementation.
type Adapter interface {
	Name() string
	Version(ctx context.Context) (string, error)
	Prepare(ctx context.Context, tr *Trial) error
	RunTurn(ctx context.Context, tr *Trial, turn task.Turn, index int, timeout time.Duration) (TurnResult, error)
	NewSession(ctx context.Context, tr *Trial) error
	Collect(ctx context.Context, tr *Trial) (Collected, error)
	Teardown(ctx context.Context, tr *Trial) (Cleanup, error)
}
