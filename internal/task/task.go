// Package task loads one benchmark task directory.
package task

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alex-ht/pinchbench-hermes/internal/tomlutil"
)

// Turn is one user prompt. Turns that share a session id resume one agent
// session. NewSession starts a fresh session before the prompt is sent.
type Turn struct {
	ID         string
	Prompt     string
	NewSession bool
	Session    string
}

// Fixture is a file copied into the trial workspace before the agent runs.
type Fixture struct {
	Src  string
	Dest string
}

// PrivateFile is a grader-only file. It is never copied into the workspace.
type PrivateFile struct {
	ID  string
	Src string
}

// Task is one directory of task.toml, grader.py, rubric.md, and fixtures.
type Task struct {
	ID            string
	Name          string
	Category      string
	GradingType   string
	Timeout       time.Duration
	GraderTimeout time.Duration
	MaxTurns      int
	Toolsets      []string
	Capabilities  map[string]bool
	WeightAuto    float64
	WeightJudge   float64
	Skip          bool
	SkipReason    string
	// Mock is "gws" or "gh" when the trial needs the per-trial mock proxy.
	Mock           string
	Turns          []Turn
	Fixtures       []Fixture
	Private        []PrivateFile
	Dir            string
	UpstreamCommit string
}

// Load reads task.toml from dir.
func floatField(m map[string]any, key string) float64 {
	switch n := m[key].(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	default:
		return 0
	}
}

func Load(dir string) (Task, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "task.toml"))
	if err != nil {
		return Task{}, err
	}
	m, err := tomlutil.Decode(string(raw))
	if err != nil {
		return Task{}, fmt.Errorf("%s: %w", dir, err)
	}
	id, err := tomlutil.String(m, "id")
	if err != nil {
		return Task{}, fmt.Errorf("%s: %w", dir, err)
	}
	name, _ := tomlutil.String(m, "name")
	category, _ := tomlutil.String(m, "category")
	grading, err := tomlutil.String(m, "grading_type")
	if err != nil || grading == "" {
		grading = "automated"
	}
	timeoutSec, err := tomlutil.Int(m, "timeout_seconds", 120)
	if err != nil {
		return Task{}, err
	}
	graderSec, err := tomlutil.Int(m, "grader_timeout_seconds", 60)
	if err != nil {
		return Task{}, err
	}
	maxTurns, err := tomlutil.Int(m, "max_turns", 0)
	if err != nil {
		return Task{}, err
	}
	toolsets, err := tomlutil.StringList(m, "toolsets")
	if err != nil {
		return Task{}, err
	}
	commit, _ := tomlutil.String(m, "upstream_commit")
	skip, err := tomlutil.Bool(m, "skip", false)
	if err != nil {
		return Task{}, err
	}
	skipReason, _ := tomlutil.String(m, "skip_reason")
	mockKind, _ := tomlutil.String(m, "mock")
	var weightAuto, weightJudge float64
	if wt, err := tomlutil.Table(m, "weights"); err != nil {
		return Task{}, err
	} else if wt != nil {
		weightAuto = floatField(wt, "automated")
		weightJudge = floatField(wt, "llm_judge")
	}
	caps := map[string]bool{}
	if tbl, err := tomlutil.Table(m, "capabilities"); err != nil {
		return Task{}, err
	} else if tbl != nil {
		for k, v := range tbl {
			b, ok := v.(bool)
			if !ok {
				return Task{}, fmt.Errorf("%s: capabilities.%s is not a bool", id, k)
			}
			caps[k] = b
		}
	}
	turnTables, err := tomlutil.TableList(m, "turns")
	if err != nil {
		return Task{}, err
	}
	var turns []Turn
	for i, tbl := range turnTables {
		prompt, err := tomlutil.String(tbl, "prompt")
		if err != nil {
			return Task{}, fmt.Errorf("%s turn %d: %w", id, i, err)
		}
		prompt = strings.TrimSpace(prompt)
		if prompt == "" {
			return Task{}, fmt.Errorf("%s turn %d: empty prompt", id, i)
		}
		tid, _ := tomlutil.String(tbl, "id")
		if tid == "" {
			tid = fmt.Sprintf("turn-%d", i+1)
		}
		session, _ := tomlutil.String(tbl, "session")
		if session == "" {
			session = "main"
		}
		fresh, err := tomlutil.Bool(tbl, "new_session", false)
		if err != nil {
			return Task{}, err
		}
		turns = append(turns, Turn{ID: tid, Prompt: prompt, NewSession: fresh, Session: session})
	}
	if len(turns) == 0 {
		return Task{}, fmt.Errorf("%s: no turns", id)
	}
	fixTables, err := tomlutil.TableList(m, "fixtures")
	if err != nil {
		return Task{}, err
	}
	var fixtures []Fixture
	for _, tbl := range fixTables {
		src, err := tomlutil.String(tbl, "src")
		if err != nil {
			return Task{}, fmt.Errorf("%s fixture: %w", id, err)
		}
		dest, err := tomlutil.String(tbl, "dest")
		if err != nil {
			return Task{}, fmt.Errorf("%s fixture: %w", id, err)
		}
		fixtures = append(fixtures, Fixture{Src: src, Dest: dest})
	}
	privTables, err := tomlutil.TableList(m, "private_files")
	if err != nil {
		return Task{}, err
	}
	var private []PrivateFile
	for _, tbl := range privTables {
		pid, err := tomlutil.String(tbl, "id")
		if err != nil {
			return Task{}, err
		}
		src, err := tomlutil.String(tbl, "src")
		if err != nil {
			return Task{}, err
		}
		private = append(private, PrivateFile{ID: pid, Src: src})
	}
	if grading != "llm_judge" {
		grader := filepath.Join(dir, "grader.py")
		if _, err := os.Stat(grader); err != nil {
			return Task{}, fmt.Errorf("%s: grader.py: %w", id, err)
		}
	}
	return Task{
		ID:             id,
		Name:           name,
		Category:       category,
		GradingType:    grading,
		Timeout:        time.Duration(timeoutSec) * time.Second,
		GraderTimeout:  time.Duration(graderSec) * time.Second,
		MaxTurns:       maxTurns,
		Toolsets:       toolsets,
		Capabilities:   caps,
		WeightAuto:     weightAuto,
		WeightJudge:    weightJudge,
		Skip:           skip,
		SkipReason:     skipReason,
		Mock:           mockKind,
		Turns:          turns,
		Fixtures:       fixtures,
		Private:        private,
		Dir:            dir,
		UpstreamCommit: commit,
	}, nil
}
