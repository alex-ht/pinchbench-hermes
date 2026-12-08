package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunHelpMentionsCustomFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Main([]string{"run", "-h"}, &stdout, &stderr); code != 2 && code != 0 {
		t.Fatalf("code %d\n%s%s", code, stdout.String(), stderr.String())
	}
	text := stdout.String() + stderr.String()
	for _, flag := range []string{"base-url", "api-key-env", "config-overlay", "api-key", "timeout-scale"} {
		if !strings.Contains(text, flag) {
			t.Fatalf("help missing %s\n%s", flag, text)
		}
	}
}

func TestTimeoutScaleRejectsNonPositive(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Main([]string{"run", "--timeout-scale", "0", "--model", "m", "--suite", t.TempDir()}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("code %d\n%s%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "--timeout-scale") {
		t.Fatalf("stderr %s", stderr.String())
	}
}

func TestCustomRunMissingBaseURLDoesNotLeakKey(t *testing.T) {
	secret := "sk-test-pinch-secret-do-not-leak"
	t.Setenv("PINCH_BASE_URL", "")
	t.Setenv("OPENAI_BASE_URL", "")
	t.Setenv("PINCH_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")
	var stdout, stderr bytes.Buffer
	code := Main([]string{
		"run", "--model", "m", "--suite", t.TempDir(),
		"--provider", "custom",
		"--api-key", secret,
	}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("expected failure")
	}
	blob := stdout.String() + stderr.String()
	if strings.Contains(blob, secret) {
		t.Fatalf("API key leaked:\n%s", blob)
	}
	if !strings.Contains(blob, "base URL") && !strings.Contains(blob, "--base-url") {
		t.Fatalf("stderr %s", blob)
	}
}
