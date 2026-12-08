package hermes

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alex-ht/pinchbench-hermes/internal/agent"
	"github.com/alex-ht/pinchbench-hermes/internal/cfgyaml"
	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
	"github.com/alex-ht/pinchbench-hermes/internal/mocknet"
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
	// BaseURL is the OpenAI-compatible server for --provider custom.
	// It is written to providers.<name>.base_url.
	BaseURL string
	// APIKeyEnv is the environment variable name recorded in config.yaml.
	// The secret itself is never written to the file.
	APIKeyEnv string
	// APIKey is forwarded only as APIKeyEnv in the trial process environment.
	APIKey string
	// Overlay is deep-merged into the generated config.yaml when HasOverlay
	// is set. An empty map is a valid overlay.
	Overlay    cfgyaml.Value
	HasOverlay bool
	// ExtraEnv is appended to the clean trial environment. It is the place
	// for a test double to opt into leftover-process behavior.
	ExtraEnv map[string]string
	// TimeoutScale multiplies the adapter's own deadlines: version probe,
	// session export, gateway stop, and the SIGTERM grace before SIGKILL.
	// 0 and 1 leave those deadlines unchanged. The trial wall clock is the
	// task timeout, which the runner scales before calling RunTurn.
	TimeoutScale float64
}

// Adapter drives Hermes as a CLI subprocess. It never imports the agent.
type Adapter struct {
	Opt Options
	Iso isolate.Backend
}

func (a *Adapter) Name() string { return "hermes" }

// scaled multiplies a host deadline by TimeoutScale. A non-positive or
// invalid scale returns d. A positive deadline stays at least one millisecond.
func (a *Adapter) scaled(d time.Duration) time.Duration {
	return ScaleDuration(d, a.Opt.TimeoutScale)
}

// ScaleDuration multiplies d by scale. A scale of 0 or 1 returns d.
// A positive d is never reduced below 1ms, and overflow saturates.
func ScaleDuration(d time.Duration, scale float64) time.Duration {
	if d <= 0 || scale == 0 || scale == 1 || scale < 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return d
	}
	scaled := float64(d) * scale
	if scaled >= float64(math.MaxInt64) {
		return time.Duration(math.MaxInt64)
	}
	out := time.Duration(scaled)
	if out < time.Millisecond {
		return time.Millisecond
	}
	return out
}

// ResolveBin turns a PATH name such as "hermes" into an absolute path.
// Trial processes get a stripped PATH, and rlimits re-exec through
// `pinch __exec`, which looks the binary up on that stripped PATH.
// The version probe does not set rlimits, so it hides the failure.
func (a *Adapter) ResolveBin() error {
	bin := a.bin()
	if !filepath.IsAbs(bin) {
		found, err := exec.LookPath(bin)
		if err != nil {
			return fmt.Errorf("hermes binary %q: %w", bin, err)
		}
		bin = found
	}
	abs, err := filepath.Abs(bin)
	if err != nil {
		return err
	}
	a.Opt.Bin = abs
	return nil
}

// Version runs `hermes --version` inside a throwaway home so the real
// $HERMES_HOME is not created or read.
func (a *Adapter) Version(ctx context.Context) (string, error) {
	root, err := os.MkdirTemp("", "pinch-hermes-version-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(root)
	env, err := a.Iso.Prepare(ctx, "ver-"+randomToken(), root)
	if err != nil {
		return "", err
	}
	defer func() {
		_, _ = a.Iso.Sweep(env)
	}()
	if err := writeConfig(env.HermesHome, configSpec{Idle: a.Opt.IdleExitSeconds}); err != nil {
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
	cctx, cancel := context.WithTimeout(ctx, a.scaled(30*time.Second))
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
	outBytes, _ := readFromStart(stdout)
	errBytes, _ := readFromStart(stderr)
	if waitErr != nil {
		msg := strings.TrimSpace(string(errBytes))
		if msg == "" {
			msg = strings.TrimSpace(string(outBytes))
		}
		return "", fmt.Errorf("%w: %s", waitErr, msg)
	}
	text := strings.TrimSpace(string(outBytes))
	if text == "" {
		return "", fmt.Errorf("hermes --version produced no output")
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
	budget := 0
	if tr.Task.Timeout > 0 {
		budget = int(tr.Task.Timeout.Seconds() * 0.8)
		if budget < 1 {
			budget = 1
		}
	}
	return writeConfig(tr.Env.HermesHome, configSpec{
		Idle:       a.Opt.IdleExitSeconds,
		Budget:     budget,
		ShellInit:  tr.ShellInit,
		Provider:   a.Opt.Provider,
		BaseURL:    a.Opt.BaseURL,
		APIKeyEnv:  a.Opt.APIKeyEnv,
		APIKey:     a.Opt.APIKey,
		Overlay:    a.Opt.Overlay,
		HasOverlay: a.Opt.HasOverlay,
	})
}

// configSpec is the trial config.yaml. Overlay is deep-merged on top of the
// runner defaults, then the custom provider base URL is merged in so it
// cannot wipe providers.<name>.extra_body.
type configSpec struct {
	Idle       int
	Budget     int
	ShellInit  string
	Provider   string
	BaseURL    string
	APIKeyEnv  string
	APIKey     string
	Overlay    cfgyaml.Value
	HasOverlay bool
}

// writeConfig is the whole Hermes config for a fresh trial home.
// updates.check disables the passive `git ls-remote` banner.
// auxiliary.title_generation.enabled disables the extra title model call.
// curator.enabled disables background skill maintenance.
func writeConfig(hermesHome string, spec configSpec) error {
	doc := baseConfig(spec.Idle, spec.Budget, spec.ShellInit)
	if spec.HasOverlay {
		if spec.Overlay.Kind != cfgyaml.KindMap {
			return fmt.Errorf("config overlay must be a YAML/JSON map")
		}
		doc = cfgyaml.Merge(doc, spec.Overlay)
	}
	doc = applyCustomProvider(doc, spec)
	doc = cfgyaml.StripAPIKeys(doc)
	if spec.APIKey != "" && cfgyaml.ContainsSecret(doc, spec.APIKey) {
		return fmt.Errorf("refusing to write config.yaml: it would contain the API key")
	}
	body := cfgyaml.Emit(doc)
	if spec.APIKey != "" && strings.Contains(body, spec.APIKey) {
		return fmt.Errorf("refusing to write config.yaml: it would contain the API key")
	}
	return os.WriteFile(filepath.Join(hermesHome, "config.yaml"), []byte(body), 0o644)
}

func baseConfig(idle, budget int, shellInit string) cfgyaml.Value {
	if idle <= 0 {
		idle = 30
	}
	doc := cfgyaml.NewMap()
	gw := cfgyaml.NewMap()
	gw.Set("unmanaged_idle_exit_seconds", cfgyaml.Int(int64(idle)))
	doc.Set("gateway", gw)
	if budget > 0 {
		ag := cfgyaml.NewMap()
		ag.Set("run_budget_seconds", cfgyaml.Int(int64(budget)))
		doc.Set("agent", ag)
	}
	up := cfgyaml.NewMap()
	up.Set("check", cfgyaml.Bool(false))
	doc.Set("updates", up)
	title := cfgyaml.NewMap()
	title.Set("enabled", cfgyaml.Bool(false))
	aux := cfgyaml.NewMap()
	aux.Set("title_generation", title)
	doc.Set("auxiliary", aux)
	cur := cfgyaml.NewMap()
	cur.Set("enabled", cfgyaml.Bool(false))
	doc.Set("curator", cur)
	pl := cfgyaml.NewMap()
	pl.Set("auto_update_check_hours", cfgyaml.Int(0))
	doc.Set("plugins", pl)
	if shellInit != "" {
		// Sourced after the login profile, so the trial wbin stays ahead of
		// /usr/local/bin. Only mock trials set this. Hermes itself does not
		// get HTTPS_PROXY; tool shells bypass the mock proxy for loopback.
		files := cfgyaml.Seq(cfgyaml.String(shellInit))
		term := cfgyaml.NewMap()
		term.Set("shell_init_files", files)
		doc.Set("terminal", term)
	}
	return doc
}

func applyCustomProvider(doc cfgyaml.Value, spec configSpec) cfgyaml.Value {
	name, custom, err := CustomProviderKey(spec.Provider)
	if err != nil || !custom || strings.TrimSpace(spec.BaseURL) == "" {
		return doc
	}
	entry := cfgyaml.NewMap()
	entry.Set("base_url", cfgyaml.String(strings.TrimSpace(spec.BaseURL)))
	if spec.APIKeyEnv != "" {
		entry.Set("api_key_env", cfgyaml.String(spec.APIKeyEnv))
	}
	prov := cfgyaml.NewMap()
	prov.Set(name, entry)
	root := cfgyaml.NewMap()
	root.Set("providers", prov)
	return cfgyaml.Merge(doc, root)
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
	interrupted := false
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
		case <-time.After(a.scaled(3 * time.Second)):
			_ = proc.Signal(int(syscall.SIGKILL))
			<-proc.Done()
		}
	case <-ctx.Done():
		_ = proc.Signal(int(syscall.SIGKILL))
		<-proc.Done()
		interrupted = true
	}
	waitErr := proc.Wait()
	rc := exitCode(waitErr)
	streamBytes, _ := readFromStart(streamFile)
	stderrBytes, _ := readFromStart(stderrFile)
	result := parseStreamResult(streamBytes)
	usage := readUsage(usagePath)
	if usage == nil {
		usage = usageFromStream(result)
	}
	if interrupted || ctx.Err() != nil {
		timedOut = false
	}
	outcome := Classify(rc, timedOut, result, usage, string(stderrBytes))
	if interrupted || ctx.Err() != nil {
		outcome.Class = agent.StatusInfraError
		outcome.Reason = "interrupted"
		outcome.Retryable = true
		outcome.Grade = false
	}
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
	cctx, cancel := context.WithTimeout(ctx, a.scaled(60*time.Second))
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
	stopCtx, cancel := context.WithTimeout(ctx, a.scaled(15*time.Second))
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
	// Sweep waits ~2s so process_supervisor.sh and its short sleep can exit
	// before anything is force-killed. dbus-daemon and other real leaks stay.
	report, err := a.Iso.Sweep(tr.Env)
	if err != nil {
		notes = append(notes, "sweep: "+err.Error())
	}
	killed := append([]string{}, report.Killed...)
	if name, ok := a.killGatewayPID(tr.Env); ok {
		killed = append(killed, name)
	}
	return agent.Cleanup{LeftoverProcesses: len(killed), Killed: killed, Notes: strings.Join(notes, "; ")}, nil
}

func (a *Adapter) killGatewayPID(env isolate.Environment) (string, bool) {
	path := filepath.Join(env.HermesHome, "gateway.pid")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	var rec struct {
		PID        int    `json:"pid"`
		HermesHome string `json:"hermes_home"`
	}
	if err := json.Unmarshal(data, &rec); err != nil || rec.PID <= 1 {
		return "", false
	}
	if rec.HermesHome != "" && rec.HermesHome != env.HermesHome {
		return "", false
	}
	if !isolate.ProcessCarries(rec.PID, env) {
		return "", false
	}
	name := readComm(rec.PID)
	_ = syscall.Kill(-rec.PID, syscall.SIGKILL)
	_ = syscall.Kill(rec.PID, syscall.SIGKILL)
	return name, true
}

func readComm(pid int) string {
	blob, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "comm"))
	if err != nil {
		return fmt.Sprintf("pid-%d", pid)
	}
	name := strings.TrimSpace(string(blob))
	if name == "" {
		return fmt.Sprintf("pid-%d", pid)
	}
	return name
}

func (a *Adapter) bin() string {
	if a.Opt.Bin != "" {
		return a.Opt.Bin
	}
	return "hermes"
}

func (a *Adapter) stubBin(env isolate.Environment) string {
	dir := filepath.Join(env.Root, "bin")
	_ = os.MkdirAll(dir, 0o755)
	stub := filepath.Join(dir, "gh")
	if _, err := os.Stat(stub); err != nil {
		_ = os.WriteFile(stub, []byte("#!/bin/sh\necho 'gh is disabled in pinch trials' >&2\nexit 1\n"), 0o755)
	}
	return dir
}

func (a *Adapter) provider() string {
	if a.Opt.Provider != "" {
		return a.Opt.Provider
	}
	return "openrouter"
}

func (a *Adapter) environ(env isolate.Environment) []string {
	// A stub `gh` is first on PATH. Hermes calls `gh auth token` on startup,
	// and a real gh autostarts a dbus-daemon that escapes the process group.
	path := a.stubBin(env) + ":/usr/bin:/bin"
	if strings.Contains(a.bin(), "/") {
		path = a.stubBin(env) + ":" + filepath.Dir(a.bin()) + ":/usr/bin:/bin"
	}
	out := []string{
		"PATH=" + path,
		"HOME=" + env.Home,
		"HERMES_HOME=" + env.HermesHome,
		"TMPDIR=" + env.Tmp,
		"LANG=C.UTF-8",
		"TERM=dumb",
		"PINCH_TRIAL_ID=" + env.ID,
		// keyring must not autostart a session bus. `disabled:` is not a
		// reachable socket, so the library gives up instead of forking dbus.
		"DBUS_SESSION_BUS_ADDRESS=disabled:",
	}
	if a.provider() == "openrouter" {
		if key := os.Getenv("OPENROUTER_API_KEY"); key != "" {
			out = append(out, "OPENROUTER_API_KEY="+key)
		}
	}
	if _, custom, err := CustomProviderKey(a.provider()); err == nil && custom {
		// Hermes v0.23.4 treats a fresh profile as unconfigured unless it sees
		// a provider env var. providers.custom.base_url in config.yaml does
		// not count, so a keyless local server exits in a few seconds with
		// "credentials or agent init failed". OPENAI_BASE_URL is the signal
		// Hermes documents for a local server that has no key. It does not
		// select the endpoint; providers.<name>.base_url does.
		if base := strings.TrimSpace(a.Opt.BaseURL); base != "" {
			out = append(out, "OPENAI_BASE_URL="+base)
		}
		if a.Opt.APIKeyEnv != "" && a.Opt.APIKey != "" {
			// The value rides the env var named in providers.<name>.api_key_env.
			// Hermes v0.23.4 scrubs that name out of tool shells because the
			// config declares it. It is never written into config.yaml.
			out = append(out, a.Opt.APIKeyEnv+"="+a.Opt.APIKey)
		}
	}
	// Loopback policy servers must not be sent through an HTTP proxy. Mock
	// trials set HTTP_PROXY only inside the gws/gh wrappers, and those
	// wrappers keep the same NO_PROXY list.
	bypass := mocknet.BypassValue(mocknet.HostsFromBaseURL(a.Opt.BaseURL))
	out = append(out, "NO_PROXY="+bypass, "no_proxy="+bypass)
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
		if tok, ok := ev["tokens"].(map[string]any); ok {
			res.HasTokens = true
			res.InputTok = jsonInt(tok["input"])
			res.OutputTok = jsonInt(tok["output"])
			res.TotalTok = jsonInt(tok["total"])
			res.CacheRead = jsonInt(tok["cache_read"])
			res.CacheWrite = jsonInt(tok["cache_write"])
		}
		last = res
	}
	return last
}

func usageFromStream(res *StreamResult) *agent.Usage {
	if res == nil || !res.HasTokens {
		return nil
	}
	return &agent.Usage{
		InputTokens:      res.InputTok,
		OutputTokens:     res.OutputTok,
		TotalTokens:      res.TotalTok,
		CacheReadTokens:  res.CacheRead,
		CacheWriteTokens: res.CacheWrite,
		CostStatus:       "unknown",
	}
}

func jsonInt(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	default:
		return 0
	}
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

func randomToken() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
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
