def grade(transcript, workspace_path, ctx=None):
    """Grade the Linux syslog service status summary task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "service_status_report.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "boots_identified": 0.0,
            "services_listed": 0.0,
            "cups_pattern": 0.0,
            "startup_ordering": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Boot events identified
    boot_dates = ["jun 9", "jun 10", "jul 27", "june 9", "june 10", "july 27"]
    boots_found = sum(1 for d in boot_dates if d in content)
    has_boot = any(kw in content for kw in ["boot", "restart", "reboot", "startup"])
    scores["boots_identified"] = (
        1.0 if boots_found >= 2 and has_boot else
        0.5 if boots_found >= 1 else 0.0
    )

    # Check 2: Services listed
    services = ["syslogd", "klogd", "crond", "cupsd", "cups", "sendmail",
                "portmap", "sshd", "named", "xinetd", "smartd", "gpm"]
    services_found = sum(1 for s in services if s in content)
    scores["services_listed"] = (
        1.0 if services_found >= 6 else
        0.5 if services_found >= 3 else 0.0
    )

    # Check 3: CUPS pattern noted
    has_cups = "cups" in content
    has_frequent = any(kw in content for kw in ["17", "frequent", "multiple",
                                                  "regular", "weekly", "logrotate"])
    scores["cups_pattern"] = (
        1.0 if has_cups and has_frequent else
        0.5 if has_cups else 0.0
    )

    # Check 4: Startup ordering analyzed
    order_keywords = ["order", "first", "before", "after", "sequence",
                      "dependency", "boot order", "startup order"]
    scores["startup_ordering"] = (
        1.0 if sum(1 for kw in order_keywords if kw in content) >= 2 else
        0.5 if sum(1 for kw in order_keywords if kw in content) >= 1 else 0.0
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
