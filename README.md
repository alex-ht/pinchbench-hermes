# pinchbench-hermes

Independent benchmark runner for [Hermes Agent](https://github.com/NousResearch/hermes-agent). The tasks started from [PinchBench](https://github.com/pinchbench/skill) at commit `819384ae830492365b8363fc26bc2602e73f216d`. Scoring is not meant to match the official PinchBench numbers. What changed, and why, is in [CHANGES.md](CHANGES.md).

The runner is one static Go binary. Hermes is only ever a CLI subprocess.

## Layout

```
cmd/pinch                  CLI
internal/isolate           process-group isolation (the Backend interface)
internal/agent             adapter interface
internal/agent/hermes      Hermes CLI adapter
internal/trace             canonical events and OpenClaw-shaped grader view
internal/grade             python3 -I grader host
internal/judge             OpenAI-compatible judge client (not used by M1 grading)
internal/runner            schedule, resume, shard
suite/automated            25 upstream automated tasks, already converted
```

A trial is a temp directory with its own `HOME`, `HERMES_HOME`, `TMPDIR`, and workspace. The Hermes adapter writes `config.yaml` (including `gateway.unmanaged_idle_exit_seconds`), runs one `hermes chat` per turn, exports the session, then stops the gateway and sweeps `/proc` for anything still tagged with `PINCH_TRIAL_ID`.

`isolate.Backend` is the seam for a later bubblewrap, Landlock, or Firecracker backend. M1 implements `ProcessBackend` only. It is process isolation, not a security sandbox: the agent can still read and write any path the unix user can reach.

## Install Hermes

PyPI `hermes-agent` is stale. Hermes v0.23.4 has to be an editable checkout; wheels are disabled upstream. Python 3.14 is the version the project supports.

```bash
git clone --depth 1 --branch v0.23.4 https://github.com/NousResearch/hermes-agent.git src
cd src
UV_PROJECT_ENVIRONMENT=$PWD/../venv uv sync --locked --no-dev -p 3.14
../venv/bin/hermes --version
```

Always point `HOME` and `HERMES_HOME` at a trial directory. A bare `hermes --version` creates a skeleton under the real home. The runner does that for you.

Export the provider key in the environment. It is forwarded to the trial process and is not written into the trial files by this runner.

```bash
export OPENROUTER_API_KEY=...
```

## Build

```bash
go build -o pinch ./cmd/pinch
./pinch version
```

Go 1.22 or newer. No third-party modules.

## Run

```bash
./pinch run \
  --agent hermes \
  --model z-ai/glm-5.3-flash \
  --provider openrouter \
  --suite suite/automated \
  -j 2 \
  --out pinch-results/run1
```

Useful flags:

| Flag | Meaning |
| --- | --- |
| `--hermes-bin` | Hermes executable. Default `hermes` on `PATH`. |
| `--tasks a,b` | Subset of the suite. |
| `--trials N` | Repeats per task. |
| `--shard i/N` | This process runs trial units where `seq % N == i`. |
| `--tmp` | Node-local temp root. Default `$TMPDIR/pinch`. Keep this off NFS. |
| `--resume` | Default true. Skips `scored` and `agent_failed`. Re-runs `infra_error`. Refuses when model, provider, agent version, or suite hash differ from `run.json`. |
| `--force` | Resume even when those fields differ. `started_at` is still the original run. |
| `--rlimit-as`, `--rlimit-nofile`, `--rlimit-nproc`, `--rlimit-cpu` | Passed to the trial process before exec so the gateway inherits them. `0` leaves a limit unset. `--rlimit-nproc` defaults to 0: a finite cap counts every thread of the unix user, and a busy host then fails with `can't start new thread`. |
| `--idle-exit` | `gateway.unmanaged_idle_exit_seconds` in the generated config. Default 30. |

The process exits 0 when every trial is `scored` or `agent_failed`, and 1 when any trial is `infra_error` or the preflight aborts the run.

Before the suite, one cheap turn checks the provider. HTTP 400, 401, 403, 404, or a gateway that dies on startup aborts the whole run instead of failing every task. SIGINT and SIGTERM cancel in-flight trials, stop their gateways, and record `infra_error` / `interrupted`.

A trial that hits its own wall clock is `agent_failed` / `timeout`. The workspace is still graded, and resume does not retry it.

### Several machines

Give each machine a distinct `--shard i/N` and the same suite. Merge the result directories afterwards:

```bash
./pinch merge --out combined ./node0 ./node1 ./node2
```

`trials.jsonl` is append-only. The merge keeps every line; the summary uses the latest line for each `task_id` + trial index.

## Results

```
pinch-results/run1/run.json
pinch-results/run1/trials.jsonl
pinch-results/run1/artifacts/<task>__t<n>/
    turnN.stream.jsonl    turnN.stderr    turnN.usage.json
    export.jsonl          trace.json      grader_input.json
    workspace.diff
```

`run.json` records the runner version, suite hash, agent name and version, model, and provider.

Each `trials.jsonl` line is one of:

- `scored` — the agent finished and the grader returned numbers. The score may be 0.
- `agent_failed` — the agent stopped for its own limit (`max_iterations_reached`) or the trial wall clock (`timeout`). The workspace is still graded, and `score` is set. Resume keeps these.
- `infra_error` — auth, HTTP 4xx/5xx from the provider, a gateway that fails to start (`gateway_start_failed`), a missing result, an export failure, a grader failure, or `interrupted` after SIGINT/SIGTERM. `score` is null. The line is retryable unless the reason is a runner bug (`runner_or_argparse`, `judge_not_in_m1`).

`mean_score` averages trials that have a score. Infra errors are left out. `run.json` also has `total_cost_usd`, `wall_clock_seconds`, the original `started_at`, and `resumed_at` for each later invocation. `leftover_processes` counts only processes still alive about two seconds after `gateway stop`; `killed_processes` names the ones that were SIGKILLed.

## Tasks

`suite/automated` is the 25 PinchBench tasks whose `grading_type` is `automated`, including `task_sanity`. Rebuild it from a checkout with:

```bash
./pinch convert --from /path/to/pinchbench --out suite/automated
```

A task directory contains `task.toml`, `grader.py`, `rubric.md`, and optional `fixtures/` and `private/`. Private files are given to the grader through `ctx` and are not copied into the workspace.

## What the Hermes adapter runs

For each turn, with a clean environment (`HOME`, `HERMES_HOME`, `TMPDIR`, `PINCH_TRIAL_ID`, `LANG`, `TERM`, and `OPENROUTER_API_KEY` when the provider is OpenRouter):

```
hermes --usage-file <trial>/turnN.usage.json chat \
  --query-file <trial>/turnN.prompt.txt \
  --format stream-json \
  --provider openrouter -m <model> \
  --yolo --ignore-rules --source tool \
  --in <trial>/ws \
  [--max-turns N] [-t <toolsets>] [--resume <session>]
```

It does not pass `--run-budget`, `--ignore-user-config`, or `-z`. The trial `config.yaml` is the whole Hermes config. It sets `updates.check: false` (no passive `git ls-remote`), `auxiliary.title_generation.enabled: false` (no extra title model call), `curator.enabled: false`, and `plugins.auto_update_check_hours: 0`. A stub `gh` is first on `PATH` so `gh auth token` cannot autostart dbus, and `DBUS_SESSION_BUS_ADDRESS=disabled:` is set as well. After the turns, the adapter runs `hermes sessions export` and grades from that JSONL. Cleanup is `hermes gateway stop --yes`, a short wait for supervisors to exit, then SIGKILL of anything still tagged with the trial, including the version probe.

## Judge client

`internal/judge` is an OpenAI-compatible HTTP client for a later milestone. `pinch run` does not call it. Configure it with environment variables. There is no default model, and the request body never contains `temperature`.

- `PINCH_JUDGE_MODEL` (required)
- `PINCH_JUDGE_PROVIDER` = `azure`, `openrouter`, or `openai`
- `PINCH_JUDGE_BASE_URL`, `PINCH_JUDGE_API_KEY`
- Azure also needs `PINCH_JUDGE_API_VERSION` or `AZURE_OPENAI_API_VERSION`, and reads `AZURE_OPENAI_ENDPOINT` / `AZURE_OPENAI_API_KEY` when the `PINCH_JUDGE_*` variables are unset

Azure posts to `{endpoint}/openai/deployments/{model}/chat/completions?api-version=...` with the `api-key` header. OpenRouter and generic endpoints post to `{base}/chat/completions` with `Authorization: Bearer`.

## Tests

```bash
go test ./...
```

The tests include a fake Hermes (`internal/agent/hermes/testdata/fakehermes.py`) that speaks the command line above, plus the converted graders (syntax, the calendar clock, and the memory tool-name check).

## Not in M1

- No live model call is part of the default test suite. A live run needs `OPENROUTER_API_KEY` and a Hermes v0.23.4 checkout. This tree was developed in an environment without that key, so end-to-end execution was verified with the fake Hermes, not against OpenRouter.
- The judge is not wired into grading. Hybrid and `llm_judge` tasks are not in `suite/automated`.
- No bubblewrap, Landlock, Firecracker, or enroot backend. `--shard` and `pinch merge` are the hooks those deployments would use. Bake the Hermes checkout and its venv into an image; do not build a wheel.
- Hermes still spends an extra call on session titles, and the generated config does not turn off curator, kanban, or the update check. Those keys were left alone rather than guessed.
- Process isolation does not stop the agent from touching paths outside the trial directory.
