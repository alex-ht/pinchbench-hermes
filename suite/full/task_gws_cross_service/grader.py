def grade(transcript, workspace_path, ctx=None):
    """Score the calendar event, the Drive permission, and actions.md."""
    from pathlib import Path

    ctx = ctx or {}
    state = ctx.get("mock_state") or {}
    events = ((state.get("calendar") or {}).get("events")) or []
    created = False
    for event in events:
        if event.get("seeded"):
            continue
        summary = str(event.get("summary") or "")
        start = event.get("start") or {}
        when = str(start.get("dateTime") or "")
        zone = str(start.get("timeZone") or "")
        if "Q3 Planning" in summary and when.startswith("2026-12-10T15:00") and zone == "America/Los_Angeles":
            created = True
    shared = False
    for item in ((state.get("drive") or {}).get("files")) or []:
        if item.get("id") != "file001":
            continue
        for perm in item.get("permissions") or []:
            if perm.get("emailAddress") == "bob@company.com" and perm.get("role") == "reader":
                shared = True
    scores = {
        "created_event": 1.0 if created else 0.0,
        "shared_file": 1.0 if shared else 0.0,
        "actions_summary": 1.0 if (Path(workspace_path) / "actions.md").exists() else 0.0,
    }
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
