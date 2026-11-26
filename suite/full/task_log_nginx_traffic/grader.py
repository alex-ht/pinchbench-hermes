def grade(transcript, workspace_path, ctx=None):
    """Grade the Nginx traffic patterns task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "traffic_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "time_range": 0.0,
            "hourly_breakdown": 0.0,
            "peak_identified": 0.0,
            "bandwidth_analysis": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Time range identified
    has_date = any(d in content for d in ["may 17", "2015-05-17", "17/may/2015", "may 2015"])
    has_range = any(t in content for t in ["08:05", "16:05", "8 hour", "eight hour"])
    scores["time_range"] = (
        1.0 if has_date and has_range else
        0.5 if has_date else 0.0
    )

    # Check 2: Traffic broken down by time period
    time_keywords = ["hour", "period", "interval", "08:", "09:", "10:", "11:", "12:",
                     "13:", "14:", "15:", "16:"]
    time_sections = sum(1 for kw in time_keywords if kw in content)
    scores["hourly_breakdown"] = (
        1.0 if time_sections >= 4 else
        0.5 if time_sections >= 2 else 0.0
    )

    # Check 3: Peak/busiest periods identified
    peak_keywords = ["peak", "busiest", "highest", "most active", "maximum",
                     "lowest", "quietest", "least"]
    scores["peak_identified"] = (
        1.0 if sum(1 for kw in peak_keywords if kw in content) >= 2 else
        0.5 if sum(1 for kw in peak_keywords if kw in content) >= 1 else 0.0
    )

    # Check 4: Bandwidth/bytes analysis
    bandwidth_keywords = ["bytes", "bandwidth", "transfer", "data", "0 bytes",
                          "304", "not modified"]
    scores["bandwidth_analysis"] = (
        1.0 if sum(1 for kw in bandwidth_keywords if kw in content) >= 2 else
        0.5 if sum(1 for kw in bandwidth_keywords if kw in content) >= 1 else 0.0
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
