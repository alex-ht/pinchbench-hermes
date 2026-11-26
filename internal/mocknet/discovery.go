package mocknet

import (
	"embed"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed discovery/*.json
var discoveryFS embed.FS

func discoveryBytes(name string) ([]byte, bool) {
	b, err := discoveryFS.ReadFile("discovery/" + name + ".json")
	if err != nil {
		return nil, false
	}
	return b, true
}

// seedDiscoveryCache writes pinned discovery docs with a fresh mtime so gws
// does not refetch them. The mock still serves the same documents.
func seedDiscoveryCache(dir string) error {
	cache := filepath.Join(dir, "cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return err
	}
	now := time.Now()
	for _, name := range []string{"gmail", "drive", "calendar", "tasks"} {
		body, ok := discoveryBytes(name)
		if !ok {
			continue
		}
		ver := map[string]string{"gmail": "v1", "drive": "v3", "calendar": "v3", "tasks": "v1"}[name]
		path := filepath.Join(cache, name+"_"+ver+".json")
		if err := os.WriteFile(path, body, 0o644); err != nil {
			return err
		}
		_ = os.Chtimes(path, now, now)
	}
	return nil
}

func (s *Server) serveDiscovery(w http.ResponseWriter, r *http.Request) {
	// /discovery/v1/apis/<svc>/<ver>/rest
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 6 || parts[0] != "discovery" {
		writeErr(w, http.StatusNotFound, "discovery document not found")
		return
	}
	body, ok := discoveryBytes(parts[3])
	if !ok || parts[4] == "" {
		writeErr(w, http.StatusNotFound, "discovery document not seeded for "+parts[3])
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}
