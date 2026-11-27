#!/usr/bin/env python3
"""Stand-in for the Hermes CLI used by unit tests.

It speaks the subset of the v0.23.4 command line the adapter depends on:
version, chat (stream-json + usage file), sessions export, and gateway stop.
It is not Hermes.
"""

from __future__ import annotations

import json
import os
import re
import sys
import time
import uuid


def main(argv: list[str]) -> int:
    if "--version" in argv or (len(argv) > 1 and argv[1] == "version"):
        if os.environ.get("FAKE_VERSION_FAIL") == "1":
            sys.stderr.write("fake version failed\n")
            return 1
        if os.environ.get("FAKE_VERSION_SPAWN") == "1":
            _spawn_sleeper(os.environ.get("HERMES_HOME", ""))
        sys.stdout.write("Hermes Agent v9.9.9-fake (test)\n")
        return 0
    args = argv[1:]
    usage_file = None
    while args and args[0].startswith("-") and args[0] != "--":
        if args[0] == "--usage-file":
            if len(args) < 2:
                return _fail("missing --usage-file value")
            usage_file = args[1]
            args = args[2:]
            continue
        return _fail("unexpected top-level flag " + args[0])
    if not args:
        return _fail("missing subcommand")
    cmd = args[0]
    rest = args[1:]
    if cmd == "gateway":
        return gateway(rest)
    if cmd == "sessions":
        return sessions(rest)
    if cmd == "chat":
        return chat(rest, usage_file)
    return _fail("unknown subcommand " + cmd)


def gateway(args: list[str]) -> int:
    if not args or args[0] != "stop":
        return _fail("gateway expects stop")
    if os.environ.get("FAKE_IGNORE_STOP") == "1":
        return 0
    pid_path = os.path.join(os.environ.get("HERMES_HOME", ""), "gateway.pid")
    if os.path.exists(pid_path):
        try:
            rec = json.loads(open(pid_path, encoding="utf-8").read())
            os.kill(int(rec["pid"]), 9)
        except OSError:
            pass
    return 0


def sessions(args: list[str]) -> int:
    if not args or args[0] != "export":
        return _fail("sessions expects export")
    fmt = "jsonl"
    sid = ""
    positional: list[str] = []
    i = 1
    while i < len(args):
        if args[i] == "--format":
            fmt = args[i + 1]
            i += 2
            continue
        if args[i] == "--session-id":
            sid = args[i + 1]
            i += 2
            continue
        positional.append(args[i])
        i += 1
    if fmt != "jsonl" or not sid or not positional:
        return _fail("bad sessions export args: " + " ".join(args))
    home = os.environ.get("HERMES_HOME", "")
    path = os.path.join(home, "sessions", sid + ".json")
    if not os.path.exists(path):
        return _fail("no such session " + sid)
    session = json.loads(open(path, encoding="utf-8").read())
    dest = positional[-1]
    os.makedirs(os.path.dirname(dest) or ".", exist_ok=True)
    with open(dest, "w", encoding="utf-8") as fh:
        fh.write(json.dumps(session, ensure_ascii=False) + "\n")
    return 0


def chat(args: list[str], usage_file: str | None) -> int:
    if not usage_file:
        return _fail("chat requires top-level --usage-file")
    opts: dict[str, str] = {}
    flags: set[str] = set()
    i = 0
    while i < len(args):
        a = args[i]
        if a in ("--yolo", "--ignore-rules"):
            flags.add(a)
            i += 1
            continue
        if a.startswith("--") or a in ("-m", "-t"):
            if i + 1 >= len(args):
                return _fail("missing value for " + a)
            opts[a] = args[i + 1]
            i += 2
            continue
        return _fail("unexpected chat arg " + a)
    for required in ("--query-file", "--format", "--provider", "-m", "--source", "--in"):
        if required not in opts:
            return _fail("missing " + required)
    if opts["--format"] != "stream-json":
        return _fail("format")
    if "--run-budget" in opts or "--ignore-user-config" in opts:
        sys.stderr.write("Error: forbidden flag\n")
        return 2
    query = open(opts["--query-file"], encoding="utf-8").read()
    home = os.environ["HERMES_HOME"]
    os.makedirs(os.path.join(home, "sessions"), exist_ok=True)
    resume = opts.get("--resume", "")
    if resume:
        sid = resume
    else:
        sid = "local-" + uuid.uuid4().hex[:12]
    session_path = os.path.join(home, "sessions", sid + ".json")
    if os.path.exists(session_path):
        session = json.loads(open(session_path, encoding="utf-8").read())
    else:
        session = {"id": sid, "model": opts["-m"], "messages": []}
    session["messages"].append({"role": "user", "content": query})

    if os.environ.get("FAKE_SPAWN_SLEEPER") == "1":
        _spawn_sleeper(home)

    now = int(time.time() * 1000)
    def emit(obj: dict) -> None:
        obj["timestamp"] = now
        sys.stdout.write(json.dumps(obj) + "\n")
        sys.stdout.flush()

    emit({"type": "system", "subtype": "init", "model": opts["-m"], "session_id": ""})

    if "single word ok" in query and os.environ.get("FAKE_PREFLIGHT_SLEEP"):
        time.sleep(float(os.environ["FAKE_PREFLIGHT_SLEEP"]))
    if "single word ok" in query and os.environ.get("FAKE_PREFLIGHT_NO_RESULT") == "1":
        sys.stderr.write("preflight died\n")
        return 143
    ms = re.search(r"PINCH_FAKE_SLEEP_MS=(\d+)", query)
    if ms:
        time.sleep(int(ms.group(1)) / 1000.0)
    elif "PINCH_FAKE_SLEEP" in query:
        ready = os.environ.get("FAKE_READY", "")
        if ready:
            open(ready, "w", encoding="utf-8").write("ready\n")
        time.sleep(30)
    if "PINCH_FAKE_NO_RESULT" in query:
        sys.stderr.write(f"session_id: {sid}\n")
        return 143

    text = "ok"
    error = ""
    rc = 0
    usage = {
        "estimated_cost_usd": float(os.environ.get("FAKE_COST", "0") or 0),
        "cost_status": "estimated",
        "input_tokens": 10,
        "output_tokens": 5,
        "cache_read_tokens": 0,
        "cache_write_tokens": 0,
        "reasoning_tokens": 0,
        "total_tokens": 15,
        "api_calls": 1,
        "model": opts["-m"],
        "provider": opts["--provider"],
        "session_id": sid,
        "completed": True,
        "partial": False,
        "interrupted": False,
        "turn_exit_reason": "text_response(finish_reason=stop)",
        "failed": False,
    }
    if "Hello, I'm ready" in query:
        text = "Hello, I'm ready!"
    if os.environ.get("FAKE_ECHO_SECRET") == "1":
        leaked = os.environ.get("OPENAI_API_KEY") or os.environ.get("PINCH_API_KEY") or ""
        sys.stderr.write("leaked-secret " + leaked + "\n")
        text = text + " " + leaked
    if "PINCH_FAKE_WRITE" in query:
        _apply_writes(opts["--in"], query)
        text = "wrote files"
    if "PINCH_FAKE_FAIL_AUTH" in query or os.environ.get("FAKE_FAIL_AUTH") == "1":
        text = "OpenRouter rejected your API key"
        error = "HTTP 401: User not found."
        rc = 1
        usage["failed"] = True
        usage["completed"] = False
    if os.environ.get("FAKE_GATEWAY_FAIL") == "1" or "PINCH_FAKE_GATEWAY" in query:
        text = "Gateway could not start: the gateway exited with status 1 before it could serve"
        error = text
        rc = 1
        usage["failed"] = True
        usage["completed"] = False
        sys.stderr.write("RuntimeError: can't start new thread\n")
    if "PINCH_FAKE_MAX_TURNS" in query:
        text = "stopped early"
        rc = 1
        usage["failed"] = False
        usage["completed"] = False
        usage["turn_exit_reason"] = "max_iterations_reached(2/2)"

    tool_calls = []
    if "notes.md" in query and "PINCH_FAKE_READ_NOTES" in query:
        tool_calls.append(
            {
                "id": "call_read",
                "type": "function",
                "function": {"name": "read_file", "arguments": json.dumps({"path": "notes.md"})},
            }
        )
        emit({"type": "tool_use", "name": "read_file", "tool_call_id": "call_read", "input": {"path": "notes.md"}})
        emit(
            {
                "type": "tool_result",
                "name": "read_file",
                "tool_call_id": "call_read",
                "output": "beta",
                "is_error": False,
            }
        )
        session["messages"].append(
            {
                "role": "assistant",
                "content": "",
                "tool_calls": tool_calls,
            }
        )
        session["messages"].append(
            {"role": "tool", "name": "read_file", "tool_call_id": "call_read", "content": "notes"}
        )

    emit({"type": "text", "text": text})
    result = {
        "type": "result",
        "session_id": sid,
        "exit_code": rc,
        "text": text,
        "tokens": {"input": 10, "output": 5, "total": 15, "cache_read": 0, "cache_write": 0},
        "duration_ms": 5,
    }
    if error:
        result["error"] = error
    emit(result)
    sys.stderr.write(f"\nsession_id: {sid}\n")
    session["messages"].append({"role": "assistant", "content": text, "tool_calls": tool_calls or None})
    # Drop a null tool_calls key so the exporter stays simple.
    if session["messages"][-1]["tool_calls"] is None:
        del session["messages"][-1]["tool_calls"]
    with open(session_path, "w", encoding="utf-8") as fh:
        json.dump(session, fh)
    if "PINCH_FAKE_NO_USAGE" not in query:
        with open(usage_file, "w", encoding="utf-8") as fh:
            json.dump(usage, fh)
    return rc


def _apply_writes(workspace: str, query: str) -> None:
    # Lines of the form: PINCH_FAKE_WRITE relative/path <<EOF\ncontent\nEOF
    marker = "PINCH_FAKE_WRITE "
    for line in query.splitlines():
        if not line.startswith(marker):
            continue
        spec = line[len(marker) :]
        if ":" not in spec:
            continue
        rel, content = spec.split(":", 1)
        dest = os.path.join(workspace, rel)
        os.makedirs(os.path.dirname(dest) or workspace, exist_ok=True)
        with open(dest, "w", encoding="utf-8") as fh:
            fh.write(content)


def _spawn_sleeper(home: str) -> None:
    pid = os.fork()
    if pid != 0:
        return
    os.setsid()
    # Do not keep the CLI's stdout/stderr. A parent Wait on a pipe would
    # otherwise block until this sleeper exits.
    devnull = os.open(os.devnull, os.O_RDWR)
    os.dup2(devnull, 0)
    os.dup2(devnull, 1)
    os.dup2(devnull, 2)
    if devnull > 2:
        os.close(devnull)
    if os.environ.get("FAKE_NO_GATEWAY_PID") != "1":
        rec = {"pid": os.getpid(), "hermes_home": home, "start_time": time.time()}
        with open(os.path.join(home, "gateway.pid"), "w", encoding="utf-8") as fh:
            json.dump(rec, fh)
    try:
        seconds = float(os.environ.get("FAKE_SLEEPER_SECONDS", "120"))
    except ValueError:
        seconds = 120
    time.sleep(seconds)
    os._exit(0)


def _fail(msg: str) -> int:
    sys.stderr.write("fakehermes: " + msg + "\n")
    return 2


if __name__ == "__main__":
    try:
        raise SystemExit(main(sys.argv))
    except BrokenPipeError:
        raise SystemExit(0)
