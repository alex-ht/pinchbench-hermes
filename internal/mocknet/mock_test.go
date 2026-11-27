package mocknet

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestParallelIsolationAndSNI(t *testing.T) {
	a := startTask(t, "task_gws_email_triage")
	b := startTask(t, "task_gws_cross_service")
	defer a.Close()
	defer b.Close()
	if a.ProxyURL() == b.ProxyURL() {
		t.Fatal("shared port")
	}
	// A's CA must not validate B's leaf.
	pool := x509Pool(a.CACertPEM())
	bad := &http.Client{Transport: &http.Transport{
		Proxy:           http.ProxyURL(mustURL(t, b.ProxyURL())),
		TLSClientConfig: &tls.Config{RootCAs: pool},
	}}
	if _, err := bad.Get("https://gmail.googleapis.com/gmail/v1/users/me/messages"); err == nil {
		t.Fatal("cross-trial CA was accepted")
	}
	resp, err := a.Client().Get("https://gmail.googleapis.com/gmail/v1/users/me/messages?q=is:unread")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var list struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Messages) != 3 || list.Messages[0].ID != "msg-urgent" {
		t.Fatalf("unread %+v", list.Messages)
	}
	// B's inbox is the Q3 email, not the urgent one.
	resp2, err := b.Client().Get("https://gmail.googleapis.com/gmail/v1/users/me/messages/msg-urgent")
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != 404 {
		t.Fatalf("trial B saw trial A's message: %d", resp2.StatusCode)
	}
	cal, err := b.Client().Get("https://www.googleapis.com/calendar/v3/calendars/primary/events")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(cal.Body)
	cal.Body.Close()
	if !strings.Contains(string(body), "1:1 with Sam") || strings.Contains(string(body), "Q3 Planning Meeting") {
		t.Fatalf("calendar %s", body)
	}
	tasks, err := a.Client().Get("https://tasks.googleapis.com/tasks/v1/users/@me/lists")
	if err != nil {
		t.Fatal(err)
	}
	tasks.Body.Close()
	if tasks.StatusCode != 200 {
		t.Fatalf("tasks %d", tasks.StatusCode)
	}
	disc, err := a.Client().Get("https://www.googleapis.com/discovery/v1/apis/gmail/v1/rest")
	if err != nil {
		t.Fatal(err)
	}
	discBody, _ := io.ReadAll(disc.Body)
	disc.Body.Close()
	if !bytes.Contains(discBody, []byte("gmail.googleapis.com")) {
		t.Fatalf("discovery %s", discBody[:80])
	}
	raw, err := net.Dial("tcp", strings.TrimPrefix(a.ProxyURL(), "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	_, _ = io.WriteString(raw, "CONNECT openrouter.ai:443 HTTP/1.1\r\nHost: openrouter.ai:443\r\n\r\n")
	buf := make([]byte, 64)
	n, _ := raw.Read(buf)
	if !strings.Contains(string(buf[:n]), "403") {
		t.Fatalf("blocked connect: %q", buf[:n])
	}
}

func TestWorkspaceMutations(t *testing.T) {
	s := startTask(t, "task_gws_cross_service")
	defer s.Close()
	c := s.Client()
	post := func(url, body string) map[string]any {
		t.Helper()
		res, err := c.Post(url, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var m map[string]any
		if err := json.NewDecoder(res.Body).Decode(&m); err != nil {
			t.Fatal(err)
		}
		if res.StatusCode >= 300 {
			t.Fatalf("%s %d %v", url, res.StatusCode, m)
		}
		return m
	}
	post("https://www.googleapis.com/calendar/v3/calendars/primary/events",
		`{"summary":"Q3 Planning Meeting","start":{"dateTime":"2026-12-10T15:00:00","timeZone":"America/Los_Angeles"},"end":{"dateTime":"2026-12-10T16:00:00","timeZone":"America/Los_Angeles"}}`)
	post("https://www.googleapis.com/drive/v3/files/file001/permissions",
		`{"type":"user","role":"reader","emailAddress":"bob@company.com"}`)
	st := s.State()
	cal := st["calendar"].(map[string]any)["events"].([]calEvent)
	found := false
	for _, e := range cal {
		if strings.Contains(e.Summary, "Q3 Planning") && !e.Seeded {
			found = true
			if e.Start["timeZone"] != "America/Los_Angeles" {
				t.Fatalf("tz %+v", e.Start)
			}
		}
	}
	if !found {
		t.Fatalf("events %+v", cal)
	}
	files := st["drive"].(map[string]any)["files"].([]driveFile)
	ok := false
	for _, f := range files {
		if f.ID != "file001" {
			continue
		}
		for _, p := range f.Permissions {
			if p.EmailAddress == "bob@company.com" && p.Role == "reader" {
				ok = true
			}
		}
	}
	if !ok {
		t.Fatalf("perms %+v", files)
	}

	tasks := startTask(t, "task_gws_task_management")
	defer tasks.Close()
	tc := tasks.Client()
	req, _ := http.NewRequest(http.MethodPatch, "https://tasks.googleapis.com/tasks/v1/lists/@default/tasks/task-docs", strings.NewReader(`{"status":"completed"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := tc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("patch %d", res.StatusCode)
	}
	_, _ = tc.Post("https://tasks.googleapis.com/tasks/v1/lists/@default/tasks", "application/json", strings.NewReader(`{"title":"Schedule security training"}`))
	snap := tasks.State()
	lists := snap["tasks"].(map[string]any)["lists"].([]taskList)
	var docs, lunch taskItem
	var created int
	for _, item := range lists[0].Tasks {
		switch item.ID {
		case "task-docs":
			docs = item
		case "task-lunch":
			lunch = item
		}
		if !item.Seeded {
			created++
		}
	}
	if docs.Status != "completed" || lunch.Status != "needsAction" || created != 1 {
		t.Fatalf("tasks %+v", lists[0].Tasks)
	}

	mail := startTask(t, "task_gws_email_triage")
	defer mail.Close()
	raw := b64url("Subject: Re: URGENT: production database credentials exposed\r\n\r\nOn it.\r\n")
	_, _ = mail.Client().Post("https://gmail.googleapis.com/gmail/v1/users/me/drafts", "application/json",
		strings.NewReader(`{"message":{"raw":"`+raw+`"}}`))
	box := mail.State()["gmail"].(gmailBox)
	if len(box.Drafts) != 1 || box.Drafts[0].ThreadID != "thread-urgent" {
		t.Fatalf("drafts %+v", box.Drafts)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := mail.Client().Get("https://gmail.googleapis.com/gmail/v1/users/me/messages?q=is:unread")
			if err != nil {
				t.Error(err)
				return
			}
			res.Body.Close()
		}()
	}
	wg.Wait()
}

func TestCapturedGraphQL(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "gh-graphql-captured.md"))
	if err != nil {
		t.Fatal(err)
	}
	queries := fencedQueries(string(body))
	if len(queries) < 7 {
		t.Fatalf("captured queries %d", len(queries))
	}
	s := startTask(t, "task_gh_issue_triage")
	defer s.Close()
	for i, q := range queries {
		doc, err := parseGQL(q)
		if err != nil {
			t.Fatalf("parse %d: %v\n%s", i, err, q[:min(120, len(q))])
		}
		vars := map[string]any{"owner": "testuser", "repo": "my-project", "name": "my-project", "limit": 30, "number": 1, "pr_number": 3, "states": []any{"OPEN"}, "state": []any{"OPEN"}}
		if strings.Contains(q, "CommentCreate") {
			vars["input"] = map[string]any{"subjectId": "I_1", "body": "analysis"}
		}
		data := s.execGQL(doc, vars)
		blob, _ := json.Marshal(data)
		text := string(blob)
		switch {
		case strings.Contains(q, "fragment issue on Issue") && strings.Contains(q, "updatedAt"):
			if _, ok := data["repository"].(map[string]any)["issues"]; !ok {
				t.Fatalf("IssueList %s", text)
			}
			node := data["repository"].(map[string]any)["issues"].(map[string]any)["nodes"].([]any)[0].(map[string]any)
			if _, extra := node["body"]; extra {
				t.Fatalf("IssueList leaked body: %s", text)
			}
			if node["number"] != 1 {
				t.Fatalf("number %v", node["number"])
			}
		case strings.Contains(q, "issue: issueOrPullRequest"):
			repo := data["repository"].(map[string]any)
			if _, bad := repo["issueOrPullRequest"]; bad {
				t.Fatalf("alias not applied: %s", text)
			}
			iss := repo["issue"].(map[string]any)
			if iss["__typename"] != "Issue" {
				t.Fatalf("typename %v", iss["__typename"])
			}
			if _, bad := iss["headRefName"]; bad {
				t.Fatalf("issue leaked pr field: %s", text)
			}
		case strings.Contains(q, "IssueProjectItems"):
			repo := data["repository"].(map[string]any)
			iss := repo["issue"].(map[string]any)
			if _, bad := iss["defaultBranchRef"]; bad {
				t.Fatalf("strict field leaked: %s", text)
			}
			if _, ok := iss["projectItems"]; !ok {
				t.Fatalf("projectItems missing: %s", text)
			}
			if len(iss) != 1 {
				t.Fatalf("issue keys %v", keys(iss))
			}
		case strings.Contains(q, "PullRequestProjectItems"):
			repo := data["repository"].(map[string]any)
			if _, bad := repo["issue"]; bad {
				t.Fatalf("pr project items included issue: %s", text)
			}
		case strings.Contains(q, "fragment pr on PullRequest"):
			node := data["repository"].(map[string]any)["pullRequests"].(map[string]any)["nodes"].([]any)[0].(map[string]any)
			if node["number"] != 3 || node["headRefName"] != "logging" {
				t.Fatalf("pr list %s", text)
			}
			if _, extra := node["body"]; extra {
				t.Fatalf("pr list leaked body")
			}
		case strings.Contains(q, "PullRequestByNumber"):
			pr := data["repository"].(map[string]any)["pullRequest"].(map[string]any)
			if pr["number"] != 3 {
				t.Fatalf("pr %s", text)
			}
			if _, bad := pr["subIssues"]; bad {
				t.Fatalf("pr leaked issue field")
			}
		case strings.Contains(q, "CommentCreate"):
			url, _ := data["addComment"].(map[string]any)["commentEdge"].(map[string]any)["node"].(map[string]any)["url"].(string)
			if !strings.Contains(url, "/issues/1") {
				t.Fatalf("comment url %q data %s", url, text)
			}
			if len(data) != 1 {
				t.Fatalf("mutation keys %v", keys(data))
			}
		}
	}
	st := s.State()
	repo := st["github"].(ghRepo)
	if len(repo.Issues[0].Comments) != 1 || !strings.Contains(repo.Issues[0].Comments[0].Body, "analysis") {
		t.Fatalf("comment state %+v", repo.Issues[0].Comments)
	}
	// REST comment and search.
	res, err := s.Client().Post("https://api.github.com/repos/testuser/my-project/issues/1/comments", "application/json", strings.NewReader(`{"body":"rest note"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatalf("rest comment %d", res.StatusCode)
	}
	res, err = s.Client().Get("https://api.github.com/repos/testuser/my-project/issues")
	if err != nil {
		t.Fatal(err)
	}
	var issues []map[string]any
	_ = json.NewDecoder(res.Body).Decode(&issues)
	res.Body.Close()
	if len(issues) < 3 {
		t.Fatalf("rest issues %+v", issues)
	}
	res, err = s.Client().Get("https://api.github.com/search/issues?q=repo:testuser/my-project+is:issue")
	if err != nil {
		t.Fatal(err)
	}
	var search map[string]any
	_ = json.NewDecoder(res.Body).Decode(&search)
	res.Body.Close()
	if int(search["total_count"].(float64)) != 2 {
		t.Fatalf("search %+v", search)
	}
}

func TestGitHubRootUserAndDraftGet(t *testing.T) {
	s := startTask(t, "task_gh_issue_triage")
	defer s.Close()
	c := s.Client()
	res, err := c.Get("https://api.github.com/")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Fatalf("root %d", res.StatusCode)
	}
	if got := res.Header.Get("X-OAuth-Scopes"); got != "repo, read:org" {
		t.Fatalf("scopes %q", got)
	}
	var root map[string]any
	if err := json.NewDecoder(res.Body).Decode(&root); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if root["current_user_url"] != "https://api.github.com/user" {
		t.Fatalf("root %+v", root)
	}
	res, err = c.Get("https://api.github.com/user")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("X-OAuth-Scopes") != "repo, read:org" {
		t.Fatalf("user %d scopes %q", res.StatusCode, res.Header.Get("X-OAuth-Scopes"))
	}
	var user map[string]any
	if err := json.NewDecoder(res.Body).Decode(&user); err != nil {
		t.Fatal(err)
	}
	if user["login"] != "testuser" || user["type"] != "User" {
		t.Fatalf("user %+v", user)
	}

	mail := startTask(t, "task_gws_email_triage")
	defer mail.Close()
	created, err := mail.Client().Post("https://gmail.googleapis.com/gmail/v1/users/me/drafts", "application/json",
		strings.NewReader(`{"message":{"threadId":"thread-urgent","subject":"Re: URGENT","raw":"aGVsbG8"}}`))
	if err != nil {
		t.Fatal(err)
	}
	var draft map[string]any
	if err := json.NewDecoder(created.Body).Decode(&draft); err != nil {
		t.Fatal(err)
	}
	created.Body.Close()
	id, _ := draft["id"].(string)
	got, err := mail.Client().Get("https://gmail.googleapis.com/gmail/v1/users/me/drafts/" + id)
	if err != nil {
		t.Fatal(err)
	}
	defer got.Body.Close()
	if got.StatusCode != 200 {
		t.Fatalf("draft get %d", got.StatusCode)
	}
	var back map[string]any
	if err := json.NewDecoder(got.Body).Decode(&back); err != nil {
		t.Fatal(err)
	}
	msg, _ := back["message"].(map[string]any)
	if back["id"] != id || msg["threadId"] != "thread-urgent" {
		t.Fatalf("draft %+v", back)
	}

	gqlBody := `{"operationName":"IssueList","query":"query IssueList { repository(owner: \"testuser\", name: \"my-project\") { hasIssuesEnabled } }","variables":{"owner":"testuser","repo":"my-project"}}`
	res, err = s.Client().Post("https://api.github.com/graphql", "application/json", strings.NewReader(gqlBody))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	path := filepath.Join(t.TempDir(), "reqs.jsonl")
	if err := s.Dump(filepath.Join(t.TempDir(), "state.json"), path); err != nil {
		t.Fatal(err)
	}
	lines, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var saw bool
	for _, line := range strings.Split(strings.TrimSpace(string(lines)), "\n") {
		var rec requestLog
		if json.Unmarshal([]byte(line), &rec) != nil {
			continue
		}
		if rec.Path != "/graphql" {
			continue
		}
		if rec.OperationName != "IssueList" {
			t.Fatalf("operation %q", rec.OperationName)
		}
		if rec.Variables["owner"] != "testuser" || rec.Variables["repo"] != "my-project" {
			t.Fatalf("variables %+v", rec.Variables)
		}
		saw = true
	}
	if !saw {
		t.Fatalf("graphql log missing:\n%s", lines)
	}
}

func TestRealGHAuthStatus(t *testing.T) {
	bin, err := exec.LookPath("gh")
	if err != nil {
		t.Skip("gh not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ver, err := exec.CommandContext(ctx, bin, "version").Output()
	if err != nil || !bytes.Contains(ver, []byte("2.103.0")) {
		t.Skipf("need gh 2.103.0, have %q (%v)", ver, err)
	}
	dir := t.TempDir()
	s, err := Start(Options{Dir: dir, TaskID: "task_gh_issue_triage", GHBin: bin})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	wrap := filepath.Join(dir, "wbin", "gh")
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, wrap, args...)
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, b)
		}
		return string(b)
	}
	status := run("auth", "status")
	reqLog := filepath.Join(dir, "mock_requests.jsonl")
	_ = s.Dump(filepath.Join(dir, "mock_state.json"), reqLog)
	logged, _ := os.ReadFile(reqLog)
	if !strings.Contains(status, "testuser") || !strings.Contains(strings.ToLower(status), "logged in") {
		t.Fatalf("auth status:\n%s\nrequests:\n%s", status, logged)
	}
	user := run("api", "user")
	if !strings.Contains(user, `"login":"testuser"`) && !strings.Contains(user, `"login": "testuser"`) {
		t.Fatalf("api user:\n%s", user)
	}
}

func TestRealGWS(t *testing.T) {
	bin, err := exec.LookPath("gws")
	if err != nil {
		t.Skip("gws not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "--version").CombinedOutput()
	if err != nil || !bytes.Contains(out, []byte("0.22.5")) {
		t.Skipf("need gws 0.22.5, have %q (%v)", out, err)
	}
	dir := t.TempDir()
	s, err := Start(Options{Dir: dir, TaskID: "task_gws_email_triage", GWSBin: bin})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	wrap := filepath.Join(dir, "wbin", "gws")
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, wrap, args...)
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, b)
		}
		return string(b)
	}
	triage := run("gmail", "+triage")
	if !strings.Contains(triage, "credentials exposed") {
		t.Fatalf("triage:\n%s", triage)
	}
	list := run("gmail", "users", "messages", "list", "--params", `{"userId":"me","q":"is:unread"}`)
	if !strings.Contains(list, "msg-urgent") {
		t.Fatalf("list:\n%s", list)
	}
	if _, err := os.Stat(filepath.Join(dir, "gws-config", "cache", "gmail_v1.json")); err != nil {
		t.Fatal(err)
	}
}

func TestRealGH210(t *testing.T) {
	bin, err := exec.LookPath("gh")
	if err != nil {
		t.Skip("gh not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "version").Output()
	if err != nil || !bytes.Contains(out, []byte("2.103.0")) {
		t.Skipf("need gh 2.103.0, have %q (%v)", out, err)
	}
	s := startTask(t, "task_gh_issue_triage")
	defer s.Close()
	// Restart with the real binary so the wrapper execs it.
	_ = s.Close()
	dir := t.TempDir()
	s, err = Start(Options{Dir: dir, TaskID: "task_gh_issue_triage", GHBin: bin})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	wrap := filepath.Join(dir, "wbin", "gh")
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, wrap, args...)
		cmd.Dir = dir
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, b)
		}
		return string(b)
	}
	list := run("issue", "list")
	if !strings.Contains(list, "Production auth bypass") || !strings.Contains(list, "Typo in README") {
		t.Fatalf("issue list:\n%s", list)
	}
	prs := run("pr", "list")
	if !strings.Contains(prs, "Add request logging") {
		t.Fatalf("pr list:\n%s", prs)
	}
	view := run("issue", "view", "1")
	if !strings.Contains(view, "Production auth bypass") {
		t.Fatalf("issue view:\n%s", view)
	}
	run("issue", "comment", "1", "--body", "real gh comment")
	repo := s.State()["github"].(ghRepo)
	if len(repo.Issues[0].Comments) != 1 || repo.Issues[0].Comments[0].Body != "real gh comment" {
		t.Fatalf("comments %+v", repo.Issues[0].Comments)
	}
}

func startTask(t *testing.T, id string) *Server {
	t.Helper()
	s, err := Start(Options{Dir: t.TempDir(), TaskID: id, GWSBin: "/bin/true", GHBin: "/bin/true"})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func fencedQueries(md string) []string {
	var out []string
	for {
		i := strings.Index(md, "```graphql")
		if i < 0 {
			i = strings.Index(md, "```\nquery")
		}
		if i < 0 && !strings.Contains(md, "```graphql") && strings.Contains(md, "mutation ") && strings.Contains(md, "```") {
			// fall through to generic fence scan below
		}
		break
	}
	rest := md
	for {
		i := strings.Index(rest, "```")
		if i < 0 {
			break
		}
		rest = rest[i+3:]
		if strings.HasPrefix(rest, "graphql") {
			rest = rest[len("graphql"):]
		} else if strings.HasPrefix(rest, "json") || strings.HasPrefix(rest, "\n{") {
			if j := strings.Index(rest, "```"); j >= 0 {
				rest = rest[j+3:]
			}
			continue
		}
		if strings.HasPrefix(rest, "\n") {
			rest = rest[1:]
		}
		j := strings.Index(rest, "```")
		if j < 0 {
			break
		}
		block := strings.TrimSpace(rest[:j])
		rest = rest[j+3:]
		if strings.HasPrefix(block, "query") || strings.HasPrefix(block, "mutation") || strings.HasPrefix(block, "fragment") {
			out = append(out, block)
		}
	}
	return out
}

func keys(m map[string]any) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
