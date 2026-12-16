package render

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/0xEl1yahu/mellifera/internal/graph"
	"github.com/0xEl1yahu/mellifera/internal/work"
)

// longError is a check's output of n lines.
func longError(n int) string {
	var lines []string
	for i := 1; i <= n; i++ {
		lines = append(lines, fmt.Sprintf("line %d", i))
	}
	return strings.Join(lines, "\n")
}

// sampleReportLog is a run on testdata/input.json: T1 and T3 landed, T2
// failed both attempts, so T4 is skipped, and T5 isn't started. T3 landed
// before land recorded the revision, so it has none. The times are fixed.
func sampleReportLog() *work.Log {
	t0 := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	ok := func(cmd string) work.Step { return work.Step{Name: "check", Command: cmd, Duration: time.Second} }
	return &work.Log{
		Run: "rate-limits",
		Tasks: []work.TaskLog{
			{Task: "T1", Attempts: []work.Attempt{{
				Number: 1, Start: t0, End: t0.Add(time.Minute), Result: work.ResultSuccess,
				Steps:          []work.Step{{Name: "merge"}, ok("go test ./internal/limit/...")},
				LandedRevision: "3f1c9a2b7d4e5f60718293a4b5c6d7e8f9012345",
			}}, Status: graph.StatusPassed},
			{Task: "T2", Attempts: []work.Attempt{
				{
					Number: 1, Start: t0, End: t0.Add(time.Minute), Result: work.ResultFailure,
					ErrorType: work.ErrorTypeCheckFailed, Error: "go test ./internal/api/...\nFAIL",
					Steps: []work.Step{{Name: "merge"}, {Name: "check", Command: "go test ./internal/api/...", ExitCode: 1}},
				},
				{
					Number: 2, Start: t0.Add(2 * time.Minute), End: t0.Add(3 * time.Minute), Result: work.ResultError,
					ErrorType: work.ErrorTypeAgentFailed, Error: longError(25),
				},
			}, Status: graph.StatusFailed},
			{Task: "T3", Attempts: []work.Attempt{{
				Number: 1, Start: t0, End: t0.Add(time.Minute), Result: work.ResultSuccess,
				Steps: []work.Step{{Name: "merge"}, ok("go test ./internal/config/...")},
			}}, Status: graph.StatusPassed},
			{Task: "T4"},
			{Task: "T5"},
		},
		Anomalies: []work.Anomaly{
			{Kind: work.AnomalyDuplicate, Task: "T2", Ref: "refs/mellifera/rate-limits/54", Index: 3, Detail: "same as record 2"},
		},
	}
}

// skips is what the caller hands the renderer: the tasks that won't run and
// the failed task above each. Here graph's own views give it; the commands
// get it from work.Evaluate.
func skips(p *graph.Plan, l *work.Log) ([]string, map[string]string) {
	st := map[string]graph.TaskStatus{}
	for _, t := range l.Tasks {
		st[t.Task] = t.Status
	}
	skip := graph.NotRun(p.Graph, st)
	because := map[string]string{}
	for _, id := range skip {
		because[id] = graph.FailedAbove(p, st, id)
	}
	return skip, because
}

func TestReport(t *testing.T) {
	input := read(t, "testdata/input.json")
	tests := []struct {
		name   string
		render func(*bytes.Buffer, *work.Log, *graph.Plan, []string, map[string]string) error
		golden string
	}{
		{"json", func(b *bytes.Buffer, l *work.Log, p *graph.Plan, skip []string, because map[string]string) error {
			return Report(b, l, p, skip, because)
		}, "testdata/report.json"},
		{"text", func(b *bytes.Buffer, l *work.Log, p *graph.Plan, skip []string, because map[string]string) error {
			return ReportText(b, l, p, skip, because)
		}, "testdata/report.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b bytes.Buffer
			l, p := sampleReportLog(), plan(t, input)
			skip, because := skips(p, l)
			if err := tt.render(&b, l, p, skip, because); err != nil {
				t.Fatal(err)
			}
			if want := read(t, tt.golden); b.String() != want {
				t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
			}
		})
	}
}

// Each section holds only what its rule says. These are the cases the golden
// run doesn't reach.
func TestReportSections(t *testing.T) {
	input := read(t, "testdata/input.json")
	t0 := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	ended := func(r work.Result, e work.ErrorType) work.Attempt {
		return work.Attempt{Number: 1, Start: t0, End: t0.Add(time.Minute), Result: r, ErrorType: e}
	}
	tests := []struct {
		name         string
		tasks        []work.TaskLog
		built        []string // task IDs, in order
		failed       []string
		skipped      []string
		skippedBy    string // the task T4 names, if skipped
		wantNoChecks bool
	}{
		{"empty run", nil, nil, nil, nil, "", true},
		{"running task is neither built nor failed",
			[]work.TaskLog{{Task: "T1", Attempts: []work.Attempt{{Number: 1, Start: t0}}, Status: graph.StatusRunning}},
			nil, nil, nil, "", true},
		{"one failed attempt leaves one to try",
			[]work.TaskLog{{Task: "T2", Attempts: []work.Attempt{ended(work.ResultFailure, work.ErrorTypeCheckFailed)}, Status: graph.StatusPending}},
			nil, nil, nil, "", true},
		{"out of credits and release by hand use no attempt",
			[]work.TaskLog{{Task: "T2", Attempts: []work.Attempt{
				ended(work.ResultError, work.ErrorTypeOutOfCredits), ended(work.ResultError, work.ErrorTypeReleased),
			}, Status: graph.StatusPending}},
			nil, nil, nil, "", true},
		{"landed on the second attempt is built, not failed",
			[]work.TaskLog{{Task: "T1", Attempts: []work.Attempt{
				ended(work.ResultFailure, work.ErrorTypeConflict), ended(work.ResultSuccess, ""),
			}, Status: graph.StatusPassed}},
			[]string{"T1"}, nil, nil, "", true},
		{"a release for agent-failed uses an attempt",
			[]work.TaskLog{
				{Task: "T1", Attempts: []work.Attempt{ended(work.ResultSuccess, "")}, Status: graph.StatusPassed},
				{Task: "T3", Attempts: []work.Attempt{
					ended(work.ResultError, work.ErrorTypeAgentFailed), ended(work.ResultError, work.ErrorTypeAgentFailed),
				}, Status: graph.StatusFailed},
			},
			[]string{"T1"}, []string{"T3"}, []string{"T4"}, "T3", true},
		{"a task upstream of two failures names the first",
			[]work.TaskLog{
				{Task: "T2", Attempts: []work.Attempt{ended(work.ResultFailure, work.ErrorTypeConflict), ended(work.ResultFailure, work.ErrorTypeConflict)}, Status: graph.StatusFailed},
				{Task: "T3", Attempts: []work.Attempt{ended(work.ResultFailure, work.ErrorTypeConflict), ended(work.ResultFailure, work.ErrorTypeConflict)}, Status: graph.StatusFailed},
			},
			nil, []string{"T2", "T3"}, []string{"T4"}, "T2", true},
		{"work's status decides, even for values the spec doesn't list",
			[]work.TaskLog{
				{Task: "T3", Attempts: []work.Attempt{ended(work.ResultError, "timeout"), ended(work.ResultError, "timeout")}, Status: graph.StatusFailed},
			},
			nil, []string{"T3"}, []string{"T4"}, "T3", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, p := &work.Log{Run: "r", Tasks: tt.tasks}, plan(t, input)
			skip, because := skips(p, l)
			r := buildReport(l, p, skip, because)
			ids := func(n int, id func(int) string) []string {
				var out []string
				for i := 0; i < n; i++ {
					out = append(out, id(i))
				}
				return out
			}
			got := map[string][]string{
				"built":   ids(len(r.Built), func(i int) string { return r.Built[i].Task }),
				"failed":  ids(len(r.Failed), func(i int) string { return r.Failed[i].Task }),
				"skipped": ids(len(r.Skipped), func(i int) string { return r.Skipped[i].Task }),
			}
			for name, want := range map[string][]string{"built": tt.built, "failed": tt.failed, "skipped": tt.skipped} {
				if strings.Join(got[name], ",") != strings.Join(want, ",") {
					t.Errorf("%s = %v, want %v", name, got[name], want)
				}
			}
			if tt.skippedBy != "" && r.Skipped[0].Because != tt.skippedBy {
				t.Errorf("skipped because %q, want %q", r.Skipped[0].Because, tt.skippedBy)
			}
		})
	}
}

// With no records at all every section is an empty list, never null, and
// the text says "none".
func TestReportEmpty(t *testing.T) {
	p := plan(t, read(t, "testdata/input.json"))
	var b bytes.Buffer
	if err := Report(&b, &work.Log{Run: "r"}, p, nil, nil); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"built": []`, `"checks_passed": []`, `"failed": []`, `"skipped": []`} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("JSON lacks %s:\n%s", want, b.String())
		}
	}
	if strings.Contains(b.String(), "anomalies") {
		t.Errorf("JSON has anomalies though there are none:\n%s", b.String())
	}
	b.Reset()
	if err := ReportText(&b, &work.Log{Run: "r"}, p, nil, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Count(b.String(), "none") != 4 {
		t.Errorf("text should say none for 4 sections:\n%s", b.String())
	}
}

// The text keeps each error's last 20 lines and says how many it cut; the
// JSON keeps every line.
func TestReportErrorCut(t *testing.T) {
	p := plan(t, read(t, "testdata/input.json"))
	for _, tt := range []struct {
		lines, shown int
		cut          bool
	}{{20, 20, false}, {21, 20, true}, {3, 3, false}} {
		t.Run(fmt.Sprint(tt.lines), func(t *testing.T) {
			l := sampleReportLog()
			l.Tasks[1].Attempts[1].Error = longError(tt.lines)
			var text, js bytes.Buffer
			if err := ReportText(&text, l, p, nil, nil); err != nil {
				t.Fatal(err)
			}
			if err := Report(&js, l, p, nil, nil); err != nil {
				t.Fatal(err)
			}
			out := text.String()
			if got := strings.Count(out, "line "); got != tt.shown {
				t.Errorf("text shows %d error lines, want %d:\n%s", got, tt.shown, out)
			}
			if !strings.Contains(out, fmt.Sprintf("line %d\n", tt.lines)) {
				t.Errorf("text lost the last line:\n%s", out)
			}
			if cut := strings.Contains(out, "earlier line"); cut != tt.cut {
				t.Errorf("cut notice = %v, want %v:\n%s", cut, tt.cut, out)
			}
			if !strings.Contains(js.String(), `line 1\n`) {
				t.Errorf("JSON should keep the whole error:\n%s", js.String())
			}
		})
	}
}

// Control codes and line breaks in what an agent wrote stay out of the text.
func TestReportTextKeepsControlCodesOut(t *testing.T) {
	l := sampleReportLog()
	l.Tasks[1].Attempts[0].Error = "boom\x1b[31m\r\nsecond\tline"
	l.Tasks[0].Attempts[0].Steps[1].Command = "go\x07 test"
	var b bytes.Buffer
	if err := ReportText(&b, l, plan(t, read(t, "testdata/input.json")), nil, nil); err != nil {
		t.Fatal(err)
	}
	for _, r := range b.String() {
		if r < ' ' && r != '\n' {
			t.Fatalf("control code %q in:\n%s", r, b.String())
		}
	}
	if !strings.Contains(b.String(), "boom[31m") || !strings.Contains(b.String(), "second line") {
		t.Errorf("text = %s", b.String())
	}
}
