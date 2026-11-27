package hermes

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"unicode"

	"github.com/alex-ht/pinchbench-hermes/internal/cfgyaml"
)

// Endpoint is the OpenAI-compatible server a custom provider should call.
// APIKey is the secret value forwarded only through the environment.
// APIKeyEnv is the variable name written into config.yaml.
type Endpoint struct {
	Custom    bool
	Name      string // providers: map key
	Provider  string // value passed to `hermes chat --provider`
	BaseURL   string
	APIKeyEnv string
	APIKey    string
}

// CustomProviderKey reports the providers: map key for --provider custom
// or custom:<name>. Non-custom providers return ok=false and a nil error.
func CustomProviderKey(provider string) (name string, ok bool, err error) {
	raw := strings.TrimSpace(provider)
	low := strings.ToLower(raw)
	if low == "custom" {
		return "custom", true, nil
	}
	const prefix = "custom:"
	if !strings.HasPrefix(low, prefix) {
		return "", false, nil
	}
	// Keep the user's spelling after the prefix.
	name = strings.TrimSpace(raw[len(prefix):])
	if name == "" {
		return "", true, fmt.Errorf("provider %q needs a name after custom:", provider)
	}
	if !validProviderKey(name) {
		return "", true, fmt.Errorf("provider name %q must be letters, digits, '.', '_' or '-'", name)
	}
	return name, true, nil
}

func validProviderKey(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}

// ResolveEndpoint applies CLI flags and the PINCH_* / OPENAI_* environment
// fallbacks. Overlay values are applied afterwards by ApplyOverlay so a
// CLI --base-url can fill providers.<name> without erasing extra_body.
// getenv may be nil, in which case os.Getenv is used.
func ResolveEndpoint(provider, baseFlag, keyFlag, keyEnvFlag string, getenv func(string) string) (Endpoint, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	name, custom, err := CustomProviderKey(provider)
	if err != nil {
		return Endpoint{}, err
	}
	ep := Endpoint{Custom: custom, Name: name, Provider: strings.TrimSpace(provider)}
	baseFlag = strings.TrimSpace(baseFlag)
	keyEnvFlag = strings.TrimSpace(keyEnvFlag)
	if !custom {
		if baseFlag != "" || keyFlag != "" || keyEnvFlag != "" {
			return Endpoint{}, fmt.Errorf("--base-url, --api-key, and --api-key-env require --provider custom or custom:<name>")
		}
		return ep, nil
	}
	if keyEnvFlag != "" && !validEnvName(keyEnvFlag) {
		return Endpoint{}, fmt.Errorf("--api-key-env %q is not a valid environment variable name", keyEnvFlag)
	}
	if err := validateAPIKey(keyFlag); err != nil {
		return Endpoint{}, err
	}
	switch {
	case baseFlag != "":
		ep.BaseURL = baseFlag
	case strings.TrimSpace(getenv("PINCH_BASE_URL")) != "":
		ep.BaseURL = strings.TrimSpace(getenv("PINCH_BASE_URL"))
	case strings.TrimSpace(getenv("OPENAI_BASE_URL")) != "":
		ep.BaseURL = strings.TrimSpace(getenv("OPENAI_BASE_URL"))
	}
	switch {
	case keyEnvFlag != "":
		ep.APIKeyEnv = keyEnvFlag
		if keyFlag != "" {
			ep.APIKey = keyFlag
		} else {
			ep.APIKey = getenv(keyEnvFlag)
		}
	case keyFlag != "":
		ep.APIKeyEnv = "PINCH_API_KEY"
		ep.APIKey = keyFlag
	case strings.TrimSpace(getenv("PINCH_API_KEY")) != "":
		ep.APIKeyEnv = "PINCH_API_KEY"
		ep.APIKey = getenv("PINCH_API_KEY")
	case strings.TrimSpace(getenv("OPENAI_API_KEY")) != "":
		ep.APIKeyEnv = "OPENAI_API_KEY"
		ep.APIKey = getenv("OPENAI_API_KEY")
	}
	if ep.BaseURL != "" {
		norm, err := NormalizeBaseURL(ep.BaseURL)
		if err != nil {
			return Endpoint{}, err
		}
		ep.BaseURL = norm
	}
	if err := validateAPIKey(ep.APIKey); err != nil {
		return Endpoint{}, err
	}
	return ep, nil
}

// ApplyOverlay fills a missing base URL or api_key_env from the overlay.
// A base URL already chosen by the CLI or the environment is kept, and is
// later merged into providers.<name> without replacing extra_body.
func ApplyOverlay(ep Endpoint, overlay cfgyaml.Value, getenv func(string) string) (Endpoint, error) {
	if !ep.Custom || overlay.Kind != cfgyaml.KindMap {
		return ep, nil
	}
	if getenv == nil {
		getenv = os.Getenv
	}
	if ep.BaseURL == "" {
		if v, ok := cfgyaml.Lookup(overlay, "providers", ep.Name, "base_url"); ok && v.Kind == cfgyaml.KindString {
			norm, err := NormalizeBaseURL(v.Str)
			if err != nil {
				return Endpoint{}, err
			}
			ep.BaseURL = norm
		}
	}
	if ep.APIKeyEnv == "" {
		if v, ok := cfgyaml.Lookup(overlay, "providers", ep.Name, "api_key_env"); ok && v.Kind == cfgyaml.KindString {
			name := strings.TrimSpace(v.Str)
			if name != "" {
				if !validEnvName(name) {
					return Endpoint{}, fmt.Errorf("overlay api_key_env %q is not a valid environment variable name", name)
				}
				ep.APIKeyEnv = name
				if ep.APIKey == "" {
					ep.APIKey = getenv(name)
				}
				if err := validateAPIKey(ep.APIKey); err != nil {
					return Endpoint{}, err
				}
			}
		}
	}
	return ep, nil
}

// NormalizeBaseURL checks that raw is an absolute http(s) URL with no
// embedded userinfo. The returned string is the trimmed URL. Errors do
// not echo the input, which may contain a credential.
func NormalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "\r\n\t ") {
		return "", fmt.Errorf("base URL must be an absolute http(s) URL with no whitespace")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", fmt.Errorf("base URL must be an absolute http(s) URL")
	}
	if u.User != nil {
		return "", fmt.Errorf("base URL must not embed credentials; pass the key with --api-key-env")
	}
	return raw, nil
}

// validateAPIKey rejects values that cannot be redacted safely. An empty
// key is a keyless local server and is allowed. The error does not echo
// the value.
func validateAPIKey(key string) error {
	if key == "" {
		return nil
	}
	if strings.ContainsAny(key, "\r\n\x00") {
		return fmt.Errorf("API key contains a newline or NUL and was rejected")
	}
	if len(key) < 8 {
		return fmt.Errorf("custom provider API key must be at least 8 characters so it can be redacted from logs; omit the key for a keyless server")
	}
	return nil
}

func validEnvName(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		ok := r == '_' || unicode.IsLetter(r) || (i > 0 && unicode.IsDigit(r))
		if !ok {
			return false
		}
	}
	return true
}

// CheckReady is the preflight credential gate for a custom provider. A
// local server does not need OPENROUTER_API_KEY. The API key itself is
// optional (keyless vLLM). The error text never includes the key.
func CheckReady(provider, baseURL string) error {
	_, custom, err := CustomProviderKey(provider)
	if err != nil {
		return err
	}
	if !custom {
		return nil
	}
	if strings.TrimSpace(baseURL) == "" {
		return fmt.Errorf("provider %s requires --base-url or PINCH_BASE_URL or OPENAI_BASE_URL", strings.TrimSpace(provider))
	}
	if _, err := NormalizeBaseURL(baseURL); err != nil {
		return err
	}
	return nil
}
