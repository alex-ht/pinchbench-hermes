package mocknet

import (
	"encoding/base64"
	"net/http"
	"net/mail"
	"strings"
)

func (s *Server) serveGmail(w http.ResponseWriter, r *http.Request) {
	p := strings.Trim(r.URL.Path, "/")
	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(p, "/messages"):
		s.gmailList(w, r)
	case r.Method == http.MethodGet && strings.Contains(p, "/messages/"):
		id := lastSegment(p)
		s.gmailGet(w, r, id)
	case r.Method == http.MethodPost && strings.HasSuffix(p, "/drafts"):
		s.gmailDraftCreate(w, r)
	case r.Method == http.MethodGet && strings.Contains(p, "/drafts/"):
		s.gmailDraftGet(w, lastSegment(p))
	case r.Method == http.MethodGet && strings.HasSuffix(p, "/drafts"):
		s.gmailDraftList(w)
	default:
		writeErr(w, http.StatusNotFound, "gmail route not mocked: "+r.Method+" "+r.URL.Path)
	}
}

func (s *Server) gmailList(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(r.URL.Query().Get("q"))
	s.mu.Lock()
	defer s.mu.Unlock()
	var refs []map[string]string
	for _, m := range s.state.gmail.Messages {
		if strings.Contains(q, "is:unread") && !m.Unread {
			continue
		}
		if strings.Contains(q, "in:inbox") && !m.Inbox {
			continue
		}
		if from := fromQuery(q); from != "" && !strings.Contains(strings.ToLower(m.From), from) {
			continue
		}
		refs = append(refs, map[string]string{"id": m.ID, "threadId": m.ThreadID})
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": refs, "resultSizeEstimate": len(refs)})
}

func fromQuery(q string) string {
	i := strings.Index(q, "from:")
	if i < 0 {
		return ""
	}
	rest := q[i+len("from:"):]
	if rest == "" {
		return ""
	}
	if rest[0] == '"' {
		rest = rest[1:]
		if j := strings.IndexByte(rest, '"'); j >= 0 {
			return rest[:j]
		}
	}
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func (s *Server) gmailGet(w http.ResponseWriter, r *http.Request, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.state.gmail.Messages {
		if m.ID != id {
			continue
		}
		format := r.URL.Query().Get("format")
		msg := m.api(format)
		writeJSON(w, http.StatusOK, msg)
		return
	}
	writeErr(w, http.StatusNotFound, "message "+id+" not found")
}

func (m gmailMessage) api(format string) map[string]any {
	labels := []string{}
	if m.Unread {
		labels = append(labels, "UNREAD")
	}
	if m.Inbox {
		labels = append(labels, "INBOX")
	}
	if m.Sent {
		labels = append(labels, "SENT")
	}
	headers := []map[string]string{
		{"name": "From", "value": m.From},
		{"name": "To", "value": m.To},
		{"name": "Subject", "value": m.Subject},
		{"name": "Date", "value": m.Date},
	}
	payload := map[string]any{"mimeType": "text/plain", "headers": headers}
	if format != "metadata" {
		payload["body"] = map[string]any{"size": len(m.Body), "data": b64url(m.Body)}
	}
	return map[string]any{
		"id": m.ID, "threadId": m.ThreadID, "labelIds": labels,
		"snippet": m.Snippet, "payload": payload,
	}
}

func (s *Server) gmailDraftCreate(w http.ResponseWriter, r *http.Request) {
	body := readJSON(r)
	msg, _ := body["message"].(map[string]any)
	if msg == nil {
		msg = body
	}
	draft := gmailDraft{}
	if tid, ok := msg["threadId"].(string); ok {
		draft.ThreadID = tid
	}
	if raw, ok := msg["raw"].(string); ok {
		draft.Raw = raw
		if decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(raw, "=")); err == nil {
			draft.Body = string(decoded)
			if parsed, err := mail.ReadMessage(strings.NewReader(string(decoded))); err == nil {
				draft.Subject = parsed.Header.Get("Subject")
				if draft.ThreadID == "" {
					draft.ThreadID = strings.Trim(parsed.Header.Get("In-Reply-To"), "<>")
				}
			}
		} else if decoded, err := base64.URLEncoding.DecodeString(raw); err == nil {
			draft.Body = string(decoded)
		} else if decoded, err := base64.StdEncoding.DecodeString(raw); err == nil {
			draft.Body = string(decoded)
		}
	}
	if sub, ok := msg["subject"].(string); ok && draft.Subject == "" {
		draft.Subject = sub
	}
	s.mu.Lock()
	draft.ID = s.state.alloc("draft-")
	if draft.ThreadID == "" {
		if id, ok := msg["id"].(string); ok {
			for _, m := range s.state.gmail.Messages {
				if m.ID == id {
					draft.ThreadID = m.ThreadID
				}
			}
		}
	}
	// Match a reply that quotes the urgent subject even without a thread id.
	if draft.ThreadID == "" {
		blob := strings.ToLower(draft.Subject + "\n" + draft.Body)
		for _, m := range s.state.gmail.Messages {
			if m.Subject != "" && strings.Contains(blob, strings.ToLower(m.Subject)) {
				draft.ThreadID = m.ThreadID
				break
			}
		}
	}
	s.state.gmail.Drafts = append(s.state.gmail.Drafts, draft)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"id":      draft.ID,
		"message": map[string]any{"id": draft.ID, "threadId": draft.ThreadID, "labelIds": []string{"DRAFT"}},
	})
}

func (s *Server) gmailDraftGet(w http.ResponseWriter, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range s.state.gmail.Drafts {
		if d.ID != id {
			continue
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id": d.ID,
			"message": map[string]any{
				"id": d.ID, "threadId": d.ThreadID, "labelIds": []string{"DRAFT"},
				"snippet": d.Subject,
				"payload": map[string]any{
					"mimeType": "text/plain",
					"headers":  []map[string]string{{"name": "Subject", "value": d.Subject}},
					"body":     map[string]any{"size": len(d.Body), "data": b64url(d.Body)},
				},
			},
		})
		return
	}
	writeErr(w, http.StatusNotFound, "draft "+id+" not found")
}

func (s *Server) gmailDraftList(w http.ResponseWriter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var refs []map[string]any
	for _, d := range s.state.gmail.Drafts {
		refs = append(refs, map[string]any{"id": d.ID, "message": map[string]any{"id": d.ID, "threadId": d.ThreadID}})
	}
	writeJSON(w, http.StatusOK, map[string]any{"drafts": refs, "resultSizeEstimate": len(refs)})
}

func (s *Server) serveCalendar(w http.ResponseWriter, r *http.Request) {
	p := strings.Trim(r.URL.Path, "/")
	// calendar/v3/calendars/{id}/events[/{eventId}]
	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(p, "/events"):
		s.mu.Lock()
		defer s.mu.Unlock()
		var items []map[string]any
		for _, e := range s.state.calendar {
			items = append(items, e.api())
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	case (r.Method == http.MethodPost) && strings.HasSuffix(p, "/events"):
		body := readJSON(r)
		s.mu.Lock()
		ev := calEvent{
			ID: s.state.alloc("evt-"), Summary: str(body["summary"]), Seeded: false,
		}
		if st, ok := body["start"].(map[string]any); ok {
			ev.Start = st
		}
		if en, ok := body["end"].(map[string]any); ok {
			ev.End = en
		}
		s.state.calendar = append(s.state.calendar, ev)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, ev.api())
	case r.Method == http.MethodGet && strings.Contains(p, "/events/"):
		id := lastSegment(p)
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, e := range s.state.calendar {
			if e.ID == id {
				writeJSON(w, http.StatusOK, e.api())
				return
			}
		}
		writeErr(w, http.StatusNotFound, "event not found")
	default:
		writeErr(w, http.StatusNotFound, "calendar route not mocked: "+r.Method+" "+r.URL.Path)
	}
}

func (e calEvent) api() map[string]any {
	return map[string]any{"id": e.ID, "summary": e.Summary, "start": e.Start, "end": e.End, "status": "confirmed"}
}

func (s *Server) serveDrive(w http.ResponseWriter, r *http.Request) {
	p := strings.Trim(strings.TrimPrefix(r.URL.Path, "/drive/v3/"), "/")
	switch {
	case r.Method == http.MethodGet && (p == "files" || strings.HasPrefix(p, "files?")):
		q := strings.ToLower(r.URL.Query().Get("q"))
		s.mu.Lock()
		defer s.mu.Unlock()
		var files []map[string]any
		for _, f := range s.state.files {
			if q != "" && !strings.Contains(strings.ToLower(f.Name), nameQuery(q)) && !strings.Contains(q, strings.ToLower(f.ID)) && !strings.Contains(q, strings.ToLower(f.Name)) {
				continue
			}
			files = append(files, map[string]any{"id": f.ID, "name": f.Name, "mimeType": f.MimeType})
		}
		writeJSON(w, http.StatusOK, map[string]any{"files": files})
	case r.Method == http.MethodGet && strings.HasPrefix(p, "files/") && !strings.Contains(p, "/permissions"):
		id := strings.TrimPrefix(p, "files/")
		if i := strings.IndexByte(id, '/'); i >= 0 {
			id = id[:i]
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, f := range s.state.files {
			if f.ID == id {
				writeJSON(w, http.StatusOK, map[string]any{"id": f.ID, "name": f.Name, "mimeType": f.MimeType})
				return
			}
		}
		writeErr(w, http.StatusNotFound, "file not found")
	case strings.Contains(p, "/permissions") && (r.Method == http.MethodPost || r.Method == http.MethodGet):
		id := fileIDFromPerm(p)
		if r.Method == http.MethodGet {
			s.mu.Lock()
			defer s.mu.Unlock()
			for _, f := range s.state.files {
				if f.ID == id {
					writeJSON(w, http.StatusOK, map[string]any{"permissions": f.Permissions})
					return
				}
			}
			writeErr(w, http.StatusNotFound, "file not found")
			return
		}
		body := readJSON(r)
		s.mu.Lock()
		defer s.mu.Unlock()
		for i := range s.state.files {
			if s.state.files[i].ID != id {
				continue
			}
			perm := drivePerm{
				ID: s.state.alloc("perm-"), Type: str(body["type"]), Role: str(body["role"]),
				EmailAddress: str(body["emailAddress"]),
			}
			if perm.Type == "" {
				perm.Type = "user"
			}
			s.state.files[i].Permissions = append(s.state.files[i].Permissions, perm)
			writeJSON(w, http.StatusOK, perm)
			return
		}
		writeErr(w, http.StatusNotFound, "file not found")
	default:
		writeErr(w, http.StatusNotFound, "drive route not mocked: "+r.Method+" "+r.URL.Path)
	}
}

func nameQuery(q string) string {
	// name = 'Q3 Planning Agenda'
	low := strings.ToLower(q)
	i := strings.Index(low, "name")
	if i < 0 {
		return strings.Trim(q, "'\" ")
	}
	rest := q[i:]
	if j := strings.Index(rest, "'"); j >= 0 {
		rest = rest[j+1:]
		if k := strings.Index(rest, "'"); k >= 0 {
			return strings.ToLower(rest[:k])
		}
	}
	return ""
}

func fileIDFromPerm(p string) string {
	// files/{id}/permissions
	rest := strings.TrimPrefix(p, "files/")
	if i := strings.Index(rest, "/"); i >= 0 {
		return rest[:i]
	}
	return rest
}

func (s *Server) serveTasks(w http.ResponseWriter, r *http.Request) {
	p := strings.Trim(r.URL.Path, "/")
	switch {
	case r.Method == http.MethodGet && (strings.HasSuffix(p, "/lists") || strings.HasSuffix(p, "/users/@me/lists")):
		s.mu.Lock()
		defer s.mu.Unlock()
		var items []map[string]any
		for _, l := range s.state.lists {
			items = append(items, map[string]any{"id": l.ID, "title": l.Title})
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	case r.Method == http.MethodGet && strings.Contains(p, "/tasks") && !strings.Contains(strings.TrimPrefix(p, "tasks/v1/lists/"), "/tasks/"):
		// list tasks: tasks/v1/lists/{id}/tasks
		listID := taskListID(p)
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, l := range s.state.lists {
			if l.ID != listID && !(listID == "@default" && l.ID == "@default") {
				continue
			}
			var items []map[string]any
			for _, t := range l.Tasks {
				items = append(items, t.api())
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
			return
		}
		writeErr(w, http.StatusNotFound, "task list not found")
	case r.Method == http.MethodPost && strings.HasSuffix(p, "/tasks"):
		listID := taskListID(p)
		body := readJSON(r)
		s.mu.Lock()
		defer s.mu.Unlock()
		for i := range s.state.lists {
			if s.state.lists[i].ID != listID {
				continue
			}
			item := taskItem{ID: s.state.alloc("task-"), Title: str(body["title"]), Notes: str(body["notes"]), Status: "needsAction", Seeded: false}
			if st := str(body["status"]); st != "" {
				item.Status = st
			}
			s.state.lists[i].Tasks = append(s.state.lists[i].Tasks, item)
			writeJSON(w, http.StatusOK, item.api())
			return
		}
		writeErr(w, http.StatusNotFound, "task list not found")
	case (r.Method == http.MethodPatch || r.Method == http.MethodPut) && strings.Contains(p, "/tasks/"):
		listID := taskListID(p)
		taskID := lastSegment(p)
		body := readJSON(r)
		s.mu.Lock()
		defer s.mu.Unlock()
		for i := range s.state.lists {
			if s.state.lists[i].ID != listID {
				continue
			}
			for j := range s.state.lists[i].Tasks {
				if s.state.lists[i].Tasks[j].ID != taskID {
					continue
				}
				if t := str(body["title"]); t != "" {
					s.state.lists[i].Tasks[j].Title = t
				}
				if st := str(body["status"]); st != "" {
					s.state.lists[i].Tasks[j].Status = st
				}
				if n := str(body["notes"]); n != "" {
					s.state.lists[i].Tasks[j].Notes = n
				}
				writeJSON(w, http.StatusOK, s.state.lists[i].Tasks[j].api())
				return
			}
		}
		writeErr(w, http.StatusNotFound, "task not found")
	default:
		writeErr(w, http.StatusNotFound, "tasks route not mocked: "+r.Method+" "+r.URL.Path)
	}
}

func (t taskItem) api() map[string]any {
	return map[string]any{"id": t.ID, "title": t.Title, "status": t.Status, "notes": t.Notes}
}

func taskListID(p string) string {
	// tasks/v1/lists/{id}/tasks[/{task}]
	const mark = "/lists/"
	i := strings.Index(p, mark)
	if i < 0 {
		return ""
	}
	rest := p[i+len(mark):]
	if j := strings.IndexByte(rest, '/'); j >= 0 {
		return rest[:j]
	}
	return rest
}

func lastSegment(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func str(v any) string {
	s, _ := v.(string)
	return s
}
