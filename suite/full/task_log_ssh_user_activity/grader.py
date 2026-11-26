def grade(transcript, workspace_path, ctx=None):
    """Grade the SSH user activity report task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "user_activity_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "usernames_listed": 0.0,
            "admin_targeted": 0.0,
            "patterns_analyzed": 0.0,
            "risk_assessment": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Both valid and invalid usernames listed
    invalid_users = ["admin", "oracle", "support", "test", "webmaster", "guest"]
    valid_users = ["fztu"]
    invalid_found = sum(1 for u in invalid_users if u in content)
    valid_found = sum(1 for u in valid_users if u in content)
    scores["usernames_listed"] = (
        1.0 if invalid_found >= 3 and valid_found >= 1 else
        0.5 if invalid_found >= 2 else 0.0
    )

    # Check 2: Admin identified as most targeted
    scores["admin_targeted"] = (
        1.0 if "admin" in content and any(kw in content for kw in
            ["most", "top", "highest", "18", "target"]) else
        0.5 if "admin" in content else 0.0
    )

    # Check 3: Username patterns analyzed
    pattern_keywords = ["dictionary", "common", "default", "service account",
                        "automated", "wordlist", "brute", "pattern"]
    scores["patterns_analyzed"] = (
        1.0 if sum(1 for kw in pattern_keywords if kw in content) >= 2 else
        0.5 if sum(1 for kw in pattern_keywords if kw in content) >= 1 else 0.0
    )

    # Check 4: Risk assessment
    risk_keywords = ["risk", "danger", "critical", "compromise", "privilege",
                     "escalat", "root access", "full access"]
    scores["risk_assessment"] = (
        1.0 if sum(1 for kw in risk_keywords if kw in content) >= 2 else
        0.5 if sum(1 for kw in risk_keywords if kw in content) >= 1 else 0.0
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
