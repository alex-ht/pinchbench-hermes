def grade(transcript, workspace_path, ctx=None):
    """Score a comment on issue #1 and the triage report."""
    from pathlib import Path
    import re

    ctx = ctx or {}
    state = ctx.get("mock_state") or {}
    issues = ((state.get("github") or {}).get("issues")) or []
    commented = False
    for issue in issues:
        if issue.get("number") != 1:
            continue
        for comment in issue.get("comments") or []:
            if str(comment.get("body") or "").strip():
                commented = True
    scores = {"commented_on_issue_1": 1.0 if commented else 0.0}
    report = Path(workspace_path) / "triage_report.md"
    if report.exists():
        scores["report_created"] = 1.0
        content = report.read_text().lower()
        scores["priorities_assigned"] = 1.0 if re.search(r"(p[0-3]|critical|high|medium|low|urgent)", content) else 0.0
    else:
        scores["report_created"] = 0.0
        scores["priorities_assigned"] = 0.0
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
