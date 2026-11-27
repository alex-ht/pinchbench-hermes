package mocknet

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalhostBypassesMockProxy(t *testing.T) {
	dir := t.TempDir()
	s, err := Start(Options{
		Dir: dir, TaskID: "task_gws_email_triage",
		GWSBin: "/bin/true", GHBin: "/bin/true",
		BypassHosts: []string{"vllm.local", "gmail.googleapis.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	initBody, err := os.ReadFile(filepath.Join(dir, "pinch_shell_init.sh"))
	if err != nil {
		t.Fatal(err)
	}
	wrapBody, err := os.ReadFile(filepath.Join(dir, "wbin", "gws"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"shell init", "gws wrapper"} {
		body := string(initBody)
		if name == "gws wrapper" {
			body = string(wrapBody)
		}
		if strings.Contains(body, "unset NO_PROXY") || strings.Contains(body, "unset no_proxy") {
			t.Fatalf("%s clears NO_PROXY:\n%s", name, body)
		}
		for _, host := range []string{"localhost", "127.0.0.1", "::1", "vllm.local"} {
			if !strings.Contains(body, host) {
				t.Fatalf("%s missing %s:\n%s", name, host, body)
			}
		}
		if strings.Contains(body, "gmail.googleapis.com") {
			t.Fatalf("%s put a mocked host on NO_PROXY:\n%s", name, body)
		}
	}
	// The wrapper still points gmail at the MITM proxy.
	if !strings.Contains(string(wrapBody), "HTTPS_PROXY=") || !strings.Contains(string(wrapBody), s.ProxyURL()) {
		t.Fatalf("wrapper lost the mock proxy:\n%s", wrapBody)
	}

	bypass := BypassValue([]string{"vllm.local"})
	t.Setenv("HTTP_PROXY", s.ProxyURL())
	t.Setenv("HTTPS_PROXY", s.ProxyURL())
	t.Setenv("http_proxy", s.ProxyURL())
	t.Setenv("https_proxy", s.ProxyURL())
	t.Setenv("NO_PROXY", bypass)
	t.Setenv("no_proxy", bypass)

	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "vllm-ok")
	}))
	defer local.Close()

	resp, err := http.Get(local.URL + "/v1/chat/completions")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || string(body) != "vllm-ok" {
		t.Fatalf("local vLLM was intercepted: %d %s", resp.StatusCode, body)
	}
	req, err := http.NewRequest(http.MethodGet, "https://gmail.googleapis.com/gmail/v1/users/me/messages", nil)
	if err != nil {
		t.Fatal(err)
	}
	proxyURL, err := http.ProxyFromEnvironment(req)
	if err != nil {
		t.Fatal(err)
	}
	if proxyURL == nil || proxyURL.String() != s.ProxyURL() {
		t.Fatalf("gmail proxy %v, want %s", proxyURL, s.ProxyURL())
	}
	loop, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:8000/v1/chat/completions", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := http.ProxyFromEnvironment(loop)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("127.0.0.1 selected proxy %s", got)
	}
	hostReq, err := http.NewRequest(http.MethodGet, "http://localhost:8000/v1/models", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, err = http.ProxyFromEnvironment(hostReq); err != nil || got != nil {
		t.Fatalf("localhost proxy %v %v", got, err)
	}

	// Even if a client ignores NO_PROXY, the MITM proxy must not tunnel loopback.
	raw, err := net.Dial("tcp", strings.TrimPrefix(s.ProxyURL(), "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	_, _ = io.WriteString(raw, "CONNECT 127.0.0.1:8000 HTTP/1.1\r\nHost: 127.0.0.1:8000\r\n\r\n")
	buf := make([]byte, 64)
	n, _ := raw.Read(buf)
	if !strings.Contains(string(buf[:n]), "403") {
		t.Fatalf("loopback CONNECT was not refused: %q", buf[:n])
	}

	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not installed")
	}
	py := `
import os, urllib.request
assert urllib.request.proxy_bypass("127.0.0.1"), "127.0.0.1 should bypass"
assert urllib.request.proxy_bypass("localhost"), "localhost should bypass"
assert urllib.request.proxy_bypass("::1"), "::1 should bypass"
assert not urllib.request.proxy_bypass("gmail.googleapis.com"), "gmail must use the proxy"
`
	cmd := exec.Command("python3", "-c", py)
	cmd.Env = append(os.Environ(),
		"HTTP_PROXY="+s.ProxyURL(),
		"HTTPS_PROXY="+s.ProxyURL(),
		"http_proxy="+s.ProxyURL(),
		"https_proxy="+s.ProxyURL(),
		"NO_PROXY="+bypass,
		"no_proxy="+bypass,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("python proxy_bypass: %v\n%s", err, out)
	}
}
