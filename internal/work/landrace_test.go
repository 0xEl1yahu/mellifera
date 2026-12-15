package work

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// landHeld starts a land of task a whose check waits for a file, and returns
// once the check is running, so the land holds its lock. let lets the check
// pass; done gives land's result.
func landHeld(t *testing.T) (repo string, p *graph.Plan, let func(), done <-chan error) {
	t.Helper()
	repo = commitRepo(t)
	gate := filepath.Join(t.TempDir(), "go")
	started := filepath.Join(t.TempDir(), "started")
	p = landPlan(t, graph.Task{ID: "a", Area: []string{"src"},
		DoneWhen: []string{"touch " + started + "; while [ ! -f " + gate + " ]; do sleep 0.05; done"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	ch := make(chan error, 1)
	go func() { ch <- Land(repo, testRun, p, "a", who("A")) }()
	for i := 0; ; i++ {
		if _, err := os.Stat(started); err == nil {
			break
		}
		if i > 400 {
			t.Fatal("the check never started")
		}
		time.Sleep(25 * time.Millisecond)
	}
	let = func() {
		if err := os.WriteFile(gate, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return repo, p, let, ch
}

// A release while the task is landing is refused, by its holder or forced
// by another agent, and the land then lands: the run branch has the work and
// the claim ends landed (docs/SPEC.md: an interrupted land changes nothing).
func TestLandRefusesReleaseWhileLanding(t *testing.T) {
	needGit(t)
	for _, tc := range []struct {
		name  string
		agent string
		force bool
	}{
		{"holder", "A", false},
		{"forced by another", "B", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, p, let, done := landHeld(t)
			err := Release(repo, testRun, p, "a", who(tc.agent), ErrorTypeOutOfCredits, "", tc.force)
			let()
			if !errors.Is(err, ErrLandRunning) {
				t.Errorf("release while landing = %v, want ErrLandRunning", err)
			}
			if err := <-done; err != nil {
				t.Fatalf("land = %v", err)
			}
			if e := lastEvent(t, repo, p, "a"); e.State != StateLanded {
				t.Errorf("claim ends %s, want landed", e.State)
			}
			if got, err := Git(repo, "show", testRunRef+":src/new.txt"); err != nil || got != "new" {
				t.Errorf("run branch src/new.txt = %q, %v", got, err)
			}
		})
	}
}

// The run branch moves only together with the landed record: if the claim
// changes before land records (here a writer that ignores the lock), land
// fails, the run branch stays where it was and nothing says landed.
func TestLandMovesBranchOnlyWithRecord(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"test -f src/new.txt"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	before := revParse(t, repo, testRunRef)
	beforeLandCommit = func() {
		claim := lastEvent(t, repo, p, "a")
		e := claim
		e.Agent, e.State, e.Result, e.ErrorType = "B", StateReleased, ResultCancellation, ErrorTypeReleased
		if err := appendAfter(repo, testRun, claim, e); err != nil {
			t.Fatal(err)
		}
	}
	defer func() { beforeLandCommit = nil }()

	err = Land(repo, testRun, p, "a", who("A"))
	if !errors.Is(err, ErrClaimMoved) {
		t.Errorf("land = %v, want ErrClaimMoved", err)
	}
	if after := revParse(t, repo, testRunRef); after != before {
		t.Errorf("run branch moved to %s without a landed record", after)
	}
	if e := lastEvent(t, repo, p, "a"); e.State != StateReleased {
		t.Errorf("claim ends %s, want the release that got in first", e.State)
	}
}
