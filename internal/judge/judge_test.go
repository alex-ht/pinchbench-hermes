package judge

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNeverSendsTemperature(t *testing.T) {
	var got map[string]any
	var path, auth, apiKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.String()
		auth = r.Header.Get("Authorization")
		apiKey = r.Header.Get("api-key")
		body, _ := io.ReadAll(r.Body)
		got = map[string]any{}
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("json: %v", err)
		}
		if _, ok := got["temperature"]; ok {
			t.Errorf("temperature was sent: %s", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"score\":1}"}}]}`))
	}))
	defer srv.Close()

	c := Client{Config: Config{
		Provider: "openrouter",
		BaseURL:  srv.URL,
		APIKey:   "test-key",
		Model:    "z-ai/glm-5.3-flash",
	}, HTTP: srv.Client()}
	text, err := c.Complete(context.Background(), []Message{{Role: "user", Content: "grade"}})
	if err != nil {
		t.Fatal(err)
	}
	if text == "" || path != "/chat/completions" {
		t.Fatalf("text %q path %s", text, path)
	}
	if auth != "Bearer test-key" {
		t.Fatalf("auth %q", auth)
	}
	if _, ok := got["temperature"]; ok {
		t.Fatal("temperature present")
	}
	if got["model"] != "z-ai/glm-5.3-flash" {
		t.Fatalf("model %#v", got["model"])
	}

	c.Config.Provider = "azure"
	c.Config.APIVersion = "2024-10-21"
	c.Config.Model = "my-deploy"
	text, err = c.Complete(context.Background(), []Message{{Role: "user", Content: "grade"}})
	if err != nil {
		t.Fatal(err)
	}
	if text == "" {
		t.Fatal("empty azure text")
	}
	if !contains(path, "/openai/deployments/my-deploy/chat/completions") || !contains(path, "api-version=2024-10-21") {
		t.Fatalf("azure path %s", path)
	}
	if apiKey != "test-key" {
		t.Fatalf("api-key %q", apiKey)
	}
	if _, ok := got["model"]; ok {
		t.Fatalf("azure body should not require model field, got %#v", got)
	}
	if _, ok := got["temperature"]; ok {
		t.Fatal("azure temperature")
	}
}

func TestFromEnvRequiresModel(t *testing.T) {
	t.Setenv("PINCH_JUDGE_MODEL", "")
	t.Setenv("OPENROUTER_API_KEY", "x")
	if _, err := FromEnv(); err == nil {
		t.Fatal("expected error")
	}
}

func TestFromEnvOpenRouter(t *testing.T) {
	t.Setenv("PINCH_JUDGE_MODEL", "some-model")
	t.Setenv("PINCH_JUDGE_PROVIDER", "openrouter")
	t.Setenv("OPENROUTER_API_KEY", "abc")
	t.Setenv("PINCH_JUDGE_BASE_URL", "")
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseURL != "https://openrouter.ai/api/v1" || cfg.Model != "some-model" || cfg.APIKey != "abc" {
		t.Fatalf("%#v", cfg)
	}
}

func TestDefaultJudgeTimeout(t *testing.T) {
	if DefaultTimeout != 300*time.Second {
		t.Fatalf("default %s", DefaultTimeout)
	}
	if (Client{}).httpTimeout() != DefaultTimeout {
		t.Fatal((Client{}).httpTimeout())
	}
	c := Client{Config: Config{Timeout: 45 * time.Second}}
	if c.httpTimeout() != 45*time.Second {
		t.Fatal(c.httpTimeout())
	}
}

func TestContextLimitIsPermanent(t *testing.T) {
	err := &StatusError{Code: 400, Body: `{"error":{"message":"maximum context length exceeded","type":"invalid_request_error"}}`}
	reason, retry := ClassifyError(err)
	if reason != "judge_context_limit" || retry {
		t.Fatalf("%s %v", reason, retry)
	}
	reason, retry = ClassifyError(&StatusError{Code: 400, Body: `{"error":{"type":"invalid_request_error","message":"bad schema"}}`})
	if reason != "judge_invalid_request" || retry {
		t.Fatalf("%s %v", reason, retry)
	}
	reason, retry = ClassifyError(&StatusError{Code: 500, Body: "upstream"})
	if reason != "judge" || !retry {
		t.Fatalf("%s %v", reason, retry)
	}
	if !strings.Contains(err.Error(), "judge http 400") {
		t.Fatal(err)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || (len(s) > 0 && (stringIndex(s, sub) >= 0)))
}

func stringIndex(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
