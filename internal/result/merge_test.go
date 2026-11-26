package result

import (
	"path/filepath"
	"testing"
)

func TestMergeAggregatesCostClockAndSuite(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "a")
	b := filepath.Join(root, "b")
	scoreA, scoreB := 1.0, 0.5
	if err := writeShard(a, RunInfo{
		SuiteName: "full", SuiteHash: "abc", SuitePath: "suite/full",
		Agent: Agent{Name: "hermes", Version: "fake"}, Model: "m", Provider: "openrouter",
		WallClockSeconds: 10, Segments: []Segment{{StartedAt: "t0", FinishedAt: "t1", Seconds: 10}},
		TotalCostUSD: 0.20, CostStatus: "complete",
		PreflightCostUSD: 0.01, PreflightCostStatus: "estimated",
		JudgeModel: "z-ai/glm-5.3-flash",
	}, []Trial{{TaskID: "task_a", Trial: 0, Status: "scored", Score: &scoreA, SuiteHash: "abc", Agent: "hermes"}}); err != nil {
		t.Fatal(err)
	}
	if err := writeShard(b, RunInfo{
		SuiteName: "full", SuiteHash: "abc",
		Agent: Agent{Name: "hermes", Version: "fake"}, Model: "m", Provider: "openrouter",
		WallClockSeconds: 4, Segments: []Segment{{StartedAt: "t2", FinishedAt: "t3", Seconds: 4}},
		TotalCostUSD: 0.30, CostStatus: "unknown",
		PreflightCostUSD: 0.02, PreflightCostStatus: "unknown",
	}, []Trial{{TaskID: "task_b", Trial: 0, Status: "scored", Score: &scoreB, SuiteHash: "abc", Agent: "hermes"}}); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "merged")
	info, err := Merge(out, []string{a, b})
	if err != nil {
		t.Fatal(err)
	}
	if info.SuiteName != "full" {
		t.Fatalf("suite %q", info.SuiteName)
	}
	if info.WallClockSeconds != 14 || len(info.Segments) != 2 {
		t.Fatalf("wall %v segments %#v", info.WallClockSeconds, info.Segments)
	}
	if info.TotalCostUSD < 0.49 || info.TotalCostUSD > 0.51 {
		t.Fatalf("cost %v", info.TotalCostUSD)
	}
	if info.PreflightCostUSD < 0.029 || info.PreflightCostUSD > 0.031 {
		t.Fatalf("preflight %v", info.PreflightCostUSD)
	}
	if info.CostStatus != "partial" {
		t.Fatalf("cost status %q", info.CostStatus)
	}
	if info.PreflightCostStatus != "partial" {
		t.Fatalf("preflight status %q", info.PreflightCostStatus)
	}
	if info.Summary.Scored != 2 || info.Summary.MeanScore == nil {
		t.Fatalf("%+v", info.Summary)
	}
	loaded, err := ReadRun(filepath.Join(out, "run.json"))
	if err != nil || loaded == nil || loaded.WallClockSeconds != 14 || loaded.SuiteName != "full" {
		t.Fatalf("%#v %v", loaded, err)
	}
}

func writeShard(dir string, info RunInfo, trials []Trial) error {
	if err := WriteRun(filepath.Join(dir, "run.json"), info); err != nil {
		return err
	}
	for _, tr := range trials {
		if err := AppendJSONL(filepath.Join(dir, "trials.jsonl"), tr); err != nil {
			return err
		}
	}
	return nil
}
