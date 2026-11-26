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
	for _, dir := range dirs {
		path := filepath.Join(dir, "trials.jsonl")
		trials, err := ReadTrials(path)
		if err != nil {
			return RunInfo{}, err
		}
		all = append(all, trials...)
		sources = append(sources, dir)
		runPath := filepath.Join(dir, "run.json")
		// run.json is optional; the lines carry suite hash and agent identity.
		_ = runPath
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
