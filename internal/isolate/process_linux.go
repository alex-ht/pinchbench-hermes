//go:build linux

package isolate

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// ProcessBackend isolates trials with directories, process groups, and rlimits.
type ProcessBackend struct {
	// Exe is the pinch binary, re-exec'd to apply rlimits before the real
	// command. Empty means os.Executable.
	Exe string
}

func (b *ProcessBackend) Name() string { return "process" }

func (b *ProcessBackend) Prepare(_ context.Context, id, root string) (Environment, error) {
	if id == "" {
		return Environment{}, fmt.Errorf("trial id is empty")
	}
	base := filepath.Join(root, id)
	env := Environment{
		ID:         id,
		Root:       base,
		Home:       filepath.Join(base, "home"),
		HermesHome: filepath.Join(base, "home", ".hermes"),
		Workspace:  filepath.Join(base, "ws"),
		Tmp:        filepath.Join(base, "tmp"),
	}
	for _, dir := range []string{env.Home, env.HermesHome, env.Workspace, env.Tmp} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return Environment{}, err
		}
	}
	return env, nil
}

func (b *ProcessBackend) Start(ctx context.Context, _ Environment, cmd Command) (Process, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(cmd.Argv) == 0 {
		return nil, fmt.Errorf("empty argv")
	}
	argv := cmd.Argv
	if cmd.Limits.Any() {
		exe := b.Exe
		if exe == "" {
			var err error
			exe, err = os.Executable()
			if err != nil {
				return nil, err
			}
		}
		argv = []string{
			exe, "__exec",
			"--as", strconv.FormatUint(cmd.Limits.AddressSpace, 10),
			"--cpu", strconv.FormatUint(cmd.Limits.CPUSeconds, 10),
			"--nofile", strconv.FormatUint(cmd.Limits.NoFile, 10),
			"--nproc", strconv.FormatUint(cmd.Limits.NProc, 10),
			"--",
		}
		argv = append(argv, cmd.Argv...)
	}
	c := exec.Command(argv[0], argv[1:]...)
	c.Env = cmd.Env
	c.Dir = cmd.Dir
	c.Stdout = cmd.Stdout
	c.Stderr = cmd.Stderr
	c.Stdin = nil
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := c.Start(); err != nil {
		return nil, err
	}
	p := &osProc{cmd: c, pid: c.Process.Pid, done: make(chan struct{})}
	go func() {
		p.waitErr = c.Wait()
		close(p.done)
	}()
	go func() {
		select {
		case <-ctx.Done():
			_ = p.Signal(int(syscall.SIGKILL))
		case <-p.done:
		}
	}()
	return p, nil
}

func (b *ProcessBackend) Sweep(env Environment) (SweepReport, error) {
	return sweepProc(env)
}

type osProc struct {
	cmd     *exec.Cmd
	pid     int
	waitErr error
	done    chan struct{}
}

func (p *osProc) PID() int              { return p.pid }
func (p *osProc) PGID() int             { return p.pid }
func (p *osProc) Done() <-chan struct{} { return p.done }
func (p *osProc) Wait() error {
	<-p.done
	return p.waitErr
}

func (p *osProc) Signal(sig int) error {
	if p.pid <= 1 {
		return fmt.Errorf("refusing to signal pid %d", p.pid)
	}
	err := syscall.Kill(-p.pid, syscall.Signal(sig))
	if err == syscall.ESRCH {
		return nil
	}
	return err
}

// sweepGrace is how long Sweep waits for a gateway's supervisors to exit
// after hermes gateway stop before SIGKILL. process_supervisor.sh and its
// short sleep leave within about a second; a real leak does not.
const sweepGrace = 2 * time.Second

func sweepProc(env Environment) (SweepReport, error) {
	deadline := time.Now().Add(sweepGrace)
	var left []taggedProc
	for {
		var err error
		left, err = listTagged(env)
		if err != nil {
			return SweepReport{}, err
		}
		if len(left) == 0 || !time.Now().Before(deadline) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	var names []string
	for _, p := range left {
		names = append(names, p.name)
		_ = syscall.Kill(p.pid, syscall.SIGKILL)
	}
	// SIGKILL leaves a zombie until the parent reaps it. /proc still
	// shows that pid, so wait until the tagged entries disappear.
	reapDeadline := time.Now().Add(500 * time.Millisecond)
	for len(left) > 0 && time.Now().Before(reapDeadline) {
		time.Sleep(20 * time.Millisecond)
		still, err := listTagged(env)
		if err != nil {
			break
		}
		left = still
	}
	return SweepReport{Killed: names}, nil
}

type taggedProc struct {
	pid  int
	name string
}

func listTagged(env Environment) ([]taggedProc, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	self := os.Getpid()
	var out []taggedProc
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == self || pid <= 1 {
			continue
		}
		blob, err := os.ReadFile(filepath.Join("/proc", e.Name(), "environ"))
		if err != nil {
			continue
		}
		if !envMatch(blob, env) {
			continue
		}
		out = append(out, taggedProc{pid: pid, name: procComm(pid)})
	}
	return out, nil
}

func procComm(pid int) string {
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

// ProcessCarries reports whether pid is alive and its environment still
// belongs to this trial. A reused pid fails the check.
func ProcessCarries(pid int, env Environment) bool {
	if pid <= 1 {
		return false
	}
	blob, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "environ"))
	if err != nil {
		return false
	}
	return envMatch(blob, env)
}

func envMatch(blob []byte, env Environment) bool {
	if env.ID != "" && hasEnv(blob, "PINCH_TRIAL_ID", env.ID) {
		return true
	}
	if env.HermesHome != "" && hasEnv(blob, "HERMES_HOME", env.HermesHome) {
		return true
	}
	return false
}

func hasEnv(blob []byte, key, value string) bool {
	want := []byte(key + "=" + value)
	for _, part := range bytes.Split(blob, []byte{0}) {
		if bytes.Equal(part, want) {
			return true
		}
	}
	return false
}

// ExecChild is the re-exec target `pinch __exec`. It sets rlimits, then
// replaces itself with the real command so the limits are inherited by
// every child the command forks (including a Hermes gateway).
func ExecChild(args []string) {
	var as, cpu, nofile, nproc uint64
	rest := args
	for len(rest) > 0 && rest[0] != "--" {
		if len(rest) < 2 {
			fmt.Fprintln(os.Stderr, "pinch __exec: bad rlimit args")
			os.Exit(2)
		}
		n, err := strconv.ParseUint(rest[1], 10, 64)
		if err != nil {
			fmt.Fprintln(os.Stderr, "pinch __exec:", err)
			os.Exit(2)
		}
		switch rest[0] {
		case "--as":
			as = n
		case "--cpu":
			cpu = n
		case "--nofile":
			nofile = n
		case "--nproc":
			nproc = n
		default:
			fmt.Fprintln(os.Stderr, "pinch __exec: unknown", rest[0])
			os.Exit(2)
		}
		rest = rest[2:]
	}
	if len(rest) == 0 || rest[0] != "--" || len(rest) < 2 {
		fmt.Fprintln(os.Stderr, "pinch __exec: missing command")
		os.Exit(2)
	}
	cmd := rest[1:]
	set := func(res int, n uint64) {
		if n == 0 {
			return
		}
		lim := syscall.Rlimit{Cur: n, Max: n}
		if err := syscall.Setrlimit(res, &lim); err != nil {
			fmt.Fprintf(os.Stderr, "pinch __exec: setrlimit %d: %v\n", res, err)
			os.Exit(2)
		}
	}
	set(syscall.RLIMIT_AS, as)
	set(syscall.RLIMIT_CPU, cpu)
	set(syscall.RLIMIT_NOFILE, nofile)
	// RLIMIT_NPROC is 6 on Linux. The syscall package in Go 1.22 does not
	// export the name.
	set(6, nproc)
	bin := cmd[0]
	if !strings.Contains(bin, "/") {
		found, err := exec.LookPath(bin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "pinch __exec:", err)
			os.Exit(127)
		}
		bin = found
		cmd[0] = bin
	}
	if err := syscall.Exec(bin, cmd, os.Environ()); err != nil {
		fmt.Fprintln(os.Stderr, "pinch __exec:", err)
		os.Exit(127)
	}
}
