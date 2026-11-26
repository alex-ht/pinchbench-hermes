package hermes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alex-ht/pinchbench-hermes/internal/agent"
	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
	"github.com/alex-ht/pinchbench-hermes/internal/task"
	"github.com/alex-ht/pinchbench-hermes/internal/trace"
)

// Options configures the Hermes CLI adapter.
type Options struct {
	Bin             string
	Model           string
	Provider        string
	IdleExitSeconds int
	Limits          isolate.Limits
	// ExtraEnv is appended to the clean trial environment. It is the place
	// for a test double to opt into leftover-process behavior.
	ExtraEnv map[string]string
}

// Adapter drives Hermes as a CLI subprocess. It never imports the agent.
type Adapter struct {
	Opt Options
	Iso isolate.Backend
}

func (a *Adapter) Name() string { return "hermes" }

// Version runs `hermes --version` inside a throwaway home so the real
// $HERMES_HOME is not created or read.
func (a *Adapter) Version(ctx context.Context) (string, error) {
	root, err := os.MkdirTemp("", "pinch-hermes-version-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(root)
	env, err := a.Iso.Prepare(ctx, "version", root)
	if err != nil {
		return "", err
	}
	stdout, err := os.Create(filepath.Join(env.Root, "version.stdout"))
	if err != nil {
		return "", err
	}
	defer stdout.Close()
	stderr, err := os.Create(filepath.Join(env.Root, "version.stderr"))
	if err != nil {
		return "", err
	}
	defer stderr.Close()
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	proc, err := a.Iso.Start(cctx, env, isolate.Command{
		Argv:   []string{a.bin(), "--version"},
		Env:    a.environ(env),
		Dir:    env.Workspace,
		Stdout: stdout,
		Stderr: stderr,
	})
	if err != nil {
		return "", err
	}
	waitErr := proc.Wait()
	// --version may exit non-zero when the update check fails. The banner
	// is still useful. Stdout is an *os.File so Wait does not block on
	// descendants that inherited the descriptor.
	outBytes, _ := readFromStart(stdout)
	errBytes, _ := readFromStart(stderr)
	text := strings.TrimSpace(string(outBytes))
	if text == "" {
		text = strings.TrimSpace(string(errBytes))
	}
	if text == "" && waitErr != nil {
		return "", waitErr
	}
	line := text
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	return strings.TrimSpace(line), nil
}

// Prepare writes the trial config.yaml. The home is fresh, so this file is
// the whole Hermes configuration. --ignore-user-config is not passed.
func (a *Adapter) Prepare(_ context.Context, tr *agent.Trial) error {
	idle := a.Opt.IdleExitSeconds
	if idle <= 0 {
		idle = 30
	}
	budget := 0
	if tr.Task.Timeout > 0 {
		budget = int(tr.Task.Timeout.Seconds() * 0.8)
		if budget < 1 {
			budget = 1
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "gateway:\n  unmanaged_idle_exit_seconds: %d\n", idle)
	if budget > 0 {
		fmt.Fprintf(&b, "agent:\n  run_budget_seconds: %d\n", budget)
	}
	return os.WriteFile(filepath.Join(tr.Env.HermesHome, "config.yaml"), []byte(b.String()), 0o644)
}

// NewSession drops the resume id. The next RunTurn starts a fresh session.
func (a *Adapter) NewSession(_ context.Context, tr *agent.Trial) error {
	tr.SessionID = ""
	return nil
}

// RunTurn executes one `hermes chat` invocation.
func (a *Adapter) RunTurn(ctx context.Context, tr *agent.Trial, turn task.Turn, index int, timeout time.Duration) (agent.TurnResult, error) {
	if timeout <= 0 {
		timeout = tr.Task.Timeout
		if timeout <= 0 {
			timeout = 120 * time.Second
		}
	}
	n := index + 1
	promptPath := filepath.Join(tr.Env.Root, fmt.Sprintf("turn%d.prompt.txt", n))
	if err := os.WriteFile(promptPath, []byte(turn.Prompt), 0o644); err != nil {
		return agent.TurnResult{}, err
	}
	usagePath := filepath.Join(tr.Env.Root, fmt.Sprintf("turn%d.usage.json", n))
	streamPath := filepath.Join(tr.Env.Root, fmt.Sprintf("turn%d.stream.jsonl", n))
	stderrPath := filepath.Join(tr.Env.Root, fmt.Sprintf("turn%d.stderr", n))
	streamFile, err := os.Create(streamPath)
	if err != nil {
		return agent.TurnResult{}, err
	}
	defer streamFile.Close()
	stderrFile, err := os.Create(stderrPath)
	if err != nil {
		return agent.TurnResult{}, err
	}
	defer stderrFile.Close()
	resume := ""
	if tr.SessionID != "" && !turn.NewSession {
		resume = tr.SessionID
	}
	argv := ChatArgs(ChatSpec{
		Bin:       a.bin(),
		UsageFile: usagePath,
		QueryFile: promptPath,
		Model:     a.Opt.Model,
		Provider:  a.provider(),
		Workspace: tr.Env.Workspace,
		MaxTurns:  tr.Task.MaxTurns,
		Toolsets:  tr.Task.Toolsets,
		Resume:    resume,
	})
	proc, err := a.Iso.Start(ctx, tr.Env, isolate.Command{
		Argv: argv,
		Env:  a.environ(tr.Env),
		Dir:  tr.Env.Workspace,
		// *os.File, not a pipe: Hermes forks a gateway that can inherit the
		// CLI's descriptors. A pipe would keep Wait blocked until every
		// descendant exited.
		Stdout: streamFile,
		Stderr: stderrFile,
		Limits: a.Opt.Limits,
	})
	if err != nil {
		return agent.TurnResult{}, err
	}
	timedOut := false
	done := proc.Done()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		timedOut = true
		_ = proc.Signal(int(syscall.SIGTERM))
		select {
		case <-proc.Done():
		case <-time.After(3 * time.Second):
			_ = proc.Signal(int(syscall.SIGKILL))
			<-proc.Done()
		}
	case <-ctx.Done():
		_ = proc.Signal(int(syscall.SIGKILL))
		<-proc.Done()
		return agent.TurnResult{}, ctx.Err()
	}
	waitErr := proc.Wait()
	rc := exitCode(waitErr)
	streamBytes, _ := readFromStart(streamFile)
	stderrBytes, _ := readFromStart(stderrFile)
	result := parseStreamResult(streamBytes)
	usage := readUsage(usagePath)
	outcome := Classify(rc, timedOut, result, usage)
	if outcome.SessionID == "" {
		outcome.SessionID = SessionIDFromStderr(string(stderrBytes))
	}
	if usage != nil && outcome.SessionID == "" {
		outcome.SessionID = usage.SessionID
	}
	if outcome.SessionID != "" {
		tr.SessionID = outcome.SessionID
		if !contains(tr.Sessions, outcome.SessionID) {
			tr.Sessions = append(tr.Sessions, outcome.SessionID)
		}
	}
	text := ""
	if result != nil {
		text = result.Text
	}
	return agent.TurnResult{Outcome: outcome, Usage: usage, Text: text}, nil
}

// Collect exports every session touched by the trial. Export works after the
// gateway has stopped; callers may invoke it before or after Teardown.
func (a *Adapter) Collect(ctx context.Context, tr *agent.Trial) (agent.Collected, error) {
	if len(tr.Sessions) == 0 {
		return agent.Collected{}, fmt.Errorf("no session id")
	}
	var combined bytes.Buffer
	var events []trace.Event
	for i, sid := range tr.Sessions {
		dest := filepath.Join(tr.Env.Root, "export.jsonl")
		if len(tr.Sessions) > 1 {
			dest = filepath.Join(tr.Env.Root, fmt.Sprintf("export-%d.jsonl", i+1))
		}
		if err := a.exportOne(ctx, tr, sid, dest); err != nil {
			return agent.Collected{}, err
		}
		data, err := os.ReadFile(dest)
		if err != nil {
			return agent.Collected{}, err
		}
		combined.Write(data)
		if !bytes.HasSuffix(data, []byte("\n")) {
			combined.WriteByte('\n')
		}
		sessions, err := trace.ParseExportJSONL(data)
		if err != nil {
			return agent.Collected{}, err
		}
		for _, session := range sessions {
			events = append(events, trace.FromExport(session, i+1)...)
		}
	}
	if len(tr.Sessions) > 1 {
		if err := os.WriteFile(filepath.Join(tr.Env.Root, "export.jsonl"), combined.Bytes(), 0o644); err != nil {
			return agent.Collected{}, err
		}
	}
	return agent.Collected{Events: events, Export: combined.Bytes()}, nil
}

func (a *Adapter) exportOne(ctx context.Context, tr *agent.Trial, sid, dest string) error {
	cctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	stdout, err := os.Create(filepath.Join(tr.Env.Root, "export.stdout"))
	if err != nil {
		return err
	}
	defer stdout.Close()
	stderr, err := os.Create(filepath.Join(tr.Env.Root, "export.stderr"))
	if err != nil {
		return err
	}
	defer stderr.Close()
	proc, err := a.Iso.Start(cctx, tr.Env, isolate.Command{
		Argv: []string{
			a.bin(), "sessions", "export",
			"--format", "jsonl",
			"--session-id", sid,
			dest,
		},
		Env:    a.environ(tr.Env),
		Dir:    tr.Env.Home,
		Stdout: stdout,
		Stderr: stderr,
	})
	if err != nil {
		return err
	}
	if err := proc.Wait(); err != nil {
		errBytes, _ := readFromStart(stderr)
		return fmt.Errorf("sessions export: %w (%s)", err, strings.TrimSpace(string(errBytes)))
	}
	if _, err := os.Stat(dest); err != nil {
		errBytes, _ := readFromStart(stderr)
		return fmt.Errorf("sessions export wrote no file: %s", strings.TrimSpace(string(errBytes)))
	}
	return nil
}

// Teardown stops the hidden gateway, kills anything still tagged with this
// trial, and reports how many processes the sweep still found.
func (a *Adapter) Teardown(ctx context.Context, tr *agent.Trial) (agent.Cleanup, error) {
	var notes []string
	stopCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	stdout, stdoutErr := os.Create(filepath.Join(tr.Env.Root, "gateway-stop.stdout"))
	stderr, stderrErr := os.Create(filepath.Join(tr.Env.Root, "gateway-stop.stderr"))
	if stdoutErr != nil || stderrErr != nil {
		cancel()
		if stdout != nil {
			stdout.Close()
		}
		if stderr != nil {
			stderr.Close()
		}
		return agent.Cleanup{}, fmt.Errorf("gateway stop logs: %v %v", stdoutErr, stderrErr)
	}
	defer stdout.Close()
	defer stderr.Close()
	proc, err := a.Iso.Start(stopCtx, tr.Env, isolate.Command{
		Argv:   []string{a.bin(), "gateway", "stop", "--yes"},
		Env:    a.environ(tr.Env),
		Dir:    tr.Env.Home,
		Stdout: stdout,
		Stderr: stderr,
	})
	if err != nil {
		notes = append(notes, "gateway stop start: "+err.Error())
	} else {
		done := make(chan struct{})
		go func() {
			_ = proc.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-stopCtx.Done():
			_ = proc.Signal(int(syscall.SIGKILL))
			<-done
			notes = append(notes, "gateway stop timed out")
		}
	}
	cancel()
	a.killGatewayPID(tr.Env)
	// One more pass in case the pid file was stale and a child remains.
	n, err := a.Iso.Sweep(tr.Env)
	if err != nil {
		notes = append(notes, "sweep: "+err.Error())
	}
	return agent.Cleanup{LeftoverProcesses: n, Notes: strings.Join(notes, "; ")}, nil
}

func (a *Adapter) killGatewayPID(env isolate.Environment) {
	path := filepath.Join(env.HermesHome, "gateway.pid")
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var rec struct {
		PID        int    `json:"pid"`
		HermesHome string `json:"hermes_home"`
	}
	if err := json.Unmarshal(data, &rec); err != nil || rec.PID <= 1 {
		return
	}
	if rec.HermesHome != "" && rec.HermesHome != env.HermesHome {
		return
	}
	if !isolate.ProcessCarries(rec.PID, env) {
		return
	}
	_ = syscall.Kill(-rec.PID, syscall.SIGKILL)
	_ = syscall.Kill(rec.PID, syscall.SIGKILL)
}

func (a *Adapter) bin() string {
	if a.Opt.Bin != "" {
		return a.Opt.Bin
	}
	return "hermes"
}

func (a *Adapter) provider() string {
	if a.Opt.Provider != "" {
		return a.Opt.Provider
	}
	return "openrouter"
}

func (a *Adapter) environ(env isolate.Environment) []string {
	path := "/usr/bin:/bin"
	if p := os.Getenv("PATH"); p != "" {
		path = p
	}
	if strings.Contains(a.bin(), "/") {
		path = filepath.Dir(a.bin()) + ":/usr/bin:/bin"
	}
	out := []string{
		"PATH=" + path,
		"HOME=" + env.Home,
		"HERMES_HOME=" + env.HermesHome,
		"TMPDIR=" + env.Tmp,
		"LANG=C.UTF-8",
		"TERM=dumb",
		"PINCH_TRIAL_ID=" + env.ID,
	}
	if a.provider() == "openrouter" {
		if key := os.Getenv("OPENROUTER_API_KEY"); key != "" {
			out = append(out, "OPENROUTER_API_KEY="+key)
		}
	}
	for _, k := range []string{"SSL_CERT_FILE", "SSL_CERT_DIR", "REQUESTS_CA_BUNDLE", "CURL_CA_BUNDLE"} {
		if v := os.Getenv(k); v != "" {
			out = append(out, k+"="+v)
		}
	}
	for k, v := range a.Opt.ExtraEnv {
		out = append(out, k+"="+v)
	}
	return out
}

// ChatSpec is the exact Hermes invocation M1 uses.
type ChatSpec struct {
	Bin       string
	UsageFile string
	QueryFile string
	Model     string
	Provider  string
	Workspace string
	MaxTurns  int
	Toolsets  []string
	Resume    string
}

// ChatArgs builds `hermes --usage-file … chat …`. It does not pass
// --run-budget, --ignore-user-config, or -z.
func ChatArgs(s ChatSpec) []string {
	args := []string{
		s.Bin, "--usage-file", s.UsageFile, "chat",
		"--query-file", s.QueryFile,
		"--format", "stream-json",
		"--provider", s.Provider,
		"-m", s.Model,
		"--yolo",
		"--ignore-rules",
		"--source", "tool",
		"--in", s.Workspace,
	}
	if s.MaxTurns > 0 {
		args = append(args, "--max-turns", strconv.Itoa(s.MaxTurns))
	}
	if len(s.Toolsets) > 0 {
		args = append(args, "-t", strings.Join(s.Toolsets, ","))
	}
	if s.Resume != "" {
		args = append(args, "--resume", s.Resume)
	}
	return args
}

func parseStreamResult(data []byte) *StreamResult {
	var last *StreamResult
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var ev map[string]any
		if err := json.Unmarshal(line, &ev); err != nil {
			continue
		}
		typ, _ := ev["type"].(string)
		if typ != "result" {
			continue
		}
		res := &StreamResult{}
		res.SessionID, _ = ev["session_id"].(string)
		res.Text, _ = ev["text"].(string)
		res.Error, _ = ev["error"].(string)
		if code, ok := ev["exit_code"].(float64); ok {
			res.ExitCode = int(code)
			res.HasExit = true
		}
		last = res
	}
	return last
}

func readUsage(path string) *agent.Usage {
	data, err := os.ReadFile(path)
	if err != nil || len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	var u agent.Usage
	if err := json.Unmarshal(data, &u); err != nil {
		return nil
	}
	return &u
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok {
			if ws.Signaled() {
				return 128 + int(ws.Signal())
			}
			return ws.ExitStatus()
		}
	}
	return -1
}

func readFromStart(f *os.File) ([]byte, error) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	return io.ReadAll(f)
}

func contains(ss []string, s string) bool {
	for _, item := range ss {
		if item == s {
			return true
		}
	}
	return false
}

// ForbiddenFlags is the set of Hermes flags the adapter must not pass.
var ForbiddenFlags = []string{"--run-budget", "--ignore-user-config", "-z", "--oneshot"}

var usageFlagPlace = regexp.MustCompile(`--usage-file`)

// ValidateArgs reports a runner bug if a built command violates the adapter spec.
func ValidateArgs(args []string) error {
	joined := strings.Join(args, " ")
	for _, flag := range ForbiddenFlags {
		for _, a := range args {
			if a == flag {
				return fmt.Errorf("forbidden flag %s", flag)
			}
		}
	}
	if !usageFlagPlace.MatchString(joined) {
		return fmt.Errorf("missing --usage-file")
	}
	// --usage-file is a top-level flag and must appear before the chat subcommand.
	chatAt := -1
	usageAt := -1
	for i, a := range args {
		if a == "chat" && chatAt < 0 {
			chatAt = i
		}
		if a == "--usage-file" && usageAt < 0 {
			usageAt = i
		}
	}
	if chatAt < 0 || usageAt < 0 || usageAt > chatAt {
		return fmt.Errorf("--usage-file must precede chat")
	}
	have := map[string]bool{}
	for _, a := range args {
		have[a] = true
	}
	for _, token := range []string{"--query-file", "--format", "stream-json", "--yolo", "--ignore-rules", "--source", "--in"} {
		if !have[token] {
			return fmt.Errorf("missing %s", token)
		}
	}
	return nil
}
