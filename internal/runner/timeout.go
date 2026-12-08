package runner

import (
	"github.com/alex-ht/pinchbench-hermes/internal/agent/hermes"
	"github.com/alex-ht/pinchbench-hermes/internal/task"
)

// scaleTaskTimeouts multiplies each task's wall clock and grader deadline.
// The 80% agent.run_budget_seconds hint is derived from the scaled wall clock
// when the trial config is written.
func scaleTaskTimeouts(tasks []task.Task, scale float64) []task.Task {
	if scale == 0 || scale == 1 {
		return tasks
	}
	out := make([]task.Task, len(tasks))
	for i, t := range tasks {
		t.Timeout = hermes.ScaleDuration(t.Timeout, scale)
		t.GraderTimeout = hermes.ScaleDuration(t.GraderTimeout, scale)
		out[i] = t
	}
	return out
}

// recordedTimeoutScale is what run.json stores. 1 is omitted so older
// readers and unscaled runs stay identical.
func recordedTimeoutScale(scale float64) float64 {
	if scale == 0 || scale == 1 {
		return 0
	}
	return scale
}
