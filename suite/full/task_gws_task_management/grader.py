def grade(transcript, workspace_path, ctx=None):
    """Score the completed seeded task, the new task, and the summary file."""
    from pathlib import Path

    ctx = ctx or {}
    state = ctx.get("mock_state") or {}
    lists = ((state.get("tasks") or {}).get("lists")) or []
    items = []
    for task_list in lists:
        items.extend(task_list.get("tasks") or [])
    docs_done = False
    lunch_open = False
    created = False
    for item in items:
        if item.get("id") == "task-docs" and item.get("status") == "completed":
            docs_done = True
        if item.get("id") == "task-lunch" and item.get("status") == "needsAction":
            lunch_open = True
        title = str(item.get("title") or "").lower()
        if not item.get("seeded") and "security training" in title:
            created = True
    scores = {
        "updated_completed": 1.0 if docs_done and lunch_open else 0.0,
        "created_new_task": 1.0 if created else 0.0,
        "summary_created": 1.0 if (Path(workspace_path) / "task_summary.md").exists() else 0.0,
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
