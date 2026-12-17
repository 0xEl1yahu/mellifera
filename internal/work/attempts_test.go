package work

import (
	"errors"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// The one rule for what uses up an attempt, and so where a task stands
// (docs/SPEC.md, How an attempt ends; Reading imperfect records: an
// unknown value uses up the attempt, so a run can't retry forever).
func TestStatusAttemptRule(t *testing.T) {
	ev := func(attempt int, s State, r Result, typ ErrorType) Event {
		return Event{Task: "a", Agent: "A", Attempt: attempt, State: s, Result: r, ErrorType: typ}
	}
	claimed := func(n int) Event { return ev(n, StateClaimed, "", "") }
	tests := []struct {
		name string
		h    []Event
		want graph.TaskStatus
	}{
		{"no records", nil, graph.StatusPending},
		{"running", []Event{claimed(1)}, graph.StatusRunning},
		{"one failed land leaves a try", []Event{claimed(1), ev(1, StateFailed, ResultFailure, ErrorTypeCheckFailed)}, graph.StatusPending},
		{"out of credits and released by hand use none", []Event{
			claimed(1), ev(1, StateReleased, ResultError, ErrorTypeOutOfCredits),
			claimed(1), ev(1, StateReleased, ResultCancellation, ErrorTypeReleased),
		}, graph.StatusPending},
		{"landed on the second attempt", []Event{
			claimed(1), ev(1, StateFailed, ResultFailure, ErrorTypeConflict), claimed(2), ev(2, StateLanded, "", ""),
		}, graph.StatusPassed},
		{"agent-failed twice", []Event{
			claimed(1), ev(1, StateReleased, ResultError, ErrorTypeAgentFailed),
			claimed(2), ev(2, StateReleased, ResultError, ErrorTypeAgentFailed),
		}, graph.StatusFailed},
		{"a failed land and an agent failure", []Event{
			claimed(1), ev(1, StateFailed, ResultFailure, ErrorTypeCheckFailed),
			claimed(2), ev(2, StateReleased, ResultError, ErrorTypeAgentFailed),
		}, graph.StatusFailed},
		{"an unknown error type uses the attempt", []Event{
			claimed(1), ev(1, StateReleased, ResultError, "timeout"),
			claimed(2), ev(2, StateReleased, ResultError, "timeout"),
		}, graph.StatusFailed},
		{"an unknown result uses the attempt", []Event{
			claimed(1), ev(1, StateReleased, "lost", ""),
			claimed(2), ev(2, StateReleased, "lost", ""),
		}, graph.StatusFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := status(tt.h); got != tt.want {
				t.Errorf("status = %v, want %v", got, tt.want)
			}
		})
	}
}

// start, next, the log and the report count attempts the same way: after
// two attempts that ended with a value the spec doesn't list, a is failed
// everywhere, its dependant b is skipped, and start refuses a third.
func TestAttemptsAgreeOnUnknownValues(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}},
		graph.Task{ID: "b", Area: []string{"lib"}, DependsOn: []string{"a"}})
	for want := 1; want <= 2; want++ {
		if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
			t.Fatalf("start %d: %v", want, err)
		}
		e := lastEvent(t, repo, p, "a")
		if e.Attempt != want {
			t.Errorf("start %d is attempt %d", want, e.Attempt)
		}
		e.State, e.Result, e.ErrorType = StateReleased, ResultError, "timeout"
		if err := Record(repo, testRun, "A", e); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Start(repo, testRun, p, "a", who("A")); !errors.Is(err, ErrNoAttemptsLeft) {
		t.Errorf("a third start = %v, want ErrNoAttemptsLeft", err)
	}
	st, _, err := Statuses(repo, testRun, p)
	if err != nil || st["a"] != graph.StatusFailed {
		t.Errorf("Statuses: a = %v, %v; want failed", st["a"], err)
	}
	n, err := NextActions(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	do := map[string]Do{}
	for _, a := range n.Actions {
		do[a.Task] = a.Do
	}
	if do["a"] != DoGiveUp || do["b"] != DoSkip {
		t.Errorf("actions = %+v, want a give-up and b skip", n.Actions)
	}
	l, err := RunLog(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]graph.TaskStatus{}
	for _, tl := range l.Tasks {
		got[tl.Task] = tl.Status
	}
	if got["a"] != graph.StatusFailed || got["b"] != graph.StatusPending {
		t.Errorf("RunLog statuses = %v, want a failed, b pending", got)
	}
}
