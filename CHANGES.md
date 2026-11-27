# Changes from PinchBench

This suite is an independent benchmark. It started from PinchBench commit `819384ae830492365b8363fc26bc2602e73f216d` (https://github.com/pinchbench/skill) and keeps the automated tasks, but scores are not required to match the official runner. The converter is `pinch convert`. Fixture bytes match `yaml.safe_load` of the upstream frontmatter.

## Every converted task

- The embedded `grade(transcript, workspace_path)` function now takes a third argument, `ctx`. The runner calls it as `python3 -I -B grader.py` with a JSON document on stdin and a JSON document on stdout. Graders stay on the Python standard library.
- `ctx` includes `run_started_at` (UTC, fixed when the trial starts), `task_id`, `trial_id`, `agent`, `model`, and `private` (grader-only files).
- A grader that crashes, times out, or returns a non-numeric score is an `infra_error`. It is not stored as 0. Upstream's runner caught grader exceptions and recorded 0.
- The transcript handed to the grader is an OpenClaw-shaped message list projected from the canonical trace, plus canonical `tool_call` / `tool_result` events. Tool events keep the Hermes name in `name` and `raw_name`, and the PinchBench alias in `openclaw_name` (`read_file` → `read`, `write_file` → `write`, `patch` → `edit`, `terminal` and `execute_code` → `exec`, and so on).
- Multi-session tasks send the frontmatter `sessions` prompts. The markdown section that only says "see the sessions field" is not sent to the agent.

## Per-task behavior

| Task | Change |
| --- | --- |
| `task_calendar` | `datetime.now()` now reads `ctx["run_started_at"]`. A trial graded on a later day uses the clock from when the trial started. Missing `run_started_at` raises, which the host records as `infra_error`. |
| `task_todo_list_cleanup` | Removed an unused `from datetime import date`. The overdue cutoff remains the fixture's `reference_date` of 2026-04-10. The grader never called `date.today()`. |
| `task_cicd_pipeline_debug` | When PyYAML is not importable (the M1 host does not provide it), `valid_yaml` requires a `jobs:` key and no tab characters. The old fallback scored 1.0 for almost any non-JSON file. The PyYAML branch is unchanged if that library is visible to the interpreter. |
| `task_k8s_debugging` | No rubric change. The existing text fallback runs under `python3 -I` because PyYAML is not installed for the grader. |
| `task_image_identification` | The answer key is `private/image_classification_answer_key.json`, passed as `ctx["private"]["image_key"]`. It is not copied into the agent workspace. The old grader read a process-global path injected by the in-process `exec`. |
| `task_memory` | `read_notes` still accepts OpenClaw `toolCall` names `read`, `read_file`, and `readFile`. It also accepts canonical `tool_call` events whose raw or alias name is `read_file`, `terminal`, `exec`, or `execute_code` when the arguments mention `notes.md`. |
| `task_files` | The prompt asked for `**pycache**` because the underscores were Markdown bold. The grader checks for the directory name `__pycache__`. The prompt now says `` `__pycache__` ``. |
| `task_iterative_code_refine` | Three turns. The third sets `new_session`, so the adapter does not pass `--resume`. Prompt text is the upstream session text. |
| `task_session_chain_analysis` | Four turns, one session. Prompt text is the upstream session text. |

The other automated tasks keep their grading logic. Their `grade()` signature and the host changed as described above.

## Runner behavior that is intentionally different

These are not task-file edits, but they change what a trial means:

- Each trial gets its own `HOME`, `HERMES_HOME`, `TMPDIR`, and workspace. The runner does not delete a global session store and does not copy the user's skills or config into the trial.
- The agent is a CLI subprocess. Hermes is not imported.
- Grading reads `hermes sessions export` (full tool output). The stream is kept as a liveness artifact. Hermes truncates stream tool output at 5000 characters; that stream is not what graders see.
- Infrastructure failures (auth, bad model id, HTTP 429/5xx, missing result, export failure, grader failure, runner timeout) are `infra_error` and are re-run by `--resume`. They are omitted from `mean_score`.
- `max_iterations_reached` is `agent_failed`. The workspace is still graded, and the score is stored on that status.
- A hard wall-clock timeout is the task's `timeout_seconds` across all turns. That trial is `agent_failed` with reason `timeout`, and the workspace is still graded. `agent.run_budget_seconds` in the generated config is only a soft wrap-up hint (80% of the timeout). `--run-budget` is not passed.
- `RLIMIT_NPROC` is unset by default. A finite cap counts every thread of the unix user, so a host that is already near the cap fails the gateway with `can't start new thread`. That failure is `infra_error` / `gateway_start_failed`, not an agent error.
- The generated config sets `updates.check: false`, `auxiliary.title_generation.enabled: false`, `curator.enabled: false`, and `plugins.auto_update_check_hours: 0`. The trial `PATH` starts with a stub `gh`, and `DBUS_SESSION_BUS_ADDRESS=disabled:`.
- SIGINT and SIGTERM cancel the run, tear down in-flight trials, and record `infra_error` / `interrupted`.
- Resume refuses a different model, provider, agent version, or suite hash unless `--force`. `started_at` stays the first run; later invocations append `resumed_at`.
- One preflight turn runs before the suite. HTTP 400/401/403/404 and a gateway that dies on startup abort the run.
- `run.json` includes `total_cost_usd` and `wall_clock_seconds`.

## Full suite (M2)

`suite/full` contains all 147 upstream tasks: 25 automated, 101 hybrid, 21 `llm_judge`. Nothing was dropped. The four Workspace and GitHub tasks run against the per-trial mock when `gws` or `gh` is installed. If the binary is missing, only those tasks are recorded as `skipped`.

Capabilities are declared and not enforced: `network` (research and URL tasks), `browser` (Playwright and browser automation), `image_generation` (`task_image_gen`), `vision` (`task_image_identification`), plus `gws`, `github`, and `credentials` on the mocked tasks.

Grader adaptations beyond the automated suite:

- Every grader that had a `grade()` function takes `ctx` and runs as `python3 -I`. Exceptions are `infra_error`.
- `task_polymarket_briefing` used `date.today()`. It now uses the date of `ctx.run_started_at`.
- `task_image_gen` also accepts Hermes `image_generate` and reads `arguments` as well as `params`.
- `task_market_research` treats Hermes `terminal` and `exec` as command tools when looking for curl or wget.
- 37 hybrid tasks have no `grading_weights`. The runner uses 50/50.
- 30 hybrid tasks have no `## LLM Judge Rubric`. The judge uses the grading criteria.

The judge sees a canonical trace with tool results capped at 12 000 characters, a workspace diff that lists fixtures separately from agent-written files, and an explicit warning that agent content is untrusted. Invalid JSON is retried. A judge failure is `infra_error`. The cache key is the full prompt. `pinch report` prints the mean, per-category means, status counts, cost, and the slowest tasks.

## After the live re-check of 7b0159c

- A bare `hermes` on `PATH` is resolved to an absolute path before rlimits. `pinch __exec` no longer looks it up on the stripped trial PATH.
- Preflight aborts on any non-completed outcome, including `no_result` and timeout, unless `--skip-preflight`. A failed version probe aborts the run.
- `wall_clock_seconds` is the sum of per-invocation segments, not `finished_at - started_at`.
- Token counts for turns with no usage file are filled from the stream `result.tokens`, with `cost_status: unknown` when there is no dollar amount. `preflight_cost_usd` is reported separately and included in `total_cost_usd` when the cost is known.

## Live run of 9d3db38

- A trial's timeout starts when it acquires an agent slot. With `-j` smaller than the suite, queued tasks no longer spend their budget waiting and get recorded as `agent_failed` / `timeout` without a turn.
- The judge HTTP deadline defaults to 300s (`--judge-timeout`). The preflight deadline defaults to 120s (`--preflight-timeout`). A preflight failure aborts before any task turn, records each unstarted task as retryable `infra_error` / `preflight`, prints the reason, and exits non-zero.
- The judge prompt omits `venv`, `.venv`, `node_modules`, `.git`, `__pycache__`, and `.cache`, and omits binary or non-UTF-8 files. Per-file and total diff size are capped, with an omission notice. HTTP 400 context-length and invalid-request responses, and HTTP 413, are `infra_error` with `retryable: false` (`judge_context_limit` or `judge_invalid_request`).
- A judge reply that echoes the example key `criterion` or the notes text `brief justification` is rejected and retried. If it still echoes the template, the trial is `infra_error`.
- The judge is told to score 0 on criteria that require a file when that file is missing from the workspace, instead of crediting a chat-only answer.
- `pinch merge` sums `total_cost_usd`, `preflight_cost_usd`, and `wall_clock_seconds`, keeps the per-invocation segments, and copies `suite_name`. Mixed cost statuses become `partial`.
- `task_polymarket_briefing` category is `research`, matching the other research tasks. The converter lowercases categories.

## Per-trial Workspace and GitHub mocks

`task_gws_email_triage`, `task_gws_cross_service`, `task_gws_task_management`, and `task_gh_issue_triage` are no longer `skip = true`. Each trial that sets `mock = "gws"` or `mock = "gh"` starts its own MITM proxy on `127.0.0.1:0` with a fresh CA. `www.googleapis.com` is routed by path. Discovery documents for Gmail, Drive, Calendar, and Tasks are pinned in the repo, copied into `$GOOGLE_WORKSPACE_CLI_CONFIG_DIR/cache` with a fresh mtime, and also served by the mock.

Hermes's own `PATH` still starts with the stub `gh` so `gh auth token` during startup cannot reach the real API or dbus. Tool shells on mock trials source `pinch_shell_init.sh` via `terminal.shell_init_files`, which puts `wbin/` first. The wrappers set the proxy, CA bundle, and fake tokens. Hermes's LLM traffic is not proxied.

If `gws` or `gh` is not on `PATH` and `--gws-bin` / `--gh-bin` is unset or missing, only the tasks that need that binary are `skipped`. `scripts/fetch-mock-clis.sh` downloads gws 0.22.5 (musl) and gh 2.103.0.

Seed changes relative to the upstream fws notes:

- Email triage: the only P0 is `msg-urgent` from security@company.com, subject `URGENT: production database credentials exposed`. The planning and CI messages stay unread and are not the draft target.
- Cross-service: the calendar does not already contain a Q3 Planning Meeting. The email asks for 2026-12-10 15:00-16:00 America/Los_Angeles. `file001` is still "Q3 Planning Agenda" and starts without a permission for bob@company.com.
- Task management: "Update documentation" starts as `needsAction`. An email says that work is finished. "Order team lunch" stays `needsAction`. A separate email asks for a new task, "Schedule security training".
- GitHub: issue #1 is the production auth bypass, issue #2 is a README typo, pull request #3 is open. The grader looks for a comment on issue #1.

The automated graders read `ctx.mock_state` (also written as `mock_state.json` and `mock_requests.jsonl` in the trial artifacts) and the required output files. They no longer score transcript substrings.

`GET https://api.github.com/` returns 200 with `X-OAuth-Scopes: repo, read:org`, and `GET /user` returns the `testuser` account, so `gh auth status` and `gh api user` succeed. The GraphQL `viewer` field used by `gh auth status` returns that same login. `GET /gmail/v1/users/{userId}/drafts/{id}` returns a draft created earlier. GraphQL lines in `mock_requests.jsonl` include `operationName` and `variables`.
