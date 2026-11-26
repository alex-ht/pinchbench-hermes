def grade(transcript, workspace_path, ctx=None):
    """Grade the Linux syslog cron job analysis task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "cron_analysis.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "cron_anacron": 0.0,
            "logrotate": 0.0,
            "su_sessions": 0.0,
            "recurring_patterns": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Crond and anacron documented
    has_crond = "crond" in content or "cron daemon" in content
    has_anacron = "anacron" in content
    scores["cron_anacron"] = (
        1.0 if has_crond and has_anacron else
        0.5 if has_crond else 0.0
    )

    # Check 2: Logrotate identified
    has_logrotate = "logrotate" in content
    has_count = "97" in content or any(kw in content for kw in
        ["frequent", "numerous", "many logrotate"])
    scores["logrotate"] = (
        1.0 if has_logrotate and has_count else
        0.5 if has_logrotate else 0.0
    )

    # Check 3: su sessions analyzed
    has_su = "su(" in content or "su(pam" in content or "su session" in content
    has_users = sum(1 for u in ["htt", "cyrus", "news"] if u in content)
    scores["su_sessions"] = (
        1.0 if has_su and has_users >= 2 else
        0.5 if has_su else 0.0
    )

    # Check 4: Recurring patterns identified
    pattern_keywords = ["daily", "weekly", "periodic", "regular", "recurring",
                        "schedule", "pattern", "at boot", "every"]
    scores["recurring_patterns"] = (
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
