package mocknet

import (
	"encoding/json"
	"net/http"
	"strings"
)

func (s *Server) serveGraphQL(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Query         string         `json:"query"`
		OperationName string         `json:"operationName"`
		Variables     map[string]any `json:"variables"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": []any{map[string]any{"message": err.Error()}}})
		return
	}
	if note, ok := r.Context().Value(gqlNoteKey{}).(*gqlNote); ok {
		note.OperationName = body.OperationName
		note.Variables = body.Variables
	}
	doc, err := parseGQL(body.Query)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": []any{map[string]any{"message": err.Error()}}})
		return
	}
	if note, ok := r.Context().Value(gqlNoteKey{}).(*gqlNote); ok && note.OperationName == "" {
		note.OperationName = doc.opName
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.execGQL(doc, body.Variables)
	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (s *Server) execGQL(doc gqlDoc, vars map[string]any) map[string]any {
	root := map[string]any{
		"$viewer": func(map[string]any) any {
			return map[string]any{
				"__typename": "User",
				"login":      "testuser",
				"id":         "U_testuser",
				"name":       "Test User",
				"databaseId": 1,
			}
		},
		"$repository": func(args map[string]any) any {
			owner := asString(subst(args["owner"], vars))
			name := asString(subst(args["name"], vars))
			if !strings.EqualFold(owner, s.state.repo.Owner) || !strings.EqualFold(name, s.state.repo.Name) {
				return nil
			}
			return s.repoObject()
		},
		"$addComment": func(args map[string]any) any {
			in, _ := subst(args["input"], vars).(map[string]any)
			if in == nil {
				return nil
			}
			id := asString(in["subjectId"])
			text := asString(in["body"])
			if iss := s.issueByNode(id); iss != nil {
				c := s.addIssueComment(iss, text)
				return map[string]any{"commentEdge": map[string]any{"node": map[string]any{"url": c.URL}}}
			}
			if pr := s.pullByNode(id); pr != nil {
				n := len(pr.Comments) + 1
				c := ghComment{ID: "PC_" + itoa(n), Body: text, URL: pr.URL + "#issuecomment-" + itoa(n), Author: "me"}
				pr.Comments = append(pr.Comments, c)
				return map[string]any{"commentEdge": map[string]any{"node": map[string]any{"url": c.URL}}}
			}
			return nil
		},
	}
	return projectMap(root, doc.sels, doc.frags, vars)
}

func (s *Server) repoObject() map[string]any {
	return map[string]any{
		"__typename":       "Repository",
		"hasIssuesEnabled": true,
		"$issues": func(args map[string]any) any {
			return connOf(s.issueNodes(args))
		},
		"$pullRequests": func(args map[string]any) any {
			return connOf(s.pullNodes(args))
		},
		"$issue": func(args map[string]any) any {
			n := asInt(args["number"])
			if iss := s.issueByNumber(n); iss != nil {
				return s.issueObject(iss)
			}
			return nil
		},
		"$pullRequest": func(args map[string]any) any {
			n := asInt(args["number"])
			if pr := s.pullByNumber(n); pr != nil {
				return s.pullObject(pr)
			}
			return nil
		},
		"$issueOrPullRequest": func(args map[string]any) any {
			n := asInt(args["number"])
			if iss := s.issueByNumber(n); iss != nil {
				return s.issueObject(iss)
			}
			if pr := s.pullByNumber(n); pr != nil {
				return s.pullObject(pr)
			}
			return nil
		},
	}
}

func (s *Server) issueNodes(args map[string]any) []any {
	states := stringSet(args["states"])
	var out []any
	for i := range s.state.repo.Issues {
		iss := &s.state.repo.Issues[i]
		if len(states) > 0 && !states[iss.State] {
			continue
		}
		out = append(out, s.issueObject(iss))
	}
	return out
}

func (s *Server) pullNodes(args map[string]any) []any {
	states := stringSet(args["state"])
	if len(states) == 0 {
		states = stringSet(args["states"])
	}
	var out []any
	for i := range s.state.repo.Pulls {
		pr := &s.state.repo.Pulls[i]
		if len(states) > 0 && !states[pr.State] {
			continue
		}
		out = append(out, s.pullObject(pr))
	}
	return out
}

func (s *Server) issueObject(iss *ghIssue) map[string]any {
	return map[string]any{
		"__typename":  "Issue",
		"id":          iss.NodeID,
		"number":      iss.Number,
		"title":       iss.Title,
		"body":        iss.Body,
		"state":       iss.State,
		"url":         iss.URL,
		"createdAt":   iss.Created,
		"updatedAt":   iss.Updated,
		"stateReason": nil,
		"author":      userObj(iss.Author),
		"milestone":   nil,
		"issueType":   nil,
		"parent":      nil,
		"labels":      labelConn(iss.Labels),
		"assignees":   connOf(nil),
		"$comments": func(args map[string]any) any {
			return commentConn(limitSlice(iss.Comments, args))
		},
		"reactionGroups":   []any{},
		"projectItems":     connOf(nil),
		"subIssues":        connOf(nil),
		"subIssuesSummary": map[string]any{"total": 0, "completed": 0, "percentCompleted": 0},
		"blockedBy":        connOf(nil),
		"blocking":         connOf(nil),
	}
}

func (s *Server) pullObject(pr *ghPull) map[string]any {
	return map[string]any{
		"__typename":          "PullRequest",
		"id":                  pr.NodeID,
		"number":              pr.Number,
		"title":               pr.Title,
		"body":                pr.Body,
		"state":               pr.State,
		"url":                 pr.URL,
		"createdAt":           pr.Created,
		"isDraft":             false,
		"isCrossRepository":   false,
		"headRefName":         pr.HeadRef,
		"baseRefName":         pr.BaseRef,
		"author":              userObj(pr.Author),
		"headRepositoryOwner": userObj(pr.Author),
		"headRepository":      map[string]any{"id": "R_1", "name": s.state.repo.Name, "nameWithOwner": s.state.repo.Owner + "/" + s.state.repo.Name},
		"labels":              labelConn(pr.Labels),
		"assignees":           connOf(nil),
		"$comments": func(args map[string]any) any {
			return commentConn(limitSlice(pr.Comments, args))
		},
		"reactionGroups":      []any{},
		"projectItems":        connOf(nil),
		"milestone":           nil,
		"autoMergeRequest":    nil,
		"maintainerCanModify": false,
		"mergeable":           "MERGEABLE",
		"additions":           1,
		"deletions":           0,
		"commits": connOf([]any{map[string]any{
			"commit": map[string]any{"oid": "abc123", "statusCheckRollup": nil},
		}}),
		"reviewRequests":    connOf(nil),
		"reviews":           connOf(nil),
		"statusCheckRollup": nil,
	}
}

func userObj(login string) map[string]any {
	name := login
	if login == "alice" {
		name = "Alice"
	}
	return map[string]any{"__typename": "User", "login": login, "id": "U_" + login, "name": name, "databaseId": 1}
}

func labelConn(ls []ghLabel) map[string]any {
	var nodes []any
	for _, l := range ls {
		nodes = append(nodes, map[string]any{"id": l.ID, "name": l.Name, "description": l.Desc, "color": l.Color})
	}
	return connOf(nodes)
}

func commentConn(cs []ghComment) map[string]any {
	var nodes []any
	for _, c := range cs {
		nodes = append(nodes, map[string]any{
			"id": c.ID, "body": c.Body, "createdAt": c.Created, "url": c.URL,
			"author": userObj(c.Author), "authorAssociation": "NONE",
			"includesCreatedEdit": false, "isMinimized": false, "minimizedReason": nil,
			"reactionGroups": []any{}, "viewerDidAuthor": false,
		})
	}
	return connOf(nodes)
}

func limitSlice(cs []ghComment, args map[string]any) []ghComment {
	last := asInt(args["last"])
	if last > 0 && last < len(cs) {
		return cs[len(cs)-last:]
	}
	first := asInt(args["first"])
	if first > 0 && first < len(cs) {
		return cs[:first]
	}
	return cs
}

func connOf(nodes []any) map[string]any {
	if nodes == nil {
		nodes = []any{}
	}
	return map[string]any{
		"totalCount": len(nodes),
		"nodes":      nodes,
		"pageInfo":   map[string]any{"hasNextPage": false, "endCursor": nil},
	}
}

func projectMap(obj map[string]any, sels []gqlSel, frags map[string]gqlFrag, vars map[string]any) map[string]any {
	if obj == nil {
		return nil
	}
	out := map[string]any{}
	for _, sel := range sels {
		if sel.onType != "" {
			if asString(obj["__typename"]) != sel.onType && sel.onType != "" {
				continue
			}
			for k, v := range projectMap(obj, sel.sels, frags, vars) {
				out[k] = v
			}
			continue
		}
		if sel.fragName != "" {
			fr, ok := frags[sel.fragName]
			if !ok {
				continue
			}
			tn := asString(obj["__typename"])
			if fr.on != "" && tn != "" && tn != fr.on {
				continue
			}
			for k, v := range projectMap(obj, fr.sels, frags, vars) {
				out[k] = v
			}
			continue
		}
		key := sel.name
		if sel.alias != "" {
			key = sel.alias
		}
		args := map[string]any{}
		for k, v := range sel.args {
			args[k] = subst(v, vars)
		}
		var val any
		if fn, ok := obj["$"+sel.name].(func(map[string]any) any); ok {
			val = fn(args)
		} else {
			val = obj[sel.name]
		}
		if len(sel.sels) > 0 {
			val = projectValue(val, sel.sels, frags, vars)
		}
		out[key] = val
	}
	return out
}

func projectValue(v any, sels []gqlSel, frags map[string]gqlFrag, vars map[string]any) any {
	switch n := v.(type) {
	case map[string]any:
		return projectMap(n, sels, frags, vars)
	case []any:
		out := make([]any, 0, len(n))
		for _, el := range n {
			out = append(out, projectValue(el, sels, frags, vars))
		}
		return out
	default:
		return v
	}
}

func subst(v any, vars map[string]any) any {
	switch n := v.(type) {
	case varRef:
		if vars == nil {
			return nil
		}
		return vars[n.name]
	case map[string]any:
		out := map[string]any{}
		for k, child := range n {
			out[k] = subst(child, vars)
		}
		return out
	case []any:
		out := make([]any, len(n))
		for i, child := range n {
			out[i] = subst(child, vars)
		}
		return out
	default:
		return v
	}
}

func asString(v any) string {
	switch n := v.(type) {
	case string:
		return n
	default:
		return ""
	}
}

func asInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	default:
		return 0
	}
}

func stringSet(v any) map[string]bool {
	out := map[string]bool{}
	switch n := v.(type) {
	case []any:
		for _, el := range n {
			if s := asString(el); s != "" {
				out[s] = true
			}
		}
	case string:
		if n != "" {
			out[n] = true
		}
	}
	return out
}
