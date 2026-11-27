package redact

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTextAndDir(t *testing.T) {
	secret := "sk-test-pinch-secret-do-not-leak"
	got := Text("error from "+secret+" and again "+secret, secret)
	if strings.Contains(got, secret) || !strings.Contains(got, "[redacted]") {
		t.Fatalf("%q", got)
	}
	// Short tokens are not redacted.
	if Text("latest test", "test") != "latest test" {
		t.Fatal("short secret was redacted")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "trials.jsonl")
	if err := os.WriteFile(path, []byte(`{"error":"`+secret+`"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Dir(dir, secret); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), secret) {
		t.Fatalf("leaked %s", body)
	}
}
