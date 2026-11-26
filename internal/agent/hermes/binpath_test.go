package hermes

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/alex-ht/pinchbench-hermes/internal/agent"
	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
	"github.com/alex-ht/pinchbench-hermes/internal/task"
)

func TestPathHermesWithDefaultRlimits(t *testing.T) {
	dir := t.TempDir()
	body, err := os.ReadFile(filepath.Join("testdata", "fakehermes.py"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hermes"), body, 0o755); err != nil {
		t.Fatal(err)
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+filepath.Dir(goBin)+":/usr/bin:/bin")
	iso := &isolate.ProcessBackend{Exe: buildPinch(t)}
	ad := &Adapter{
		Iso: iso,
		Opt: Options{
			Bin:      "hermes",
			Model:    "google/gemma-4-26b-a4b-it",
			Provider: "openrouter",
			Limits:   isolate.Limits{AddressSpace: 8 << 30, NoFile: 4096},
		},
	}
	if err := ad.ResolveBin(); err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(ad.Opt.Bin) {
		t.Fatalf("bin %q", ad.Opt.Bin)
	}
	env, err := iso.Prepare(context.Background(), "path-hermes", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tr := &agent.Trial{
		ID: env.ID,
		Task: task.Task{
			ID: "task_sanity", Timeout: 15 * time.Second,
			Turns: []task.Turn{{ID: "main", Prompt: `Say "Hello, I'm ready!"`, Session: "main"}},
		},
		Env: env, Started: time.Now(),
	}
	if err := ad.Prepare(context.Background(), tr); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = ad.Teardown(context.Background(), tr) }()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := ad.RunTurn(ctx, tr, tr.Task.Turns[0], 0, 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome.Class != "completed" {
		t.Fatalf("outcome %+v", res.Outcome)
	}
}

func buildPinch(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "pinch")
	cmd := exec.Command("go", "build", "-o", bin, "github.com/alex-ht/pinchbench-hermes/cmd/pinch")
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build pinch: %v\n%s", err, out)
	}
	return bin
}
