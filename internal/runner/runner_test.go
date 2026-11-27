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
	// The prompt change alters the suite hash, so resume requires --force.
	// The infra trial itself is still re-run.
	writeTask(t, suiteDir, "task_boom", `Say "Hello, I'm ready!" now.`, sanityGrader)
	cfg.Force = true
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
	if trials[0].LeftoverProcesses < 1 || len(trials[0].KilledProcesses) == 0 {
		t.Fatalf("expected a named force-kill, got %+v", trials[0])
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

func TestPreflightAbortsOnNoResult(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeMiniSuite(t, suiteDir)
	out := filepath.Join(root, "out")
	_, err := Run(context.Background(), Config{
		Model: "google/gemma-4-26b-a4b-it", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3",
		ExtraEnv: map[string]string{"FAKE_PREFLIGHT_NO_RESULT": "1"},
	})
	if err == nil || !strings.Contains(err.Error(), "preflight failed") || !strings.Contains(err.Error(), "no_result") {
		t.Fatalf("err %v", err)
	}
	_, err = Run(context.Background(), Config{
		Model: "google/gemma-4-26b-a4b-it", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: filepath.Join(root, "out2"), TmpDir: filepath.Join(root, "tmp2"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3", SkipPreflight: true,
		ExtraEnv: map[string]string{"FAKE_PREFLIGHT_NO_RESULT": "1"},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestVersionProbeFailureAborts(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeMiniSuite(t, suiteDir)
	_, err := Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: filepath.Join(root, "out"), TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3",
		ExtraEnv: map[string]string{"FAKE_VERSION_FAIL": "1"},
	})
	if err == nil || !strings.Contains(err.Error(), "version probe") {
		t.Fatalf("err %v", err)
	}
}

func TestWallClockIgnoresResumeGap(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeMiniSuite(t, suiteDir)
	out := filepath.Join(root, "out")
	info, err := Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Resume: true, Python: "python3",
	})
	if err != nil {
		t.Fatal(err)
	}
	first := info.WallClockSeconds
	// Pretend the first run started long ago. Resume must not count the gap.
	saved, err := result.ReadRun(filepath.Join(out, "run.json"))
	if err != nil || saved == nil {
		t.Fatal(err)
	}
	saved.StartedAt = time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339)
	if err := result.WriteRun(filepath.Join(out, "run.json"), *saved); err != nil {
		t.Fatal(err)
	}
	info, err = Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp2"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Resume: true, Python: "python3",
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.WallClockSeconds > first+30 || info.WallClockSeconds < first {
		t.Fatalf("wall %v first %v segments %#v", info.WallClockSeconds, first, info.Segments)
	}
}

func TestCostIncludesPreflightAndBackfill(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeTask(t, suiteDir, "task_cost", `Say "Hello, I'm ready!" PINCH_FAKE_NO_USAGE`, sanityGrader)
	out := filepath.Join(root, "out")
	info, err := Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3",
		ExtraEnv: map[string]string{"FAKE_COST": "0.25"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.PreflightCostUSD < 0.24 || info.PreflightCostUSD > 0.26 {
		t.Fatalf("preflight cost %v", info.PreflightCostUSD)
	}
	trials, _ := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if trials[0].Usage == nil || trials[0].Usage.CostStatus != "unknown" || trials[0].Usage.InputTokens == 0 {
		t.Fatalf("usage %+v", trials[0].Usage)
	}
	if info.CostStatus != "partial" {
		t.Fatalf("cost status %s total %v", info.CostStatus, info.TotalCostUSD)
	}
	if info.TotalCostUSD < 0.24 {
		t.Fatalf("total missing preflight %v", info.TotalCostUSD)
	}
}

func TestPreflightAbortsOnAuth(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeMiniSuite(t, suiteDir)
	out := filepath.Join(root, "out")
	_, err := Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3",
		ExtraEnv: map[string]string{"FAKE_FAIL_AUTH": "1"},
	})
	if err == nil || !strings.Contains(err.Error(), "preflight failed") || !strings.Contains(err.Error(), "http_401") {
		t.Fatalf("err %v", err)
	}
	if !strings.Contains(err.Error(), "aborted before any task turn") {
		t.Fatalf("err %v", err)
	}
	trials, rerr := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if rerr != nil {
		t.Fatal(rerr)
	}
	if len(trials) != 1 || trials[0].TaskID != "task_sanity" || trials[0].Status != "infra_error" || trials[0].Reason != "preflight" || !trials[0].Retryable {
		t.Fatalf("recorded %+v", trials)
	}
	info, err := result.ReadRun(filepath.Join(out, "run.json"))
	if err != nil || info == nil || info.PreflightError == "" {
		t.Fatalf("run.json %#v %v", info, err)
	}
}

func TestGatewayStartIsInfraNotExport(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeTask(t, suiteDir, "task_gw", "PINCH_FAKE_GATEWAY please", sanityGrader)
	out := filepath.Join(root, "out")
	info, err := Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3",
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Summary.InfraError != 1 || info.Summary.AgentFailed != 0 {
		t.Fatalf("%+v", info.Summary)
	}
	trials, _ := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if trials[0].Reason != "gateway_start_failed" || trials[0].Score != nil {
		t.Fatalf("%+v", trials[0])
	}
}

func TestTaskTimeoutIsAgentFailedAndGraded(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeTask(t, suiteDir, "task_slow", "PINCH_FAKE_SLEEP", sanityGrader)
	tomlPath := filepath.Join(suiteDir, "task_slow", "task.toml")
	raw, err := os.ReadFile(tomlPath)
	if err != nil {
		t.Fatal(err)
	}
	raw = []byte(strings.Replace(string(raw), "timeout_seconds = 30", "timeout_seconds = 1", 1))
	if err := os.WriteFile(tomlPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "out")
	info, err := Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Resume: true, Python: "python3",
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Summary.AgentFailed != 1 || info.Summary.InfraError != 0 || info.WallClockSeconds <= 0 {
		t.Fatalf("%+v", info.Summary)
	}
	trials, _ := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if trials[0].Reason != "timeout" || trials[0].Retryable || trials[0].Score == nil || trials[0].LeftoverProcesses != 0 {
		t.Fatalf("%+v", trials[0])
	}
	// agent_failed is kept on resume.
	info, err = Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp2"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Resume: true, Python: "python3",
	})
	if err != nil {
		t.Fatal(err)
	}
	trials, _ = result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if len(trials) != 1 {
		t.Fatalf("timeout was retried: %d lines", len(trials))
	}
}

func TestResumeRejectsModelChange(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeMiniSuite(t, suiteDir)
	out := filepath.Join(root, "out")
	base := Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Resume: true, Python: "python3",
	}
	info, err := Run(context.Background(), base)
	if err != nil {
		t.Fatal(err)
	}
	started := info.StartedAt
	base.Model = "openai/gpt-fake-model"
	base.TmpDir = filepath.Join(root, "tmp2")
	_, err = Run(context.Background(), base)
	if err == nil || !strings.Contains(err.Error(), "refusing to resume") {
		t.Fatalf("err %v", err)
	}
	again, err := result.ReadRun(filepath.Join(out, "run.json"))
	if err != nil || again.Model != "z-ai/glm-5.3-flash" || again.StartedAt != started {
		t.Fatalf("run.json was rewritten: %#v %v", again, err)
	}
	base.Model = "z-ai/glm-5.3-flash"
	base.TmpDir = filepath.Join(root, "tmp3")
	info, err = Run(context.Background(), base)
	if err != nil {
		t.Fatal(err)
	}
	if info.StartedAt != started || len(info.ResumedAt) != 1 {
		t.Fatalf("started %q resumed %#v", info.StartedAt, info.ResumedAt)
	}
}

func TestShortLivedLeftoverIsNotForceKilled(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeMiniSuite(t, suiteDir)
	out := filepath.Join(root, "out")
	info, err := Run(context.Background(), Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3",
		ExtraEnv: map[string]string{
			"FAKE_SPAWN_SLEEPER":   "1",
			"FAKE_IGNORE_STOP":     "1",
			"FAKE_NO_GATEWAY_PID":  "1",
			"FAKE_SLEEPER_SECONDS": "0.2",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	trials, err := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if trials[0].LeftoverProcesses != 0 || len(trials[0].KilledProcesses) != 0 {
		t.Fatalf("short-lived process was force-killed: %+v (scored %d)", trials[0], info.Summary.Scored)
	}
}

func TestInterruptRecordsInfra(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeTask(t, suiteDir, "task_slow", "PINCH_FAKE_SLEEP now", sanityGrader)
	out := filepath.Join(root, "out")
	ready := filepath.Join(root, "ready")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(ready); err == nil {
				cancel()
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
	info, err := Run(ctx, Config{
		Model: "z-ai/glm-5.3-flash", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3",
		ExtraEnv: map[string]string{"FAKE_READY": ready},
	})
	if err != nil && !strings.Contains(err.Error(), "interrupt") {
		// A cancelled run still returns the summary; an error is also fine
		// when the preflight itself was cancelled.
		t.Fatal(err)
	}
	trials, err := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(trials) != 1 || trials[0].Status != "infra_error" || trials[0].Reason != "interrupted" {
		t.Fatalf("info err=%v summary=%+v trials=%+v", err, info.Summary, trials)
	}
}

func TestQueuedTrialsDoNotConsumeTimeout(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	for _, id := range []string{"task_a", "task_b", "task_c"} {
		writeTask(t, suiteDir, id, "PINCH_FAKE_SLEEP_MS=1200", sanityGrader)
		path := filepath.Join(suiteDir, id, "task.toml")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		raw = []byte(strings.Replace(string(raw), "timeout_seconds = 30", "timeout_seconds = 2", 1))
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(root, "out")
	info, err := Run(context.Background(), Config{
		Model: "google/gemma-4-26b-a4b-it", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3", SkipPreflight: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Summary.Scored != 3 || info.Summary.AgentFailed != 0 {
		t.Fatalf("%+v", info.Summary)
	}
	trials, err := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(trials) != 3 {
		t.Fatalf("trials %d", len(trials))
	}
	for _, tr := range trials {
		if tr.Status != "scored" || tr.Reason == "timeout" {
			t.Fatalf("%s %s %s", tr.TaskID, tr.Status, tr.Reason)
		}
	}
}

func TestMissingMockBinarySkipsOnlyThatTask(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeMiniSuite(t, suiteDir)
	writeTask(t, suiteDir, "task_needs_gws", "Say hello", sanityGrader)
	path := filepath.Join(suiteDir, "task_needs_gws", "task.toml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(raw), "[[turns]]", "mock = \"gws\"\n\n[[turns]]", 1)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "out")
	info, err := Run(context.Background(), Config{
		Model: "google/gemma-4-26b-a4b-it", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 2, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3", SkipPreflight: true,
		GWSBin: "/no/such/gws",
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Summary.Scored != 1 || info.Summary.Skipped != 1 {
		t.Fatalf("%+v", info.Summary)
	}
	trials, err := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tr := range trials {
		if tr.TaskID == "task_needs_gws" {
			if tr.Status != "skipped" || !strings.Contains(tr.Reason, "gws binary not found") {
				t.Fatalf("%+v", tr)
			}
		}
	}
}

func TestPreflightTimeoutRecordsTask(t *testing.T) {
	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeMiniSuite(t, suiteDir)
	out := filepath.Join(root, "out")
	info, err := Run(context.Background(), Config{
		Model: "google/gemma-4-26b-a4b-it", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3",
		PreflightTimeout: time.Second,
		ExtraEnv:         map[string]string{"FAKE_PREFLIGHT_SLEEP": "8"},
	})
	if err == nil || !strings.Contains(err.Error(), "preflight failed") || !strings.Contains(err.Error(), "aborted before any task turn") {
		t.Fatalf("err %v", err)
	}
	if info.PreflightError == "" {
		t.Fatal("empty preflight error")
	}
	trials, rerr := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if rerr != nil {
		t.Fatal(rerr)
	}
	if len(trials) != 1 || trials[0].TaskID != "task_sanity" || trials[0].Status != "infra_error" || trials[0].Reason != "preflight" || trials[0].Score != nil {
		t.Fatalf("%+v", trials)
	}
}
