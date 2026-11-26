def grade(transcript, workspace_path, ctx=None):
    """Grade the MapReduce job completion summary task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "job_completion_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "job_id": 0.0,
            "task_counts": 0.0,
            "duration": 0.0,
            "final_status": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Job ID identified
    scores["job_id"] = (
        1.0 if "job_1445062781478_0011" in content or "1445062781478_0011" in content else 0.0
    )

    # Check 2: Task counts correct
    has_10_map = any(kw in content for kw in ["10 map", "ten map", "10 mapper"])
    has_1_reduce = any(kw in content for kw in ["1 reduce", "one reduce", "single reduce",
                                                  "1 reducer"])
    scores["task_counts"] = (
        1.0 if has_10_map and has_1_reduce else
        0.5 if has_10_map or has_1_reduce else 0.0
    )

    # Check 3: Duration calculated
    duration_keywords = ["5 minute", "~5 min", "4 minute", "4:51", "4:50",
                         "approximately 5", "about 5", "15:37", "15:42",
                         "nearly 5"]
    scores["duration"] = (
        1.0 if sum(1 for kw in duration_keywords if kw in content) >= 1 else 0.0
    )

    # Check 4: Final status
    scores["final_status"] = (
        1.0 if "succeeded" in content else
        0.5 if "success" in content or "completed" in content else 0.0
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
