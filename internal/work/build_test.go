package work

import (
	"os"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// TestMain names the build every test runs as, as the command does.
func TestMain(m *testing.M) {
	Build = "test-build"
	os.Exit(m.Run())
}

// resources lists the build of each resource record in the run's log.
func resources(t *testing.T, repo string) []string {
	t.Helper()
	recs, err := ReadLog(repo, testRun)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, r := range recs {
		if v, ok := r.Attributes["mellifera.version"]; ok && r.Attributes["error.type"] == "" {
			out = append(out, v)
		}
	}
	return out
}

// Each build that touches a run says so once, so a run's records always
// tell which builds wrote them.
func TestBuildRecordedOncePerBuild(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}}, graph.Task{ID: "b", Area: []string{"docs"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	if _, err := Start(repo, testRun, p, "b", who("B")); err != nil {
		t.Fatal(err)
	}
	if got := resources(t, repo); len(got) != 1 || got[0] != "test-build" {
		t.Fatalf("resource records = %q, want one for test-build", got)
	}
	recs, _ := ReadLog(repo, testRun)
	r := recs[0]
	for k, want := range map[string]string{"mellifera.schema.version": "1", "mellifera.run.name": testRun, "mellifera.plan.id": p.ID} {
		if r.Attributes[k] != want {
			t.Errorf("%s = %q, want %q", k, r.Attributes[k], want)
		}
	}
	if r.SeverityText != "INFO" {
		t.Errorf("severity = %s, want INFO", r.SeverityText)
	}

	Build = "other-build"
	defer func() { Build = "test-build" }()
	if err := Land(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	if got := resources(t, repo); len(got) != 2 || got[1] != "other-build" {
		t.Fatalf("resource records = %q, want test-build then other-build", got)
	}
	l, err := RunLog(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	if n := countKind(l, AnomalyMixedBuilds); n != 1 {
		t.Errorf("mixed-builds anomalies = %d, want 1: %+v", n, l.Anomalies)
	}
}

// A run driven by a build that recorded no version (as before slice 6's
// fixes) is flagged: its refusals may be missing from the records.
func TestOldBuildFlagged(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	Build = ""
	_, err := Start(repo, testRun, p, "a", who("A"))
	Build = "test-build"
	if err != nil {
		t.Fatal(err)
	}
	l, err := RunLog(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	if n := countKind(l, AnomalyOldBuild); n != 1 {
		t.Errorf("old-build anomalies = %d, want 1: %+v", n, l.Anomalies)
	}
}

func countKind(l *Log, k AnomalyKind) int {
	n := 0
	for _, a := range l.Anomalies {
		if a.Kind == k {
			n++
		}
	}
	return n
}

// logEvents is the run's log without its resource records: what tests
// about refusals and takeovers look at.
func logEvents(repo, run string) ([]TimedRecord, error) {
	recs, err := ReadLog(repo, run)
	var out []TimedRecord
	for _, r := range recs {
		if !isResource(r.LogRecord) {
			out = append(out, r)
		}
	}
	return out, err
}

// nonResource drops resource records from a log's records.
func nonResource(recs []TimedRecord) []TimedRecord {
	var out []TimedRecord
	for _, r := range recs {
		if !isResource(r.LogRecord) {
			out = append(out, r)
		}
	}
	return out
}
