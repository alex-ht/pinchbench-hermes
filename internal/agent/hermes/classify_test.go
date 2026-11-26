package hermes

import (
	"testing"

	"github.com/alex-ht/pinchbench-hermes/internal/agent"
)

func TestClassifyTable(t *testing.T) {
	apiNil := (*int)(nil)
	one := 1
	cases := []struct {
		name     string
		rc       int
		timedOut bool
		result   *StreamResult
		usage    *agent.Usage
		class    string
		reason   string
		retry    bool
		grade    bool
	}{
		{
			name: "success", rc: 0,
			result: &StreamResult{ExitCode: 0, HasExit: true, Text: "DONE", SessionID: "s"},
			usage:  &agent.Usage{Completed: true, Failed: false, TurnExitReason: "text_response(finish_reason=stop)"},
			class:  "completed", reason: "completed", grade: true,
		},
		{
			name: "bad model", rc: 1,
			result: &StreamResult{ExitCode: 1, HasExit: true, Error: "HTTP 400: z is not a valid model ID"},
			usage:  &agent.Usage{Failed: true, APICalls: &one},
			class:  agent.StatusInfraError, reason: "http_400", retry: true,
		},
		{
			name: "bad key", rc: 1,
			result: &StreamResult{ExitCode: 1, HasExit: true, Error: "HTTP 401: User not found."},
			usage:  &agent.Usage{Failed: true, APICalls: &one},
			class:  agent.StatusInfraError, reason: "http_401", retry: true,
		},
		{
			name: "no key", rc: 1,
			result: &StreamResult{ExitCode: 1, HasExit: true, Text: "Worker execution is unknown."},
			usage:  &agent.Usage{Failed: true, APICalls: apiNil},
			class:  agent.StatusInfraError, reason: "worker_unknown", retry: true,
		},
		{
			name: "max turns", rc: 1,
			result: &StreamResult{ExitCode: 1, HasExit: true},
			usage:  &agent.Usage{Failed: false, Completed: false, TurnExitReason: "max_iterations_reached(2/2)"},
			class:  agent.StatusAgentFailed, reason: "max_iterations", grade: true,
		},
		{
			name: "unsupported option", rc: 2,
			result: &StreamResult{ExitCode: 2, HasExit: true, Error: "Unsupported gateway CLI options: --run-budget"},
			class:  agent.StatusInfraError, reason: "runner_or_argparse", retry: false,
		},
		{
			name: "argparse no result", rc: 2,
			class: agent.StatusInfraError, reason: "runner_or_argparse", retry: false,
		},
		{
			name: "killed", rc: 143, timedOut: true,
			class: agent.StatusAgentFailed, reason: "timeout", grade: true,
		},
		{
			name: "server error", rc: 1,
			result: &StreamResult{ExitCode: 1, HasExit: true, Error: "HTTP 503: unavailable"},
			class:  agent.StatusInfraError, reason: "http_503", retry: true,
		},
		{
			name: "rate limit", rc: 1,
			result: &StreamResult{ExitCode: 1, HasExit: true, Error: "HTTP 429: slow down"},
			class:  agent.StatusInfraError, reason: "http_429", retry: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Classify(tc.rc, tc.timedOut, tc.result, tc.usage, "")
			if got.Class != tc.class || got.Reason != tc.reason || got.Retryable != tc.retry || got.Grade != tc.grade {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestArgparseRC2WithoutResultIsNotRetryable(t *testing.T) {
	got := Classify(2, false, nil, nil, "")
	if got.Class != agent.StatusInfraError || got.Retryable || got.Reason != "runner_or_argparse" {
		t.Fatalf("%+v", got)
	}
}

func TestGatewayStartIsInfra(t *testing.T) {
	got := Classify(1, false, &StreamResult{
		ExitCode: 1, HasExit: true,
		Error: "Gateway could not start: the gateway exited with status 1 before it could serve",
	}, nil, "RuntimeError: can't start new thread")
	if got.Class != agent.StatusInfraError || got.Reason != "gateway_start_failed" || !got.Retryable || got.Grade {
		t.Fatalf("%+v", got)
	}
	// Stderr alone is enough when the process dies before a result event.
	got = Classify(1, false, nil, nil, "RuntimeError: can't start new thread")
	if got.Reason != "gateway_start_failed" {
		t.Fatalf("%+v", got)
	}
}

func TestSessionStderr(t *testing.T) {
	got := SessionIDFromStderr("noise\nsession_id: local-abc123\n")
	if got != "local-abc123" {
		t.Fatal(got)
	}
}
