package work

import (
	"errors"
	"strings"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

func TestOtherRun(t *testing.T) {
	needGit(t)
	tests := []struct {
		name string
		// theirs is the area of the task in the other run; end is how its
		// attempt ended ("" = still running); sameRun puts it in this run.
		theirs  []string
		end     State
		sameRun bool
		mine    []string
		refused bool
	}{
		{name: "running claim in a parent folder", theirs: []string{"internal/api"}, mine: []string{"internal/api/v2"}, refused: true},
		{name: "running claim in a sub folder", theirs: []string{"internal/api/v2"}, mine: []string{"internal/api"}, refused: true},
		{name: "sibling folder with the same prefix", theirs: []string{"internal/api"}, mine: []string{"internal/apix"}},
		{name: "landed task", theirs: []string{"internal/api"}, end: StateLanded, mine: []string{"internal/api/v2"}},
		{name: "released task", theirs: []string{"internal/api"}, end: StateReleased, mine: []string{"internal/api/v2"}},
		{name: "this run's own claim", theirs: []string{"internal/api"}, sameRun: true, mine: []string{"internal/api/v2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			run := "other"
			if tt.sameRun {
				run = testRun
			}
			if _, err := Start(repo, run, startPlan(t, graph.Task{ID: "x", Area: tt.theirs}), "x", who("B")); err != nil {
				t.Fatal(err)
			}
			if tt.end != "" {
				if err := Record(repo, run, "B", Event{Task: "x", State: tt.end}); err != nil {
					t.Fatal(err)
				}
			}
			_, err := Start(repo, testRun, startPlan(t, graph.Task{ID: "y", Area: tt.mine}), "y", who("A"))
			recs, rerr := logEvents(repo, testRun)
			if rerr != nil {
				t.Fatal(rerr)
			}
			if !tt.refused {
				if err != nil || len(recs) != 0 {
					t.Fatalf("err = %v, log = %d records; want a start and no record", err, len(recs))
				}
				return
			}
			var oe *AreaInOtherRunError
			if !errors.Is(err, ErrAreaInOtherRun) || !errors.As(err, &oe) ||
				oe.Run != "other" || oe.Other != "x" {
				t.Fatalf("err = %#v, want area-in-other-run naming other and x", err)
			}
			if len(recs) != 1 || recs[0].SeverityText != "WARN" ||
				recs[0].Attributes["error.type"] != string(ErrorTypeAreaInOtherRun) {
				t.Fatalf("log = %+v, want one WARN area-in-other-run record", recs)
			}
			if claimExists(t, repo, nil, "y") {
				t.Fatal("a refused start left a claim")
			}
		})
	}
}

// Another run's running claim with no area recorded (made before claims
// recorded it) can't be ruled out, so it blocks, and says why.
func TestOtherRunUnknownArea(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if err := Claim(repo, "older", Event{Task: "x", Agent: "B", Harness: "h", Attempt: 1, State: StateClaimed}); err != nil {
		t.Fatal(err)
	}
	_, err := Start(repo, testRun, p, "a", who("A"))
	if !errors.Is(err, ErrAreaInOtherRun) || !strings.Contains(err.Error(), "not recorded") {
		t.Errorf("err = %v; want ErrAreaInOtherRun saying the other area isn't recorded", err)
	}
}
