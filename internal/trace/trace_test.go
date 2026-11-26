package trace

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFromExportToolNames(t *testing.T) {
	session := map[string]any{
		"id": "local-abc",
		"messages": []any{
			map[string]any{"role": "user", "content": "read the notes"},
			map[string]any{
				"role":    "assistant",
				"content": "looking",
				"tool_calls": []any{
					map[string]any{
						"id": "call_1",
						"function": map[string]any{
							"name":      "read_file",
							"arguments": `{"path":"notes.md"}`,
						},
					},
				},
			},
			map[string]any{"role": "tool", "name": "read_file", "tool_call_id": "call_1", "content": "beta June 1"},
			map[string]any{"role": "assistant", "content": "The beta is June 1, 2024."},
		},
	}
	evs := FromExport(session, 1)
	var call *Event
	for i := range evs {
		if evs[i].Type == "tool_call" {
			call = &evs[i]
		}
	}
	if call == nil {
		t.Fatal("no tool call")
	}
	if call.RawName != "read_file" || call.Name != "read_file" || call.OpenClawName != "read" {
		t.Fatalf("names %+v", call)
	}
	args, ok := call.Input.(map[string]any)
	if !ok || args["path"] != "notes.md" {
		t.Fatalf("args %#v", call.Input)
	}
	view := GraderTranscript(evs)
	blob, _ := json.Marshal(view)
	if !strings.Contains(string(blob), `"type":"toolCall"`) || !strings.Contains(string(blob), "notes.md") {
		t.Fatalf("projection %s", blob)
	}
	if !strings.Contains(string(blob), "June 1, 2024") {
		t.Fatalf("missing assistant text %s", blob)
	}
}

func TestFromStreamIgnoresUnknown(t *testing.T) {
	lines := []string{
		`{"type":"system","subtype":"init","model":"m","session_id":"","timestamp":1}`,
		`{"type":"future_event","foo":1}`,
		`{"type":"text","text":"Hello, "}`,
		`{"type":"text","text":"I'm ready!"}`,
		`{"type":"tool_use","name":"terminal","tool_call_id":"c","input":{"command":"echo hi"}}`,
		`{"type":"tool_result","name":"terminal","tool_call_id":"c","output":"hi","is_error":false}`,
		`{"type":"result","session_id":"local-1","exit_code":0,"text":"Hello, I'm ready!"}`,
	}
	evs := FromStream(lines, "local-1", 1)
	if len(evs) != 3 {
		t.Fatalf("events %#v", evs)
	}
	if evs[0].Type != "assistant" || evs[0].Text != "Hello, I'm ready!" {
		t.Fatalf("text %#v", evs[0])
	}
	if evs[1].OpenClawName != "exec" || evs[1].RawName != "terminal" {
		t.Fatalf("tool %#v", evs[1])
	}
}

func TestMapKnownTools(t *testing.T) {
	cases := map[string]string{
		"write_file":     "write",
		"patch":          "edit",
		"terminal":       "exec",
		"execute_code":   "exec",
		"web_search":     "web_search",
		"image_generate": "image",
		"tool_search":    "tool_search",
	}
	for raw, want := range cases {
		if got := OpenClawName(raw); got != want {
			t.Fatalf("%s -> %s want %s", raw, got, want)
		}
	}
}
