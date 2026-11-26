package runner

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alex-ht/pinchbench-hermes/internal/judge"
	"github.com/alex-ht/pinchbench-hermes/internal/report"
	"github.com/alex-ht/pinchbench-hermes/internal/result"
)

func TestHybridJudgeAndSkip(t *testing.T) {
	var sawModel string
	var sawTemp bool
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if _, ok := body["temperature"]; ok {
			sawTemp = true
		}
		sawModel, _ = body["model"].(string)
		attempts++
		w.Header().Set("Content-Type", "application/json")
		content := `{"scores": {"clarity": 1.0, "coverage": 0.5}, "total": 0.75, "notes": "ok"}`
		if attempts == 1 {
			content = "not json"
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":` + jsonString(content) + `}}],"usage":{"prompt_tokens":3,"completion_tokens":4,"cost":0.01}}`))
	}))
	defer srv.Close()
	t.Setenv("PINCH_JUDGE_BASE_URL", srv.URL)
	t.Setenv("OPENROUTER_API_KEY", "test-key")

	root := t.TempDir()
	suiteDir := filepath.Join(root, "suite")
	writeHybrid(t, suiteDir)
	writeSkipped(t, suiteDir)
	out := filepath.Join(root, "out")
	info, err := Run(context.Background(), Config{
		Model: "google/gemma-4-26b-a4b-it", Provider: "openrouter", SuiteDir: suiteDir,
		OutDir: out, TmpDir: filepath.Join(root, "tmp"), Jobs: 1, Trials: 1,
		ShardCount: 1, HermesBin: fakeBin(t), Python: "python3", SkipPreflight: true,
		JudgeModel: "z-ai/glm-5.3-flash", JudgeProvider: "openrouter", JudgeJobs: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sawTemp {
		t.Fatal("temperature was sent")
	}
	if sawModel != "z-ai/glm-5.3-flash" {
		t.Fatalf("judge model %q", sawModel)
	}
	if info.Summary.Scored != 1 || info.Summary.Skipped != 1 {
		t.Fatalf("%+v", info.Summary)
	}
	trials, err := result.ReadTrials(filepath.Join(out, "trials.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var hybrid, skipped result.Trial
	for _, tr := range trials {
		switch tr.TaskID {
		case "task_mix":
			hybrid = tr
		case "task_skip":
			skipped = tr
		}
	}
	if skipped.Status != "skipped" || skipped.Score != nil || skipped.Reason == "" {
		t.Fatalf("skipped %+v", skipped)
	}
	if hybrid.Status != "scored" || hybrid.AutoScore == nil || hybrid.JudgeScore == nil || hybrid.Score == nil {
		t.Fatalf("hybrid %+v", hybrid)
	}
	// auto is 1.0 (sanity grader), judge total 0.75, weights 0.4/0.6
	want := 1.0*0.4 + 0.75*0.6
	if *hybrid.Score < want-0.01 || *hybrid.Score > want+0.01 {
		t.Fatalf("combined %v want %v", *hybrid.Score, want)
	}
	if _, err := os.Stat(filepath.Join(out, "artifacts", "task_mix__t0", "judge_prompt.txt")); err != nil {
		t.Fatal(err)
	}
	text, err := report.Markdown(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "task_skip") || !strings.Contains(text, "Overall mean") {
		t.Fatalf("report:\n%s", text)
	}
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func writeHybrid(t *testing.T, suiteDir string) {
	t.Helper()
	writeTask(t, suiteDir, "task_mix", `Say "Hello, I'm ready!"`, sanityGrader)
	tomlPath := filepath.Join(suiteDir, "task_mix", "task.toml")
	raw, err := os.ReadFile(tomlPath)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(raw), `grading_type = "automated"`, `grading_type = "hybrid"`, 1)
	text += "\n[weights]\nautomated = 0.4\nllm_judge = 0.6\n"
	if err := os.WriteFile(tomlPath, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	rubric := "# mix\n\n## Expected Behavior\n\nSay hello.\n\n## Grading Criteria\n\n- clarity\n- coverage\n"
	if err := os.WriteFile(filepath.Join(suiteDir, "task_mix", "rubric.md"), []byte(rubric), 0o644); err != nil {
		t.Fatal(err)
	}
	rewriteSuite(t, suiteDir)
}

func writeSkipped(t *testing.T, suiteDir string) {
	t.Helper()
	dir := filepath.Join(suiteDir, "task_skip")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	toml := "id = \"task_skip\"\nname = \"Skip\"\ncategory = \"integrations\"\ngrading_type = \"hybrid\"\ntimeout_seconds = 30\nskip = true\nskip_reason = \"requires gws\"\n\n[[turns]]\nid = \"main\"\nprompt = \"nope\"\n"
	if err := os.WriteFile(filepath.Join(dir, "task.toml"), []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "grader.py"), []byte(sanityGrader), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rubric.md"), []byte("# skip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rewriteSuite(t, suiteDir)
}

func rewriteSuite(t *testing.T, suiteDir string) {
	t.Helper()
	entries, err := os.ReadDir(suiteDir)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	b.WriteString("name = \"mini\"\ndescription = \"test\"\ntasks = [\n")
	for _, e := range entries {
		if e.IsDir() {
			b.WriteString("  \"" + e.Name() + "\",\n")
		}
	}
	b.WriteString("]\n")
	if err := os.WriteFile(filepath.Join(suiteDir, "suite.toml"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestJudgeModelStrings(t *testing.T) {
	c := judge.Client{Config: judge.Config{Provider: "openrouter", BaseURL: "https://openrouter.ai/api/v1", APIKey: "k", Model: "google/gemma-4-26b-a4b-it"}}
	if c.Config.Model != "google/gemma-4-26b-a4b-it" {
		t.Fatal(c.Config.Model)
	}
}
