package runner

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/alex-ht/pinchbench-hermes/internal/agent"
	"github.com/alex-ht/pinchbench-hermes/internal/judge"
	"github.com/alex-ht/pinchbench-hermes/internal/task"
	"github.com/alex-ht/pinchbench-hermes/internal/trace"
)

func newJudgeClient(cfg Config) (*judge.Client, error) {
	if strings.TrimSpace(cfg.JudgeModel) == "" {
		return nil, nil
	}
	jc := judge.Config{Model: cfg.JudgeModel, Provider: cfg.JudgeProvider, Timeout: cfg.JudgeTimeout}
	if jc.Provider == "" {
		jc.Provider = strings.ToLower(os.Getenv("PINCH_JUDGE_PROVIDER"))
	}
	if jc.Provider == "" {
		switch {
		case os.Getenv("AZURE_OPENAI_ENDPOINT") != "":
			jc.Provider = "azure"
		default:
			jc.Provider = "openrouter"
		}
	}
	switch jc.Provider {
	case "azure":
		jc.BaseURL = firstNonEmpty(os.Getenv("PINCH_JUDGE_BASE_URL"), os.Getenv("AZURE_OPENAI_ENDPOINT"))
		jc.APIKey = firstNonEmpty(os.Getenv("PINCH_JUDGE_API_KEY"), os.Getenv("AZURE_OPENAI_API_KEY"))
		jc.APIVersion = firstNonEmpty(os.Getenv("PINCH_JUDGE_API_VERSION"), os.Getenv("AZURE_OPENAI_API_VERSION"))
		if jc.BaseURL == "" || jc.APIKey == "" || jc.APIVersion == "" {
			return nil, fmt.Errorf("azure judge requires an endpoint, api key, and api version")
		}
	case "openai":
		jc.BaseURL = firstNonEmpty(os.Getenv("PINCH_JUDGE_BASE_URL"), os.Getenv("OPENAI_BASE_URL"))
		if jc.BaseURL == "" {
			jc.BaseURL = "https://api.openai.com/v1"
		}
		jc.APIKey = firstNonEmpty(os.Getenv("PINCH_JUDGE_API_KEY"), os.Getenv("OPENAI_API_KEY"))
		if jc.APIKey == "" {
			return nil, fmt.Errorf("openai judge requires an api key")
		}
	default:
		jc.Provider = "openrouter"
		jc.BaseURL = os.Getenv("PINCH_JUDGE_BASE_URL")
		if jc.BaseURL == "" {
			jc.BaseURL = "https://openrouter.ai/api/v1"
		}
		jc.APIKey = firstNonEmpty(os.Getenv("PINCH_JUDGE_API_KEY"), os.Getenv("OPENROUTER_API_KEY"))
		if jc.APIKey == "" {
			return nil, fmt.Errorf("openrouter judge requires OPENROUTER_API_KEY or PINCH_JUDGE_API_KEY")
		}
	}
	return &judge.Client{Config: jc}, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func requireJudge(tasks []task.Task, cfg Config) error {
	for _, t := range tasks {
		if t.Skip {
			continue
		}
		if t.GradingType == "llm_judge" || t.GradingType == "hybrid" {
			if strings.TrimSpace(cfg.JudgeModel) == "" {
				return fmt.Errorf("suite includes %s tasks; pass --judge-model (for example z-ai/glm-5.3-flash)", t.GradingType)
			}
		}
	}
	return nil
}

func runJudge(ctx context.Context, cfg Config, client *judge.Client, t task.Task, events []trace.Event, workspace, diffPath, trialRoot string) (float64, map[string]float64, *agent.Usage, error) {
	if client == nil {
		return 0, nil, nil, fmt.Errorf("judge client is nil")
	}
	var prompts []string
	for _, turn := range t.Turns {
		prompts = append(prompts, turn.Prompt)
	}
	rubric, expected := readRubric(t.Dir)
	diff, _ := os.ReadFile(diffPath)
	var fixtures []string
	for _, f := range t.Fixtures {
		fixtures = append(fixtures, f.Dest)
	}
	ws := judge.WorkspaceSection(workspace, fixtures, string(diff))
	prompt := judge.BuildPrompt(t.Name, strings.Join(prompts, "\n\n"), expected, rubric, events, ws)
	_ = os.WriteFile(trialRoot+"/judge_prompt.txt", []byte(prompt), 0o644)
	cache := ""
	if cfg.OutDir != "" {
		cache = cfg.OutDir + "/judge-cache"
	}
	verdict, raw, err := judge.Grade(ctx, *client, cache, prompt)
	_ = os.WriteFile(trialRoot+"/judge_response.txt", []byte(raw), 0o644)
	if err != nil {
		return 0, nil, &verdict.Usage, err
	}
	return verdict.Total, verdict.Scores, &verdict.Usage, nil
}

func readRubric(dir string) (rubric, expected string) {
	body, err := os.ReadFile(dir + "/rubric.md")
	if err != nil {
		return "", ""
	}
	text := string(body)
	rubric = sectionText(text, "LLM Judge Rubric")
	if strings.TrimSpace(rubric) == "" {
		rubric = sectionText(text, "Grading Criteria")
	}
	expected = sectionText(text, "Expected Behavior")
	return rubric, expected
}

func sectionText(body, name string) string {
	header := "## " + name
	i := strings.Index(body, header)
	if i < 0 {
		return ""
	}
	rest := body[i+len(header):]
	if j := strings.Index(rest, "\n## "); j >= 0 {
		rest = rest[:j]
	}
	return strings.TrimSpace(rest)
}

func combineScores(t task.Task, auto, judged *float64) float64 {
	switch t.GradingType {
	case "llm_judge":
		if judged == nil {
			return 0
		}
		return *judged
	case "hybrid":
		wa, wj := t.WeightAuto, t.WeightJudge
		if wa == 0 && wj == 0 {
			wa, wj = 0.5, 0.5
		}
		var a, j float64
		if auto != nil {
			a = *auto
		}
		if judged != nil {
			j = *judged
		}
		return (a*wa + j*wj) / (wa + wj)
	default:
		if auto == nil {
			return 0
		}
		return *auto
	}
}
