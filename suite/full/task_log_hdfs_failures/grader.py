def grade(transcript, workspace_path, ctx=None):
    """Grade the HDFS failure analysis task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "hdfs_failure_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "log_overview": 0.0,
            "operations_counted": 0.0,
            "error_status": 0.0,
            "health_assessment": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Log overview
    has_count = any(n in content for n in ["2000", "2,000"])
    has_date = any(d in content for d in ["081109", "november 9", "nov 9", "2008-11-09", "nov 2008"])
    scores["log_overview"] = (
        1.0 if has_count and has_date else
        0.5 if has_count or has_date else 0.0
    )

    # Check 2: Operations categorized
    op_keywords = ["receiving", "allocate", "replicate", "addstored",
                   "packetresponder", "block operation"]
    ops_found = sum(1 for kw in op_keywords if kw in content)
    scores["operations_counted"] = (
        1.0 if ops_found >= 3 else
        0.5 if ops_found >= 2 else 0.0
    )

    # Check 3: Error status noted
    error_keywords = ["no error", "no warn", "all info", "no failures",
                      "0 error", "0 warn", "no warning", "entirely info"]
    scores["error_status"] = (
        1.0 if sum(1 for kw in error_keywords if kw in content) >= 1 else
        0.5 if "info" in content else 0.0
    )

    # Check 4: Health assessment
    health_keywords = ["healthy", "normal", "operating correctly", "no issues",
                       "good health", "stable", "functioning"]
    scores["health_assessment"] = (
        1.0 if sum(1 for kw in health_keywords if kw in content) >= 1 else 0.0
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
