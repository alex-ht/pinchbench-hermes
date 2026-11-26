def grade(transcript, workspace_path, ctx=None):
    """Grade the Nginx error pattern analysis task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "error_analysis.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "error_rate_breakdown": 0.0,
            "path_analysis": 0.0,
            "top_error_ips": 0.0,
            "recommendations": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Error rate and breakdown
    has_total = any(n in content for n in ["690", "688", "69%", "68.8%", "69.0%"])
    has_404 = "404" in content
    has_403 = "403" in content
    scores["error_rate_breakdown"] = (
        1.0 if has_total and has_404 and has_403 else
        0.5 if has_404 and has_total else 0.0
    )

    # Check 2: Path analysis
    has_product_1 = "product_1" in content
    has_product_2 = "product_2" in content
    scores["path_analysis"] = (
        1.0 if has_product_1 and has_product_2 else
        0.5 if has_product_1 or has_product_2 else 0.0
    )

    # Check 3: Top error IPs
    top_ips = ["80.91.33.133", "5.83.131.103", "202.143.95.26", "50.57.209.92"]
    ips_found = sum(1 for ip in top_ips if ip in content)
    scores["top_error_ips"] = (
        1.0 if ips_found >= 3 else
        0.5 if ips_found >= 1 else 0.0
    )

    # Check 4: Recommendations provided
    rec_keywords = ["recommend", "suggestion", "fix", "should", "consider",
                    "implement", "configure", "add", "improve"]
    lines = content.split("\n")
    rec_lines = [l for l in lines if any(kw in l for kw in rec_keywords)]
    scores["recommendations"] = (
        1.0 if len(rec_lines) >= 2 else
        0.5 if len(rec_lines) >= 1 else 0.0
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
