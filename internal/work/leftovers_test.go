package work

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// warnRecords returns the run's WARN records with the given error.type.
func warnRecords(t *testing.T, repo string, typ ErrorType) []LogRecord {
	t.Helper()
	recs, err := logEvents(repo, testRun)
	if err != nil {
		t.Fatal(err)
	}
	var out []LogRecord
	for _, r := range recs {
		if r.SeverityNumber == SeverityWarn && r.Attributes["error.type"] == string(typ) {
			out = append(out, r.LogRecord)
		}
	}
	return out
}

func TestLandCleanupFailed(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	// A locked worktree can't be removed, even with --force.
	beforeCleanup = func(repo, wt string) {
		if _, err := Git(repo, "worktree", "lock", wt); err != nil {
			t.Fatal(err)
		}
	}
	defer func() { beforeCleanup = nil }()

	if err := Land(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatalf("land: %v", err)
	}
	if got := lastEvent(t, repo, p, "a"); got.State != StateLanded {
		t.Fatalf("last event = %+v, want landed", got)
	}
	recs := warnRecords(t, repo, ErrorTypeCleanupFailed)
	if len(recs) != 1 {
		t.Fatalf("got %d cleanup-failed records, want 1: %+v", len(recs), recs)
	}
	r := recs[0]
	if r.SpanID != TaskSpanID("a") || r.TraceID != TraceID(testRun) || r.Attributes["gen_ai.agent.id"] != "A" {
		t.Errorf("record = %+v", r)
	}
	if r.Body == "" {
		t.Error("record has no body")
	}
}

func TestLandRunBranchCheckedOut(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	other := filepath.Join(t.TempDir(), "other")
	if _, err := Git(repo, "worktree", "add", other, "mellifera-work/"+testRun+"/run"); err != nil {
		t.Fatal(err)
	}
	before := revParse(t, repo, testRunRef)

	err = Land(repo, testRun, p, "a", who("A"))
	if !errors.Is(err, ErrRunBranchCheckedOut) {
		t.Fatalf("err = %v, want ErrRunBranchCheckedOut", err)
	}
	if got := revParse(t, repo, testRunRef); got != before {
		t.Errorf("run branch moved: %s -> %s", before, got)
	}
	if got := lastEvent(t, repo, p, "a"); got.State != StateClaimed {
		t.Errorf("last event = %+v, want still claimed", got)
	}
	recs := warnRecords(t, repo, ErrorTypeRunBranchCheckedOut)
	if len(recs) != 1 {
		t.Fatalf("got %d records, want 1: %+v", len(recs), recs)
	}
	if recs[0].SpanID != TaskSpanID("a") || recs[0].Attributes["gen_ai.agent.id"] != "A" {
		t.Errorf("record = %+v", recs[0])
	}
}
