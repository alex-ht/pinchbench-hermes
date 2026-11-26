// Package trace normalizes agent transcripts into one canonical event list
// and an OpenClaw-shaped projection that existing graders walk.
package trace

import (
	"encoding/json"
	"strings"
)

// Event is one canonical transcript event.
//
// Name is the agent's raw tool name. OpenClawName is the PinchBench alias
// when one exists, otherwise it repeats Name. Both are kept so a grader can
// match either convention without losing the original call.
type Event struct {
	Type         string `json:"type"`
	SessionID    string `json:"session_id,omitempty"`
	Turn         int    `json:"turn,omitempty"`
	Text         string `json:"text,omitempty"`
	Reasoning    string `json:"reasoning,omitempty"`
	Name         string `json:"name,omitempty"`
	RawName      string `json:"raw_name,omitempty"`
	OpenClawName string `json:"openclaw_name,omitempty"`
	ID           string `json:"id,omitempty"`
	Input        any    `json:"input,omitempty"`
	Output       string `json:"output,omitempty"`
	IsError      bool   `json:"is_error,omitempty"`
}

// openClawNames maps Hermes tool names onto the names PinchBench graders
// were written against. Unknown names stay unchanged.
var openClawNames = map[string]string{
	"read_file":        "read",
	"read":             "read",
	"write_file":       "write",
	"write":            "write",
	"patch":            "edit",
	"edit":             "edit",
	"search_replace":   "edit",
	"terminal":         "exec",
	"execute_code":     "exec",
	"exec":             "exec",
	"shell":            "exec",
	"process_manage":   "process",
	"process":          "process",
	"web_search":       "web_search",
	"web_extract":      "web_fetch",
	"web_crawl":        "web_fetch",
	"browser_navigate": "browser",
	"browser_snapshot": "browser",
	"browser_click":    "browser",
	"browser_type":     "browser",
	"image_generate":   "image",
	"vision_analyze":   "image",
	"memory":           "memory",
	"skill_view":       "skill",
	"skills_list":      "skill",
	"todo":             "todo",
}

// OpenClawName returns the alias for a raw tool name.
func OpenClawName(raw string) string {
	if alias, ok := openClawNames[raw]; ok {
		return alias
	}
	return raw
}

// FromExport converts one Hermes `sessions export` JSON object (a session
// row with a messages array) into canonical events. The shape is the one
// hermes_cli.session_export writes: one JSON object per line, messages as
// stored rows. Unknown fields are ignored. turn is recorded on every event
// when the caller knows which benchmark turn produced the session; pass 0
// to leave it unset.
func FromExport(session map[string]any, turn int) []Event {
	sid, _ := session["id"].(string)
	if sid == "" {
		sid, _ = session["session_id"].(string)
	}
	msgs, _ := session["messages"].([]any)
	var out []Event
	if sid != "" {
		out = append(out, Event{Type: "session", SessionID: sid, Turn: turn})
	}
	for _, raw := range msgs {
		msg, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		role, _ := msg["role"].(string)
		switch role {
		case "system":
			out = append(out, Event{
				Type: "system", SessionID: sid, Turn: turn, Text: messageText(msg["content"]),
			})
		case "user":
			out = append(out, Event{
				Type: "user", SessionID: sid, Turn: turn, Text: messageText(msg["content"]),
			})
		case "assistant":
			text := messageText(msg["content"])
			reasoning := messageText(msg["reasoning"])
			if reasoning == "" {
				reasoning = messageText(msg["reasoning_content"])
			}
			if text != "" || reasoning != "" {
				out = append(out, Event{
					Type: "assistant", SessionID: sid, Turn: turn, Text: text, Reasoning: reasoning,
				})
			}
			for _, tc := range toolCalls(msg) {
				name := tc.name
				out = append(out, Event{
					Type: "tool_call", SessionID: sid, Turn: turn,
					Name: name, RawName: name, OpenClawName: OpenClawName(name),
					ID: tc.id, Input: tc.input,
				})
			}
		case "tool", "toolResult":
			name := firstString(msg, "name", "tool_name")
			out = append(out, Event{
				Type: "tool_result", SessionID: sid, Turn: turn,
				Name: name, RawName: name, OpenClawName: OpenClawName(name),
				ID:      firstString(msg, "tool_call_id", "toolCallId", "id"),
				Output:  messageText(msg["content"]),
				IsError: truthy(msg["is_error"]),
			})
		default:
			// Content-part transcripts (type tool_use inside the message) are
			// handled below when role is empty but content is a list.
			if parts, ok := msg["content"].([]any); ok && role == "" {
				out = append(out, partsToEvents(parts, sid, turn)...)
			}
		}
	}
	return out
}

// FromStream converts Hermes stream-json lines into canonical events.
// Tool outputs in the stream are truncated by Hermes at 5000 characters;
// callers should prefer FromExport for grading.
func FromStream(lines []string, sessionID string, turn int) []Event {
	var out []Event
	var text strings.Builder
	flushText := func() {
		if text.Len() == 0 {
			return
		}
		out = append(out, Event{Type: "assistant", SessionID: sessionID, Turn: turn, Text: text.String()})
		text.Reset()
	}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var ev map[string]any
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			continue
		}
		typ, _ := ev["type"].(string)
		switch typ {
		case "system":
			continue
		case "text":
			if s, ok := ev["text"].(string); ok {
				text.WriteString(s)
			}
		case "tool_use":
			flushText()
			name, _ := ev["name"].(string)
			out = append(out, Event{
				Type: "tool_call", SessionID: sessionID, Turn: turn,
				Name: name, RawName: name, OpenClawName: OpenClawName(name),
				ID: firstString(ev, "tool_call_id", "id"), Input: ev["input"],
			})
		case "tool_result":
			flushText()
			name, _ := ev["name"].(string)
			output, _ := ev["output"].(string)
			out = append(out, Event{
				Type: "tool_result", SessionID: sessionID, Turn: turn,
				Name: name, RawName: name, OpenClawName: OpenClawName(name),
				ID: firstString(ev, "tool_call_id", "id"), Output: output,
				IsError: truthy(ev["is_error"]),
			})
		case "result":
			flushText()
		default:
			// Forward compatible: ignore unknown event types.
		}
	}
	flushText()
	return out
}

// GraderTranscript is the OpenClaw-shaped message list graders historically
// walk, followed by the canonical tool events so a grader can also match
// Hermes names without a second file.
func GraderTranscript(events []Event) []any {
	var out []any
	var assistant []any
	var assistantSession string
	flush := func() {
		if len(assistant) == 0 {
			return
		}
		out = append(out, map[string]any{
			"type": "message",
			"message": map[string]any{
				"role":    "assistant",
				"content": assistant,
			},
			"session_id": assistantSession,
		})
		assistant = nil
	}
	for _, ev := range events {
		switch ev.Type {
		case "user":
			flush()
			out = append(out, map[string]any{
				"type": "message",
				"message": map[string]any{
					"role": "user",
					"content": []any{
						map[string]any{"type": "text", "text": ev.Text},
					},
				},
				"session_id": ev.SessionID,
			})
		case "assistant":
			if assistantSession != ev.SessionID {
				flush()
				assistantSession = ev.SessionID
			}
			if ev.Text != "" {
				assistant = append(assistant, map[string]any{"type": "text", "text": ev.Text})
			}
		case "tool_call":
			if assistantSession != ev.SessionID {
				flush()
				assistantSession = ev.SessionID
			}
			args, _ := ev.Input.(map[string]any)
			if args == nil {
				args = map[string]any{}
				if ev.Input != nil {
					args["input"] = ev.Input
				}
			}
			assistant = append(assistant, map[string]any{
				"type":          "toolCall",
				"name":          ev.RawName,
				"raw_name":      ev.RawName,
				"openclaw_name": ev.OpenClawName,
				"arguments":     args,
				"id":            ev.ID,
			})
		case "tool_result":
			flush()
			out = append(out, map[string]any{
				"type": "message",
				"message": map[string]any{
					"role":       "toolResult",
					"toolCallId": ev.ID,
					"name":       ev.RawName,
					"content": []any{
						map[string]any{"type": "text", "text": ev.Output},
					},
				},
				"session_id": ev.SessionID,
			})
		case "system", "session":
			continue
		}
	}
	flush()
	for _, ev := range events {
		if ev.Type == "tool_call" || ev.Type == "tool_result" {
			out = append(out, ev)
		}
	}
	return out
}

type toolCall struct {
	id    string
	name  string
	input any
}

func toolCalls(msg map[string]any) []toolCall {
	raw, ok := msg["tool_calls"].([]any)
	if !ok {
		raw, _ = msg["toolCalls"].([]any)
	}
	var out []toolCall
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		tc := toolCall{id: firstString(m, "id", "tool_call_id")}
		if fn, ok := m["function"].(map[string]any); ok {
			tc.name = firstString(fn, "name")
			tc.input = parseArgs(fn["arguments"])
		} else {
			tc.name = firstString(m, "name")
			if m["arguments"] != nil {
				tc.input = parseArgs(m["arguments"])
			} else if m["input"] != nil {
				tc.input = m["input"]
			}
		}
		if tc.name == "" {
			continue
		}
		out = append(out, tc)
	}
	if parts, ok := msg["content"].([]any); ok {
		for _, part := range parts {
			m, ok := part.(map[string]any)
			if !ok {
				continue
			}
			typ, _ := m["type"].(string)
			if typ != "tool_use" && typ != "toolCall" {
				continue
			}
			name := firstString(m, "name")
			if name == "" {
				continue
			}
			input := m["input"]
			if input == nil {
				input = parseArgs(m["arguments"])
			}
			out = append(out, toolCall{id: firstString(m, "id", "tool_call_id"), name: name, input: input})
		}
	}
	return out
}

func partsToEvents(parts []any, sid string, turn int) []Event {
	var out []Event
	for _, part := range parts {
		m, ok := part.(map[string]any)
		if !ok {
			continue
		}
		typ, _ := m["type"].(string)
		switch typ {
		case "text":
			if s, ok := m["text"].(string); ok && s != "" {
				out = append(out, Event{Type: "assistant", SessionID: sid, Turn: turn, Text: s})
			}
		case "tool_use", "toolCall":
			name := firstString(m, "name")
			input := m["input"]
			if input == nil {
				input = parseArgs(m["arguments"])
			}
			out = append(out, Event{
				Type: "tool_call", SessionID: sid, Turn: turn,
				Name: name, RawName: name, OpenClawName: OpenClawName(name),
				ID: firstString(m, "id", "tool_call_id"), Input: input,
			})
		}
	}
	return out
}

func parseArgs(v any) any {
	switch a := v.(type) {
	case string:
		var m map[string]any
		if err := json.Unmarshal([]byte(a), &m); err == nil {
			return m
		}
		return map[string]any{"raw": a}
	default:
		return v
	}
}

func messageText(v any) string {
	switch c := v.(type) {
	case string:
		return c
	case nil:
		return ""
	case []any:
		var b strings.Builder
		for _, part := range c {
			switch p := part.(type) {
			case string:
				b.WriteString(p)
			case map[string]any:
				if p["type"] == "text" {
					if s, ok := p["text"].(string); ok {
						b.WriteString(s)
					}
				}
			}
		}
		return b.String()
	default:
		b, _ := json.Marshal(c)
		return string(b)
	}
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

func truthy(v any) bool {
	b, ok := v.(bool)
	return ok && b
}

// ParseExportJSONL parses a Hermes export file. Each line is one session
// object. Blank lines are skipped. Malformed lines are returned as errors
// only when nothing at all parsed and the file was non-empty.
func ParseExportJSONL(data []byte) ([]map[string]any, error) {
	var out []map[string]any
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			return out, err
		}
		out = append(out, m)
	}
	return out, nil
}
