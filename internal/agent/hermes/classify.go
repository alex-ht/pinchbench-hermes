package hermes

import (
	"regexp"
	"strings"

	"github.com/alex-ht/pinchbench-hermes/internal/agent"
)

// StreamResult is the terminal stream-json result event.
type StreamResult struct {
	SessionID  string
	ExitCode   int
	Text       string
	Error      string
	HasExit    bool
	HasTokens  bool
	InputTok   int
	OutputTok  int
	TotalTok   int
	CacheRead  int
	CacheWrite int
}

var (
	httpStatus = regexp.MustCompile(`HTTP\s+([0-9]{3})`)
	sessionRE  = regexp.MustCompile(`session_id:\s*(\S+)`)
)

// Classify maps a Hermes turn onto completed, agent_failed, or infra_error.
//
// Process exit code 1 is ambiguous (bad model, auth failure, and max-turns
// all use it). The result event's error string and the usage file's
// failed / turn_exit_reason fields decide. Infrastructure failures are not
// given a score.
func Classify(rc int, timedOut bool, result *StreamResult, usage *agent.Usage, stderr string) agent.TurnOutcome {
	out := agent.TurnOutcome{ExitCode: rc}
	blob := stderr
	if result != nil {
		blob += "\n" + result.Error + "\n" + result.Text
	}
	// Gateway start failures (including RLIMIT_NPROC "can't start new thread")
	// are infrastructure. They used to fall through to agent_error, and the
	// following export failure was then recorded as the trial reason.
	if gatewayStartFailed(blob) {
		out.Class = agent.StatusInfraError
		out.Reason = "gateway_start_failed"
		out.Retryable = true
		return out
	}
	// The runner's wall clock expired. The workspace is still graded. This is
	// not a retryable infrastructure error: the agent did not finish in time.
	if timedOut {
		out.Class = agent.StatusAgentFailed
		out.Reason = "timeout"
		out.Grade = true
		return out
	}
	if result == nil {
		out.Class = agent.StatusInfraError
		out.Reason = "no_result"
		out.Retryable = true
		// Exit 2 is argparse or a rejected flag. That is a runner bug, not a
		// flake, so it is not retried.
		if rc == 2 {
			out.Reason = "runner_or_argparse"
			out.Retryable = false
		}
		return out
	}
	out.SessionID = result.SessionID
	if result.HasExit {
		out.ExitCode = result.ExitCode
		rc = result.ExitCode
	}
	if rc == 2 || strings.Contains(result.Error, "Unsupported gateway CLI options") {
		out.Class = agent.StatusInfraError
		out.Reason = "runner_or_argparse"
		out.Retryable = false
		return out
	}
	if reason, ok := infraReason(result.Error, result.Text); ok {
		out.Class = agent.StatusInfraError
		out.Reason = reason
		out.Retryable = true
		return out
	}
	if usage != nil && strings.HasPrefix(usage.TurnExitReason, "max_iterations_reached") {
		out.Class = agent.StatusAgentFailed
		out.Reason = "max_iterations"
		out.Grade = true
		return out
	}
	if usage != nil && usage.Failed && usage.APICalls == nil && result.Error == "" {
		out.Class = agent.StatusInfraError
		out.Reason = "worker_unknown"
		out.Retryable = true
		return out
	}
	if rc == 0 && result.Error == "" && (usage == nil || usage.Completed || !usage.Failed) {
		out.Class = agent.StatusScored
		out.Reason = "completed"
		out.Grade = true
		// StatusScored here means the turn completed. The runner renames the
		// trial to scored only after the grader returns.
		out.Class = "completed"
		return out
	}
	out.Class = agent.StatusAgentFailed
	out.Reason = "agent_error"
	if result.Error != "" {
		out.Reason = "agent_error"
	}
	out.Grade = true
	return out
}

func gatewayStartFailed(blob string) bool {
	low := strings.ToLower(blob)
	if strings.Contains(blob, "can't start new thread") || strings.Contains(blob, "cannot start new thread") {
		return true
	}
	if strings.Contains(low, "gateway could not start") {
		return true
	}
	if strings.Contains(low, "gateway exited with status") {
		return true
	}
	return false
}

func infraReason(errText, text string) (string, bool) {
	blob := errText + "\n" + text
	if strings.Contains(blob, "Worker execution is unknown") {
		return "worker_unknown", true
	}
	if strings.Contains(blob, "Unsupported gateway CLI options") {
		return "runner_or_argparse", true
	}
	m := httpStatus.FindStringSubmatch(blob)
	if m == nil {
		return "", false
	}
	code := m[1]
	switch code {
	case "400", "401", "403", "404", "429":
		return "http_" + code, true
	}
	if strings.HasPrefix(code, "5") {
		return "http_" + code, true
	}
	return "", false
}

// SessionIDFromStderr reads the `session_id:` line Hermes prints on stderr.
func SessionIDFromStderr(stderr string) string {
	m := sessionRE.FindStringSubmatch(stderr)
	if m == nil {
		return ""
	}
	return m[1]
}
