// Package judge is an OpenAI-compatible chat client for a future LLM judge.
//
// M1 does not call it while grading. The client exists so the runner can grow
// a judge without inventing a second HTTP stack. It supports Azure OpenAI and
// OpenRouter (and any other OpenAI-compatible base URL). The model is always
// taken from configuration: there is no built-in default. The request body
// never contains a temperature field.
package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Message is one chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// DefaultTimeout is the judge HTTP client deadline. Reasoning models
// regularly need more than two minutes for one completion.
const DefaultTimeout = 300 * time.Second

// Config is resolved from the environment by FromEnv.
type Config struct {
	Provider   string // azure, openrouter, openai
	BaseURL    string
	APIKey     string
	Model      string
	APIVersion string // Azure only
	Timeout    time.Duration
}

// FromEnv reads judge configuration.
//
// Model: PINCH_JUDGE_MODEL. There is no default.
// Provider selection:
//   - PINCH_JUDGE_PROVIDER if set (azure, openrouter, openai)
//   - else Azure when AZURE_OPENAI_ENDPOINT is set
//   - else OpenRouter when OPENROUTER_API_KEY is set and OPENAI_BASE_URL is not
//   - else a generic OpenAI-compatible endpoint
//
// Keys and base URLs prefer PINCH_JUDGE_API_KEY and PINCH_JUDGE_BASE_URL,
// then the provider's own variables.
func FromEnv() (Config, error) {
	model := strings.TrimSpace(os.Getenv("PINCH_JUDGE_MODEL"))
	if model == "" {
		return Config{}, fmt.Errorf("PINCH_JUDGE_MODEL is required (no default judge model)")
	}
	provider := strings.ToLower(strings.TrimSpace(os.Getenv("PINCH_JUDGE_PROVIDER")))
	if provider == "" {
		switch {
		case os.Getenv("AZURE_OPENAI_ENDPOINT") != "":
			provider = "azure"
		case os.Getenv("OPENAI_BASE_URL") != "":
			provider = "openai"
		case os.Getenv("OPENROUTER_API_KEY") != "":
			provider = "openrouter"
		default:
			provider = "openai"
		}
	}
	cfg := Config{Provider: provider, Model: model}
	switch provider {
	case "azure":
		cfg.BaseURL = firstEnv("PINCH_JUDGE_BASE_URL", "AZURE_OPENAI_ENDPOINT")
		cfg.APIKey = firstEnv("PINCH_JUDGE_API_KEY", "AZURE_OPENAI_API_KEY")
		cfg.APIVersion = firstEnv("PINCH_JUDGE_API_VERSION", "AZURE_OPENAI_API_VERSION")
		if cfg.BaseURL == "" || cfg.APIKey == "" || cfg.APIVersion == "" {
			return Config{}, fmt.Errorf("azure judge requires endpoint, api key, and api version")
		}
	case "openrouter":
		cfg.BaseURL = firstEnv("PINCH_JUDGE_BASE_URL")
		if cfg.BaseURL == "" {
			cfg.BaseURL = "https://openrouter.ai/api/v1"
		}
		cfg.APIKey = firstEnv("PINCH_JUDGE_API_KEY", "OPENROUTER_API_KEY")
		if cfg.APIKey == "" {
			return Config{}, fmt.Errorf("openrouter judge requires an api key")
		}
	case "openai":
		cfg.BaseURL = firstEnv("PINCH_JUDGE_BASE_URL", "OPENAI_BASE_URL")
		if cfg.BaseURL == "" {
			cfg.BaseURL = "https://api.openai.com/v1"
		}
		cfg.APIKey = firstEnv("PINCH_JUDGE_API_KEY", "OPENAI_API_KEY")
		if cfg.APIKey == "" {
			return Config{}, fmt.Errorf("openai judge requires an api key")
		}
	default:
		return Config{}, fmt.Errorf("unknown judge provider %q", provider)
	}
	return cfg, nil
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

// Client posts chat completions.
type Client struct {
	Config Config
	HTTP   *http.Client
}

// Completion is one judge response plus token accounting.
type Completion struct {
	Content          string
	PromptTokens     int
	CompletionTokens int
	CostUSD          float64
	// CostStatus is "estimated" when the provider reported a dollar cost,
	// otherwise "unknown".
	CostStatus string
}

// Complete sends messages and returns the assistant text.
func (c Client) Complete(ctx context.Context, messages []Message) (string, error) {
	got, err := c.CompleteDetail(ctx, messages)
	if err != nil {
		return "", err
	}
	return got.Content, nil
}

// CompleteDetail is Complete plus token and cost fields from the response.
func (c Client) CompleteDetail(ctx context.Context, messages []Message) (Completion, error) {
	if c.Config.Model == "" {
		return Completion{}, fmt.Errorf("judge model is empty")
	}
	httpc := c.HTTP
	if httpc == nil {
		httpc = &http.Client{Timeout: c.httpTimeout()}
	}
	endpoint, headers, err := c.endpoint()
	if err != nil {
		return Completion{}, err
	}
	// Temperature is intentionally absent. Callers cannot set it.
	body := map[string]any{
		"model":    c.Config.Model,
		"messages": messages,
	}
	if c.Config.Provider == "azure" {
		// Azure takes the deployment from the URL, not a model field, but
		// including model is harmless. We still send it for non-Azure only
		// when the endpoint is generic. Azure rejects unknown fields on some
		// API versions, so drop model there.
		delete(body, "model")
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return Completion{}, err
	}
	if bytes.Contains(payload, []byte(`"temperature"`)) {
		return Completion{}, fmt.Errorf("refusing to send temperature")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return Completion{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return Completion{}, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return Completion{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Completion{}, &StatusError{Code: resp.StatusCode, Body: string(respBody)}
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return Completion{}, err
	}
	if len(parsed.Choices) == 0 {
		return Completion{}, fmt.Errorf("judge response has no choices")
	}
	out := Completion{Content: parsed.Choices[0].Message.Content, CostStatus: "unknown"}
	var usage struct {
		PromptTokens     int     `json:"prompt_tokens"`
		CompletionTokens int     `json:"completion_tokens"`
		Cost             float64 `json:"cost"`
		TotalCost        float64 `json:"total_cost"`
	}
	// Re-parse usage from the raw body. Missing usage leaves cost unknown.
	var wrap struct {
		Usage json.RawMessage `json:"usage"`
	}
	if json.Unmarshal(respBody, &wrap) == nil && len(wrap.Usage) > 0 {
		_ = json.Unmarshal(wrap.Usage, &usage)
		out.PromptTokens = usage.PromptTokens
		out.CompletionTokens = usage.CompletionTokens
		switch {
		case usage.Cost > 0:
			out.CostUSD = usage.Cost
			out.CostStatus = "estimated"
		case usage.TotalCost > 0:
			out.CostUSD = usage.TotalCost
			out.CostStatus = "estimated"
		}
	}
	return out, nil
}

func (c Client) endpoint() (string, map[string]string, error) {
	base := strings.TrimRight(c.Config.BaseURL, "/")
	switch c.Config.Provider {
	case "azure":
		u, err := url.Parse(base)
		if err != nil {
			return "", nil, err
		}
		deploy := url.PathEscape(c.Config.Model)
		u.Path = strings.TrimRight(u.Path, "/") + "/openai/deployments/" + deploy + "/chat/completions"
		q := u.Query()
		q.Set("api-version", c.Config.APIVersion)
		u.RawQuery = q.Encode()
		return u.String(), map[string]string{"api-key": c.Config.APIKey}, nil
	default:
		return base + "/chat/completions", map[string]string{
			"Authorization": "Bearer " + c.Config.APIKey,
		}, nil
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func (c Client) httpTimeout() time.Duration {
	if c.Config.Timeout > 0 {
		return c.Config.Timeout
	}
	return DefaultTimeout
}

// StatusError is a non-2xx judge HTTP response.
type StatusError struct {
	Code int
	Body string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("judge http %d: %s", e.Code, truncate(e.Body, 500))
}

// Permanent is true for deterministic request failures: context-length and
// invalid-request 400s, and 413 payload-too-large. Those will not succeed
// on a resume of the same prompt.
func (e *StatusError) Permanent() bool {
	if e == nil {
		return false
	}
	if e.Code == 413 {
		return true
	}
	if e.Code != 400 {
		return false
	}
	return contextLimited(e.Body) || invalidRequest(e.Body)
}

// ClassifyError maps a judge failure onto a trial reason and retry bit.
func ClassifyError(err error) (reason string, retryable bool) {
	var se *StatusError
	if errors.As(err, &se) && se.Permanent() {
		if se.Code == 413 || contextLimited(se.Body) {
			return "judge_context_limit", false
		}
		return "judge_invalid_request", false
	}
	return "judge", true
}

func contextLimited(body string) bool {
	s := strings.ToLower(body)
	for _, p := range []string{
		"context length", "context_length", "maximum context", "context window",
		"too many tokens", "token limit", "prompt is too long", "maximum tokens",
	} {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

func invalidRequest(body string) bool {
	s := strings.ToLower(body)
	return strings.Contains(s, "invalid_request") || strings.Contains(s, "invalid request")
}
