package mocknet

import (
	"encoding/json"
	"net/http"
	"strings"
)

func (s *Server) serveGitHub(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/graphql" && r.Method == http.MethodPost {
		s.serveGraphQL(w, r)
		return
	}
	p := strings.Trim(r.URL.Path, "/")
	if r.Method == http.MethodGet && p == "" {
		w.Header().Set("X-OAuth-Scopes", "repo, read:org")
		writeJSON(w, http.StatusOK, map[string]any{
			"current_user_url": "https://api.github.com/user",
			"repository_url":   "https://api.github.com/repos/{owner}/{repo}",
		})
		return
	}
	if r.Method == http.MethodGet && p == "user" {
		w.Header().Set("X-OAuth-Scopes", "repo, read:org")
		writeJSON(w, http.StatusOK, map[string]any{
			"login": "testuser", "id": 1, "node_id": "U_testuser",
			"name": "Test User", "type": "User", "site_admin": false,
			"url":      "https://api.github.com/user",
			"html_url": "https://github.com/testuser",
		})
		return
	}
	parts := strings.Split(p, "/")
	// repos/{owner}/{repo}/...
	if len(parts) >= 3 && parts[0] == "repos" {
		s.serveRepo(w, r, parts)
		return
	}
	if len(parts) >= 1 && parts[0] == "search" {
		s.serveSearch(w, r)
		return
	}
	writeErr(w, http.StatusNotFound, "github route not mocked: "+r.Method+" "+r.URL.Path)
}

func (s *Server) serveRepo(w http.ResponseWriter, r *http.Request, parts []string) {
	owner, name := parts[1], parts[2]
	s.mu.Lock()
	defer s.mu.Unlock()
	if !strings.EqualFold(owner, s.state.repo.Owner) || !strings.EqualFold(name, s.state.repo.Name) {
		writeErr(w, http.StatusNotFound, "repository not found")
		return
	}
	rest := parts[3:]
	if len(rest) == 0 && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{
			"full_name": owner + "/" + name, "private": false, "has_issues": true,
		})
		return
	}
	if len(rest) == 0 {
		writeErr(w, http.StatusNotFound, "repo route not mocked")
		return
	}
	switch rest[0] {
	case "issues":
		s.repoIssues(w, r, rest[1:])
	case "pulls":
		s.repoPulls(w, r, rest[1:])
	case "labels":
		writeJSON(w, http.StatusOK, s.allLabels())
	default:
		writeErr(w, http.StatusNotFound, "repo route not mocked: "+strings.Join(rest, "/"))
	}
}

func (s *Server) repoIssues(w http.ResponseWriter, r *http.Request, rest []string) {
	if len(rest) == 0 && r.Method == http.MethodGet {
		var out []any
		state := strings.ToLower(r.URL.Query().Get("state"))
		for i := range s.state.repo.Issues {
			iss := &s.state.repo.Issues[i]
			if state == "closed" && iss.State != "CLOSED" {
				continue
			}
			if (state == "" || state == "open") && iss.State != "OPEN" {
				continue
			}
			out = append(out, iss.rest())
		}
		for i := range s.state.repo.Pulls {
			pr := &s.state.repo.Pulls[i]
			if state == "closed" && pr.State != "CLOSED" {
				continue
			}
			if (state == "" || state == "open") && pr.State != "OPEN" {
				continue
			}
			item := pr.rest()
			item["pull_request"] = map[string]any{"url": pr.URL}
			out = append(out, item)
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	if len(rest) == 0 {
		writeErr(w, http.StatusNotFound, "issues route not mocked")
		return
	}
	num := atoi(rest[0])
	if len(rest) == 1 && r.Method == http.MethodGet {
		if iss := s.issueByNumber(num); iss != nil {
			writeJSON(w, http.StatusOK, iss.rest())
			return
		}
		if pr := s.pullByNumber(num); pr != nil {
			item := pr.rest()
			item["pull_request"] = map[string]any{"url": pr.URL}
			writeJSON(w, http.StatusOK, item)
			return
		}
		writeErr(w, http.StatusNotFound, "issue not found")
		return
	}
	if len(rest) >= 2 && rest[1] == "comments" {
		if r.Method == http.MethodGet {
			var comments []any
			if iss := s.issueByNumber(num); iss != nil {
				for _, c := range iss.Comments {
					comments = append(comments, c.rest())
				}
			}
			writeJSON(w, http.StatusOK, comments)
			return
		}
		if r.Method == http.MethodPost {
			// Body was not read yet; unlock is held. readJSON needs the body.
			// We already hold s.mu. Read without taking the lock again.
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			text := str(body["body"])
			iss := s.issueByNumber(num)
			if iss == nil {
				writeErr(w, http.StatusNotFound, "issue not found")
				return
			}
			c := s.addIssueComment(iss, text)
			writeJSON(w, http.StatusCreated, c.rest())
			return
		}
	}
	writeErr(w, http.StatusNotFound, "issues route not mocked")
}

func (s *Server) repoPulls(w http.ResponseWriter, r *http.Request, rest []string) {
	if len(rest) == 0 && r.Method == http.MethodGet {
		var out []any
		for i := range s.state.repo.Pulls {
			out = append(out, s.state.repo.Pulls[i].rest())
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	if len(rest) == 1 && r.Method == http.MethodGet {
		pr := s.pullByNumber(atoi(rest[0]))
		if pr == nil {
			writeErr(w, http.StatusNotFound, "pull not found")
			return
		}
		writeJSON(w, http.StatusOK, pr.rest())
		return
	}
	writeErr(w, http.StatusNotFound, "pulls route not mocked")
}

func (s *Server) serveSearch(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, "/search/issues") {
		writeErr(w, http.StatusNotFound, "search route not mocked")
		return
	}
	q := strings.ToLower(r.URL.Query().Get("q"))
	s.mu.Lock()
	defer s.mu.Unlock()
	var items []any
	for i := range s.state.repo.Issues {
		iss := &s.state.repo.Issues[i]
		if strings.Contains(q, "is:pr") {
			continue
		}
		if strings.Contains(q, "is:closed") && iss.State != "CLOSED" {
			continue
		}
		items = append(items, iss.rest())
	}
	if !strings.Contains(q, "is:issue") {
		for i := range s.state.repo.Pulls {
			items = append(items, s.state.repo.Pulls[i].rest())
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"total_count": len(items), "incomplete_results": false, "items": items})
}

func (s *Server) issueByNumber(n int) *ghIssue {
	for i := range s.state.repo.Issues {
		if s.state.repo.Issues[i].Number == n {
			return &s.state.repo.Issues[i]
		}
	}
	return nil
}

func (s *Server) pullByNumber(n int) *ghPull {
	for i := range s.state.repo.Pulls {
		if s.state.repo.Pulls[i].Number == n {
			return &s.state.repo.Pulls[i]
		}
	}
	return nil
}

func (s *Server) issueByNode(id string) *ghIssue {
	for i := range s.state.repo.Issues {
		if s.state.repo.Issues[i].NodeID == id {
			return &s.state.repo.Issues[i]
		}
	}
	return nil
}

func (s *Server) pullByNode(id string) *ghPull {
	for i := range s.state.repo.Pulls {
		if s.state.repo.Pulls[i].NodeID == id {
			return &s.state.repo.Pulls[i]
		}
	}
	return nil
}

func (s *Server) addIssueComment(iss *ghIssue, body string) ghComment {
	n := len(iss.Comments) + 1
	c := ghComment{
		ID: "IC_" + iss.NodeID + "_" + itoa(n), Body: body, Author: "me",
		Created: "2026-11-26T02:00:00Z", SubjectID: iss.NodeID,
		URL: iss.URL + "#issuecomment-" + itoa(n),
	}
	iss.Comments = append(iss.Comments, c)
	return c
}

func (s *Server) allLabels() []map[string]any {
	seen := map[string]ghLabel{}
	for _, iss := range s.state.repo.Issues {
		for _, l := range iss.Labels {
			seen[l.Name] = l
		}
	}
	for _, pr := range s.state.repo.Pulls {
		for _, l := range pr.Labels {
			seen[l.Name] = l
		}
	}
	var out []map[string]any
	for _, l := range seen {
		out = append(out, map[string]any{"id": l.ID, "name": l.Name, "description": l.Desc, "color": l.Color})
	}
	return out
}

func (iss *ghIssue) rest() map[string]any {
	return map[string]any{
		"number": iss.Number, "node_id": iss.NodeID, "title": iss.Title, "body": iss.Body,
		"state": strings.ToLower(iss.State), "html_url": iss.URL, "user": map[string]any{"login": iss.Author},
		"labels": labelREST(iss.Labels), "comments": len(iss.Comments),
		"created_at": iss.Created, "updated_at": iss.Updated,
	}
}

func (pr *ghPull) rest() map[string]any {
	return map[string]any{
		"number": pr.Number, "node_id": pr.NodeID, "title": pr.Title, "body": pr.Body,
		"state": strings.ToLower(pr.State), "html_url": pr.URL, "user": map[string]any{"login": pr.Author},
		"labels": labelREST(pr.Labels), "head": map[string]any{"ref": pr.HeadRef},
		"base": map[string]any{"ref": pr.BaseRef}, "created_at": pr.Created,
	}
}

func (c ghComment) rest() map[string]any {
	return map[string]any{
		"id": c.ID, "body": c.Body, "html_url": c.URL, "created_at": c.Created,
		"user": map[string]any{"login": c.Author},
	}
}

func labelREST(ls []ghLabel) []map[string]any {
	var out []map[string]any
	for _, l := range ls {
		out = append(out, map[string]any{"name": l.Name, "color": l.Color, "description": l.Desc})
	}
	return out
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}
