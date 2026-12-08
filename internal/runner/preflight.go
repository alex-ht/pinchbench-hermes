package runner

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/alex-ht/pinchbench-hermes/internal/agent"
	"github.com/alex-ht/pinchbench-hermes/internal/agent/hermes"
	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
	"github.com/alex-ht/pinchbench-hermes/internal/redact"
	"github.com/alex-ht/pinchbench-hermes/internal/task"
)

// preflight runs one cheap turn before the suite. Provider and model errors
// abort the run so every task does not fail the same way.
func preflight(ctx context.Context, cfg Config, iso isolate.Backend, ad agent.Adapter, runTmp string) (*agent.Usage, error) {
	if cfg.SkipPreflight {
		return nil, nil
	}
	if ctx.Err() != nil {
		return nil, fmt.Errorf("preflight interrupted: %w", ctx.Err())
	}
	timeout := cfg.PreflightTimeout
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	id := "preflight-" + randomID()
	env, err := iso.Prepare(ctx, id, runTmp)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = redact.Dir(env.Root, cfg.APIKey)
		_ = os.RemoveAll(env.Root)
	}()
	tsk := task.Task{
		ID:      "preflight",
		Timeout: timeout,
		Turns: []task.Turn{{
			ID:      "preflight",
			Prompt:  "Reply with the single word ok.",
			Session: "main",
		}},
		GradingType: "automated",
	}
	tr := &agent.Trial{ID: id, Task: tsk, Env: env, Started: time.Now().UTC()}
	if err := ad.Prepare(ctx, tr); err != nil {
		return nil, err
	}
	defer func() {
		cctx, cancel := context.WithTimeout(context.Background(), hermes.ScaleDuration(20*time.Second, cfg.TimeoutScale))
		defer cancel()
		_, _ = ad.Teardown(cctx, tr)
	}()
	res, err := ad.RunTurn(ctx, tr, tsk.Turns[0], 0, timeout)
	if err != nil {
		if ctx.Err() != nil {
			return res.Usage, fmt.Errorf("preflight interrupted after %s: %w", timeout, err)
		}
		return res.Usage, fmt.Errorf("preflight failed after %s: %w", timeout, err)
	}
	if res.Outcome.Class != "completed" {
		detail := cfg.redact(strings.TrimSpace(res.Text))
		if detail == "" {
			detail = res.Outcome.Reason
		}
		return res.Usage, fmt.Errorf("preflight failed (%s) after %s: %s", res.Outcome.Reason, timeout, detail)
	}
	return res.Usage, nil
}
