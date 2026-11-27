package hermes

import (
	"strings"
	"testing"

	"github.com/alex-ht/pinchbench-hermes/internal/cfgyaml"
)

func TestResolveCustomEndpointEnvFallback(t *testing.T) {
	getenv := func(k string) string {
		switch k {
		case "OPENAI_BASE_URL":
			return "http://127.0.0.1:8000/v1"
		case "OPENAI_API_KEY":
			return "sk-test-pinch-secret-do-not-leak"
		case "OPENROUTER_API_KEY":
			return "should-not-be-required"
		default:
			return ""
		}
	}
	ep, err := ResolveEndpoint("custom", "", "", "", getenv)
	if err != nil {
		t.Fatal(err)
	}
	if !ep.Custom || ep.Name != "custom" || ep.BaseURL != "http://127.0.0.1:8000/v1" {
		t.Fatalf("%+v", ep)
	}
	if ep.APIKeyEnv != "OPENAI_API_KEY" || ep.APIKey != "sk-test-pinch-secret-do-not-leak" {
		t.Fatal("key env")
	}
	if err := CheckReady(ep.Provider, ep.BaseURL); err != nil {
		t.Fatal(err)
	}
	// Missing OpenRouter key must not fail the custom preflight.
	if err := CheckReady("custom", ep.BaseURL); err != nil {
		t.Fatal(err)
	}
	if err := CheckReady("custom", ""); err == nil || strings.Contains(err.Error(), "sk-") {
		t.Fatalf("err %v", err)
	}
}

func TestResolveNamedProviderAndFlags(t *testing.T) {
	getenv := mapGetenv(map[string]string{
		"PINCH_BASE_URL": "http://127.0.0.1:9/v1",
		"OPENAI_API_KEY": "from-env-not-used",
	})
	ep, err := ResolveEndpoint("custom:Local_vllm", "http://127.0.0.1:8000/v1", "", "OPENAI_API_KEY", getenv)
	if err != nil {
		t.Fatal(err)
	}
	if ep.Name != "Local_vllm" || ep.Provider != "custom:Local_vllm" {
		t.Fatalf("%+v", ep)
	}
	if ep.BaseURL != "http://127.0.0.1:8000/v1" {
		t.Fatalf("base %s", ep.BaseURL)
	}
	if ep.APIKeyEnv != "OPENAI_API_KEY" || ep.APIKey != "from-env-not-used" {
		t.Fatal("expected env key")
	}
	ep, err = ResolveEndpoint("custom", "", "sk-test-pinch-secret-do-not-leak", "", mapGetenv(nil))
	if err != nil {
		t.Fatal(err)
	}
	if ep.BaseURL != "" {
		t.Fatalf("base %s", ep.BaseURL)
	}
	if ep.APIKeyEnv != "PINCH_API_KEY" || !strings.HasPrefix(ep.APIKey, "sk-test-") {
		t.Fatalf("%+v", ep)
	}
}

func TestResolveRejectsOpenRouterFlagsAndUserinfo(t *testing.T) {
	if _, err := ResolveEndpoint("openrouter", "http://127.0.0.1:8000/v1", "", "", mapGetenv(nil)); err == nil {
		t.Fatal("expected error")
	}
	getenv := mapGetenv(map[string]string{
		"OPENAI_BASE_URL": "http://127.0.0.1:8000/v1",
		"OPENAI_API_KEY":  "sk-test-pinch-secret-do-not-leak",
	})
	ep, err := ResolveEndpoint("openrouter", "", "", "", getenv)
	if err != nil {
		t.Fatal(err)
	}
	if ep.Custom || ep.BaseURL != "" || ep.APIKey != "" {
		t.Fatalf("openrouter picked up custom env: %+v", ep)
	}
	if _, err := ResolveEndpoint("custom", "http://user:sk-test-pinch-secret-do-not-leak@127.0.0.1:8000/v1", "", "", mapGetenv(nil)); err == nil || strings.Contains(err.Error(), "sk-test") {
		t.Fatalf("err %v", err)
	}
}

func TestApplyOverlayBaseURLWithoutWipingKeyEnv(t *testing.T) {
	doc, err := cfgyaml.Parse(`
providers:
  custom:
    base_url: http://127.0.0.1:8000/v1
    api_key_env: LOCAL_VLLM_KEY
    extra_body:
      skip_special_tokens: false
`)
	if err != nil {
		t.Fatal(err)
	}
	ep, err := ResolveEndpoint("custom", "", "", "", mapGetenv(nil))
	if err != nil {
		t.Fatal(err)
	}
	ep, err = ApplyOverlay(ep, doc, mapGetenv(map[string]string{"LOCAL_VLLM_KEY": "sk-test-pinch-secret-do-not-leak"}))
	if err != nil {
		t.Fatal(err)
	}
	if ep.BaseURL != "http://127.0.0.1:8000/v1" || ep.APIKeyEnv != "LOCAL_VLLM_KEY" {
		t.Fatalf("%+v", ep)
	}
	// CLI base URL wins and does not clear the overlay key env when the
	// flag did not set one... ApplyOverlay only fills gaps. A later merge
	// of the CLI URL is covered by the config writer test.
	ep.BaseURL = ""
	ep.APIKeyEnv = "OPENAI_API_KEY"
	ep, err = ApplyOverlay(ep, doc, mapGetenv(nil))
	if err != nil {
		t.Fatal(err)
	}
	if ep.BaseURL != "http://127.0.0.1:8000/v1" || ep.APIKeyEnv != "OPENAI_API_KEY" {
		t.Fatalf("%+v", ep)
	}
}

func TestPINCHBaseURLPreferredOverOpenAI(t *testing.T) {
	getenv := mapGetenv(map[string]string{
		"PINCH_BASE_URL":  "http://127.0.0.1:8000/v1",
		"OPENAI_BASE_URL": "http://127.0.0.1:9/v1",
		"PINCH_API_KEY":   "sk-test-pinch-secret-do-not-leak",
		"OPENAI_API_KEY":  "sk-other-pinch-secret-do-not-use",
	})
	ep, err := ResolveEndpoint("custom:vllm", "", "", "", getenv)
	if err != nil {
		t.Fatal(err)
	}
	if ep.Name != "vllm" || ep.BaseURL != "http://127.0.0.1:8000/v1" || ep.APIKeyEnv != "PINCH_API_KEY" {
		t.Fatalf("%+v", ep)
	}
}

func TestShortAPIKeyRejectedWithoutEcho(t *testing.T) {
	_, err := ResolveEndpoint("custom", "http://127.0.0.1:8000/v1", "short", "", mapGetenv(nil))
	if err == nil || strings.Contains(err.Error(), "short") {
		t.Fatalf("err %v", err)
	}
	_, err = ResolveEndpoint("custom", "http://127.0.0.1:8000/v1", "", "", mapGetenv(map[string]string{
		"OPENAI_API_KEY": "tiny",
	}))
	if err == nil || strings.Contains(err.Error(), "tiny") {
		t.Fatalf("err %v", err)
	}
}

func mapGetenv(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}
