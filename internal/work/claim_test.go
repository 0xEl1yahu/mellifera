package work

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
)

const testRun = "r1"

func claimed(task, agent string) Event {
	return Event{
		Task: task, Fingerprint: "tk_1", Agent: agent,
		Worktree: "/wt/" + agent, Branch: "mellifera/" + task,
		Attempt: 1, State: StateClaimed,
	}
}

func TestClaimRace(t *testing.T) {
	needGit(t)
	repo := newRepo(t)

	const n = 20
	errs := make([]error, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs[i] = Claim(repo, testRun, claimed("a", fmt.Sprintf("agent-%d", i)))
		}()
	}
	close(start)
	wg.Wait()

	winner := -1
	for i, err := range errs {
		if err == nil {
			if winner >= 0 {
				t.Fatalf("two winners: agent-%d and agent-%d", winner, i)
			}
			winner = i
		}
	}
	if winner < 0 {
		t.Fatalf("no winner: %v", errs)
	}
	want := fmt.Sprintf("agent-%d", winner)
	for i, err := range errs {
		if i == winner {
			continue
		}
		if !errors.Is(err, ErrClaimed) {
			t.Fatalf("agent-%d: err = %v, want ErrClaimed", i, err)
		}
		var ce *ClaimedError
		if !errors.As(err, &ce) || ce.Agent != want || ce.State != StateClaimed {
			t.Fatalf("agent-%d: err = %#v, want held by %s", i, err, want)
		}
	}

	h, err := History(repo, testRun, "a")
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != 1 || h[0].Agent != want {
		t.Fatalf("history = %+v, want one event by %s", h, want)
	}
}

func TestClaimTakeover(t *testing.T) {
	needGit(t)
	repo := newRepo(t)
	if err := Claim(repo, testRun, claimed("a", "A")); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		agent   string
		task    string
		wantErr error
	}{
		{name: "another agent can't record", agent: "B", task: "a", wantErr: ErrNotHolder},
		{name: "no claim to record on", agent: "A", task: "nope", wantErr: ErrNotClaimed},
		{name: "another agent can't claim", agent: "B", task: "a", wantErr: ErrClaimed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error
			if tt.wantErr == ErrClaimed {
				err = Claim(repo, testRun, claimed(tt.task, tt.agent))
			} else {
				err = Record(repo, testRun, tt.agent, Event{Task: tt.task, State: StateLanded})
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}

	h, err := History(repo, testRun, "a")
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != 1 || h[0].Agent != "A" || h[0].State != StateClaimed {
		t.Fatalf("history = %+v, want A's claim only", h)
	}
}

func TestClaimHistory(t *testing.T) {
	needGit(t)
	repo := newRepo(t)

	tests := []struct {
		name string
		task string
	}{
		{name: "plain id", task: "build"},
		{name: "id git refuses in a ref", task: "a..b.lock"},
		{name: "leading dot", task: ".x"},
		{name: "spaces and slashes", task: "a b/c~^:?*[\\"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first := claimed(tt.task, "A")
			failed := Event{Task: tt.task, Attempt: 1, State: StateFailed,
				Reason: "check failed", Error: "go test\nFAIL\n\x00 \"quoted\""}
			landed := Event{Task: tt.task, Attempt: 2, State: StateLanded}

			if err := Claim(repo, testRun, first); err != nil {
				t.Fatal(err)
			}
			// The holder claiming again is told so, and adds nothing.
			if err := Claim(repo, testRun, first); !errors.Is(err, ErrAlreadyHeld) {
				t.Fatalf("same agent claiming again: %v, want ErrAlreadyHeld", err)
			}
			for _, e := range []Event{failed, landed} {
				if err := Record(repo, testRun, "A", e); err != nil {
					t.Fatal(err)
				}
			}

			got, err := History(repo, testRun, tt.task)
			if err != nil {
				t.Fatal(err)
			}
			failed.Agent, landed.Agent = "A", "A"
			want := []Event{first, failed, landed}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("history =\n%+v\nwant\n%+v", got, want)
			}
		})
	}

	if h, err := History(repo, testRun, "never-claimed"); err != nil || len(h) != 0 {
		t.Fatalf("unclaimed history = %v, %v; want empty", h, err)
	}
}

func TestClaimRefusesBadEvent(t *testing.T) {
	needGit(t)
	repo := newRepo(t)

	tests := []struct {
		name string
		e    Event
	}{
		{name: "no task", e: Event{Agent: "A", State: StateClaimed}},
		{name: "no agent", e: Event{Task: "a", State: StateClaimed}},
		{name: "not a claim", e: Event{Task: "a", Agent: "A", State: StateLanded}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Claim(repo, testRun, tt.e); !errors.Is(err, ErrBadEvent) {
				t.Fatalf("err = %v, want ErrBadEvent", err)
			}
		})
	}
}

func TestBadRun(t *testing.T) {
	needGit(t)
	repo := newRepo(t)
	tests := []struct {
		run string
		ok  bool
	}{
		{"r1", true},
		{"rate-limits_2.b", true},
		{"", false},
		{".hidden", false},
		{"-flag", false},
		{"a..b", false},
		{"run.lock", false},
		{"a/b", false},
		{"a b", false},
		{"a~1", false},
		{"é", false},
	}
	for _, tt := range tests {
		t.Run(tt.run, func(t *testing.T) {
			err := Claim(repo, tt.run, claimed("a", "A"))
			if got := !errors.Is(err, ErrBadRun); got != tt.ok {
				t.Fatalf("Claim with run %q: err = %v, want ok %v", tt.run, err, tt.ok)
			}
			if _, err := History(repo, tt.run, "a"); errors.Is(err, ErrBadRun) == tt.ok {
				t.Fatalf("History with run %q: err = %v", tt.run, err)
			}
		})
	}
}
