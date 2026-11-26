package yamlfront

import "testing"

func TestSessionsAndBlock(t *testing.T) {
	src := `
id: task_iterative_code_refine
name: Iterative Code Refinement
multi_session: true
sessions:
  - id: initial_implementation
    prompt: |
      Create a file.
      Keep going.
  - id: final_review
    new_session: true
    prompt: |-
      Read it.
workspace_files: []
`
	n, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if id, _ := n.Scalar("id"); id != "task_iterative_code_refine" {
		t.Fatalf("id %q", id)
	}
	sessions, ok := n.Child("sessions")
	if !ok || len(sessions.List) != 2 {
		t.Fatalf("sessions %#v", sessions)
	}
	p, _ := sessions.List[0].Scalar("prompt")
	if p != "Create a file.\nKeep going.\n" {
		t.Fatalf("prompt %q", p)
	}
	ns, _ := sessions.List[1].Scalar("new_session")
	if ns != "true" {
		t.Fatalf("new_session %q", ns)
	}
	p2, _ := sessions.List[1].Scalar("prompt")
	if p2 != "Read it." {
		t.Fatalf("prompt2 %q", p2)
	}
	ws, ok := n.Child("workspace_files")
	if !ok || ws.Kind != "list" || len(ws.List) != 0 {
		t.Fatalf("ws %#v", ws)
	}
}

func TestQuotedAndContent(t *testing.T) {
	src := `
workspace_files:
  - path: "config/settings.json"
    content: |
      {
        "database": {
          "host": "localhost"
        }
      }
  - source: "OpenClaw Agent Use Cases and Gap Analysis for PinchBench.pdf"
    dest: "openclaw_report.pdf"
`
	n, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	files := n.Map["workspace_files"]
	if len(files.List) != 2 {
		t.Fatalf("len %d", len(files.List))
	}
	content, _ := files.List[0].Scalar("content")
	want := "{\n  \"database\": {\n    \"host\": \"localhost\"\n  }\n}\n"
	if content != want {
		t.Fatalf("content %q", content)
	}
	srcName, _ := files.List[1].Scalar("source")
	if srcName != "OpenClaw Agent Use Cases and Gap Analysis for PinchBench.pdf" {
		t.Fatalf("source %q", srcName)
	}
}
