// Package report renders a markdown summary of a finished run.
package report

import (
	"fmt"
	"sort"
	"strings"

	"github.com/alex-ht/pinchbench-hermes/internal/agent"
	"github.com/alex-ht/pinchbench-hermes/internal/result"
)

// Markdown reads run.json and trials.jsonl and returns a summary.
func Markdown(dir string) (string, error) {
	info, err := result.ReadRun(dir + "/run.json")
	if err != nil {
		return "", err
	}
	if info == nil {
		return "", fmt.Errorf("no run.json in %s", dir)
	}
	trials, err := result.ReadTrials(dir + "/trials.jsonl")
	if err != nil {
		return "", err
	}
	latest := result.Latest(trials)
	var rows []result.Trial
	for _, tr := range latest {
		rows = append(rows, tr)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Category == rows[j].Category {
			return rows[i].TaskID < rows[j].TaskID
		}
		return rows[i].Category < rows[j].Category
	})
	var b strings.Builder
	fmt.Fprintf(&b, "# PinchBench report\n\n")
	fmt.Fprintf(&b, "- Suite: `%s`\n", info.SuiteName)
	fmt.Fprintf(&b, "- Agent: %s %s\n", info.Agent.Name, info.Agent.Version)
	fmt.Fprintf(&b, "- Model: `%s` via %s\n", info.Model, info.Provider)
	if info.JudgeModel != "" {
		fmt.Fprintf(&b, "- Judge: `%s` via %s\n", info.JudgeModel, info.JudgeProvider)
	}
	fmt.Fprintf(&b, "- Wall clock: %.1f s across %d invocation(s)\n", info.WallClockSeconds, len(info.Segments))
	fmt.Fprintf(&b, "- Cost: $%.6f (%s)", info.TotalCostUSD, emptyAs(info.CostStatus, "unknown"))
	fmt.Fprintf(&b, "; preflight $%.6f (%s)\n", info.PreflightCostUSD, emptyAs(info.PreflightCostStatus, "n/a"))
	if info.Summary.MeanScore != nil {
		fmt.Fprintf(&b, "- Overall mean: **%.4f**\n", *info.Summary.MeanScore)
	} else {
		b.WriteString("- Overall mean: n/a\n")
	}
	fmt.Fprintf(&b, "- Status: scored %d, agent_failed %d, infra_error %d, skipped %d\n\n",
		info.Summary.Scored, info.Summary.AgentFailed, info.Summary.InfraError, info.Summary.Skipped)

	b.WriteString("## By category\n\n")
	b.WriteString("| Category | Tasks | Mean |\n| --- | --- | --- |\n")
	type cat struct {
		name   string
		n      int
		sum    float64
		scored int
	}
	order := []string{}
	cats := map[string]*cat{}
	for _, tr := range rows {
		c := cats[tr.Category]
		if c == nil {
			c = &cat{name: tr.Category}
			cats[tr.Category] = c
			order = append(order, tr.Category)
		}
		c.n++
		if tr.Score != nil && tr.Status != agent.StatusInfraError && tr.Status != agent.StatusSkipped {
			c.sum += *tr.Score
			c.scored++
		}
	}
	for _, name := range order {
		c := cats[name]
		mean := "n/a"
		if c.scored > 0 {
			mean = fmt.Sprintf("%.4f", c.sum/float64(c.scored))
		}
		fmt.Fprintf(&b, "| %s | %d | %s |\n", name, c.n, mean)
	}

	b.WriteString("\n## Slowest tasks\n\n")
	slow := append([]result.Trial{}, rows...)
	sort.Slice(slow, func(i, j int) bool { return slow[i].DurationMS > slow[j].DurationMS })
	if len(slow) > 10 {
		slow = slow[:10]
	}
	for _, tr := range slow {
		score := "-"
		if tr.Score != nil {
			score = fmt.Sprintf("%.3f", *tr.Score)
		}
		fmt.Fprintf(&b, "- `%s` %s %.1fs score %s\n", tr.TaskID, tr.Status, float64(tr.DurationMS)/1000, score)
	}

	b.WriteString("\n## Skipped\n\n")
	anySkip := false
	for _, tr := range rows {
		if tr.Status != agent.StatusSkipped {
			continue
		}
		anySkip = true
		fmt.Fprintf(&b, "- `%s`: %s\n", tr.TaskID, tr.Reason)
	}
	if !anySkip {
		b.WriteString("None.\n")
	}
	return b.String(), nil
}

func emptyAs(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}
