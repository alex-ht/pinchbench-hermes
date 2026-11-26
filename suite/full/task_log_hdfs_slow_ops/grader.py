def grade(transcript, workspace_path, ctx=None):
    """Grade the HDFS slow operation detection task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "hdfs_slow_ops_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "lifecycle_timing": 0.0,
            "size_correlation": 0.0,
            "time_range": 0.0,
            "performance_assessment": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Block lifecycle timing calculated
    has_timing = any(kw in content for kw in ["1 second", "2 second", "3 second",
                                                "elapsed", "duration", "latency",
                                                "took", "completed in"])
    has_block = "blk_" in content or "blk-" in content or "block" in content
    scores["lifecycle_timing"] = (
        1.0 if has_timing and has_block else
        0.5 if has_timing or has_block else 0.0
    )

    # Check 2: Block sizes mentioned
    sizes = ["91178", "233217", "11971", "11977"]
    sizes_found = sum(1 for s in sizes if s in content)
    has_correlation = any(kw in content for kw in ["size", "bytes", "larger", "smaller"])
    scores["size_correlation"] = (
        1.0 if sizes_found >= 2 and has_correlation else
        0.5 if sizes_found >= 1 else 0.0
    )

    # Check 3: Time range identified
    has_28s = any(kw in content for kw in ["28 second", "~28", "30 second",
                                            "half a minute", "less than a minute"])
    has_timestamps = "203518" in content or "20:35:18" in content or "20:35" in content
    scores["time_range"] = (
        1.0 if has_28s or has_timestamps else
        0.5 if any(kw in content for kw in ["short", "brief", "seconds"]) else 0.0
    )

    # Check 4: Performance assessment
    perf_keywords = ["healthy", "normal", "fast", "no slow", "performing well",
                     "efficient", "optimal", "good performance"]
    scores["performance_assessment"] = (
        1.0 if sum(1 for kw in perf_keywords if kw in content) >= 1 else 0.0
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
