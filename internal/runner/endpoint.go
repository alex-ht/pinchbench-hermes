package runner

import (
	"fmt"
	"os"

	"github.com/alex-ht/pinchbench-hermes/internal/agent/hermes"
	"github.com/alex-ht/pinchbench-hermes/internal/cfgyaml"
	"github.com/alex-ht/pinchbench-hermes/internal/redact"
)

func loadOverlay(path string) (cfgyaml.Value, bool, error) {
	if path == "" {
		return cfgyaml.Value{}, false, nil
	}
	v, err := cfgyaml.LoadFile(path)
	if err != nil {
		return cfgyaml.Value{}, false, err
	}
	if v.Kind != cfgyaml.KindMap {
		return cfgyaml.Value{}, false, fmt.Errorf("config overlay %s must be a map", path)
	}
	return v, true, nil
}

// prepareEndpoint resolves --provider custom against flags, the environment,
// and the overlay. The API key stays in memory for the child environment
// and for redaction. It is not returned in errors.
func prepareEndpoint(cfg Config, overlay cfgyaml.Value, hasOverlay bool) (Config, error) {
	ep, err := hermes.ResolveEndpoint(cfg.Provider, cfg.BaseURL, cfg.APIKey, cfg.APIKeyEnv, os.Getenv)
	if err != nil {
		return cfg, err
	}
	if hasOverlay {
		ep, err = hermes.ApplyOverlay(ep, overlay, os.Getenv)
		if err != nil {
			return cfg, err
		}
	}
	if err := hermes.CheckReady(cfg.Provider, ep.BaseURL); err != nil {
		return cfg, err
	}
	cfg.BaseURL = ep.BaseURL
	cfg.APIKey = ep.APIKey
	cfg.APIKeyEnv = ep.APIKeyEnv
	if ep.Provider != "" {
		cfg.Provider = ep.Provider
	}
	return cfg, nil
}

func (cfg Config) redact(s string) string {
	if cfg.APIKey == "" {
		return s
	}
	return redact.Text(s, cfg.APIKey)
}
