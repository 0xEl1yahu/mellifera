package work_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/0xEl1yahu/mellifera/internal/graph"
	"github.com/0xEl1yahu/mellifera/internal/render"
	"github.com/0xEl1yahu/mellifera/internal/work"
)

// These tests read records Mellifera never writes (docs/SPEC.md, Reading
// imperfect records). They are in package work_test because they render.

const run = work.TestRun

var t0 = time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)

// at is t0 plus m minutes.
func at(m int) time.Time { return t0.Add(time.Duration(m) * time.Minute) }

// raw is v as JSON, as Mellifera would write it, dated when.
func raw(t *testing.T, when time.Time, v any) work.RawCommit {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return work.RawCommit{Msg: string(b) + "\n", Time: when}
}

func event(task, agent string, attempt int, st work.State, worktree string) work.Event {
	return work.Event{
		Task: task, Fingerprint: "tk_1", Agent: agent, Harness: "claude-code",
		Worktree: worktree, Branch: "b/" + task, Attempt: attempt, State: st,
	}
}

// ended is e, the same attempt, ended in state st.
func ended(e work.Event, st work.State) work.Event {
	e.State = st
	return e
}

func refusal(span, typ, body string) work.LogRecord {
	return work.LogRecord{
		SeverityNumber: work.SeverityWarn, SeverityText: "WARN", TraceID: work.TraceID(run),
		SpanID: span, Attributes: map[string]string{"error.type": typ}, Body: body,
	}
}

// plan is a plan with tasks of these IDs, each in an area of its own.
func plan(t *testing.T, ids ...string) *graph.Plan {
	t.Helper()
	var tasks []graph.Task
	for _, id := range ids {
		tasks = append(tasks, graph.Task{ID: id, Area: []string{id}})
	}
	return work.LandPlan(t, tasks...)
}

// read reads the run back both ways; neither may fail.
func read(t *testing.T, repo string, p *graph.Plan) (*work.Log, map[string]graph.TaskStatus) {
	t.Helper()
	l, err := work.RunLog(repo, run, p)
	if err != nil {
		t.Fatalf("RunLog: %v", err)
	}
	st, _, err := work.Statuses(repo, run, p)
	if err != nil {
		t.Fatalf("Statuses: %v", err)
	}
	return l, st
}

func checkAnomalies(t *testing.T, got, want []work.Anomaly) {
	t.Helper()
	got = withoutOldBuild(got)
	same := len(got) == len(want)
	for i := 0; same && i < len(got); i++ {
		same = got[i] == want[i]
	}
	if same {
		return
	}
	var b strings.Builder
	for _, a := range got {
		fmt.Fprintf(&b, "  %+v\n", a)
	}
	b.WriteString("want:\n")
	for _, a := range want {
		fmt.Fprintf(&b, "  %+v\n", a)
	}
	t.Errorf("anomalies:\n%s", b.String())
}

// rendered writes l as JSON and as text, checks the JSON is valid and the
// text has no control codes, and returns both.
func rendered(t *testing.T, l *work.Log) (string, string) {
	t.Helper()
	var j, x bytes.Buffer
	if err := render.Log(&j, l); err != nil {
		t.Fatal(err)
	}
	if !json.Valid(j.Bytes()) {
		t.Fatalf("invalid JSON:\n%.2000s", j.String())
	}
	if err := render.LogText(&x, l); err != nil {
		t.Fatal(err)
	}
	noControl(t, x.String())
	return j.String(), x.String()
}

func noControl(t *testing.T, s string) {
	t.Helper()
	if !utf8.ValidString(s) {
		t.Fatalf("text is not UTF-8:\n%q", s)
	}
	for _, r := range s {
		if r != '\n' && unicode.IsControl(r) {
			t.Fatalf("control code %q in:\n%s", r, s)
		}
	}
}

func TestLogDuplicate(t *testing.T) {
	work.NeedGit(t)
	repo := work.NewRepo(t)
	p := plan(t, "a")
	claim := event("a", "A", 1, work.StateClaimed, t.TempDir())
	failed := ended(claim, work.StateFailed)
	failed.Result, failed.ErrorType = work.ResultFailure, work.ErrorTypeCheckFailed
	work.WriteRaw(t, repo, work.TaskRef(run, "a"), raw(t, at(0), claim), raw(t, at(1), failed), raw(t, at(1), failed))
	r := refusal("a#1", "claimed", "a is already claimed")
	work.WriteRaw(t, repo, work.LogRef(run), raw(t, at(2), r), raw(t, at(2), r))

	l, st := read(t, repo, p)
	if s, ok := st["a"]; ok {
		t.Errorf("a is %v, want pending: the failure counts once", s)
	}
	if l.Totals.Failed != 0 || l.Totals.NotStarted != 1 {
		t.Errorf("totals = %+v, want a not started", l.Totals)
	}
	if n := len(l.Tasks[0].Attempts); n != 1 {
		t.Errorf("a has %d attempts, want 1", n)
	}
	if len(l.Records) != 2 || l.Records[0].Body != r.Body || l.Records[1].Body != r.Body {
		t.Errorf("records = %+v, want the refusal shown twice", l.Records)
	}
	if n := l.Totals.Refusals[work.ErrorTypeClaimed]; n != 1 || len(l.Totals.Refusals) != 1 {
		t.Errorf("refusals = %v, want claimed counted once", l.Totals.Refusals)
	}
	checkAnomalies(t, l.Anomalies, []work.Anomaly{
		{Kind: work.AnomalyDuplicate, Task: "a", Ref: work.TaskRef(run, "a"), Index: 2, Detail: "same as record 1"},
		{Kind: work.AnomalyDuplicate, Ref: work.LogRef(run), Index: 1, Detail: "same as record 0"},
	})
	rendered(t, l)
}

func TestLogContradictory(t *testing.T) {
	work.NeedGit(t)
	ref := work.TaskRef(run, "a")
	tests := []struct {
		name     string
		chain    func(claim work.Event) []work.Event
		attempts int
		want     []work.Anomaly
	}{
		{
			name: "an event after landed",
			chain: func(c work.Event) []work.Event {
				return []work.Event{c, ended(c, work.StateLanded), ended(c, work.StateFailed)}
			},
			attempts: 1,
			want:     []work.Anomaly{{Kind: work.AnomalyContradictory, Task: "a", Ref: ref, Index: 2, Detail: "failed after landed"}},
		},
		{
			name: "a claim after landed",
			chain: func(c work.Event) []work.Event {
				again := c
				again.Agent, again.Attempt = "B", 2
				return []work.Event{c, ended(c, work.StateLanded), again}
			},
			attempts: 2, // shown as written, but a stays passed
			want:     []work.Anomaly{{Kind: work.AnomalyContradictory, Task: "a", Ref: ref, Index: 2, Detail: "claimed after landed"}},
		},
		{
			name: "landed twice",
			chain: func(c work.Event) []work.Event {
				second := ended(c, work.StateLanded)
				second.Agent = "B"
				return []work.Event{c, ended(c, work.StateLanded), second}
			},
			attempts: 1,
			want:     []work.Anomaly{{Kind: work.AnomalyContradictory, Task: "a", Ref: ref, Index: 2, Detail: "landed after landed"}},
		},
		{
			name: "landed with no claim",
			chain: func(c work.Event) []work.Event {
				return []work.Event{ended(c, work.StateLanded)}
			},
			want: []work.Anomaly{{Kind: work.AnomalyContradictory, Task: "a", Ref: ref, Index: 0, Detail: "landed with no open claim"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := work.NewRepo(t)
			p := plan(t, "a")
			var recs []work.RawCommit
			for i, e := range tt.chain(event("a", "A", 1, work.StateClaimed, t.TempDir())) {
				recs = append(recs, raw(t, at(i), e))
			}
			work.WriteRaw(t, repo, ref, recs...)

			l, st := read(t, repo, p)
			if st["a"] != graph.StatusPassed {
				t.Errorf("a is %v, want passed: the first landed decides", st["a"])
			}
			if l.Totals.Landed != 1 || l.Totals.Running != 0 || l.Totals.NotStarted != 0 {
				t.Errorf("totals = %+v, want a landed", l.Totals)
			}
			if n := len(l.Tasks[0].Attempts); n != tt.attempts {
				t.Errorf("a has %d attempts, want %d", n, tt.attempts)
			}
			checkAnomalies(t, l.Anomalies, tt.want)
			rendered(t, l)
		})
	}
}

func TestLogOutOfOrder(t *testing.T) {
	work.NeedGit(t)
	repo := work.NewRepo(t)
	p := plan(t, "a")
	claim := event("a", "A", 1, work.StateClaimed, t.TempDir())
	work.WriteRaw(t, repo, work.TaskRef(run, "a"), raw(t, at(10), claim), raw(t, at(0), ended(claim, work.StateLanded)))
	work.WriteRaw(t, repo, work.LogRef(run),
		raw(t, at(5), refusal("a#1", "claimed", "first")), raw(t, at(3), refusal("a#1", "claimed", "second")))

	l, st := read(t, repo, p)
	if st["a"] != graph.StatusPassed {
		t.Errorf("a is %v, want passed", st["a"])
	}
	if len(l.Records) != 2 || l.Records[0].Body != "first" || l.Records[1].Body != "second" {
		t.Errorf("records = %+v, want the chain's order", l.Records)
	}
	a := l.Tasks[0].Attempts
	if len(a) != 1 || !a[0].Start.Equal(at(10)) || !a[0].End.Equal(at(0)) || a[0].Result != work.ResultSuccess {
		t.Errorf("attempts = %+v, want one from the claim to the landing, times as written", a)
	}
	checkAnomalies(t, l.Anomalies, []work.Anomaly{
		{Kind: work.AnomalyOutOfOrder, Task: "a", Ref: work.TaskRef(run, "a"), Index: 1,
			Detail: "2026-12-15T09:00:00Z is earlier than record 0 (2026-12-15T09:10:00Z)"},
		{Kind: work.AnomalyOutOfOrder, Ref: work.LogRef(run), Index: 1,
			Detail: "2026-12-15T09:03:00Z is earlier than record 0 (2026-12-15T09:05:00Z)"},
	})
	_, text := rendered(t, l)
	row := regexp.MustCompile(`(?m)^a +1 +success .*$`).FindString(text)
	if !strings.HasSuffix(row, "  –") {
		t.Errorf("a's row = %q, want the duration unknown:\n%s", row, text)
	}
}

func TestLogChaotic(t *testing.T) {
	work.NeedGit(t)
	repo := work.NewRepo(t)
	const n = 10
	var ids []string
	for i := range n {
		ids = append(ids, fmt.Sprintf("t%d", i))
	}
	p := plan(t, ids...)
	wt := t.TempDir()

	done := make(chan struct{})
	var reads int
	var rg sync.WaitGroup
	rg.Add(1)
	go func() {
		defer rg.Done()
		for {
			select {
			case <-done:
				return
			default:
			}
			l, err := work.RunLog(repo, run, p)
			if err == nil {
				_, _, err = work.Statuses(repo, run, p)
			}
			if err != nil {
				t.Errorf("read %d: %v", reads, err)
				return
			}
			if a := withoutOldBuild(l.Anomalies); len(a) != 0 {
				t.Errorf("read %d: anomalies %+v", reads, a)
				return
			}
			for _, r := range l.Records {
				if r.Attributes["error.type"] != "claimed" || !strings.HasPrefix(r.Body, "refused ") {
					t.Errorf("read %d: half a record %+v", reads, r)
					return
				}
			}
			reads++
		}
	}()

	var wg sync.WaitGroup
	start := make(chan struct{})
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			agent := fmt.Sprintf("agent-%d", i)
			if err := work.Claim(repo, run, event(id, agent, 1, work.StateClaimed, wt)); err != nil {
				t.Errorf("claim %s: %v", id, err)
			}
			if err := work.AppendLog(repo, run, refusal(id+"#1", "claimed", "refused "+agent)); err != nil {
				t.Errorf("append %s: %v", id, err)
			}
		}()
	}
	close(start)
	wg.Wait()
	close(done)
	rg.Wait()
	if reads == 0 {
		t.Error("the reader never finished a read")
	}

	l, _ := read(t, repo, p)
	if len(l.Records) != n || l.Totals.Refusals[work.ErrorTypeClaimed] != n {
		t.Errorf("records = %d, refusals = %v, want %d", len(l.Records), l.Totals.Refusals, n)
	}
	if l.Totals.Running != n || l.Totals.Attempts != n {
		t.Errorf("totals = %+v, want %d running", l.Totals, n)
	}
	checkAnomalies(t, l.Anomalies, nil)
}

func TestLogNoisy(t *testing.T) {
	work.NeedGit(t)
	repo := work.NewRepo(t)
	p := plan(t, "a")
	noisy := "ev\x1b[31mil\nagent\x00\r\tend"

	claim := event("a", noisy, 1, work.StateClaimed, "/tmp/x\r\ny")
	claim.Model = noisy
	work.WriteRaw(t, repo, work.TaskRef(run, "a"), raw(t, at(0), claim), raw(t, at(1), ended(claim, work.StateLanded)))

	big := strings.Repeat("x", 1<<20) + "END"
	odd := refusal("a#1", "claimed", noisy+"@BAD@")
	odd.Attributes["gen_ai.agent.id"] = noisy
	oddRaw := raw(t, at(3), odd)
	oddRaw.Msg = strings.Replace(oddRaw.Msg, "@BAD@", "\xff\xfe", 1) // invalid UTF-8, as written
	recs := []work.RawCommit{
		raw(t, at(2), refusal("a#1", "claimed", big)),
		oddRaw,
		{Msg: "garbage\x00\x00\xff\n", Time: at(4)},
	}
	for i := range 10000 {
		typ := "claimed"
		if i%5 >= 3 {
			typ = "not-ready"
		}
		recs = append(recs, raw(t, at(5), refusal("a#1", typ, fmt.Sprintf("refusal %d", i))))
	}
	work.WriteRaw(t, repo, work.LogRef(run), recs...)

	l, st := read(t, repo, p)
	if st["a"] != graph.StatusPassed {
		t.Errorf("a is %v, want passed", st["a"])
	}
	if len(l.Records) != 10003 {
		t.Fatalf("%d records, want 10003", len(l.Records))
	}
	want := map[work.ErrorType]int{work.ErrorTypeClaimed: 6002, work.ErrorTypeNotReady: 4000}
	if len(l.Totals.Refusals) != 2 || l.Totals.Refusals["claimed"] != 6002 || l.Totals.Refusals["not-ready"] != 4000 {
		t.Errorf("refusals = %v, want %v", l.Totals.Refusals, want)
	}
	checkAnomalies(t, l.Anomalies, []work.Anomaly{
		{Kind: work.AnomalyUnreadable, Ref: work.LogRef(run), Index: 2, Detail: `not a record: "garbage\x00\x00\xff"`},
	})

	js, text := rendered(t, l)
	var out struct {
		Records []struct {
			Body       string            `json:"body"`
			Attributes map[string]string `json:"attributes"`
			Truncated  bool              `json:"truncated"`
		} `json:"records"`
	}
	if err := json.Unmarshal([]byte(js), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Records) != 10003 {
		t.Fatalf("JSON has %d records, want all 10003", len(out.Records))
	}
	if r := out.Records[0]; !r.Truncated || len(r.Body) != 64<<10 || !strings.HasSuffix(r.Body, "END") {
		t.Errorf("1 MiB body: truncated %v, %d bytes, want the last 64 KiB, marked", r.Truncated, len(r.Body))
	}
	if r := out.Records[1]; r.Truncated || r.Body != noisy+"\ufffd\ufffd" || r.Attributes["gen_ai.agent.id"] != noisy {
		t.Errorf("noisy record = %+v", r)
	}
	if r := out.Records[2]; r.Body != "garbage\x00\x00\ufffd" {
		t.Errorf("unreadable record's body = %q, want it raw", r.Body)
	}

	for _, re := range []string{
		`(?m)^a +1 +success +– +ev\[31mil agent end +ev\[31mil agent end +– +/tmp/x y +1m0s$`,
		`(?m)^  claimed +6002$`, `(?m)^  not-ready +4000$`,
		`(?m)^  unreadable +– +refs/mellifera/r1/_log#2 +not a record: "garbage\\x00\\x00\\xff"$`,
	} {
		if !regexp.MustCompile(re).MatchString(text) {
			t.Errorf("text doesn't match %s:\n%s", re, text)
		}
	}
	if lines := strings.Count(text, "\n"); lines > 20 {
		t.Errorf("text has %d lines, want the refusals counted, not listed", lines)
	}
}

func TestLogIncomplete(t *testing.T) {
	work.NeedGit(t)
	repo := work.NewRepo(t)
	p := plan(t, "a", "b")
	wt := t.TempDir()
	aRef, bRef, logRef := work.TaskRef(run, "a"), work.TaskRef(run, "b"), work.LogRef(run)

	// a: an attempt with no agent or number, ended with an unlisted
	// error_type, then one ended in an unlisted state. Both count as errors,
	// so a has used both its attempts.
	first := event("a", "", 0, work.StateClaimed, wt)
	gremlins := ended(first, work.StateReleased)
	gremlins.Result, gremlins.ErrorType = work.ResultError, "gremlins"
	second := event("a", "B", 2, work.StateClaimed, wt)
	work.WriteRaw(t, repo, aRef, raw(t, at(0), first), raw(t, at(1), gremlins),
		raw(t, at(2), second), raw(t, at(3), ended(second, "exploded")))
	// b: a claim with a field the spec doesn't list, then a record that
	// isn't JSON.
	work.WriteRaw(t, repo, bRef,
		work.RawCommit{Msg: `{"task":"b","agent":"C","attempt":1,"state":"claimed","worktree":"` + wt + `","colour":"red"}`, Time: at(0)},
		work.RawCommit{Msg: "not json at all\n", Time: at(1)})

	schema := work.LogRecord{
		SeverityNumber: work.SeverityInfo, SeverityText: "INFO", TraceID: work.TraceID(run), SpanID: "a#1",
		Attributes: map[string]string{"error.type": "forced", "mellifera.schema.version": "2"},
	}
	colour := refusal("b#1", "claimed", "b is claimed")
	colour.Attributes["colour"] = "red"
	work.WriteRaw(t, repo, logRef,
		work.RawCommit{Msg: `{"severity_number":13,"severity_text":"WARN","trace_id":"run:r1","attributes":{},"body":"x"}`, Time: at(4)},
		raw(t, at(5), refusal("a#1", "gremlins", "?")),
		raw(t, at(6), schema),
		work.RawCommit{Msg: "{oops", Time: at(7)},
		raw(t, at(8), colour))

	l, st := read(t, repo, p)
	if st["a"] != graph.StatusFailed || st["b"] != graph.StatusRunning {
		t.Errorf("statuses = %v, want a failed and b running", st)
	}
	a := l.Tasks[0].Attempts
	if len(a) != 2 || a[0].Agent != "" || a[0].Number != 0 || a[0].Result != work.ResultError ||
		a[0].ErrorType != "gremlins" || a[1].Result != "" || a[1].ErrorType != "" || a[1].End.IsZero() {
		t.Errorf("a's attempts = %+v, want them as written", a)
	}
	if len(l.Records) != 5 || l.Records[3].Body != "{oops" {
		t.Errorf("records = %+v, want all 5, the unreadable one raw", l.Records)
	}
	if len(l.Totals.Refusals) != 2 || l.Totals.Refusals["gremlins"] != 1 || l.Totals.Refusals["claimed"] != 1 {
		t.Errorf("refusals = %v", l.Totals.Refusals)
	}
	checkAnomalies(t, l.Anomalies, []work.Anomaly{
		{Kind: work.AnomalyIncomplete, Task: "a", Ref: aRef, Index: 0, Detail: "missing agent"},
		{Kind: work.AnomalyIncomplete, Task: "a", Ref: aRef, Index: 0, Detail: "missing attempt"},
		{Kind: work.AnomalyIncomplete, Task: "a", Ref: aRef, Index: 1, Detail: "missing agent"},
		{Kind: work.AnomalyIncomplete, Task: "a", Ref: aRef, Index: 1, Detail: "missing attempt"},
		{Kind: work.AnomalyUnknownValue, Task: "a", Ref: aRef, Index: 1, Detail: `error_type "gremlins" is not listed`},
		{Kind: work.AnomalyUnknownValue, Task: "a", Ref: aRef, Index: 3, Detail: `state "exploded" is not listed`},
		{Kind: work.AnomalyUnknownValue, Task: "b", Ref: bRef, Index: 0, Detail: `field "colour" is not listed`},
		{Kind: work.AnomalyUnreadable, Task: "b", Ref: bRef, Index: 1, Detail: `not a record: "not json at all"`},
		{Kind: work.AnomalyIncomplete, Ref: logRef, Index: 0, Detail: "missing span_id"},
		{Kind: work.AnomalyIncomplete, Ref: logRef, Index: 0, Detail: "missing error.type"},
		{Kind: work.AnomalyUnknownValue, Ref: logRef, Index: 1, Detail: `error.type "gremlins" is not listed`},
		{Kind: work.AnomalyUnknownValue, Ref: logRef, Index: 2, Detail: `mellifera.schema.version "2" is not 1`},
		{Kind: work.AnomalyUnreadable, Ref: logRef, Index: 3, Detail: `not a record: "{oops"`},
		{Kind: work.AnomalyUnknownValue, Ref: logRef, Index: 4, Detail: `attribute "colour" is not listed`},
	})
	rendered(t, l)
}

func TestLogPartial(t *testing.T) {
	work.NeedGit(t)
	repo := work.NewRepo(t)
	p := plan(t, "a", "b", "c", "d")
	cRef, dRef, ghostRef := work.TaskRef(run, "c"), work.TaskRef(run, "d"), work.TaskRef(run, "ghost")

	// a is running, started 90 seconds ago; b has no records; c's reference
	// is a blob; d's worktree is gone; ghost isn't in the plan.
	started := time.Now().Add(-90 * time.Second)
	work.WriteRaw(t, repo, work.TaskRef(run, "a"), raw(t, started, event("a", "A", 1, work.StateClaimed, t.TempDir())))
	work.PointRef(t, repo, cRef, "not a record\n")
	gone := "/nonexistent/mellifera/wt"
	work.WriteRaw(t, repo, dRef, raw(t, at(0), event("d", "D", 1, work.StateClaimed, gone)))
	ghost := event("ghost", "G", 1, work.StateClaimed, "")
	work.WriteRaw(t, repo, ghostRef, raw(t, at(0), ghost), raw(t, at(1), ended(ghost, work.StateLanded)))

	l, st := read(t, repo, p)
	want := map[string]graph.TaskStatus{"a": graph.StatusRunning, "d": graph.StatusRunning}
	if len(st) != 2 || st["a"] != want["a"] || st["d"] != want["d"] {
		t.Errorf("statuses = %v, want %v", st, want)
	}
	var tasks []string
	for _, tl := range l.Tasks {
		tasks = append(tasks, fmt.Sprintf("%s:%d", tl.Task, len(tl.Attempts)))
	}
	if got := strings.Join(tasks, " "); got != "a:1 b:0 c:0 d:1 ghost:1" {
		t.Errorf("tasks = %s, want ghost kept after the plan's", got)
	}
	if tt := l.Totals; tt.Landed != 0 || tt.Running != 2 || tt.NotStarted != 2 || tt.Attempts != 2 {
		t.Errorf("totals = %+v, want ghost left out", tt)
	}
	checkAnomalies(t, l.Anomalies, []work.Anomaly{
		{Kind: work.AnomalyUnreadable, Task: "c", Ref: cRef, Index: 0, Detail: "points to a blob, not a record"},
		{Kind: work.AnomalyOrphaned, Task: "d", Ref: dRef, Index: 0, Detail: "worktree " + gone + " no longer exists"},
		{Kind: work.AnomalyOrphaned, Task: "ghost", Ref: ghostRef, Index: 0, Detail: `task "ghost" is not in the plan`},
	})
	_, text := rendered(t, l)
	for _, re := range []string{`(?m)^a +1 +running .* 1m3\ds so far$`, `(?m)^b +– +not started `} {
		if !regexp.MustCompile(re).MatchString(text) {
			t.Errorf("text doesn't match %s:\n%s", re, text)
		}
	}
}

// FuzzLogRecord feeds any bytes as a record's message: as a log record and
// as a task's event. Reading never panics, keeps the record, and the JSON
// stays valid.
func FuzzLogRecord(f *testing.F) {
	for _, s := range []string{
		`{"severity_number":13,"severity_text":"WARN","trace_id":"run:r1","span_id":"a#1","attributes":{"error.type":"claimed"},"body":"x"}`,
		`{"task":"a","agent":"A","attempt":1,"state":"claimed"}`,
		`{"task":"a","state":"landed","attempt":-1}`,
		"not json", "", "\x00\xff\xfe", "null", "[]", `{"attributes":{"\u001b":"\n"}}`, `{"severity_number":1e999}`,
		"a\n\nb", "0000 commit 5\nabc",
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, msg []byte) {
		work.ParseBatch(msg) // as git's own output: must not panic either
		l := work.ReadMessage(run, msg)
		if len(l.Records) != 1 {
			t.Fatalf("%d records, want the one kept", len(l.Records))
		}
		var j, x bytes.Buffer
		if err := render.Log(&j, l); err != nil {
			t.Fatal(err)
		}
		if !json.Valid(j.Bytes()) {
			t.Fatalf("invalid JSON for %q:\n%s", msg, j.String())
		}
		if err := render.LogText(&x, l); err != nil {
			t.Fatal(err)
		}
		noControl(t, x.String())
	})
}

// withoutOldBuild drops the old-build anomaly. These tests write claims by
// hand, with no build record, so every run here is an old build's; that kind
// has its own test (TestOldBuildFlagged).
func withoutOldBuild(as []work.Anomaly) []work.Anomaly {
	var out []work.Anomaly
	for _, a := range as {
		if a.Kind != work.AnomalyOldBuild {
			out = append(out, a)
		}
	}
	return out
}
