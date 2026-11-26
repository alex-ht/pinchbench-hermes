//go:build linux

package isolate

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestPrepareAndCleanEnv(t *testing.T) {
	b := &ProcessBackend{}
	root := t.TempDir()
	env, err := b.Prepare(context.Background(), "trial-1", root)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{env.Home, env.HermesHome, env.Workspace, env.Tmp} {
		st, err := os.Stat(dir)
		if err != nil || !st.IsDir() {
			t.Fatalf("%s: %v", dir, err)
		}
	}
	t.Setenv("PINCH_SECRET_LEAK", "super-secret")
	var stdout, stderr bytes.Buffer
	proc, err := b.Start(context.Background(), env, Command{
		Argv: []string{"python3", "-c", "import os; print(os.environ.get('PINCH_SECRET_LEAK')); print(os.environ.get('PINCH_TRIAL_ID')); print(os.environ.get('HOME'))"},
		Env: []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + env.Home,
			"HERMES_HOME=" + env.HermesHome,
			"TMPDIR=" + env.Tmp,
			"PINCH_TRIAL_ID=" + env.ID,
			"LANG=C.UTF-8",
		},
		Dir:    env.Workspace,
		Stdout: &stdout,
		Stderr: &stderr,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := proc.Wait(); err != nil {
		t.Fatalf("wait %v stderr %s", err, stderr.String())
	}
	got := stdout.String()
	if strings.Contains(got, "super-secret") {
		t.Fatalf("secret leaked: %s", got)
	}
	if !strings.Contains(got, "trial-1") || !strings.Contains(got, env.Home) {
		t.Fatalf("stdout %q", got)
	}
}

func TestSweepKillsMarker(t *testing.T) {
	b := &ProcessBackend{}
	root := t.TempDir()
	env, err := b.Prepare(context.Background(), "sweep-me", root)
	if err != nil {
		t.Fatal(err)
	}
	proc, err := b.Start(context.Background(), env, Command{
		Argv: []string{"sleep", "60"},
		Env: []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + env.Home,
			"HERMES_HOME=" + env.HermesHome,
			"PINCH_TRIAL_ID=" + env.ID,
		},
		Dir: env.Workspace,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Detach our handle so the sleeper is not in the test's wait. The sweep
	// must find it via /proc even though it is its own process group.
	time.Sleep(50 * time.Millisecond)
	rep, err := b.Sweep(env)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Killed) < 1 {
		t.Fatalf("sweep found %d", len(rep.Killed))
	}
	if rep.Killed[0] == "" {
		t.Fatal("killed process has no name")
	}
	select {
	case <-proc.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("sleeper still running")
	}
	// A second sweep should find nothing once the kernel reaps it. Give the
	// process a moment to disappear from /proc.
	deadline := time.Now().Add(2 * time.Second)
	for {
		rep, err = b.Sweep(env)
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.Killed) == 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if len(rep.Killed) != 0 {
		t.Fatalf("leftover after kill: %v", rep.Killed)
	}
}

func TestStartHonorsContext(t *testing.T) {
	b := &ProcessBackend{}
	root := t.TempDir()
	env, err := b.Prepare(context.Background(), "ctx-kill", root)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	proc, err := b.Start(ctx, env, Command{
		Argv: []string{"sleep", "30"},
		Env:  []string{"PATH=" + os.Getenv("PATH"), "HOME=" + env.Home, "PINCH_TRIAL_ID=" + env.ID},
		Dir:  env.Workspace,
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-proc.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("context cancel did not kill the process")
	}
	if time.Since(start) > 3*time.Second {
		t.Fatalf("kill took %s", time.Since(start))
	}
}

func TestRlimitNoFile(t *testing.T) {
	b := &ProcessBackend{Exe: pinchTestBin(t)}
	root := t.TempDir()
	env, err := b.Prepare(context.Background(), "rlimit", root)
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	proc, err := b.Start(context.Background(), env, Command{
		Argv:   []string{"python3", "-c", "import resource; print(resource.getrlimit(resource.RLIMIT_NOFILE)[0])"},
		Env:    []string{"PATH=" + os.Getenv("PATH"), "HOME=" + env.Home, "PINCH_TRIAL_ID=" + env.ID},
		Dir:    env.Workspace,
		Stdout: &stdout,
		Stderr: &stderr,
		Limits: Limits{NoFile: 256},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := proc.Wait(); err != nil {
		t.Fatalf("wait %v stderr %s", err, stderr.String())
	}
	got := strings.TrimSpace(stdout.String())
	if got != "256" {
		t.Fatalf("nofile %q stderr %s", got, stderr.String())
	}
}

func TestSignalGroup(t *testing.T) {
	b := &ProcessBackend{}
	root := t.TempDir()
	env, err := b.Prepare(context.Background(), "sig", root)
	if err != nil {
		t.Fatal(err)
	}
	// A shell that spawns a grandchild in the same group. Signaling the
	// group must stop both.
	proc, err := b.Start(context.Background(), env, Command{
		Argv: []string{"bash", "-c", "sleep 60 & wait"},
		Env:  []string{"PATH=" + os.Getenv("PATH"), "HOME=" + env.Home, "PINCH_TRIAL_ID=" + env.ID},
		Dir:  env.Workspace,
	})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if err := proc.Signal(int(syscall.SIGTERM)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-proc.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("group did not exit")
	}
}

func pinchTestBin(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "pinch")
	cmd := exec.Command("go", "build", "-o", bin, "github.com/alex-ht/pinchbench-hermes/cmd/pinch")
	cmd.Dir = repoRoot(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build pinch: %v\n%s", err, out)
	}
	return bin
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
