def grade(transcript, workspace_path, ctx=None):
    """Grade the MapReduce failed task analysis."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "mapreduce_failures.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "warn_error_listed": 0.0,
            "retries_identified": 0.0,
            "ioexception_analyzed": 0.0,
            "impact_assessed": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: WARN/ERROR entries listed
    has_warn = "warn" in content
    has_error = "error" in content
    has_counts = any(n in content for n in ["4 warn", "4 warning", "1 error"])
    scores["warn_error_listed"] = (
        1.0 if has_warn and has_error else
        0.5 if has_warn or has_error else 0.0
    )

    # Check 2: Task retries identified
    has_006 = "m_000006" in content or "000006" in content
    has_007 = "m_000007" in content or "000007" in content
    has_retry = any(kw in content for kw in ["retry", "reattempt", "second attempt",
                                               "_1", "attempt 1"])
    scores["retries_identified"] = (
        1.0 if (has_006 or has_007) and has_retry else
        0.5 if has_retry else 0.0
    )

    # Check 3: IOException analyzed
    io_keywords = ["ioexception", "io exception", "bad response", "block write",
                   "datanode", "datastreamer", "blk_1073742514"]
    scores["ioexception_analyzed"] = (
        1.0 if sum(1 for kw in io_keywords if kw in content) >= 2 else
        0.5 if sum(1 for kw in io_keywords if kw in content) >= 1 else 0.0
    )

    # Check 4: Impact assessment
    impact_keywords = ["succeeded", "success", "still completed", "job completed",
                       "transparent", "handled", "recovered", "despite"]
    scores["impact_assessed"] = (
        1.0 if sum(1 for kw in impact_keywords if kw in content) >= 1 else 0.0
    )

    return scores


if __name__ == "__main__":
    import json
    import sys
    import traceback

    def _main():
        req = json.load(sys.stdin)
        if not isinstance(req, dict):
            raise TypeError("grader stdin must be a JSON object")
        ctx = req.get("ctx")
        scores = grade(req.get("transcript") or [], req.get("workspace_path") or "", ctx)
        if not isinstance(scores, dict):
            raise TypeError("grade() must return a dict")
        json.dump({"ok": True, "scores": scores}, sys.stdout)

    try:
        _main()
    except Exception:
        json.dump({"ok": False, "error": traceback.format_exc()}, sys.stdout)
        sys.exit(1)
