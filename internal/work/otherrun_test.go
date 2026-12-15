package work

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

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

// An unreadable claim in another run can't be compared, so it blocks start
// like any claim that may overlap, naming the run and how to recover. The
// recovery is explicit, release --force in that run, and it keeps every
// record: it appends a release after the unreadable one, then start goes on.
func TestOtherRunUnreadableClaim(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	theirs := startPlan(t, graph.Task{ID: "x", Area: []string{"src"}})
	wt, err := Start(repo, "other", theirs, "x", who("B"))
	if err != nil {
		t.Fatal(err)
	}
	ref := claimRef("other", "x")
	WriteRaw(t, repo, ref, RawCommit{Msg: "{oops", Time: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)})
	mine := startPlan(t, graph.Task{ID: "y", Area: []string{"src/y"}})

	_, err = Start(repo, testRun, mine, "y", who("A"))
	var ae *AreaInOtherRunError
	if !errors.Is(err, ErrAreaInOtherRun) || !errors.As(err, &ae) || ae.Run != "other" || ae.Other != "x" ||
		!strings.Contains(err.Error(), "release x --run other --force") {
		t.Fatalf("start beside an unreadable claim = %v, want area-in-other-run naming run other and the release", err)
	}
	if err := Release(repo, "other", theirs, "x", who("A"), ErrorTypeReleased, "", false); !errors.Is(err, ErrUnreadableClaim) {
		t.Errorf("release without --force = %v, want ErrUnreadableClaim", err)
	}
	if err := Release(repo, "other", theirs, "x", who("A"), ErrorTypeReleased, "", true); err != nil {
		t.Fatalf("release --force = %v", err)
	}
	if err := Release(repo, "other", theirs, "x", who("A"), ErrorTypeReleased, "", true); !errors.Is(err, ErrNotClaimed) {
		t.Errorf("a second release --force = %v, want ErrNotClaimed", err)
	}
	if _, err := Start(repo, testRun, mine, "y", who("A")); err != nil {
		t.Errorf("start after the release = %v", err)
	}

	// Every record is kept: claimed, the unreadable one, then the release.
	raws, _, err := readRaw(repo, ref)
	if err != nil || len(raws) != 3 || raws[1].Msg != "{oops" {
		t.Fatalf("records = %+v, %v; want 3 with the unreadable one kept", raws, err)
	}
	c := readEvents("x", ref, raws)
	if n := len(c.shown); n != 2 || c.shown[1].State != StateReleased || c.shown[1].Agent != "A" || c.shown[1].Worktree != wt {
		t.Errorf("readable events = %+v; want the claim, then a release by A naming its worktree", c.shown)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Errorf("the worktree was removed: %v", err)
	}
}
