package hermes

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
)

func TestConfigDisablesUpdateTitleCurator(t *testing.T) {
	dir := t.TempDir()
	if err := writeConfig(dir, 30, 12, ""); err != nil {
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
	if err := writeConfig(dir, 30, 0, script); err != nil {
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
