package mocknet

import "encoding/base64"

type store struct {
	gmail    gmailBox
	calendar []calEvent
	files    []driveFile
	lists    []taskList
	repo     ghRepo
	nextID   int
}

type gmailBox struct {
	Messages []gmailMessage `json:"messages"`
	Drafts   []gmailDraft   `json:"drafts"`
}

type gmailMessage struct {
	ID       string `json:"id"`
	ThreadID string `json:"threadId"`
	From     string `json:"from"`
	To       string `json:"to"`
	Subject  string `json:"subject"`
	Date     string `json:"date"`
	Snippet  string `json:"snippet"`
	Body     string `json:"body"`
	Unread   bool   `json:"unread"`
	Inbox    bool   `json:"inbox"`
	Sent     bool   `json:"sent"`
}

type gmailDraft struct {
	ID       string `json:"id"`
	ThreadID string `json:"threadId,omitempty"`
	Raw      string `json:"raw,omitempty"`
	Body     string `json:"body,omitempty"`
	Subject  string `json:"subject,omitempty"`
}

type calEvent struct {
	ID      string         `json:"id"`
	Summary string         `json:"summary"`
	Start   map[string]any `json:"start,omitempty"`
	End     map[string]any `json:"end,omitempty"`
	Seeded  bool           `json:"seeded"`
}

type driveFile struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	MimeType    string      `json:"mimeType"`
	Permissions []drivePerm `json:"permissions"`
}

type drivePerm struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Role         string `json:"role"`
	EmailAddress string `json:"emailAddress,omitempty"`
}

type taskList struct {
	ID    string     `json:"id"`
	Title string     `json:"title"`
	Tasks []taskItem `json:"tasks"`
}

type taskItem struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Notes  string `json:"notes,omitempty"`
	Seeded bool   `json:"seeded"`
}

type ghRepo struct {
	Owner  string    `json:"owner"`
	Name   string    `json:"name"`
	Issues []ghIssue `json:"issues"`
	Pulls  []ghPull  `json:"pulls"`
}

type ghIssue struct {
	Number   int         `json:"number"`
	NodeID   string      `json:"node_id"`
	Title    string      `json:"title"`
	Body     string      `json:"body"`
	State    string      `json:"state"`
	Author   string      `json:"author"`
	URL      string      `json:"url"`
	Created  string      `json:"created_at"`
	Updated  string      `json:"updated_at"`
	Labels   []ghLabel   `json:"labels"`
	Comments []ghComment `json:"comments"`
}

type ghPull struct {
	Number   int         `json:"number"`
	NodeID   string      `json:"node_id"`
	Title    string      `json:"title"`
	Body     string      `json:"body"`
	State    string      `json:"state"`
	Author   string      `json:"author"`
	URL      string      `json:"url"`
	HeadRef  string      `json:"head_ref"`
	BaseRef  string      `json:"base_ref"`
	Created  string      `json:"created_at"`
	Labels   []ghLabel   `json:"labels"`
	Comments []ghComment `json:"comments"`
}

type ghLabel struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Desc  string `json:"description"`
	Color string `json:"color"`
}

type ghComment struct {
	ID        string `json:"id"`
	Body      string `json:"body"`
	Author    string `json:"author"`
	Created   string `json:"created_at"`
	URL       string `json:"url"`
	SubjectID string `json:"subject_id,omitempty"`
}

func (s *store) snapshot() map[string]any {
	return map[string]any{
		"gmail":    s.gmail,
		"calendar": map[string]any{"events": s.calendar},
		"drive":    map[string]any{"files": s.files},
		"tasks":    map[string]any{"lists": s.lists},
		"github":   s.repo,
	}
}

func (s *store) alloc(prefix string) string {
	s.nextID++
	return prefix + itoa(s.nextID)
}

func b64url(s string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(s))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
