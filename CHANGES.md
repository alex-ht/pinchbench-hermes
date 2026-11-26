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
- The LLM judge is not called. `grading_type` other than `automated` is `infra_error` with reason `judge_not_in_m1`.
