def grade(transcript, workspace_path, ctx=None):
    """Grade the SSH unusual hours detection task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "unusual_hours_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "hourly_distribution": 0.0,
            "off_hours_identified": 0.0,
            "successful_timing": 0.0,
            "timing_patterns": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Hourly distribution provided
    hour_markers = ["06:", "07:", "08:", "09:", "10:"]
    alt_markers = ["6 am", "7 am", "8 am", "9 am", "10 am", "6:00", "7:00",
                   "8:00", "9:00", "10:00"]
    all_markers = hour_markers + alt_markers
    hours_found = sum(1 for m in all_markers if m in content)
    scores["hourly_distribution"] = (
        1.0 if hours_found >= 4 else
        0.5 if hours_found >= 2 else 0.0
    )

    # Check 2: Off-hours events identified
    off_hours_keywords = ["before 08", "before 8:00", "early morning",
                          "06:55", "pre-business", "off-hour", "off hour",
                          "unusual hour", "outside business"]
    scores["off_hours_identified"] = (
        1.0 if sum(1 for kw in off_hours_keywords if kw in content) >= 1 else 0.0
    )

    # Check 3: Successful login timing noted
    has_fztu = "fztu" in content
    has_time = "09:32" in content or "9:32" in content
    has_business = any(kw in content for kw in ["business hour", "normal hour",
                                                  "working hour", "during"])
    scores["successful_timing"] = (
        1.0 if has_fztu and (has_time or has_business) else
        0.5 if has_fztu else 0.0
    )

    # Check 4: Timing patterns analyzed
    pattern_keywords = ["peak", "escalat", "increas", "pattern", "trend",
                        "676", "530", "busiest", "most active", "concentrated"]
    scores["timing_patterns"] = (
        1.0 if sum(1 for kw in pattern_keywords if kw in content) >= 2 else
        0.5 if sum(1 for kw in pattern_keywords if kw in content) >= 1 else 0.0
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
