package result

import (
	"fmt"
	"os"
	"path/filepath"
)

// Merge concatenates trials.jsonl files from dirs into out.
// The latest line for each task/trial wins in the summary. Lines stay in
// input order so the merged log is still append-only history.
func Merge(out string, dirs []string) (RunInfo, error) {
	var all []Trial
	var sources []string
	var info RunInfo
	seenHash := map[string]bool{}
	var costParts, preParts []string
	for _, dir := range dirs {
		path := filepath.Join(dir, "trials.jsonl")
		trials, err := ReadTrials(path)
		if err != nil {
			return RunInfo{}, err
		}
		all = append(all, trials...)
		sources = append(sources, dir)
		run, err := ReadRun(filepath.Join(dir, "run.json"))
		if err != nil {
			return RunInfo{}, err
		}
		absorbRun(&info, run, trials, &costParts, &preParts)
		for _, tr := range trials {
			if tr.SuiteHash != "" {
				seenHash[tr.SuiteHash] = true
			}
			if info.Agent.Name == "" {
				info.Agent.Name = tr.Agent
				info.Agent.Version = tr.AgentVersion
				info.Model = tr.Model
				info.Provider = tr.Provider
				info.RunnerVersion = tr.RunnerVersion
				info.SuiteHash = tr.SuiteHash
			}
		}
	}
	if len(seenHash) > 1 {
		info.SuiteHash = "mixed"
	}
	info.CostStatus = mergeStatus(costParts)
	info.PreflightCostStatus = mergeStatus(preParts)
	if err := osWriteMerged(out, all); err != nil {
		return RunInfo{}, err
	}
	info.Sources = sources
	info.Summary = Summarize(all)
	info.FinishedAt = ""
	if err := WriteRun(filepath.Join(out, "run.json"), info); err != nil {
		return RunInfo{}, err
	}
	return info, nil
}

func absorbRun(info *RunInfo, run *RunInfo, trials []Trial, costParts, preParts *[]string) {
	if run == nil {
		total, status, _, _ := RollupCost(trials, nil)
		info.TotalCostUSD += total
		if status != "" {
			*costParts = append(*costParts, status)
		}
		return
	}
	if info.SuiteName == "" {
		info.SuiteName = run.SuiteName
	} else if run.SuiteName != "" && run.SuiteName != info.SuiteName && info.SuiteName != "mixed" {
		info.SuiteName = "mixed"
	}
	if info.SuitePath == "" {
		info.SuitePath = run.SuitePath
	}
	if info.JudgeModel == "" {
		info.JudgeModel = run.JudgeModel
		info.JudgeProvider = run.JudgeProvider
	}
	wall := run.WallClockSeconds
	if wall == 0 {
		wall = segmentSeconds(run.Segments)
	}
	info.WallClockSeconds += wall
	if len(run.Segments) > 0 {
		info.Segments = append(info.Segments, run.Segments...)
	} else if wall > 0 {
		info.Segments = append(info.Segments, Segment{
			StartedAt: run.StartedAt, FinishedAt: run.FinishedAt, Seconds: wall,
		})
	}
	if run.TotalCostUSD != 0 || run.CostStatus != "" {
		info.TotalCostUSD += run.TotalCostUSD
		if run.CostStatus != "" {
			*costParts = append(*costParts, run.CostStatus)
		}
	} else {
		total, status, _, _ := RollupCost(trials, nil)
		info.TotalCostUSD += total
		if status != "" {
			*costParts = append(*costParts, status)
		}
	}
	info.PreflightCostUSD += run.PreflightCostUSD
	if run.PreflightCostStatus != "" {
		*preParts = append(*preParts, run.PreflightCostStatus)
	}
}

func segmentSeconds(segs []Segment) float64 {
	var s float64
	for _, seg := range segs {
		s += seg.Seconds
	}
	return s
}

func mergeStatus(parts []string) string {
	seen := map[string]bool{}
	for _, p := range parts {
		if p != "" {
			seen[p] = true
		}
	}
	if len(seen) == 0 {
		return ""
	}
	if len(seen) == 1 {
		for k := range seen {
			return k
		}
	}
	return "partial"
}

func osWriteMerged(out string, trials []Trial) error {
	path := filepath.Join(out, "trials.jsonl")
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, tr := range trials {
		if err := AppendJSONL(path, tr); err != nil {
			return fmt.Errorf("merge append: %w", err)
		}
	}
	return nil
}
