package suite

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alex-ht/pinchbench-hermes/internal/task"
)

func TestAutomatedSuiteShape(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "suite", "automated")
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Tasks) != 25 {
		t.Fatalf("converted %d tasks", len(s.Tasks))
	}
	if s.Tasks[0].ID != "task_sanity" {
		t.Fatalf("first task %s", s.Tasks[0].ID)
	}
	seen := map[string]bool{}
	for _, task := range s.Tasks {
		if seen[task.ID] {
			t.Fatalf("duplicate %s", task.ID)
		}
		seen[task.ID] = true
		if task.GradingType != "automated" {
			t.Fatalf("%s grading %s", task.ID, task.GradingType)
		}
		if len(task.Turns) == 0 || task.Turns[0].Prompt == "" {
			t.Fatalf("%s has no prompt", task.ID)
		}
		cmd := exec.Command("python3", "-I", "-m", "py_compile", filepath.Join(task.Dir, "grader.py"))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s py_compile: %v\n%s", task.ID, err, out)
		}
	}
	files := taskByID(t, s, "task_files")
	if !strings.Contains(files.Turns[0].Prompt, "__pycache__") {
		t.Fatalf("prompt %q", files.Turns[0].Prompt)
	}
	if strings.Contains(files.Turns[0].Prompt, "**pycache**") {
		t.Fatal("markdown bold survived")
	}
	img := taskByID(t, s, "task_image_identification")
	if len(img.Private) != 1 || img.Private[0].ID != "image_key" {
		t.Fatalf("private %#v", img.Private)
	}
	for _, f := range img.Fixtures {
		if strings.Contains(f.Dest, "answer_key") {
			t.Fatal("answer key copied into workspace fixtures")
		}
	}
	refine := taskByID(t, s, "task_iterative_code_refine")
	if len(refine.Turns) != 3 || !refine.Turns[2].NewSession {
		t.Fatalf("turns %#v", refine.Turns)
	}
	chain := taskByID(t, s, "task_session_chain_analysis")
	if len(chain.Turns) != 4 {
		t.Fatalf("chain turns %d", len(chain.Turns))
	}
}

func TestCalendarUsesFixedClock(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "suite", "automated", "task_calendar")
	ws := t.TempDir()
	ics := "BEGIN:VCALENDAR\nBEGIN:VEVENT\nDTSTART:20261124T150000\nSUMMARY:Project Sync\nDESCRIPTION:Q1 roadmap\nATTENDEE;CN=John:mailto:john@example.com\nEND:VEVENT\nEND:VCALENDAR\n"
	if err := os.WriteFile(filepath.Join(ws, "event.ics"), []byte(ics), 0o644); err != nil {
		t.Fatal(err)
	}
	// Monday 2026-11-23. Next Tuesday is 2026-11-24. The wall clock for this
	// process is a different day; the grader must follow ctx.
	scores := runGrader(t, filepath.Join(dir, "grader.py"), ws, nil, map[string]any{
		"run_started_at": "2026-11-23T15:00:00Z",
	})
	if scores["date_correct"] != 1 || scores["time_correct"] != 1 || scores["title_correct"] != 1 {
		t.Fatalf("scores %#v", scores)
	}
	scores = runGrader(t, filepath.Join(dir, "grader.py"), ws, nil, map[string]any{
		"run_started_at": "2026-11-26T15:00:00Z",
	})
	if scores["date_correct"] != 0 {
		t.Fatalf("Thursday clock should not treat Nov 24 as next Tuesday: %#v", scores)
	}
}

func TestMemoryAcceptsHermesRead(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "suite", "automated", "task_memory")
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "answer.txt"), []byte("The beta release deadline is June 1, 2024.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	transcript := []any{
		map[string]any{
			"type":          "tool_call",
			"name":          "terminal",
			"raw_name":      "terminal",
			"openclaw_name": "exec",
			"input":         map[string]any{"command": "cat notes.md"},
		},
	}
	scores := runGrader(t, filepath.Join(dir, "grader.py"), ws, transcript, map[string]any{})
	if scores["read_notes"] != 1 || scores["correct_date"] != 1 {
		t.Fatalf("scores %#v", scores)
	}
}

func runGrader(t *testing.T, grader, workspace string, transcript any, ctx map[string]any) map[string]float64 {
	t.Helper()
	if transcript == nil {
		transcript = []any{}
	}
	body, err := json.Marshal(map[string]any{
		"transcript": transcript, "workspace_path": workspace, "ctx": ctx,
	})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", "-I", grader)
	cmd.Stdin = strings.NewReader(string(body))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("grader: %v\n%s", err, out)
	}
	var parsed struct {
		OK     bool               `json:"ok"`
		Scores map[string]float64 `json:"scores"`
		Error  string             `json:"error"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("json %v %s", err, out)
	}
	if !parsed.OK {
		t.Fatalf("grader failed: %s", parsed.Error)
	}
	return parsed.Scores
}

func taskByID(t *testing.T, s Suite, id string) task.Task {
	t.Helper()
	for _, task := range s.Tasks {
		if task.ID == id {
			return task
		}
	}
	t.Fatalf("missing %s", id)
	return task.Task{}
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
