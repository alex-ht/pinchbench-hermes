package grade

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeGrader(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "grader.py")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

const wrapper = `
import json, sys, traceback

def grade(transcript, workspace_path, ctx=None):
    __BODY__

if __name__ == "__main__":
    try:
        req = json.load(sys.stdin)
        scores = grade(req.get("transcript") or [], req.get("workspace_path") or "", req.get("ctx"))
        if not isinstance(scores, dict):
            raise TypeError("grade() must return a dict")
        json.dump({"ok": True, "scores": scores}, sys.stdout)
    except Exception:
        json.dump({"ok": False, "error": traceback.format_exc()}, sys.stdout)
        sys.exit(1)
`

func TestGradeScores(t *testing.T) {
	src := `
import json, sys, traceback

def grade(transcript, workspace_path, ctx=None):
    assert ctx["run_started_at"] == "2026-11-23T00:00:00Z"
    return {"a": 1.0, "b": 0.5}

if __name__ == "__main__":
    req = json.load(sys.stdin)
    scores = grade(req["transcript"], req["workspace_path"], req["ctx"])
    json.dump({"ok": True, "scores": scores}, sys.stdout)
`
	path := writeGrader(t, src)
	res, err := Run(context.Background(), "python3", path, t.TempDir(), []any{}, map[string]any{
		"run_started_at": "2026-11-23T00:00:00Z",
	}, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if res.Score < 0.74 || res.Score > 0.76 {
		t.Fatalf("score %v", res.Score)
	}
}

func TestGradeCrashIsInfra(t *testing.T) {
	src := `
import json, sys
def grade(transcript, workspace_path, ctx=None):
    raise RuntimeError("boom")
if __name__ == "__main__":
    req = json.load(sys.stdin)
    try:
        grade(req["transcript"], req["workspace_path"], req["ctx"])
        json.dump({"ok": True, "scores": {}}, sys.stdout)
    except Exception as exc:
        json.dump({"ok": False, "error": str(exc)}, sys.stdout)
        sys.exit(1)
`
	path := writeGrader(t, src)
	_, err := Run(context.Background(), "python3", path, t.TempDir(), []any{}, map[string]any{}, 10*time.Second)
	if err == nil {
		t.Fatal("expected failure")
	}
	f, ok := err.(*Failure)
	if !ok {
		t.Fatalf("type %T", err)
	}
	if f.Reason != "grader_exit" && f.Reason != "grader_failed" {
		t.Fatalf("reason %s", f.Reason)
	}
}

func TestGradeTimeout(t *testing.T) {
	src := `
import time
time.sleep(30)
`
	path := writeGrader(t, src)
	start := time.Now()
	_, err := Run(context.Background(), "python3", path, t.TempDir(), []any{}, nil, 500*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout")
	}
	f, ok := err.(*Failure)
	if !ok || f.Reason != "grader_timeout" {
		t.Fatalf("err %#v", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("timeout too slow: %s", time.Since(start))
	}
}
