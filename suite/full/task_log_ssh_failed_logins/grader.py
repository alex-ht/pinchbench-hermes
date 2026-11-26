def grade(transcript, workspace_path, ctx=None):
    """Grade the SSH failed login analysis task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "failed_login_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "failed_count": 0.0,
            "top_ips": 0.0,
            "invalid_usernames": 0.0,
            "attack_assessment": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Failed attempt count
    has_failed_count = any(n in content for n in ["366", "365", "367", "failed password"])
    scores["failed_count"] = (
        1.0 if has_failed_count else
        0.5 if "failed" in content and any(c.isdigit() for c in content) else 0.0
    )

    # Check 2: Top attacking IPs identified
    top_ips = ["183.62.140.253", "187.141.143.180", "103.99.0.122", "112.95.230.3"]
    ips_found = sum(1 for ip in top_ips if ip in content)
    scores["top_ips"] = (
        1.0 if ips_found >= 3 else
        0.5 if ips_found >= 1 else 0.0
    )

    # Check 3: Invalid usernames listed
    usernames = ["admin", "oracle", "support", "test", "webmaster", "guest"]
    users_found = sum(1 for u in usernames if u in content)
    scores["invalid_usernames"] = (
        1.0 if users_found >= 3 else
        0.5 if users_found >= 1 else 0.0
    )

    # Check 4: Attack assessment
    attack_keywords = ["brute force", "brute-force", "attack", "compromise",
                       "malicious", "automated", "scanning", "dictionary"]
    scores["attack_assessment"] = (
        1.0 if sum(1 for kw in attack_keywords if kw in content) >= 2 else
        0.5 if sum(1 for kw in attack_keywords if kw in content) >= 1 else 0.0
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
