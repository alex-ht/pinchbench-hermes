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
  --model google/gemma-4-26b-a4b-it \
  --provider openrouter \
  --judge-model z-ai/glm-5.3-flash \
  --judge-provider openrouter \
  --suite suite/full \
  -j 4 \
  --judge-j 2 \
  --out pinch-results/full

./pinch report pinch-results/full
```

`suite/automated` is the 25 automated tasks and does not need `--judge-model`. `suite/full` is all 147 upstream tasks. Model ids with slashes, such as `google/gemma-4-26b-a4b-it` and `z-ai/glm-5.3-flash`, are passed through to OpenRouter as-is.

`hermes` may be a bare name on `PATH`. The runner resolves it to an absolute path before applying rlimits, because the trial PATH does not include the directory that held the original name.

A preflight turn runs first. Any outcome other than a completed turn aborts the run (`--skip-preflight` turns that off). A failed `hermes --version` aborts too.

Useful flags:

| Flag | Meaning |
| --- | --- |
| `--hermes-bin` | Hermes executable. Default `hermes` on `PATH`. |
| `--gws-bin` | `gws` for mocked Workspace tasks. Default: `gws` on `PATH`. |
| `--gh-bin` | `gh` for the mocked GitHub task. Default: `gh` on `PATH`. |
| `--tasks a,b` | Subset of the suite. |
| `--trials N` | Repeats per task. |
| `--shard i/N` | This process runs trial units where `seq % N == i`. |
| `--tmp` | Node-local temp root. Default `$TMPDIR/pinch`. Keep this off NFS. |
| `--judge-model` | Required when the suite contains `hybrid` or `llm_judge` tasks. |
| `--judge-provider` | `openrouter`, `azure`, or `openai`. Empty uses `PINCH_JUDGE_PROVIDER`, then `azure` when `AZURE_OPENAI_ENDPOINT` is set, otherwise `openrouter`. |
| `--judge-j` | Parallel judge calls. Default 2. Independent of `-j`. |
| `--judge-timeout` | HTTP deadline for one judge completion. Default 300s. |
| `--preflight-timeout` | Deadline for the preflight turn. Default 120s. A timeout aborts the run, records each unstarted task as `infra_error` / `preflight`, and exits non-zero. |
| `--timeout-scale` | Multiply task `timeout_seconds`, `grader_timeout_seconds`, `--preflight-timeout`, `--judge-timeout`, and the host limits for `hermes --version` (30s), `sessions export` (60s), `gateway stop` (15s), and the SIGTERM grace (3s). Default 1. The soft `agent.run_budget_seconds` hint stays at 80% of the scaled task timeout. `--idle-exit` is not scaled. A value other than 1 is stored as `timeout_scale` in `run.json`. |
| `--skip-preflight` | Do not send the cheap check turn before the suite. |
| `--resume` | Default true. Skips `scored`, `agent_failed`, and `skipped`. Re-runs `infra_error`. Refuses when model, provider, agent version, or suite hash differ from `run.json`. |
| `--force` | Resume even when those fields differ. `started_at` is still the original run. |
| `--rlimit-as`, `--rlimit-nofile`, `--rlimit-nproc`, `--rlimit-cpu` | Passed to the trial process before exec so the gateway inherits them. `0` leaves a limit unset. `--rlimit-nproc` defaults to 0: a finite cap counts every thread of the unix user, and a busy host then fails with `can't start new thread`. |
| `--idle-exit` | `gateway.unmanaged_idle_exit_seconds` in the generated config. Default 30. An overlay value replaces it. |
| `--provider` | `openrouter` (default), `custom`, or `custom:<name>` for an OpenAI-compatible server. |
| `--base-url` | Base URL for `--provider custom` (for example `http://127.0.0.1:8000/v1`). Fallback: `PINCH_BASE_URL`, then `OPENAI_BASE_URL`. |
| `--api-key-env` | Environment variable that holds the custom provider key. Fallback: `PINCH_API_KEY`, then `OPENAI_API_KEY`, when that variable is set. |
| `--api-key` | Custom provider key. Prefer `--api-key-env` so the secret is not on the process command line. The value is injected as `PINCH_API_KEY` (or the name from `--api-key-env`) and is never written to `config.yaml`, logs, `trials.jsonl`, or `REPORT.md`. |
| `--config-overlay` | YAML or JSON file deep-merged into each trial `config.yaml`. |

The process exits 0 when every trial is `scored` or `agent_failed`, and 1 when any trial is `infra_error` or the preflight aborts the run.

### Local / custom OpenAI-compatible server

`--provider custom` (or `custom:<name>`) points Hermes at a local server such as vLLM. Hermes v0.23.4 reads the `providers:` map and converts it with `providers_dict_to_custom_providers`. `--provider custom` writes `providers.custom`; `--provider custom:vllm` writes `providers.vllm` and passes `custom:vllm` through to `hermes chat --provider`. Preflight does not look for `OPENROUTER_API_KEY` on these providers. A keyless server is allowed: omit the key flags and leave `PINCH_API_KEY` / `OPENAI_API_KEY` unset.

The key is forwarded only as an environment variable named in `providers.<name>.api_key_env`. The raw secret is not written into `config.yaml`. Hermes scrubs that variable out of tool shells because the name is declared in the trial config. `--api-key` is accepted, but the value then appears in the `pinch` process arguments; `--api-key-env` avoids that. A non-empty key shorter than 8 characters is rejected so redaction cannot clip ordinary words; leave the key unset for a keyless server.

```bash
export OPENAI_API_KEY=local-dev-key   # optional for a keyless server
./pinch run \
  --agent hermes \
  --provider custom \
  --base-url http://127.0.0.1:8000/v1 \
  --api-key-env OPENAI_API_KEY \
  --model your-model \
  --suite suite/full \
  --tasks task_gws_email_triage \
  -j 1 \
  --config-overlay overlay.yaml \
  --out pinch-results/gym-one
```

`overlay.yaml` is deep-merged into the generated trial config. Maps merge key by key. Scalars and lists in the overlay replace the generated value. `pinch` then merges `--base-url` into `providers.custom` (or `providers.<name>`), so a CLI base URL does not wipe `extra_body`. Keys the runner needs and the overlay does not set stay in place, including `terminal.shell_init_files` on mock trials and `agent.run_budget_seconds`.

```yaml
providers:
  custom:
    extra_body:
      chat_template_kwargs: {enable_thinking: true}
      skip_special_tokens: false
compression:
  enabled: false
agent:
  disabled_toolsets: [web, search, x_search, browser, vision, image_gen, video, video_gen, computer_use]
gateway:
  unmanaged_idle_exit_seconds: 20
```

`gateway.unmanaged_idle_exit_seconds` in the overlay replaces `--idle-exit`. A JSON overlay (`.json`, or a file whose contents are a JSON object) is accepted too. Do not put `api_key` in the overlay; that field is dropped. Use `api_key_env` instead.

One task, `-j 1`, and `--out <dir>` still append the usual `trials.jsonl` line (`scored`, `agent_failed`, `infra_error`, or `skipped`). The line schema is unchanged.

`trials.jsonl` from that directory is what an external trainer should read. The API key is redacted from the runner's stdout, stderr, `trials.jsonl`, `REPORT.md`, and the trial files copied into `--out`.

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
- `infra_error` — auth, HTTP 4xx/5xx from the provider, a gateway that fails to start (`gateway_start_failed`), a missing result, an export failure, a grader failure, a judge failure, or `interrupted` after SIGINT/SIGTERM. `score` is null. The line is retryable unless the reason is a runner bug (`runner_or_argparse`).
- `skipped` — the task declares `skip` because it cannot run under this isolation (no `gws` mock, stub `gh`). `score` is null. Resume keeps these.

The task timeout starts when the trial acquires an agent slot. Time spent waiting behind `-j` is not counted against it. `--timeout-scale` multiplies that budget before the slot is acquired, so a slow machine can keep the suite's relative limits.

`mean_score` averages scored and agent-failed trials. Infra errors and skipped tasks are left out. `wall_clock_seconds` is the sum of per-invocation segments, so time between resumes is not counted. `total_cost_usd` adds known trial costs and the preflight cost; `preflight_cost_usd` is also stored on its own. A turn with tokens but no usage file is backfilled from the stream and marked `cost_status: unknown`, which makes the run cost `partial` instead of pretending the dollars were zero. `leftover_processes` counts only processes still alive about two seconds after `gateway stop`; `killed_processes` names the ones that were SIGKILLed.

## Tasks

`suite/automated` is the 25 PinchBench tasks whose `grading_type` is `automated`, including `task_sanity`. Rebuild it from a checkout with:

```bash
./pinch convert --from /path/to/pinchbench --out suite/automated
```

A task directory contains `task.toml`, `rubric.md`, optional `grader.py` (`llm_judge` tasks have none), and optional `fixtures/` and `private/`. Private files are given to the grader through `ctx` and are not copied into the workspace.

`suite/full` is every upstream task (147): 25 automated, 101 hybrid, 21 `llm_judge`. Image generation, browser, and network tasks still run. They declare a capability and can score low when the tool is unavailable. Rebuild the full suite with `./pinch convert --from /path/to/pinchbench --out suite/full --only all`.

## Mocked `gws` and `gh` tasks

Four tasks talk to a per-trial mock instead of the network: `task_gws_email_triage`, `task_gws_cross_service`, `task_gws_task_management` (`mock = "gws"`), and `task_gh_issue_triage` (`mock = "gh"`, repository `testuser/my-project`). Each trial gets its own proxy on `127.0.0.1:0` and its own CA. Pass `--gws-bin` and `--gh-bin`, or leave them empty to use `PATH`. A missing binary skips only the tasks that need it.

```bash
scripts/fetch-mock-clis.sh "$HOME/.local/bin"
export PATH="$HOME/.local/bin:$PATH"
```

The script downloads:

| Tool | Pin | URL |
| --- | --- | --- |
| gws | 0.22.5, static musl | https://github.com/googleworkspace/cli/releases/download/v0.22.5/google-workspace-cli-x86_64-unknown-linux-musl.tar.gz |
| gh | 2.103.0 | https://github.com/cli/cli/releases/download/v2.103.0/gh_2.103.0_linux_amd64.tar.gz |

sha256 of the gws tarball: `4db473dde4b1ab872e4ff35d769b0d4af1f1a6441a605e79d5cf8ada9c87e920`. sha256 of the gh tarball: `fdd768eb70f6409f80fcfa9f3a1c0adf0fc98d827ab3ce0bed2ac22762c5d786`.

Hermes still sees a stub `gh` on its process `PATH`. Only the tool shell, via `terminal.shell_init_files`, sees the real wrappers.

The wrappers export `HTTPS_PROXY` / `HTTP_PROXY` at the mock proxy and set `NO_PROXY` / `no_proxy` to `localhost,127.0.0.1,::1` plus the host of `--base-url` when that host is not one of the mocked APIs. `ALL_PROXY` is unset. The tool-shell init script sets the same `NO_PROXY` list, and the Hermes process itself never receives `HTTP_PROXY` or `HTTPS_PROXY`. A local vLLM on `127.0.0.1` or `localhost` is therefore not intercepted by the mock proxy. `gmail.googleapis.com` and `api.github.com` still go through it. The proxy also refuses `CONNECT` to any other host, including loopback, so a client that ignored `NO_PROXY` cannot be silently rewritten.

## What the Hermes adapter runs

For each turn, with a clean environment (`HOME`, `HERMES_HOME`, `TMPDIR`, `PINCH_TRIAL_ID`, `LANG`, `TERM`, `NO_PROXY` for loopback, `OPENROUTER_API_KEY` when the provider is OpenRouter, and `OPENAI_API_KEY` or the `api_key_env` name when the provider is custom):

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

## Judge

`pinch run` calls the judge for `hybrid` and `llm_judge` tasks. Pass `--judge-model` and `--judge-provider` (`openrouter`, `openai`, or `azure`). Any other provider name is treated as `openrouter`. For `openrouter` and `openai`, the model string goes in the JSON body as-is, including slashes. For `azure`, `--judge-model` is the deployment name and is placed in the URL path. The request never includes `temperature`. Invalid JSON is retried; a judge failure is `infra_error`, not a score of 0. Results are cached on the full prompt under the results directory. Each trial stores `judge_prompt.txt` and `judge_response.txt`.

When `--judge-provider` is empty, the runner reads `PINCH_JUDGE_PROVIDER`. If that is also empty, `AZURE_OPENAI_ENDPOINT` selects `azure`; otherwise the provider is `openrouter`.

Keys and base URLs prefer `PINCH_JUDGE_API_KEY` and `PINCH_JUDGE_BASE_URL`, then the provider's own variables. OpenRouter uses `OPENROUTER_API_KEY` and, when `PINCH_JUDGE_BASE_URL` is unset, `https://openrouter.ai/api/v1`. The `openai` provider uses `OPENAI_API_KEY` and `OPENAI_BASE_URL`, and defaults the base URL to `https://api.openai.com/v1`.

Dollar cost is recorded only when the response `usage` object has `cost` or `total_cost` greater than zero (`cost_status: estimated`). Otherwise the judge cost is `unknown`. A cached judge call is `cost_status: cached` and is left out of the dollar sum. Known agent costs plus an `unknown` judge cost make the run `cost_status` `partial`.

Hybrid scores use the task's `[weights]`. When upstream omitted them, the split is 50/50.

### Azure OpenAI v1 API

Use this for an OpenAI-compatible endpoint such as `https://<resource>.openai.azure.com/openai/v1`. Pass `--judge-provider openai` and set `--judge-model` to the deployment or model name. `--judge-provider openai` sends `POST .../openai/v1/chat/completions` with `Authorization: Bearer` and `"model"` in the request body, and it does not send `temperature`. That matches Azure OpenAI's v1 API directly.

```bash
export PINCH_JUDGE_BASE_URL=https://<resource>.openai.azure.com/openai/v1
export PINCH_JUDGE_API_KEY="$AZURE_OPENAI_API_KEY"

./pinch run \
  --agent hermes \
  --model google/gemma-4-26b-a4b-it \
  --provider openrouter \
  --judge-model <model> \
  --judge-provider openai \
  --suite suite/full \
  -j 4 \
  --out pinch-results/full
```

Azure does not return dollar cost metadata in the response, so the judge cost is `unknown`. With a known agent cost, the overall run is `cost_status=partial`.

### Azure OpenAI deployment endpoint

`--judge-provider azure` is the legacy deployment URL, not the v1 API. The base URL is `PINCH_JUDGE_BASE_URL`, then `AZURE_OPENAI_ENDPOINT`. The key is `PINCH_JUDGE_API_KEY`, then `AZURE_OPENAI_API_KEY`. The `api-version` query parameter is `PINCH_JUDGE_API_VERSION`, then `AZURE_OPENAI_API_VERSION`. All three are required. There is no default API version. The client posts to `{base}/openai/deployments/<deployment>/chat/completions?api-version=<api-version>` with an `api-key` header. The JSON body is `messages` only: `"model"` is omitted because the deployment name is in the path, and `temperature` is omitted.

Pass the resource root, `https://<resource>.openai.azure.com`, not an `/openai/v1` URL. The `azure` provider appends `/openai/deployments/<deployment>/chat/completions` and omits `"model"` from the body, so an `/openai/v1` base is requested at the wrong path. The v1 endpoint belongs on `--judge-provider openai`, above.

```bash
export AZURE_OPENAI_ENDPOINT=https://<resource>.openai.azure.com
export AZURE_OPENAI_API_KEY=...
export AZURE_OPENAI_API_VERSION=<api-version>

./pinch run \
  --agent hermes \
  --model google/gemma-4-26b-a4b-it \
  --provider openrouter \
  --judge-model <deployment> \
  --judge-provider azure \
  --suite suite/full \
  -j 4 \
  --out pinch-results/full
```

`<deployment>` is the Azure deployment name passed as `--judge-model`. `PINCH_JUDGE_BASE_URL`, `PINCH_JUDGE_API_KEY`, and `PINCH_JUDGE_API_VERSION` override the `AZURE_OPENAI_*` variables when they are set. The same missing dollar-cost metadata applies here: the judge cost is `unknown`, and the run `cost_status` is `partial` when the agent turns have a known cost.

`pinch report <results-dir>` writes a markdown summary: overall mean, per-category means, status counts, cost, and the slowest tasks.

## Tests

```bash
go test ./...
```

The tests include a fake Hermes (`internal/agent/hermes/testdata/fakehermes.py`) that speaks the command line above, plus the converted graders (syntax, the calendar clock, and the memory tool-name check).

## Not yet

- No live model call is part of the default test suite. A live OpenRouter run needs `OPENROUTER_API_KEY` and a Hermes v0.23.4 checkout. A local server uses `--provider custom` and `--base-url` instead. This tree was developed without that key, so end-to-end execution was verified with the fake Hermes and a fake judge server, not against OpenRouter.
- No bubblewrap, Landlock, Firecracker, or enroot backend. `--shard` and `pinch merge` are the hooks those deployments would use. Bake the Hermes checkout and its venv into an image; do not build a wheel.
- The generated trial config turns off the update check, title generation, and the curator. Kanban is left at Hermes's default.
- Process isolation does not stop the agent from touching paths outside the trial directory.
