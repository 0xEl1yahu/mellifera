package work

import (
	"errors"
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

// MaxCheckOutput is how much of a failing command's output is kept: the last
// 64 KiB.
const MaxCheckOutput = 64 << 10

// outputGrace is how long, after a check's shell exits, its output is still
// read. It isn't a limit on the check itself: checks have none.
const outputGrace = time.Second

// CheckFailure is the first command that exited non-zero.
type CheckFailure struct {
	Command  string
	ExitCode int
	Output   string // stdout and stderr together, the last MaxCheckOutput bytes
}

// RunChecks runs each command with sh -c in dir, in order, and stops at the
// first that exits non-zero. It returns nil when every command passed. The
// error is only for being unable to run at all, such as sh missing or dir not
// found. There is no time limit.
func RunChecks(dir string, commands []string) (*CheckFailure, error) {
	_, f, err := RunCheckSteps(dir, commands)
	return f, err
}

// RunCheckSteps is RunChecks that also returns a step for every command that
// ran, passing or not, with its exit code and how long it took.
func RunCheckSteps(dir string, commands []string) ([]Step, *CheckFailure, error) {
	var steps []Step
	for _, command := range commands {
		began := time.Now()
		tail := &tailWriter{max: MaxCheckOutput}
		cmd := exec.Command("sh", "-c", command)
		cmd.Dir = dir
		cmd.Stdout = tail
		cmd.Stderr = tail
		// A background process the check started (a test database, a
		// server) can hold the output open after the shell exits. Once the
		// shell has exited, stop waiting for it: the check is over.
		cmd.WaitDelay = outputGrace
		err := cmd.Run()
		if err == nil || errors.Is(err, exec.ErrWaitDelay) {
			steps = append(steps, Step{Name: "check", Command: command, Duration: time.Since(began)})
			continue
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			f := &CheckFailure{Command: command, ExitCode: exit.ExitCode(), Output: string(tail.last())}
			// A command killed by a signal (a crash, an out-of-memory kill)
			// failed too. Report it the way a shell would: 128 + the signal.
			if ws, ok := exit.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				f.ExitCode = 128 + int(ws.Signal())
				f.Output += fmt.Sprintf("\n(killed by signal %d: %v)\n", int(ws.Signal()), ws.Signal())
			}
			steps = append(steps, Step{Name: "check", Command: command, ExitCode: f.ExitCode, Duration: time.Since(began)})
			return steps, f, nil
		}
		return steps, nil, fmt.Errorf("run %q in %s: %w", command, dir, err)
	}
	return steps, nil, nil
}

// tailWriter keeps only the last max bytes written to it.
type tailWriter struct {
	buf []byte
	max int
}

func (w *tailWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	if len(w.buf) > 2*w.max {
		w.buf = append([]byte(nil), w.buf[len(w.buf)-w.max:]...)
	}
	return len(p), nil
}

func (w *tailWriter) last() []byte {
	if len(w.buf) > w.max {
		return w.buf[len(w.buf)-w.max:]
	}
	return w.buf
}
