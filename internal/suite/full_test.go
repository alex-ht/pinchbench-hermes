package suite

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullSuiteCounts(t *testing.T) {
	s, err := Load(filepath.Join(repoRoot(t), "suite", "full"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Tasks) != 147 {
		t.Fatalf("got %d tasks", len(s.Tasks))
	}
	var auto, hybrid, llm, skipped int
	for _, task := range s.Tasks {
		switch task.GradingType {
		case "automated":
			auto++
		case "hybrid":
			hybrid++
			if task.WeightAuto == 0 && task.WeightJudge == 0 {
				// default 50/50 is applied at score time
			}
		case "llm_judge":
			llm++
		default:
			t.Fatalf("%s type %s", task.ID, task.GradingType)
		}
		if task.Category != strings.ToLower(task.Category) {
			t.Fatalf("%s category %q", task.ID, task.Category)
		}
		if task.ID == "task_polymarket_briefing" && task.Category != "research" {
			t.Fatalf("category %q", task.Category)
		}
		if task.Skip {
			skipped++
			if task.SkipReason == "" {
				t.Fatalf("%s skip without reason", task.ID)
			}
		}
		switch task.ID {
		case "task_gws_email_triage", "task_gws_cross_service", "task_gws_task_management":
			if task.Skip || task.Mock != "gws" {
				t.Fatalf("%s mock %q skip %v", task.ID, task.Mock, task.Skip)
			}
		case "task_gh_issue_triage":
			if task.Skip || task.Mock != "gh" {
				t.Fatalf("%s mock %q skip %v", task.ID, task.Mock, task.Skip)
			}
		}
	}
	if auto != 25 || hybrid != 101 || llm != 21 || skipped != 0 {
		t.Fatalf("auto %d hybrid %d llm %d skip %d", auto, hybrid, llm, skipped)
	}
}
