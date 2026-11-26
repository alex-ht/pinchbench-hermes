// Package isolate starts one trial in its own temporary world.
//
// Backend is the seam a later bubblewrap, Landlock, or Firecracker
// implementation would fill. ProcessBackend is the M1 implementation: a
// private HOME, HERMES_HOME, TMPDIR, and workspace, a new process group,
// optional rlimits inherited across exec, and a /proc sweep keyed by
// PINCH_TRIAL_ID. It is not a security sandbox. The agent can still reach
// any path the unix user can reach.
package isolate

import (
	"context"
	"io"
)

// Limits are optional POSIX rlimits applied to the trial process and every
// process it forks. Zero means "do not set".
type Limits struct {
	AddressSpace uint64
	CPUSeconds   uint64
	NoFile       uint64
	NProc        uint64
}

// Any reports whether a limit should be applied.
func (l Limits) Any() bool {
	return l.AddressSpace > 0 || l.CPUSeconds > 0 || l.NoFile > 0 || l.NProc > 0
}

// Environment is the on-disk world for one trial.
type Environment struct {
	ID         string
	Root       string
	Home       string
	HermesHome string
	Workspace  string
	Tmp        string
}

// Command is one process to run inside an environment.
type Command struct {
	Argv   []string
	Env    []string
	Dir    string
	Stdout io.Writer
	Stderr io.Writer
	Limits Limits
}

// Process is a running command in its own process group.
type Process interface {
	PID() int
	PGID() int
	Wait() error
	Signal(sig int) error
	Done() <-chan struct{}
}

// Backend prepares trial directories, starts processes, and sweeps leftovers.
type Backend interface {
	Name() string
	Prepare(ctx context.Context, id, root string) (Environment, error)
	Start(ctx context.Context, env Environment, cmd Command) (Process, error)
	// Sweep waits briefly for tagged processes to exit on their own, then
	// SIGKILLs whoever is left. Killed names are the /proc comm of each
	// process that had to be force-killed.
	Sweep(env Environment) (SweepReport, error)
}

// SweepReport is the force-kill pass after the grace period.
type SweepReport struct {
	Killed []string
}
