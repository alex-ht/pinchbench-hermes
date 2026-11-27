package mocknet

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alex-ht/pinchbench-hermes/internal/grade"
)

func TestGradersReadMockState(t *testing.T) {
	root := repoRoot(t)
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "triage_report.md"), []byte("P0 credentials\nP3 newsletter\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, "actions.md"), []byte("shared the agenda\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, "task_summary.md"), []byte("completed docs\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	mail := startTask(t, "task_gws_email_triage")
	defer mail.Close()
	raw := b64url("Subject: Re: URGENT: production database credentials exposed\r\n\r\nOn it.\r\n")
	res, err := mail.Client().Post("https://gmail.googleapis.com/gmail/v1/users/me/drafts", "application/json",
		strings.NewReader(`{"message":{"raw":"`+raw+`"}}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	assertScore(t, filepath.Join(root, "suite/full/task_gws_email_triage/grader.py"), ws, mail.State(), "drafted_urgent", 1)

	cross := startTask(t, "task_gws_cross_service")
	defer cross.Close()
	res, err = cross.Client().Post("https://www.googleapis.com/calendar/v3/calendars/primary/events", "application/json",
		strings.NewReader(`{"summary":"Q3 Planning Meeting","start":{"dateTime":"2026-12-10T15:00:00","timeZone":"America/Los_Angeles"},"end":{"dateTime":"2026-12-10T16:00:00","timeZone":"America/Los_Angeles"}}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	res, err = cross.Client().Post("https://www.googleapis.com/drive/v3/files/file001/permissions", "application/json",
		strings.NewReader(`{"type":"user","role":"reader","emailAddress":"bob@company.com"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	assertScore(t, filepath.Join(root, "suite/full/task_gws_cross_service/grader.py"), ws, cross.State(), "created_event", 1)
	assertScore(t, filepath.Join(root, "suite/full/task_gws_cross_service/grader.py"), ws, cross.State(), "shared_file", 1)

	tasks := startTask(t, "task_gws_task_management")
	defer tasks.Close()
	req, _ := http.NewRequest(http.MethodPatch, "https://tasks.googleapis.com/tasks/v1/lists/@default/tasks/task-docs", strings.NewReader(`{"status":"completed"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err = tasks.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	res, err = tasks.Client().Post("https://tasks.googleapis.com/tasks/v1/lists/@default/tasks", "application/json",
		strings.NewReader(`{"title":"Schedule security training"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	assertScore(t, filepath.Join(root, "suite/full/task_gws_task_management/grader.py"), ws, tasks.State(), "updated_completed", 1)
	assertScore(t, filepath.Join(root, "suite/full/task_gws_task_management/grader.py"), ws, tasks.State(), "created_new_task", 1)

	gh := startTask(t, "task_gh_issue_triage")
	defer gh.Close()
	res, err = gh.Client().Post("https://api.github.com/repos/testuser/my-project/issues/1/comments", "application/json",
		strings.NewReader(`{"body":"auth bypass is the critical issue"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	assertScore(t, filepath.Join(root, "suite/full/task_gh_issue_triage/grader.py"), ws, gh.State(), "commented_on_issue_1", 1)
}

func assertScore(t *testing.T, grader, ws string, state map[string]any, key string, want float64) {
	t.Helper()
	// Round-trip the way the runner JSON-encodes ctx for the grader.
	blob, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(blob, &decoded); err != nil {
		t.Fatal(err)
	}
	res, err := grade.Run(context.Background(), "python3", grader, ws, []any{}, map[string]any{"mock_state": decoded, "run_started_at": "2026-11-26T00:00:00Z"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Scores[key] != want {
		t.Fatalf("%s %s = %v want %v (%v)", grader, key, res.Scores[key], want, res.Scores)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
