def grade(transcript, workspace_path, ctx=None):
    """Grade the SSH successful authentication summary task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "successful_auth_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "login_identified": 0.0,
            "ratio_calculated": 0.0,
            "ip_checked": 0.0,
            "legitimacy_assessed": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Successful login identified
    has_user = "fztu" in content
    has_ip = "119.137.62.142" in content
    has_accepted = "accepted" in content or "successful" in content
    scores["login_identified"] = (
        1.0 if has_user and has_ip else
        0.5 if has_user or has_ip else 0.0
    )

    # Check 2: Ratio calculated
    ratio_keywords = ["ratio", "percent", "1 success", "1 out of", "only 1",
                      "single success", "one success", "0."]
    scores["ratio_calculated"] = (
        1.0 if sum(1 for kw in ratio_keywords if kw in content) >= 1 else 0.0
    )

    # Check 3: IP checked against failed attempts
    check_keywords = ["119.137.62.142", "not associated", "not found",
                      "does not appear", "no failed", "legitimate",
                      "only successful", "no other"]
    scores["ip_checked"] = (
        1.0 if has_ip and sum(1 for kw in check_keywords if kw in content) >= 2 else
        0.5 if has_ip else 0.0
    )

    # Check 4: Legitimacy assessment
    legit_keywords = ["legitimate", "authorized", "valid", "genuine",
                      "suspicious", "anomal", "normal", "expected"]
    scores["legitimacy_assessed"] = (
        1.0 if sum(1 for kw in legit_keywords if kw in content) >= 1 else 0.0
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
