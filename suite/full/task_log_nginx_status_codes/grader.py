def grade(transcript, workspace_path, ctx=None):
    """Grade the Nginx status code distribution task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "status_code_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "total_count": 0.0,
            "status_codes_listed": 0.0,
            "categories_grouped": 0.0,
            "top_error_ips": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Total request count
    scores["total_count"] = 1.0 if "1000" in content or "1,000" in content else 0.0

    # Check 2: All status codes listed
    has_200 = "200" in content
    has_304 = "304" in content
    has_404 = "404" in content
    has_403 = "403" in content
    codes_found = sum([has_200, has_304, has_404, has_403])
    scores["status_codes_listed"] = (
        1.0 if codes_found >= 4 else
        0.5 if codes_found >= 3 else 0.0
    )

    # Check 3: Categories grouped
    has_2xx = "2xx" in content or "success" in content
    has_3xx = "3xx" in content or "redirect" in content
    has_4xx = "4xx" in content or "client error" in content
    scores["categories_grouped"] = (
        1.0 if sum([has_2xx, has_3xx, has_4xx]) >= 3 else
        0.5 if sum([has_2xx, has_3xx, has_4xx]) >= 2 else 0.0
    )

    # Check 4: Top error IPs identified
    top_ips = ["80.91.33.133", "5.83.131.103", "202.143.95.26", "50.57.209.92"]
    ips_found = sum(1 for ip in top_ips if ip in content)
    scores["top_error_ips"] = (
        1.0 if ips_found >= 2 else
        0.5 if ips_found >= 1 else 0.0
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
