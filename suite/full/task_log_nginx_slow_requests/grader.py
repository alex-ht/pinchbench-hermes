def grade(transcript, workspace_path, ctx=None):
    """Grade the Nginx largest responses task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "large_responses_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "top_responses_listed": 0.0,
            "zero_byte_analysis": 0.0,
            "distribution_stats": 0.0,
            "paths_identified": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Top responses listed with byte counts
    has_max_bytes = any(b in content for b in ["3318", "3316", "3301"])
    has_ranking = any(kw in content for kw in ["top", "largest", "biggest", "highest"])
    scores["top_responses_listed"] = (
        1.0 if has_max_bytes and has_ranking else
        0.5 if has_max_bytes else 0.0
    )

    # Check 2: Zero-byte / 304 analysis
    has_zero = "0 byte" in content or "zero byte" in content or "zero-byte" in content or "no data" in content
    has_304 = "304" in content
    scores["zero_byte_analysis"] = (
        1.0 if has_304 and has_zero else
        0.5 if has_304 else 0.0
    )

    # Check 3: Distribution statistics
    stat_keywords = ["min", "max", "mean", "median", "average", "total bytes",
                     "distribution", "range"]
    scores["distribution_stats"] = (
        1.0 if sum(1 for kw in stat_keywords if kw in content) >= 3 else
        0.5 if sum(1 for kw in stat_keywords if kw in content) >= 1 else 0.0
    )

    # Check 4: Paths identified
    has_product_1 = "product_1" in content
    has_product_2 = "product_2" in content
    has_downloads = "downloads" in content or "/download" in content
    scores["paths_identified"] = (
        1.0 if has_product_1 and has_product_2 else
        0.5 if has_downloads else 0.0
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
