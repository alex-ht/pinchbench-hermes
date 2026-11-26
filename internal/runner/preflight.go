package runner

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/alex-ht/pinchbench-hermes/internal/agent"
	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
	"github.com/alex-ht/pinchbench-hermes/internal/task"
)

// preflight runs one cheap turn before the suite. Provider and model errors
// abort the run so every task does not fail the same way.
func preflight(ctx context.Context, cfg Config, iso isolate.Backend, ad agent.Adapter, runTmp string) error {
	if ctx.Err() != nil {
		return fmt.Errorf("preflight interrupted: %w", ctx.Err())
	}
	id := "preflight-" + randomID()
	env, err := iso.Prepare(ctx, id, runTmp)
	if err != nil {
		return err
	}
	defer os.RemoveAll(env.Root)
	tsk := task.Task{
		ID:      "preflight",
		Timeout: 60 * time.Second,
		Turns: []task.Turn{{
			ID:      "preflight",
			Prompt:  "Reply with the single word ok.",
			Session: "main",
		}},
		GradingType: "automated",
	}
	tr := &agent.Trial{ID: id, Task: tsk, Env: env, Started: time.Now().UTC()}
	if err := ad.Prepare(ctx, tr); err != nil {
		return err
	}
	defer func() {
		cctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_, _ = ad.Teardown(cctx, tr)
	}()
	res, err := ad.RunTurn(ctx, tr, tsk.Turns[0], 0, 60*time.Second)
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("preflight interrupted: %w", err)
		}
		return fmt.Errorf("preflight: %w", err)
	}
	if abortPreflight(res.Outcome) {
		detail := strings.TrimSpace(res.Text)
		if detail == "" {
			detail = res.Outcome.Reason
		}
		return fmt.Errorf("preflight failed (%s): %s", res.Outcome.Reason, detail)
	}
	return nil
}

func abortPreflight(o agent.TurnOutcome) bool {
	switch o.Reason {
	case "http_400", "http_401", "http_403", "http_404", "gateway_start_failed":
		return true
	default:
		return false
	}
}
