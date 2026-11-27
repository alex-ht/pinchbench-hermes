package cfgyaml

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const gymOverlay = `
# Gym policy server. Comments and inline collections must survive.
providers:
  custom:
    extra_body:
      chat_template_kwargs: {enable_thinking: true}
      skip_special_tokens: false
    # a raw api_key must be strippable and must not win over base_url
    api_key: "sk-test-pinch-secret-do-not-leak"
compression:
  enabled: false
agent:
  disabled_toolsets: [web, search, x_search, browser, vision, image_gen, video, video_gen, computer_use]
gateway:
  unmanaged_idle_exit_seconds: 20
rate: 0.5
note: "keep: this"
`

func TestParseGymOverlay(t *testing.T) {
	v, err := Parse(gymOverlay)
	if err != nil {
		t.Fatal(err)
	}
	body, ok := Lookup(v, "providers", "custom", "extra_body")
	if !ok || body.Kind != KindMap {
		t.Fatalf("extra_body %#v", body)
	}
	kw, ok := Lookup(body, "chat_template_kwargs", "enable_thinking")
	if !ok || kw.Kind != KindBool || !kw.Bool {
		t.Fatalf("enable_thinking %#v", kw)
	}
	skip, ok := body.Get("skip_special_tokens")
	if !ok || skip.Kind != KindBool || skip.Bool {
		t.Fatalf("skip %#v", skip)
	}
	en, ok := Lookup(v, "compression", "enabled")
	if !ok || en.Kind != KindBool || en.Bool {
		t.Fatalf("compression %#v", en)
	}
	tools, ok := Lookup(v, "agent", "disabled_toolsets")
	if !ok || tools.Kind != KindSeq || len(tools.Seq) != 9 {
		t.Fatalf("tools %#v", tools)
	}
	want := []string{"web", "search", "x_search", "browser", "vision", "image_gen", "video", "video_gen", "computer_use"}
	for i, name := range want {
		if tools.Seq[i].Kind != KindString || tools.Seq[i].Str != name {
			t.Fatalf("tool %d %#v", i, tools.Seq[i])
		}
	}
	idle, ok := Lookup(v, "gateway", "unmanaged_idle_exit_seconds")
	if !ok || idle.Kind != KindInt || idle.Int != 20 {
		t.Fatalf("idle %#v", idle)
	}
	rate, ok := v.Get("rate")
	if !ok || rate.Kind != KindFloat || rate.Float != 0.5 {
		t.Fatalf("rate %#v", rate)
	}
	note, ok := v.Get("note")
	if !ok || note.Str != "keep: this" {
		t.Fatalf("note %#v", note)
	}
}

func TestParseJSONOverlay(t *testing.T) {
	src := `{
	  "providers": {
	    "custom": {
	      "extra_body": {"chat_template_kwargs": {"enable_thinking": true}, "skip_special_tokens": false},
	      "base_url": "http://127.0.0.1:8000/v1"
	    }
	  },
	  "compression": {"enabled": false},
	  "gateway": {"unmanaged_idle_exit_seconds": 20}
	}`
	v, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	u, ok := Lookup(v, "providers", "custom", "base_url")
	if !ok || u.Str != "http://127.0.0.1:8000/v1" {
		t.Fatalf("base %#v", u)
	}
	idle, _ := Lookup(v, "gateway", "unmanaged_idle_exit_seconds")
	if idle.Kind != KindInt || idle.Int != 20 {
		t.Fatalf("idle %#v", idle)
	}
}

func TestDeepMergePreservesSiblingKeys(t *testing.T) {
	base, err := Parse(`
gateway:
  unmanaged_idle_exit_seconds: 30
agent:
  run_budget_seconds: 12
terminal:
  shell_init_files:
    - /tmp/pinch_shell_init.sh
providers:
  custom:
    base_url: http://127.0.0.1:8000/v1
`)
	if err != nil {
		t.Fatal(err)
	}
	over, err := Parse(gymOverlay)
	if err != nil {
		t.Fatal(err)
	}
	merged := StripAPIKeys(Merge(base, over))
	// CLI base_url is applied after the overlay, the same order writeConfig uses.
	cli := NewMap()
	custom := NewMap()
	custom.Set("base_url", String("http://127.0.0.1:8000/v1"))
	custom.Set("api_key_env", String("OPENAI_API_KEY"))
	prov := NewMap()
	prov.Set("custom", custom)
	cli.Set("providers", prov)
	merged = Merge(merged, cli)

	if ContainsSecret(merged, "sk-test-pinch-secret-do-not-leak") {
		t.Fatal("api key survived merge")
	}
	idle, _ := Lookup(merged, "gateway", "unmanaged_idle_exit_seconds")
	if idle.Kind != KindInt || idle.Int != 20 {
		t.Fatalf("idle overridden %#v", idle)
	}
	budget, ok := Lookup(merged, "agent", "run_budget_seconds")
	if !ok || budget.Int != 12 {
		t.Fatalf("budget %#v", budget)
	}
	shell, ok := Lookup(merged, "terminal", "shell_init_files")
	if !ok || len(shell.Seq) != 1 || shell.Seq[0].Str != "/tmp/pinch_shell_init.sh" {
		t.Fatalf("shell %#v", shell)
	}
	url, ok := Lookup(merged, "providers", "custom", "base_url")
	if !ok || url.Str != "http://127.0.0.1:8000/v1" {
		t.Fatalf("base_url %#v", url)
	}
	if _, ok := Lookup(merged, "providers", "custom", "extra_body", "chat_template_kwargs", "enable_thinking"); !ok {
		t.Fatal("extra_body was wiped by base_url merge")
	}
	tools, _ := Lookup(merged, "agent", "disabled_toolsets")
	if len(tools.Seq) != 9 || tools.Seq[0].Str != "web" || tools.Seq[8].Str != "computer_use" {
		t.Fatalf("tools %#v", tools)
	}
	text := Emit(merged)
	again, err := Parse(text)
	if err != nil {
		t.Fatalf("reparse %s\n%s", err, text)
	}
	if again.Kind != KindMap {
		t.Fatalf("reparse kind %v\n%s", again.Kind, text)
	}
	if !strings.Contains(text, "unmanaged_idle_exit_seconds: 20") {
		t.Fatalf("emit:\n%s", text)
	}
	if !strings.Contains(text, "run_budget_seconds: 12") {
		t.Fatalf("emit:\n%s", text)
	}
	if !strings.Contains(text, "shell_init_files:") || !strings.Contains(text, "/tmp/pinch_shell_init.sh") {
		t.Fatalf("emit:\n%s", text)
	}
	if strings.Contains(text, "sk-test-pinch-secret-do-not-leak") || strings.Contains(text, "api_key:") {
		t.Fatalf("secret emitted:\n%s", text)
	}
}

func TestLoadJSONFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "overlay.json")
	body := `{"compression":{"enabled":false},"gateway":{"unmanaged_idle_exit_seconds":20}}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	v, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	en, ok := Lookup(v, "compression", "enabled")
	if !ok || en.Kind != KindBool || en.Bool {
		t.Fatalf("%#v", en)
	}
}

func TestCommentsAndMultilineFlow(t *testing.T) {
	v, err := Parse(`
# header
agent: # inline
  disabled_toolsets: [
    web,
    search, # keep
  ]
extra:
  {
    # brace in comment }
    chat_template_kwargs: {enable_thinking: true}
  }
`)
	if err != nil {
		t.Fatal(err)
	}
	tools, ok := Lookup(v, "agent", "disabled_toolsets")
	if !ok || len(tools.Seq) != 2 || tools.Seq[1].Str != "search" {
		t.Fatalf("%#v", tools)
	}
	kw, ok := Lookup(v, "extra", "chat_template_kwargs", "enable_thinking")
	if !ok || !kw.Bool {
		t.Fatalf("%#v", kw)
	}
}
