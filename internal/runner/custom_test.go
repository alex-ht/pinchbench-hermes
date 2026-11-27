package runner

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alex-ht/pinchbench-hermes/internal/cfgyaml"
	"github.com/alex-ht/pinchbench-hermes/internal/report"
	"github.com/alex-ht/pinchbench-hermes/internal/result"
)

func TestCustomProviderOverlayAndRedaction(t *testing.T) {
	secret := "sk-test-pinch-secret-do-not-leak"
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeTask(t, suiteDir, "task_gws_email_triage", `Say "Hello, I'm ready!" to confirm you can respond.`, sanityGrader)
	// Turn the automated sanity task into a mocked gws trial so shell init
	// and the MITM proxy are both active while the policy server is local.
	tomlPath := filepath.Join(suiteDir, "task_gws_email_triage", "task.toml")
	toml, err := os.ReadFile(tomlPath)
	if err != nil {
		t.Fatal(err)
	}
	// mock belongs on the task, before [[turns]] opens a nested table.
	text := strings.Replace(string(toml), "[[turns]]", "mock = \"gws\"\n\n[[turns]]", 1)
	if err := os.WriteFile(tomlPath, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	overlayPath := filepath.Join(root, "overlay.yaml")
	overlay := []byte(`
# gym overlay
providers:
  custom:
    extra_body:
      chat_template_kwargs: {enable_thinking: true}
      skip_special_tokens: false
compression:
  enabled: false
agent:
  disabled_toolsets: [web, search, x_search, browser, vision, image_gen, video, video_gen, computer_use]
gateway:
  unmanaged_idle_exit_seconds: 20
`)
	if err := os.WriteFile(overlayPath, overlay, 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "out")
	tmp := filepath.Join(root, "tmp")
	var logs bytes.Buffer
	info, err := Run(context.Background(), Config{
		Model:         "local-policy",
		Provider:      "custom",
		BaseURL:       "http://127.0.0.1:8000/v1",
		APIKey:        secret,
		APIKeyEnv:     "OPENAI_API_KEY",
		ConfigOverlay: overlayPath,
		SuiteDir:      suiteDir,
		OutDir:        out,
		TmpDir:        tmp,
		Jobs:          1,
		Trials:        1,
		ShardCount:    1,
		HermesBin:     fakeBin(t),
		GWSBin:        "/bin/true",
		Resume:        false,
		Python:        "python3",
		KeepTmp:       true,
		ExtraEnv:      map[string]string{"FAKE_ECHO_SECRET": "1"},
		Logf: func(format string, args ...any) {
			logs.WriteString(format)
			logs.WriteByte('\n')
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Summary.Scored != 1 || info.Summary.InfraError != 0 {
		t.Fatalf("summary %+v", info.Summary)
	}
	trials, err := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(trials) != 1 || trials[0].Status != "scored" || trials[0].TaskID != "task_gws_email_triage" || trials[0].LeftoverProcesses != 0 {
		t.Fatalf("%+v", trials)
	}
	if trials[0].Score == nil {
		t.Fatal("missing score")
	}
	md, err := report.Markdown(out)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(logs.String(), secret) || strings.Contains(md, secret) {
		t.Fatal("secret leaked into logs or report")
	}
	if err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		if strings.Contains(string(body), secret) {
			t.Errorf("secret leaked into %s", path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var cfgPath string
	var initPath string
	_ = filepath.WalkDir(tmp, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		switch d.Name() {
		case "config.yaml":
			cfgPath = path
		case "pinch_shell_init.sh":
			initPath = path
		}
		return nil
	})
	if cfgPath == "" || initPath == "" {
		t.Fatalf("missing trial files cfg=%s init=%s", cfgPath, initPath)
	}
	doc, err := cfgyaml.LoadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	url, ok := cfgyaml.Lookup(doc, "providers", "custom", "base_url")
	if !ok || url.Str != "http://127.0.0.1:8000/v1" {
		t.Fatalf("base_url %#v", url)
	}
	think, ok := cfgyaml.Lookup(doc, "providers", "custom", "extra_body", "chat_template_kwargs", "enable_thinking")
	if !ok || !think.Bool {
		t.Fatal("extra_body missing")
	}
	idle, _ := cfgyaml.Lookup(doc, "gateway", "unmanaged_idle_exit_seconds")
	if idle.Int != 20 {
		t.Fatalf("idle %#v", idle)
	}
	budget, ok := cfgyaml.Lookup(doc, "agent", "run_budget_seconds")
	if !ok || budget.Int <= 0 {
		t.Fatalf("budget %#v", budget)
	}
	tools, _ := cfgyaml.Lookup(doc, "agent", "disabled_toolsets")
	if len(tools.Seq) != 9 {
		t.Fatalf("tools %d", len(tools.Seq))
	}
	shell, _ := cfgyaml.Lookup(doc, "terminal", "shell_init_files")
	if len(shell.Seq) != 1 || shell.Seq[0].Str != initPath {
		t.Fatalf("shell init %#v want %s", shell, initPath)
	}
	keyEnv, _ := cfgyaml.Lookup(doc, "providers", "custom", "api_key_env")
	if keyEnv.Str != "OPENAI_API_KEY" {
		t.Fatalf("api_key_env %#v", keyEnv)
	}
	initBody, err := os.ReadFile(initPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, host := range []string{"localhost", "127.0.0.1", "::1"} {
		if !strings.Contains(string(initBody), host) {
			t.Fatalf("shell init missing %s:\n%s", host, initBody)
		}
	}
	if strings.Contains(string(initBody), secret) {
		t.Fatal("shell init contains the API key")
	}
}

func TestCustomProviderDoesNotRequireOpenRouter(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("PINCH_BASE_URL", "http://127.0.0.1:8000/v1")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("PINCH_API_KEY", "")
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeMiniSuite(t, suiteDir)
	info, err := Run(context.Background(), Config{
		Model: "local-policy", Provider: "custom",
		SuiteDir: suiteDir, OutDir: filepath.Join(root, "out"),
		TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1, ShardCount: 1,
		HermesBin: fakeBin(t), Resume: false, Python: "python3",
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Summary.Scored != 1 || info.Provider != "custom" {
		t.Fatalf("%+v", info.Summary)
	}
}
