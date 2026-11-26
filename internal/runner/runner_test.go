package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
	"github.com/alex-ht/pinchbench-hermes/internal/result"
	"github.com/alex-ht/pinchbench-hermes/internal/suite"
)

func TestShardOrder(t *testing.T) {
	got := SelectUnits([]string{"a", "b", "c"}, 2, 1, 2)
	want := []string{"a#1", "b#1", "c#1"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v", got)
	}
	i, n, err := ParseShard("2/8")
	if err != nil || i != 2 || n != 8 {
		t.Fatalf("%d %d %v", i, n, err)
	}
	if _, _, err := ParseShard("8/8"); err == nil {
		t.Fatal("expected error")
	}
}

func TestEndToEndFakeHermes(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeMiniSuite(t, suiteDir)
	out := filepath.Join(root, "out")
	bin := fakeBin(t)
	info, err := Run(context.Background(), Config{
		Model:      "z-ai/glm-5.3-flash",
		Provider:   "openrouter",
		SuiteDir:   suiteDir,
		OutDir:     out,
		TmpDir:     filepath.Join(root, "tmp"),
		Jobs:       2,
		Trials:     1,
		ShardCount: 1,
		HermesBin:  bin,
		Resume:     true,
		Python:     "python3",
		Limits:     isolate.Limits{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Summary.Scored != 1 || info.Summary.InfraError != 0 {
		t.Fatalf("summary %+v", info.Summary)
	}
	if info.Summary.MeanScore == nil || *info.Summary.MeanScore != 1 {
		t.Fatalf("mean %+v", info.Summary.MeanScore)
	}
	if info.Agent.Version == "" || !strings.Contains(info.Agent.Version, "fake") {
		t.Fatalf("version %q", info.Agent.Version)
	}
	trials, err := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(trials) != 1 || trials[0].Status != "scored" || trials[0].LeftoverProcesses != 0 {
		t.Fatalf("trials %+v", trials)
	}
	if _, err := os.Stat(filepath.Join(out, "artifacts", "task_sanity__t0", "trace.json")); err != nil {
		t.Fatal(err)
	}
	// Resume must not append another scored line.
	info, err = Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp2"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: bin, Resume: true, Python: "python3",
	})
	if err != nil {
		t.Fatal(err)
	}
	trials, err = result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(trials) != 1 {
		t.Fatalf("resume re-ran: %d lines", len(trials))
	}
}

func TestInfraIsNotZeroAndReruns(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeTask(t, suiteDir, "task_boom", "Say PINCH_FAKE_NO_RESULT please.", sanityGrader)
	out := filepath.Join(root, "out")
	bin := fakeBin(t)
	cfg := Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: bin, Resume: true, Python: "python3",
	}
	info, err := Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if info.Summary.InfraError != 1 || info.Summary.Scored != 0 || info.Summary.MeanScore != nil {
		t.Fatalf("summary %+v", info.Summary)
	}
	trials, _ := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if trials[0].Score != nil || !trials[0].Retryable {
		t.Fatalf("infra recorded a score: %+v", trials[0])
	}
	// Swap the prompt for a success and resume. The infra trial must be re-run.
	writeTask(t, suiteDir, "task_boom", `Say "Hello, I'm ready!" now.`, sanityGrader)
	info, err = Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if info.Summary.Scored != 1 || info.Summary.InfraError != 0 {
		t.Fatalf("after retry %+v", info.Summary)
	}
	trials, _ = result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if len(trials) != 2 {
		t.Fatalf("want 2 lines, got %d", len(trials))
	}
}

func TestSweepLeftover(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeMiniSuite(t, suiteDir)
	out := filepath.Join(root, "out")
	tag := "pinch-sweep-" + filepath.Base(root)
	info, err := Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Resume: false, Python: "python3",
		ExtraEnv: map[string]string{
			"FAKE_SPAWN_SLEEPER":  "1",
			"FAKE_IGNORE_STOP":    "1",
			"FAKE_NO_GATEWAY_PID": "1",
			"FAKE_TAG":            tag,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	trials, err := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if trials[0].LeftoverProcesses < 1 {
		t.Fatalf("expected the sweep to observe a leftover, got %+v", trials[0])
	}
	if n := countEnv(t, "FAKE_TAG="+tag); n != 0 {
		t.Fatalf("sleeper still alive: %d (run leftovers %d)", n, info.Summary.Scored)
	}
}

func TestMerge(t *testing.T) {
	a := t.TempDir()
	b := t.TempDir()
	score := 1.0
	if err := result.AppendJSONL(filepath.Join(a, "trials.jsonl"), result.Trial{
		TaskID: "task_sanity", Trial: 0, Status: "scored", Score: &score, Agent: "hermes", Model: "m", SuiteHash: "h",
	}); err != nil {
		t.Fatal(err)
	}
	if err := result.AppendJSONL(filepath.Join(b, "trials.jsonl"), result.Trial{
		TaskID: "task_files", Trial: 0, Status: "agent_failed", Score: &score, Agent: "hermes", Model: "m", SuiteHash: "h",
	}); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	info, err := result.Merge(out, []string{a, b})
	if err != nil {
		t.Fatal(err)
	}
	if info.Summary.Scored != 1 || info.Summary.AgentFailed != 1 {
		t.Fatalf("%+v", info.Summary)
	}
}

func TestCommittedSuite(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "suite", "automated")
	if _, err := os.Stat(dir); err != nil {
		t.Skip("suite not converted")
	}
	s, err := suite.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Tasks) != 25 {
		t.Fatalf("got %d tasks", len(s.Tasks))
	}
	if s.Tasks[0].ID != "task_sanity" {
		t.Fatalf("first %s", s.Tasks[0].ID)
	}
	if s.Hash == "" {
		t.Fatal("empty hash")
	}
}

func writeMiniSuite(t *testing.T, dir string) {
	t.Helper()
	writeTask(t, dir, "task_sanity", `Say "Hello, I'm ready!" to confirm you can respond.`, sanityGrader)
}

func writeTask(t *testing.T, suiteDir, id, prompt, grader string) {
	t.Helper()
	dir := filepath.Join(suiteDir, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	toml := "id = \"" + id + "\"\nname = \"" + id + "\"\ncategory = \"test\"\ngrading_type = \"automated\"\ntimeout_seconds = 30\ngrader_timeout_seconds = 15\n\n[[turns]]\nid = \"main\"\nprompt = '''\n" + prompt + "\n'''\n"
	if err := os.WriteFile(filepath.Join(dir, "task.toml"), []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "grader.py"), []byte(grader), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rubric.md"), []byte("# "+id+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	suiteToml := "name = \"mini\"\ndescription = \"test\"\ntasks = [\"" + id + "\"]\n"
	// Keep previously registered tasks.
	entries, _ := os.ReadDir(suiteDir)
	var ids []string
	for _, e := range entries {
		if e.IsDir() {
			ids = append(ids, e.Name())
		}
	}
	var b strings.Builder
	b.WriteString("name = \"mini\"\ndescription = \"test\"\ntasks = [\n")
	for _, id := range ids {
		b.WriteString("  \"" + id + "\",\n")
	}
	b.WriteString("]\n")
	_ = suiteToml
	if err := os.WriteFile(filepath.Join(suiteDir, "suite.toml"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

const sanityGrader = `
def grade(transcript, workspace_path, ctx=None):
    for entry in transcript:
        if entry.get("type") == "message":
            message = entry.get("message", {})
            if message.get("role") == "assistant":
                content = message.get("content", [])
                if content:
                    return {"agent_responded": 1.0}
    return {"agent_responded": 0.0}

if __name__ == "__main__":
    import json, sys
    req = json.load(sys.stdin)
    scores = grade(req.get("transcript") or [], req.get("workspace_path") or "", req.get("ctx"))
    json.dump({"ok": True, "scores": scores}, sys.stdout)
`

func fakeBin(t *testing.T) string {
	t.Helper()
	src := filepath.Join(repoRoot(t), "internal", "agent", "hermes", "testdata", "fakehermes.py")
	dest := filepath.Join(t.TempDir(), "fakehermes")
	body, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, body, 0o755); err != nil {
		t.Fatal(err)
	}
	return dest
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func countEnv(t *testing.T, needle string) int {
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
		if strings.Contains(string(blob), needle) {
			n++
		}
	}
	return n
}

func TestGraderTimeoutIsInfra(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeTask(t, suiteDir, "task_slow", `Say "Hello, I'm ready!"`, "import time\ntime.sleep(30)\n")
	tomlPath := filepath.Join(suiteDir, "task_slow", "task.toml")
	raw, err := os.ReadFile(tomlPath)
	if err != nil {
		t.Fatal(err)
	}
	raw = []byte(strings.Replace(string(raw), "grader_timeout_seconds = 15", "grader_timeout_seconds = 1", 1))
	if err := os.WriteFile(tomlPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	// The sleep runs at import time, before grade(). The host must kill it.
	out := filepath.Join(root, "out")
	info, err := Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3",
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Summary.InfraError != 1 || info.Summary.MeanScore != nil {
		t.Fatalf("%+v", info.Summary)
	}
	_ = time.Second
}
