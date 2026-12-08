package hermes

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alex-ht/pinchbench-hermes/internal/cfgyaml"
	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
)

func TestConfigDisablesUpdateTitleCurator(t *testing.T) {
	dir := t.TempDir()
	if err := writeConfig(dir, configSpec{Idle: 30, Budget: 12}); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	for _, want := range []string{
		"unmanaged_idle_exit_seconds: 30",
		"run_budget_seconds: 12",
		"updates:\n  check: false",
		"title_generation:\n    enabled: false",
		"curator:\n  enabled: false",
		"auto_update_check_hours: 0",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in\n%s", want, text)
		}
	}
	if strings.Contains(text, "shell_init_files") {
		t.Fatalf("shell init leaked into a normal trial:\n%s", text)
	}
}

func TestShellInitOnlyForMockTrials(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "pinch_shell_init.sh")
	if err := writeConfig(dir, configSpec{Idle: 30, ShellInit: script}); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "shell_init_files:") || !strings.Contains(string(body), script) {
		t.Fatalf("config:\n%s", body)
	}
}

func TestOverlayMergeKeepsShellInitAndExtraBody(t *testing.T) {
	secret := "sk-test-pinch-secret-do-not-leak"
	overlay, err := cfgyaml.Parse(`
providers:
  custom:
    extra_body:
      chat_template_kwargs: {enable_thinking: true}
      skip_special_tokens: false
    api_key: "` + secret + `"
compression:
  enabled: false
agent:
  disabled_toolsets: [web, search, x_search, browser, vision, image_gen, video, video_gen, computer_use]
gateway:
  unmanaged_idle_exit_seconds: 20
`)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "pinch_shell_init.sh")
	err = writeConfig(dir, configSpec{
		Idle: 30, Budget: 48, ShellInit: script,
		Provider: "custom", BaseURL: "http://127.0.0.1:8000/v1",
		APIKeyEnv: "OPENAI_API_KEY", APIKey: secret,
		Overlay: overlay, HasOverlay: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if strings.Contains(text, secret) {
		t.Fatalf("secret written to config.yaml:\n%s", text)
	}
	doc, err := cfgyaml.Parse(text)
	if err != nil {
		t.Fatalf("parse %s\n%s", err, text)
	}
	idle, _ := cfgyaml.Lookup(doc, "gateway", "unmanaged_idle_exit_seconds")
	if idle.Kind != cfgyaml.KindInt || idle.Int != 20 {
		t.Fatalf("idle %#v\n%s", idle, text)
	}
	budget, ok := cfgyaml.Lookup(doc, "agent", "run_budget_seconds")
	if !ok || budget.Int != 48 {
		t.Fatalf("budget %#v", budget)
	}
	tools, _ := cfgyaml.Lookup(doc, "agent", "disabled_toolsets")
	if len(tools.Seq) != 9 || tools.Seq[0].Str != "web" || tools.Seq[8].Str != "computer_use" {
		t.Fatalf("tools %#v", tools)
	}
	shell, _ := cfgyaml.Lookup(doc, "terminal", "shell_init_files")
	if len(shell.Seq) != 1 || shell.Seq[0].Str != script {
		t.Fatalf("shell %#v", shell)
	}
	url, _ := cfgyaml.Lookup(doc, "providers", "custom", "base_url")
	if url.Str != "http://127.0.0.1:8000/v1" {
		t.Fatalf("base_url %#v", url)
	}
	envName, _ := cfgyaml.Lookup(doc, "providers", "custom", "api_key_env")
	if envName.Str != "OPENAI_API_KEY" {
		t.Fatalf("api_key_env %#v", envName)
	}
	if _, ok := doc.Map["providers"].Map["custom"].Map["api_key"]; ok {
		t.Fatal("raw api_key field survived")
	}
	think, ok := cfgyaml.Lookup(doc, "providers", "custom", "extra_body", "chat_template_kwargs", "enable_thinking")
	if !ok || !think.Bool {
		t.Fatalf("extra_body lost %#v\n%s", think, text)
	}
	skip, _ := cfgyaml.Lookup(doc, "providers", "custom", "extra_body", "skip_special_tokens")
	if skip.Kind != cfgyaml.KindBool || skip.Bool {
		t.Fatalf("skip %#v", skip)
	}
	comp, _ := cfgyaml.Lookup(doc, "compression", "enabled")
	if comp.Kind != cfgyaml.KindBool || comp.Bool {
		t.Fatalf("compression %#v", comp)
	}
	for _, want := range []string{
		"updates:\n  check: false",
		"title_generation:\n    enabled: false",
		"curator:\n  enabled: false",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q\n%s", want, text)
		}
	}
}

func TestCustomEnvForwardsKeyNotOpenRouter(t *testing.T) {
	secret := "sk-test-pinch-secret-do-not-leak"
	t.Setenv("OPENROUTER_API_KEY", "router-secret-should-stay-out")
	t.Setenv("OPENAI_API_KEY", "parent-value-not-used-here")
	iso := &isolate.ProcessBackend{}
	env, err := iso.Prepare(context.Background(), "env", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ad := &Adapter{Opt: Options{
		Bin: "/opt/venv/bin/hermes", Provider: "custom",
		BaseURL:   "http://127.0.0.1:8000/v1",
		APIKeyEnv: "OPENAI_API_KEY", APIKey: secret,
	}}
	got := ad.environ(env)
	joined := strings.Join(got, "\n")
	if strings.Contains(joined, "OPENROUTER_API_KEY=") {
		t.Fatal("custom provider forwarded OPENROUTER_API_KEY")
	}
	if !strings.Contains(joined, "OPENAI_API_KEY="+secret) {
		t.Fatal("custom key was not forwarded")
	}
	if !strings.Contains(joined, "OPENAI_BASE_URL=http://127.0.0.1:8000/v1") {
		t.Fatal("keyless-server signal missing")
	}
	if !strings.Contains(joined, "NO_PROXY=") || !strings.Contains(joined, "127.0.0.1") || !strings.Contains(joined, "localhost") {
		t.Fatalf("missing loopback bypass:\n%s", joined)
	}
	for _, e := range got {
		if strings.HasPrefix(e, "HTTP_PROXY=") || strings.HasPrefix(e, "HTTPS_PROXY=") || strings.HasPrefix(e, "ALL_PROXY=") {
			t.Fatalf("hermes process got a proxy: %s", e)
		}
	}
}

func TestTrialEnvDisablesDBusAndGh(t *testing.T) {
	iso := &isolate.ProcessBackend{}
	env, err := iso.Prepare(context.Background(), "env", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ad := &Adapter{Opt: Options{Bin: "/opt/venv/bin/hermes", Provider: "openrouter"}}
	got := strings.Join(ad.environ(env), "\n")
	if !strings.Contains(got, "DBUS_SESSION_BUS_ADDRESS=disabled:") {
		t.Fatalf("env:\n%s", got)
	}
	if !strings.Contains(got, env.Root+"/bin:") {
		t.Fatalf("stub bin not first: %s", got)
	}
	stub, err := os.ReadFile(filepath.Join(env.Root, "bin", "gh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stub), "exit 1") {
		t.Fatalf("stub %s", stub)
	}
	st, err := os.Stat(filepath.Join(env.Root, "bin", "gh"))
	if err != nil || st.Mode()&0o111 == 0 {
		t.Fatalf("gh stub not executable: %v", st)
	}
}

func TestVersionProbeSweeps(t *testing.T) {
	iso := &isolate.ProcessBackend{}
	tag := "pinch-ver-" + strings.ReplaceAll(t.TempDir(), "/", "-")
	ad := &Adapter{
		Iso: iso,
		Opt: Options{
			Bin: fakePath(t),
			ExtraEnv: map[string]string{
				"FAKE_VERSION_SPAWN":   "1",
				"FAKE_SLEEPER_SECONDS": "30",
				"FAKE_TAG":             tag,
			},
		},
	}
	ver, err := ad.Version(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ver, "fake") {
		t.Fatalf("version %q", ver)
	}
	if n := countTag(t, tag); n != 0 {
		t.Fatalf("version probe left %d processes", n)
	}
}

func fakePath(t *testing.T) string {
	t.Helper()
	src := filepath.Join("testdata", "fakehermes.py")
	body, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "fakehermes")
	if err := os.WriteFile(dest, body, 0o755); err != nil {
		t.Fatal(err)
	}
	return dest
}

func countTag(t *testing.T, tag string) int {
	t.Helper()
	entries, err := os.ReadDir("/proc")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		blob, err := os.ReadFile(filepath.Join("/proc", e.Name(), "environ"))
		if err != nil {
			continue
		}
		if strings.Contains(string(blob), "FAKE_TAG="+tag) {
			n++
		}
	}
	return n
}
