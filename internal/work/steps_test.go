package work

import (
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// A land records its merge and every check it ran, with command and exit
// code, tied to the attempt; log reads them back under that attempt.
func TestLandRecordsSteps(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"true", "test -f src/new.txt"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	if err := Land(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	recs, err := logEvents(repo, testRun)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range recs {
		if r.SpanID != "a#1" {
			t.Errorf("step %+v isn't tied to attempt a#1", r)
		}
		got = append(got, r.Attributes["mellifera.step.name"]+":"+r.Attributes["mellifera.check.command"]+":"+r.Attributes["mellifera.check.exit_code"])
	}
	want := []string{"merge::0", "check:true:0", "check:test -f src/new.txt:0"}
	if len(got) != len(want) {
		t.Fatalf("steps = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("step %d = %q, want %q", i, got[i], want[i])
		}
	}
	l, err := RunLog(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	if s := l.Tasks[0].Attempts[0].Steps; len(s) != 3 || s[2].Command != "test -f src/new.txt" || s[2].ExitCode != 0 {
		t.Errorf("attempt's steps = %+v, want merge and two checks", s)
	}
	if n := len(nonResource(l.Records)); n != 0 {
		t.Errorf("%d step records also listed as log records; steps belong to their attempt", n)
	}
}

// A failing check is a step too, with its exit code.
func TestLandRecordsFailedStep(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"true", "exit 4"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	if err := Land(repo, testRun, p, "a", who("A")); err == nil {
		t.Fatal("land passed a failing check")
	}
	l, err := RunLog(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	s := l.Tasks[0].Attempts[0].Steps
	if len(s) != 3 || s[2].Command != "exit 4" || s[2].ExitCode != 4 {
		t.Errorf("steps = %+v, want merge, true, and exit 4 with code 4", s)
	}
}
