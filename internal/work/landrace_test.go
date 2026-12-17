package work

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

// TestLandApproval uses real approvals and holds the shell check at a file
// gate, so the approval moves after the check starts and before it returns.
func TestLandApproval(t *testing.T) {
	needGit(t)
	for _, tc := range []struct {
		name, phase string
		fails       bool
		unrelated   bool
	}{
		{name: "changed before land", phase: "before"},
		{name: "changed during passing check", phase: "check"},
		{name: "changed during failing check", phase: "check", fails: true},
		{name: "changed just before publish", phase: "publish"},
		{name: "unrelated approval keeps checked merge", phase: "check", unrelated: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, signals := commitRepo(t), t.TempDir()
			count := filepath.Join(signals, "count")
			gate := filepath.Join(signals, "go")
			quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
			check := "printf x >> " + quote(count)
			if tc.phase == "check" {
				check += "; while [ ! -f " + quote(gate) + " ]; do sleep 0.05; done"
			}
			if tc.fails {
				check += "; exit 1"
			}
			p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{check}},
				graph.Task{ID: "b", Area: []string{"docs"}})
			approve := func(g *graph.Graph, want int) {
				t.Helper()
				raw, err := json.Marshal(g)
				if err != nil {
					t.Fatal(err)
				}
				v, added, err := approveRaw(repo, testRun, raw, "Eli")
				if err != nil || !added || v.Version != want {
					t.Fatalf("approval = %+v, added %v, %v; want new version %d", v, added, err, want)
				}
			}
			approve(p.Graph, 1)
			wt, err := Start(repo, testRun, p, "a", who("A"))
			if err != nil {
				t.Fatal(err)
			}
			write(t, wt, "src/new.txt", "new\n")
			before := revParse(t, repo, testRunRef)
			claim := revParse(t, repo, claimRef(testRun, "a"))
			edited := *p.Graph
			edited.Tasks = slices.Clone(p.Graph.Tasks)
			if tc.unrelated {
				edited.Tasks[1].Instructions = "An unrelated edit"
			} else {
				edited.Tasks[0].DoneWhen = []string{"true"}
			}
			land := func() error { return Land(repo, testRun, p, "a", who("A")) }
			switch tc.phase {
			case "before":
				approve(&edited, 2)
				err = land()
			case "publish":
				beforeLandCommit = func() { approve(&edited, 2) }
				defer func() { beforeLandCommit = nil }()
				err = land()
			case "check":
				done := make(chan error, 1)
				finished := make(chan struct{})
				go func() {
					defer close(finished)
					done <- land()
				}()
				t.Cleanup(func() {
					if err := os.WriteFile(gate, nil, 0o644); err != nil {
						t.Error(err)
						return
					}
					<-finished
				})
				waitForLandingCheck(t, count, done)
				approve(&edited, 2)
				if err := os.WriteFile(gate, nil, 0o644); err != nil {
					t.Fatal(err)
				}
				err = <-done
			}

			if tc.unrelated {
				if err != nil {
					t.Fatalf("land = %v, want success", err)
				}
				if got, err := Git(repo, "show", testRunRef+":src/new.txt"); err != nil || got != "new" {
					t.Errorf("run branch file = %q, %v", got, err)
				}
				if got := lastEvent(t, repo, p, "a").State; got != StateLanded {
					t.Errorf("claim state = %s, want landed", got)
				}
				if got, err := os.ReadFile(count); err != nil || string(got) != "x" {
					t.Errorf("check ran %d times, want once: %v", len(got), err)
				}
				return
			}

			if !errors.Is(err, ErrPlanChanged) {
				t.Errorf("land = %v, want ErrPlanChanged", err)
			}
			if got := revParse(t, repo, testRunRef); got != before {
				t.Error("stale merge moved the run branch")
			}
			if got := revParse(t, repo, claimRef(testRun, "a")); got != claim {
				t.Error("stale outcome changed the claim")
			}
			if _, err := os.Stat(wt); err != nil {
				t.Errorf("worktree was not kept: %v", err)
			}
			records, err := logEvents(repo, testRun)
			if err != nil || !slices.ContainsFunc(records, func(r TimedRecord) bool {
				return r.SeverityNumber == SeverityWarn && r.Attributes["error.type"] == string(ErrorTypePlanChanged)
			}) {
				t.Errorf("missing plan-changed refusal in log: %+v, %v", records, err)
			}
			if tc.phase == "before" {
				if _, err := os.Stat(count); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("stale check ran after the new approval: %v", err)
				}
			}
		})
	}
}

func waitForLandingCheck(t *testing.T, count string, done <-chan error) {
	t.Helper()
	timeout := time.NewTimer(10 * time.Second)
	defer timeout.Stop()
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			t.Fatalf("land finished before its check gate: %v", err)
		case <-timeout.C:
			t.Fatal("landing check did not reach its gate")
		case <-tick.C:
			if _, err := os.Stat(count); err == nil {
				return
			}
		}
	}
}

func TestLandRetriesMovedRun(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	count := filepath.Join(t.TempDir(), "count")
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"},
		DoneWhen: []string{"test -f src/new.txt && printf x >> " + count}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	base := revParse(t, repo, testRunRef)
	tree := revParse(t, repo, base+"^{tree}")
	external, err := GitWith(repo, identity, "external move\n", "commit-tree", tree, "-p", base)
	if err != nil {
		t.Fatal(err)
	}
	beforeLandCommit = func() {
		beforeLandCommit = nil
		if _, err := Git(repo, "update-ref", testRunRef, external, base); err != nil {
			t.Fatal(err)
		}
	}
	defer func() { beforeLandCommit = nil }()
	if err := Land(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	if got := revParse(t, repo, testRunRef+"^1"); got != external {
		t.Fatalf("first parent = %s, want external move %s", got, external)
	}
	if data, err := os.ReadFile(count); err != nil || string(data) != "xx" {
		t.Fatalf("check ran %d times, want initial check and retry: %v", len(data), err)
	}
}

func TestLandRejectsReplacedRunLock(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	base := revParse(t, repo, testRunRef)
	claim := revParse(t, repo, claimRef(testRun, "a"))
	lock := runLandingRef(testRun)
	var next string
	beforeLandCommit = func() {
		token := revParse(t, repo, lock)
		if _, err := Git(repo, "update-ref", "-d", lock, token); err != nil {
			t.Fatal(err)
		}
		var err error
		next, err = takeLandingRef(repo, lock, "b")
		if err != nil {
			t.Fatal(err)
		}
	}
	defer func() { beforeLandCommit = nil }()
	if err := Land(repo, testRun, p, "a", who("A")); !errors.Is(err, ErrLandRunning) {
		t.Fatalf("stale land = %v, want ErrLandRunning", err)
	}
	if revParse(t, repo, testRunRef) != base || revParse(t, repo, claimRef(testRun, "a")) != claim {
		t.Fatal("stale land changed the run branch or claim")
	}
	if got := revParse(t, repo, lock); got != next {
		t.Fatalf("run landing lock = %s, want successor token %s", got, next)
	}
}
