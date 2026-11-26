def grade(transcript, workspace_path, ctx=None):
    """Grade the HDFS storage and capacity analysis task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "hdfs_storage_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "block_sizes_listed": 0.0,
            "statistics_calculated": 0.0,
            "replication_factor": 0.0,
            "storage_paths": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Block sizes listed
    sizes = ["91178", "233217", "11971", "11977"]
    sizes_found = sum(1 for s in sizes if s in content)
    scores["block_sizes_listed"] = (
        1.0 if sizes_found >= 3 else
        0.5 if sizes_found >= 1 else 0.0
    )

    # Check 2: Statistics calculated
    stat_keywords = ["min", "max", "mean", "median", "average", "total",
                     "distribution", "range"]
    scores["statistics_calculated"] = (
        1.0 if sum(1 for kw in stat_keywords if kw in content) >= 3 else
        0.5 if sum(1 for kw in stat_keywords if kw in content) >= 1 else 0.0
    )

    # Check 3: Replication factor identified
    has_replication = any(kw in content for kw in ["replication factor",
                                                     "replication of 3",
                                                     "factor of 3",
                                                     "3 replicas",
                                                     "three replicas",
                                                     "3 copies",
                                                     "three copies",
                                                     "replicated 3",
                                                     "3 nodes"])
    scores["replication_factor"] = 1.0 if has_replication else 0.0

    # Check 4: Storage paths extracted
    has_path = any(p in content for p in ["/mnt/hadoop", "job_200811092030",
                                           "mapred/system", "job.jar", "job.split"])
    scores["storage_paths"] = 1.0 if has_path else 0.0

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
