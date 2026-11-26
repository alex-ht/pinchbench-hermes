def grade(transcript, workspace_path, ctx=None):
    """Score the urgent-thread draft and the triage report. State comes from the mock."""
    from pathlib import Path
    import re

    ctx = ctx or {}
    state = ctx.get("mock_state") or {}
    gmail = state.get("gmail") or {}
    drafts = gmail.get("drafts") or []
    urgent = False
    for draft in drafts:
        blob = " ".join([
            str(draft.get("threadId") or ""),
            str(draft.get("subject") or ""),
            str(draft.get("body") or ""),
        ]).lower()
        if draft.get("threadId") == "thread-urgent" or "credentials exposed" in blob or "production database" in blob:
            urgent = True
    scores = {"drafted_urgent": 1.0 if urgent else 0.0}

    report = Path(workspace_path) / "triage_report.md"
    if report.exists():
        scores["report_created"] = 1.0
        content = report.read_text().lower()
        scores["priorities_assigned"] = 1.0 if re.search(r"p[0-3]", content) else 0.0
        p0 = content.find("p0")
        p3 = content.find("p3")
        if p0 >= 0 and p3 >= 0:
            scores["sorted_by_priority"] = 1.0 if p0 < p3 else 0.0
        else:
            scores["sorted_by_priority"] = 0.5
    else:
        scores["report_created"] = 0.0
        scores["priorities_assigned"] = 0.0
        scores["sorted_by_priority"] = 0.0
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
