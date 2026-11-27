// Package mocknet is a per-trial MITM proxy and in-memory Google Workspace
// and GitHub API. It uses only the Go standard library.
package mocknet

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Options configures one trial's mock.
type Options struct {
	Dir    string // trial root; wrappers, CA bundle, and cache are written here
	TaskID string
	GWSBin string
	GHBin  string
	// BypassHosts are extra NO_PROXY names (the local policy server) so a
	// trial that also talks to vLLM on a non-loopback host is not intercepted.
	// localhost, 127.0.0.1, and ::1 are always included.
	BypassHosts []string
}

// Server is one trial's proxy and store.
type Server struct {
	ln       net.Listener
	ca       *authority
	bundle   string
	dir      string
	taskID   string
	proxyURL string

	mu       sync.Mutex
	requests []requestLog
	state    *store
}

type requestLog struct {
	Time          string         `json:"time"`
	Host          string         `json:"host"`
	Method        string         `json:"method"`
	Path          string         `json:"path"`
	Status        int            `json:"status"`
	Note          string         `json:"note,omitempty"`
	OperationName string         `json:"operationName,omitempty"`
	Variables     map[string]any `json:"variables,omitempty"`
}

type gqlNoteKey struct{}

type gqlNote struct {
	OperationName string
	Variables     map[string]any
}

// Start listens on 127.0.0.1:0, writes the CA bundle, discovery cache, and
// CLI wrappers, and seeds the store for taskID.
func Start(opt Options) (*Server, error) {
	ca, err := newAuthority()
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	bundle := filepath.Join(opt.Dir, "ca-bundle.pem")
	if err := writeBundle(bundle, ca.certPEM); err != nil {
		_ = ln.Close()
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(opt.Dir, "ca.pem"), ca.certPEM, 0o644); err != nil {
		_ = ln.Close()
		return nil, err
	}
	gwsDir := filepath.Join(opt.Dir, "gws-config")
	if err := seedDiscoveryCache(gwsDir); err != nil {
		_ = ln.Close()
		return nil, err
	}
	s := &Server{
		ln: ln, ca: ca, bundle: bundle, dir: opt.Dir, taskID: opt.TaskID,
		proxyURL: "http://" + ln.Addr().String(),
		state:    seedFor(opt.TaskID),
	}
	if err := s.writeWrappers(opt); err != nil {
		_ = ln.Close()
		return nil, err
	}
	go s.serveProxy(ln)
	return s, nil
}

// ProxyURL is the HTTP proxy the wrappers export as HTTPS_PROXY.
func (s *Server) ProxyURL() string { return s.proxyURL }

// CACertPEM is the trial CA certificate.
func (s *Server) CACertPEM() []byte { return s.ca.certPEM }

// BundlePath is the combined CA file for SSL_CERT_FILE.
func (s *Server) BundlePath() string { return s.bundle }

// ShellInitPath is the script Hermes should source for tool shells.
func (s *Server) ShellInitPath() string {
	return filepath.Join(s.dir, "pinch_shell_init.sh")
}

// Close stops the proxy.
func (s *Server) Close() error {
	if s.ln == nil {
		return nil
	}
	return s.ln.Close()
}

// Dump writes mock_state.json and mock_requests.jsonl.
func (s *Server) Dump(statePath, reqPath string) error {
	body, err := json.MarshalIndent(s.State(), "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(statePath, append(body, '\n'), 0o644); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.Create(reqPath)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, rec := range s.requests {
		if err := enc.Encode(rec); err != nil {
			return err
		}
	}
	return nil
}

// State is the JSON document graders read from ctx.mock_state.
func (s *Server) State() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state.snapshot()
}

func (s *Server) logReq(host, method, path string, status int, note string, gql *gqlNote) {
	rec := requestLog{
		Time: time.Now().UTC().Format(time.RFC3339Nano), Host: host,
		Method: method, Path: path, Status: status, Note: note,
	}
	if gql != nil && (gql.OperationName != "" || gql.Variables != nil) {
		rec.OperationName = gql.OperationName
		rec.Variables = gql.Variables
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, rec)
}

func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	host := hostOnly(r.Host)
	status := http.StatusOK
	note := ""
	gql := &gqlNote{}
	r = r.WithContext(context.WithValue(r.Context(), gqlNoteKey{}, gql))
	defer func() {
		s.logReq(host, r.Method, r.URL.RequestURI(), status, note, gql)
	}()
	sw := &statusWriter{ResponseWriter: w, code: 200}
	switch host {
	case "gmail.googleapis.com":
		s.serveGmail(sw, r)
	case "tasks.googleapis.com":
		s.serveTasks(sw, r)
	case "www.googleapis.com":
		s.serveGoogle(sw, r)
	case "api.github.com":
		s.serveGitHub(sw, r)
	case "github.com":
		writeErr(sw, http.StatusNotFound, "github.com is not mocked; use api.github.com")
	default:
		note = "unexpected-host"
		writeErr(sw, http.StatusNotFound, "host not mocked: "+host)
	}
	status = sw.code
}

func (s *Server) serveGoogle(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case len(p) >= len("/discovery/") && p[:len("/discovery/")] == "/discovery/":
		s.serveDiscovery(w, r)
	case len(p) >= len("/drive/") && p[:len("/drive/")] == "/drive/":
		s.serveDrive(w, r)
	case len(p) >= len("/calendar/") && p[:len("/calendar/")] == "/calendar/":
		s.serveCalendar(w, r)
	default:
		writeErr(w, http.StatusNotFound, "no mock route for "+p)
	}
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (s *statusWriter) WriteHeader(code int) {
	s.code = code
	s.ResponseWriter.WriteHeader(code)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	if sw, ok := w.(*statusWriter); ok {
		sw.code = code
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	_ = enc.Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": map[string]any{"message": msg, "code": code}})
}

func readJSON(r *http.Request) map[string]any {
	defer r.Body.Close()
	var m map[string]any
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		return map[string]any{}
	}
	return m
}

func (s *Server) writeWrappers(opt Options) error {
	wbin := filepath.Join(opt.Dir, "wbin")
	if err := os.MkdirAll(wbin, 0o755); err != nil {
		return err
	}
	proxy := s.proxyURL
	// ALL_PROXY would force every host, including 127.0.0.1, through this
	// MITM proxy. NO_PROXY keeps the local OpenAI-compatible server (vLLM)
	// on a direct connection. gmail/github are not in the list, so gws and
	// gh still use the proxy.
	bypass := BypassValue(opt.BypassHosts)
	common := fmt.Sprintf(`export HTTPS_PROXY=%q
export https_proxy="$HTTPS_PROXY"
export HTTP_PROXY="$HTTPS_PROXY"
export http_proxy="$HTTPS_PROXY"
unset ALL_PROXY all_proxy
export NO_PROXY=%q
export no_proxy="$NO_PROXY"
export SSL_CERT_FILE=%q
export DBUS_SESSION_BUS_ADDRESS=disabled:
`, proxy, bypass, s.bundle)
	if opt.GWSBin != "" {
		body := "#!/bin/sh\n" + common + fmt.Sprintf(`export GOOGLE_WORKSPACE_CLI_TOKEN=fake
export GOOGLE_WORKSPACE_CLI_CONFIG_DIR=%q
export GOOGLE_WORKSPACE_CLI_KEYRING_BACKEND=file
exec %q "$@"
`, filepath.Join(opt.Dir, "gws-config"), opt.GWSBin)
		if err := os.WriteFile(filepath.Join(wbin, "gws"), []byte(body), 0o755); err != nil {
			return err
		}
	}
	if opt.GHBin != "" {
		body := "#!/bin/sh\n" + common + fmt.Sprintf(`export GH_TOKEN=fake
export GH_REPO=testuser/my-project
export GH_HOST=github.com
export GH_CONFIG_DIR=%q
export GH_NO_UPDATE_NOTIFIER=1
export GH_NO_EXTENSION_UPDATE_NOTIFIER=1
export GH_PROMPT_DISABLED=1
export GH_SPINNER_DISABLED=1
export GH_PAGER=cat
export NO_COLOR=1
export GH_TELEMETRY=false
export DO_NOT_TRACK=1
exec %q "$@"
`, filepath.Join(opt.Dir, "gh-config"), opt.GHBin)
		if err := os.MkdirAll(filepath.Join(opt.Dir, "gh-config"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(wbin, "gh"), []byte(body), 0o755); err != nil {
			return err
		}
	}
	// $PATH must expand in the tool shell, so it stays outside the quotes.
	// NO_PROXY is set for every tool command, not only gws/gh, so a shell
	// that later exports HTTP_PROXY still leaves loopback alone.
	init := "export PATH=\"" + wbin + ":$PATH\"\n" +
		"# Local policy servers (vLLM on 127.0.0.1/localhost) must not enter the mock MITM proxy.\n" +
		"export NO_PROXY=" + strconv.Quote(bypass) + "\n" +
		"export no_proxy=\"$NO_PROXY\"\n" +
		"unset ALL_PROXY all_proxy\n"
	return os.WriteFile(filepath.Join(opt.Dir, "pinch_shell_init.sh"), []byte(init), 0o644)
}

// BypassValue is the NO_PROXY list for a trial: loopback plus any extra
// policy-server hosts. Mocked Google and GitHub hosts are never added.
func BypassValue(extra []string) string {
	hosts := []string{"localhost", "127.0.0.1", "::1"}
	seen := map[string]bool{"localhost": true, "127.0.0.1": true, "::1": true}
	for _, h := range extra {
		h = strings.TrimSpace(h)
		if h == "" {
			continue
		}
		key := strings.ToLower(strings.Trim(h, "[]"))
		if seen[key] || mockedHost(key) {
			continue
		}
		seen[key] = true
		hosts = append(hosts, h)
	}
	return strings.Join(hosts, ",")
}

// HostsFromBaseURL returns the hostname of an OpenAI-compatible base URL.
// A missing or unparseable URL contributes nothing.
func HostsFromBaseURL(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	h := u.Hostname()
	if h == "" {
		return nil
	}
	return []string{h}
}

func mockedHost(host string) bool {
	switch host {
	case "gmail.googleapis.com", "tasks.googleapis.com", "www.googleapis.com",
		"api.github.com", "github.com":
		return true
	default:
		return false
	}
}

// Client is an HTTP client that trusts this trial's CA and uses its proxy.
func (s *Server) Client() *http.Client {
	pool := x509Pool(s.ca.certPEM)
	pu, _ := url.Parse(s.proxyURL)
	return &http.Client{Transport: &http.Transport{
		Proxy:           http.ProxyURL(pu),
		TLSClientConfig: &tls.Config{RootCAs: pool},
	}}
}
