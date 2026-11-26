// Package grade runs a task grader as a python3 -I subprocess.
//
// The grader speaks JSON on stdin/stdout and is killed when it exceeds its
// timeout. A crash, timeout, or malformed response is an infrastructure
// failure: the host does not invent a score of zero.
package grade

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Request is the document written to the grader's stdin.
type Request struct {
	Transcript    any            `json:"transcript"`
	WorkspacePath string         `json:"workspace_path"`
	Ctx           map[string]any `json:"ctx"`
}

// Result is a successful grader response.
type Result struct {
	Scores map[string]float64
	Score  float64
	Notes  string
	Stdout string
	Stderr string
}

// Failure is an infrastructure failure of the grader itself.
type Failure struct {
	Reason string
	Stdout string
	Stderr string
	Err    error
}

func (f *Failure) Error() string {
	if f.Err != nil {
		return f.Reason + ": " + f.Err.Error()
	}
	return f.Reason
}

// Run executes grader.py with a clean argv: python3 -I -B <grader>.
func Run(ctx context.Context, python, graderPath, workspace string, transcript any, gctx map[string]any, timeout time.Duration) (Result, error) {
	if python == "" {
		python = "python3"
	}
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	graderPath, err := filepath.Abs(graderPath)
	if err != nil {
		return Result{}, &Failure{Reason: "grader_path", Err: err}
	}
	req := Request{Transcript: transcript, WorkspacePath: workspace, Ctx: gctx}
	body, err := json.Marshal(req)
	if err != nil {
		return Result{}, &Failure{Reason: "grader_request", Err: err}
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(cctx, python, "-I", "-B", graderPath)
	cmd.Stdin = bytes.NewReader(body)
	cmd.Dir = filepath.Dir(graderPath)
	// Isolated mode already drops PYTHONPATH and user site. Keep the rest
	// of the environment so the interpreter can find the stdlib.
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	outStr := stdout.String()
	errStr := stderr.String()
	if cctx.Err() == context.DeadlineExceeded {
		return Result{}, &Failure{Reason: "grader_timeout", Stdout: outStr, Stderr: errStr, Err: cctx.Err()}
	}
	if err != nil {
		return Result{}, &Failure{Reason: "grader_exit", Stdout: outStr, Stderr: errStr, Err: err}
	}
	var parsed struct {
		OK     bool           `json:"ok"`
		Scores map[string]any `json:"scores"`
		Notes  string         `json:"notes"`
		Error  string         `json:"error"`
	}
	if jerr := json.Unmarshal(stdout.Bytes(), &parsed); jerr != nil {
		return Result{}, &Failure{Reason: "grader_output", Stdout: outStr, Stderr: errStr, Err: jerr}
	}
	if !parsed.OK {
		msg := parsed.Error
		if msg == "" {
			msg = "grader reported ok=false"
		}
		return Result{}, &Failure{Reason: "grader_failed", Stdout: outStr, Stderr: errStr, Err: fmt.Errorf("%s", msg)}
	}
	scores := map[string]float64{}
	var sum float64
	n := 0
	for k, v := range parsed.Scores {
		f, ok := asFloat(v)
		if !ok {
			return Result{}, &Failure{
				Reason: "grader_score_type",
				Stdout: outStr,
				Stderr: errStr,
				Err:    fmt.Errorf("score %s is not a number", k),
			}
		}
		scores[k] = f
		sum += f
		n++
	}
	score := 0.0
	if n > 0 {
		score = sum / float64(n)
	}
	return Result{Scores: scores, Score: score, Notes: parsed.Notes, Stdout: outStr, Stderr: errStr}, nil
}

func asFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

// WriteInput saves the grader request next to other trial artifacts.
func WriteInput(path string, req Request) error {
	body, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(body, '\n'), 0o644)
}
