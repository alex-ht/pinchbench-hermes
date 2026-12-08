package runner

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/alex-ht/pinchbench-hermes/internal/task"
)

func TestScaleTaskTimeouts(t *testing.T) {
	tasks := []task.Task{{
		ID:            "task_sanity",
		Timeout:       30 * time.Second,
		GraderTimeout: 15 * time.Second,
	}}
	same := scaleTaskTimeouts(tasks, 1)
	if same[0].Timeout != 30*time.Second || same[0].GraderTimeout != 15*time.Second {
		t.Fatalf("scale 1 changed deadlines: %s %s", same[0].Timeout, same[0].GraderTimeout)
	}
	scaled := scaleTaskTimeouts(tasks, 2.5)
	if scaled[0].Timeout != 75*time.Second || scaled[0].GraderTimeout != 37500*time.Millisecond {
		t.Fatalf("scaled %s %s", scaled[0].Timeout, scaled[0].GraderTimeout)
	}
	if tasks[0].Timeout != 30*time.Second {
		t.Fatal("scale mutated the input task")
	}
	if recordedTimeoutScale(1) != 0 || recordedTimeoutScale(4) != 4 {
		t.Fatalf("record %v %v", recordedTimeoutScale(1), recordedTimeoutScale(4))
	}
}

func TestTimeoutScaleRejectsNonPositive(t *testing.T) {
	for _, scale := range []float64{-2, math.NaN(), math.Inf(1)} {
		_, err := Run(context.Background(), Config{
			Model:        "m",
			SuiteDir:     t.TempDir(),
			TimeoutScale: scale,
		})
		if err == nil {
			t.Fatalf("scale %v accepted", scale)
		}
	}
}
