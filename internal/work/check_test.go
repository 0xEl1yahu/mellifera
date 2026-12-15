package work

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"time"
)

func TestRunChecks(t *testing.T) {
	tests := []struct {
		name     string
		commands []string
		want     *CheckFailure // nil when every command passes
	}{
		{name: "no commands", commands: nil},
		{name: "all pass", commands: []string{"true", "echo ok"}},
		{
			name:     "second fails",
			commands: []string{"echo first", "echo boom; exit 3", "echo never > ran.txt"},
			want:     &CheckFailure{Command: "echo boom; exit 3", ExitCode: 3, Output: "boom\n"},
		},
		{
			name:     "stderr is kept with stdout",
			commands: []string{"echo out; echo err >&2; exit 1"},
			want:     &CheckFailure{Command: "echo out; echo err >&2; exit 1", ExitCode: 1, Output: "out\nerr\n"},
		},
		{
			name:     "long output is cut from the front",
			commands: []string{"head -c 1000 /dev/zero | tr '\\0' a; head -c 65536 /dev/zero | tr '\\0' b; exit 1"},
			want: &CheckFailure{
				Command:  "head -c 1000 /dev/zero | tr '\\0' a; head -c 65536 /dev/zero | tr '\\0' b; exit 1",
				ExitCode: 1,
				Output:   strings.Repeat("b", MaxCheckOutput),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			got, err := RunChecks(dir, tt.commands)
			if err != nil {
				t.Fatalf("RunChecks error: %v", err)
			}
			if (got == nil) != (tt.want == nil) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
			if got != nil && *got != *tt.want {
				t.Errorf("got %q exit %d output len %d, want %q exit %d output len %d",
					got.Command, got.ExitCode, len(got.Output), tt.want.Command, tt.want.ExitCode, len(tt.want.Output))
			}
		})
	}
}

func TestRunChecksRunsInDir(t *testing.T) {
	dir := t.TempDir()
	got, err := RunChecks(dir, []string{"pwd -P; exit 1"})
	if err != nil || got == nil {
		t.Fatalf("got %+v, %v", got, err)
	}
	if !strings.HasSuffix(strings.TrimSpace(got.Output), strings.TrimPrefix(dir, "/private")) {
		t.Errorf("ran in %q, want %q", got.Output, dir)
	}
}

func TestRunChecksStopsAtFirstFailure(t *testing.T) {
	dir := t.TempDir()
	if _, err := RunChecks(dir, []string{"exit 1", "touch ran.txt"}); err != nil {
		t.Fatal(err)
	}
	got, err := RunChecks(dir, []string{"test ! -e ran.txt"})
	if err != nil || got != nil {
		t.Errorf("a command after the failure ran: %+v, %v", got, err)
	}
}

func TestRunChecksCannotRun(t *testing.T) {
	_, err := RunChecks("/no/such/dir/for/mellifera", []string{"true"})
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %v, want an error wrapping fs.ErrNotExist", err)
	}
}

// A check killed by a signal (a crash, an out-of-memory kill) failed: it must
// be reported like any other failing check, with its output and the signal.
func TestRunChecksKilled(t *testing.T) {
	f, err := RunChecks(t.TempDir(), []string{"echo before; kill -KILL $$"})
	if err != nil {
		t.Fatalf("err = %v, want a CheckFailure", err)
	}
	if f == nil || f.ExitCode != 128+9 || !strings.Contains(f.Output, "before") || !strings.Contains(f.Output, "signal") {
		t.Fatalf("failure = %+v, want exit 137 with the output and the signal", f)
	}
}

// A check that leaves a background process behind (a test database, a server)
// has still finished when its shell exits: RunChecks must not wait for that
// process to close the output.
func TestRunChecksBackgroundProcess(t *testing.T) {
	done := make(chan struct{})
	var f *CheckFailure
	var err error
	go func() {
		defer close(done)
		f, err = RunChecks(t.TempDir(), []string{"(sleep 30 &); echo started; true"})
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("RunChecks still waiting 10s after the check exited")
	}
	if f != nil || err != nil {
		t.Fatalf("got %+v, %v; want a pass", f, err)
	}
}

// Every command that ran is a step with its exit code, passing or not, so a
// record can prove which checks passed.
func TestRunCheckSteps(t *testing.T) {
	tests := []struct {
		name     string
		commands []string
		codes    []int
		failed   bool
	}{
		{"all pass", []string{"true", "exit 0", "echo hi"}, []int{0, 0, 0}, false},
		{"the second fails", []string{"true", "exit 3", "true"}, []int{0, 3}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps, f, err := RunCheckSteps(t.TempDir(), tt.commands)
			if err != nil {
				t.Fatal(err)
			}
			if (f != nil) != tt.failed {
				t.Errorf("failure = %+v, want failed %v", f, tt.failed)
			}
			if len(steps) != len(tt.codes) {
				t.Fatalf("steps = %+v, want %d", steps, len(tt.codes))
			}
			for i, s := range steps {
				if s.Command != tt.commands[i] || s.ExitCode != tt.codes[i] || s.Duration < 0 {
					t.Errorf("step %d = %+v, want %q exit %d", i, s, tt.commands[i], tt.codes[i])
				}
			}
		})
	}
}
