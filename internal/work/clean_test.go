package work

import (
	"errors"
	"strings"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// branchExists reports whether the local branch exists.
func branchExists(t *testing.T, repo, branch string) bool {
	t.Helper()
	_, err := Git(repo, "rev-parse", "--verify", "-q", "refs/heads/"+branch)
	return err == nil
}

// refExists reports whether the reference exists.
func refExists(t *testing.T, repo, ref string) bool {
	t.Helper()
	_, err := Git(repo, "rev-parse", "--verify", "-q", ref)
	return err == nil
}

// crashedRecords returns the ERROR crashed records in the run's log.
func crashedRecords(t *testing.T, repo, run string) []LogRecord {
	t.Helper()
	recs, err := logEvents(repo, run)
	if err != nil {
		t.Fatal(err)
	}
	var out []LogRecord
	for _, r := range recs {
		if r.SeverityNumber == SeverityError && r.Attributes["error.type"] == string(ErrorTypeCrashed) {
			out = append(out, r.LogRecord)
		}
	}
	return out
}

// endAs records the next event of a started task without removing its
// worktree, as a crash between the two would leave it.
func endAs(t *testing.T, repo string, id, agent string, state State) {
	t.Helper()
	e := lastEvent(t, repo, nil, id)
	e.State = state
	if state == StateReleased {
		e.Result, e.ErrorType, e.Reason = ResultCancellation, ErrorTypeReleased, string(ErrorTypeReleased)
	}
	if err := Record(repo, testRun, agent, e); err != nil {
		t.Fatal(err)
	}
}

// plantLock leaves a landing lock, as a crashed land would.
func plantLock(t *testing.T, repo, run, id string) string {
	t.Helper()
	empty, err := Git(repo, "mktree")
	if err != nil {
		t.Fatal(err)
	}
	lock := "refs/mellifera-landing/" + run + "/" + hexID(id)
	if _, err := Git(repo, "update-ref", lock, empty, ""); err != nil {
		t.Fatal(err)
	}
	return lock
}

func TestCleanLandedAndReleased(t *testing.T) {
	needGit(t)
	for _, state := range []State{StateLanded, StateReleased} {
		t.Run(string(state), func(t *testing.T) {
			repo := commitRepo(t)
			p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
			wt, err := Start(repo, testRun, p, "a", who("A"))
			if err != nil {
				t.Fatal(err)
			}
			branch := lastEvent(t, repo, p, "a").Branch
			endAs(t, repo, "a", "A", state)

			got, err := Clean(repo, testRun, false)
			if err != nil {
				t.Fatal(err)
			}
			if !gone(t, wt) || branchExists(t, repo, branch) {
				t.Fatalf("worktree or branch kept: %+v", got)
			}
			if !branchExists(t, repo, "mellifera-work/"+testRun+"/run") {
				t.Fatal("clean removed the run branch")
			}
			if len(got.Removed) != 2 || len(got.Kept) != 0 {
				t.Fatalf("cleaned = %+v", got)
			}
			if recs := crashedRecords(t, repo, testRun); len(recs) != 0 {
				t.Fatalf("records = %+v", recs)
			}
		})
	}
}

func TestCleanRunning(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	branch := lastEvent(t, repo, p, "a").Branch

	got, err := Clean(repo, testRun, false)
	if err != nil {
		t.Fatal(err)
	}
	if gone(t, wt) || !branchExists(t, repo, branch) {
		t.Fatalf("running task's work removed: %+v", got)
	}
	if len(got.Removed) != 0 || len(got.Kept) != 2 || !strings.Contains(got.Kept[0].Why, "A") {
		t.Fatalf("cleaned = %+v", got)
	}

	if _, err := Clean(repo, testRun, true); err != nil {
		t.Fatal(err)
	}
	if !gone(t, wt) || branchExists(t, repo, branch) {
		t.Fatal("force kept the running task's work")
	}
}

// A task with no attempts left is over: its worktrees go, and its branches
// stay, holding the work for inspection. One failed attempt isn't over.
func TestCleanGivenUp(t *testing.T) {
	tests := []struct {
		name     string
		failures int
		removed  bool
	}{
		{name: "an attempt left", failures: 1},
		{name: "no attempts left", failures: 2, removed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			needGit(t)
			repo := commitRepo(t)
			p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"false"}})
			var wts, branches []string
			for range tt.failures {
				wt, err := Start(repo, testRun, p, "a", who("A"))
				if err != nil {
					t.Fatal(err)
				}
				write(t, wt, "src/new.txt", "new\n")
				if err := Land(repo, testRun, p, "a", who("A")); !errors.Is(err, ErrCheckFailed) {
					t.Fatalf("land: err = %v, want ErrCheckFailed", err)
				}
				wts, branches = append(wts, wt), append(branches, lastEvent(t, repo, p, "a").Branch)
			}

			got, err := Clean(repo, testRun, false)
			if err != nil {
				t.Fatal(err)
			}
			for _, wt := range wts {
				if gone(t, wt) != tt.removed {
					t.Errorf("worktree %s gone = %v, want %v: %+v", wt, !tt.removed, tt.removed, got)
				}
			}
			for _, b := range branches {
				if !branchExists(t, repo, b) {
					t.Errorf("branch %s removed: %+v", b, got)
				}
			}
			if tt.removed && (len(got.Removed) != len(wts) || !strings.Contains(got.Removed[0].Why, "no attempts left")) {
				t.Errorf("cleaned = %+v, want the worktrees removed as no attempts left", got)
			}
		})
	}
}

func TestCleanLandWorktree(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Git(repo, "worktree", "add", "--detach", wt+"-land", "HEAD"); err != nil {
		t.Fatal(err)
	}

	got, err := Clean(repo, testRun, false)
	if err != nil {
		t.Fatal(err)
	}
	if !gone(t, wt+"-land") || gone(t, wt) {
		t.Fatalf("land worktree kept or task worktree removed: %+v", got)
	}
	recs := crashedRecords(t, repo, testRun)
	if len(recs) != 1 || recs[0].SpanID != TaskSpanID("a") ||
		!strings.Contains(recs[0].Body, wt+"-land") || !strings.Contains(recs[0].Body, "A") {
		t.Fatalf("records = %+v", recs)
	}
}

func TestCleanLandingLock(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	lock := plantLock(t, repo, testRun, "a")

	got, err := Clean(repo, testRun, false)
	if err != nil {
		t.Fatal(err)
	}
	if !refExists(t, repo, lock) {
		t.Fatal("lock removed without force")
	}
	if recs := crashedRecords(t, repo, testRun); len(recs) != 0 {
		t.Fatalf("records without force = %+v", recs)
	}
	kept := false
	for _, k := range got.Kept {
		kept = kept || k.Path == lock
	}
	if !kept {
		t.Fatalf("lock not listed as kept: %+v", got)
	}

	if _, err := Clean(repo, testRun, true); err != nil {
		t.Fatal(err)
	}
	if refExists(t, repo, lock) {
		t.Fatal("lock kept with force")
	}
	recs := crashedRecords(t, repo, testRun)
	if len(recs) != 1 || recs[0].SpanID != TaskSpanID("a") ||
		!strings.Contains(recs[0].Body, lock) || !strings.Contains(recs[0].Body, "A") {
		t.Fatalf("records = %+v", recs)
	}
}

func TestCleanRunLandingLock(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	lock := runLandingRef(testRun)
	if _, err := takeLandingRef(repo, lock, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := Git(repo, "worktree", "add", "--detach", wt+"-land", "HEAD"); err != nil {
		t.Fatal(err)
	}

	if _, err := Clean(repo, testRun, false); err != nil {
		t.Fatal(err)
	}
	if !refExists(t, repo, lock) || gone(t, wt+"-land") {
		t.Fatal("clean removed the run landing lock or its worktree without force")
	}
	if _, err := Clean(repo, testRun, true); err != nil {
		t.Fatal(err)
	}
	if refExists(t, repo, lock) || !gone(t, wt+"-land") {
		t.Fatal("force clean kept the run landing lock or its worktree")
	}
	recs := crashedRecords(t, repo, testRun)
	if len(recs) != 2 || recs[1].SpanID != TaskSpanID("a") ||
		!strings.Contains(recs[1].Body, lock) || !strings.Contains(recs[1].Body, "A") {
		t.Fatalf("records = %+v", recs)
	}
}

func TestCleanNoClaimWorktree(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	path := repo + "/" + worktreeDir + "/" + testRun + "/" + hexID("ghost")
	if _, err := Git(repo, "worktree", "add", "--detach", path, "HEAD"); err != nil {
		t.Fatal(err)
	}
	if _, err := Clean(repo, testRun, false); err != nil {
		t.Fatal(err)
	}
	if gone(t, path) {
		t.Fatal("a worktree no claim names was removed without force")
	}
	if _, err := Clean(repo, testRun, true); err != nil {
		t.Fatal(err)
	}
	recs := crashedRecords(t, repo, testRun)
	if !gone(t, path) || len(recs) != 1 || recs[0].SpanID != TaskSpanID("ghost") ||
		!strings.Contains(recs[0].Body, "no claim") {
		t.Fatalf("records = %+v", recs)
	}
}

func TestCleanLeavesOtherRuns(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}}, graph.Task{ID: "b", Area: []string{"docs"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	other, err := Start(repo, "r2", p, "b", who("B"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Git(repo, "worktree", "add", "--detach", other+"-land", "HEAD"); err != nil {
		t.Fatal(err)
	}
	lock := plantLock(t, repo, "r2", "b")
	endAs(t, repo, "a", "A", StateLanded)

	if _, err := Clean(repo, testRun, true); err != nil {
		t.Fatal(err)
	}
	if !gone(t, wt) {
		t.Fatal("this run's worktree kept")
	}
	if gone(t, other) || gone(t, other+"-land") || !refExists(t, repo, lock) ||
		!branchExists(t, repo, "mellifera-work/r2/"+hexID("b")) {
		t.Fatal("another run's work was touched")
	}
	if recs := crashedRecords(t, repo, "r2"); len(recs) != 0 {
		t.Fatalf("records for r2 = %+v", recs)
	}
}

func TestCleanTwice(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Git(repo, "worktree", "add", "--detach", wt+"-land", "HEAD"); err != nil {
		t.Fatal(err)
	}
	plantLock(t, repo, testRun, "a")
	endAs(t, repo, "a", "A", StateLanded)

	first, err := Clean(repo, testRun, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Removed) == 0 {
		t.Fatal("first clean removed nothing")
	}
	before := len(crashedRecords(t, repo, testRun))
	second, err := Clean(repo, testRun, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Removed) != 0 || len(second.Kept) != 0 || len(crashedRecords(t, repo, testRun)) != before {
		t.Fatalf("second clean = %+v, records %d -> %d", second, before, len(crashedRecords(t, repo, testRun)))
	}
}

func TestCleanBadRun(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	if _, err := Clean(repo, "../x", false); !errors.Is(err, ErrBadRun) {
		t.Fatalf("err = %v, want ErrBadRun", err)
	}
}
