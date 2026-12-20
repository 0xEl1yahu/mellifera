package work

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// refusal is a valid log record: agent's start of task refused as claimed.
func refusal(task, agent string) LogRecord {
	return LogRecord{
		SeverityNumber: SeverityWarn,
		SeverityText:   "WARN",
		TraceID:        TraceID(testRun),
		SpanID:         TaskSpanID(task),
		Attributes: map[string]string{
			"error.type":      string(ErrorTypeClaimed),
			"gen_ai.agent.id": agent,
		},
		Body: "task " + task + " is already claimed",
	}
}

// objects counts the repo's loose objects, to see that nothing was written.
func objects(t *testing.T, repo string) string {
	t.Helper()
	out, err := Git(repo, "count-objects")
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRecordIDs(t *testing.T) {
	tests := []struct{ got, want string }{
		{TraceID("rate-limits"), "run:rate-limits"},
		{TaskSpanID("T1"), "task:T1"},
		{SpanID("T1", 1), "T1#1"},
		{SpanID("T2", 12), "T2#12"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("got %q, want %q", tt.got, tt.want)
		}
	}
}

func TestRecordLinkKinds(t *testing.T) {
	tests := []struct {
		link Link
		ok   bool
	}{
		{Link{SpanID: "T1#1", Kind: LinkDependsOn}, true},
		{Link{SpanID: "T1#1", Kind: LinkArea}, true},
		{Link{SpanID: "T1#1", Kind: "blocks"}, false},
		{Link{SpanID: "", Kind: LinkArea}, false},
	}
	for _, tt := range tests {
		if got := tt.link.Valid(); got != tt.ok {
			t.Errorf("%+v.Valid() = %v, want %v", tt.link, got, tt.ok)
		}
	}
}

func TestErrorTypesClosed(t *testing.T) {
	listed := []ErrorType{
		"check-failed", "conflict", "outside-area",
		"agent-failed", "out-of-credits", "crashed",
		"blocked-by", "released",
		"claimed", "not-holder", "not-ready", "dirty-area", "wrong-branch", "nothing-to-land",
		"land-running", "already-landed", "no-attempts-left", "plan-changed",
		"area-in-other-run", "area-in-use", "run-branch-checked-out",
		"cleanup-failed", "forced",
	}
	for _, e := range listed {
		if !ValidErrorType(e) {
			t.Errorf("ValidErrorType(%q) = false, want true", e)
		}
	}
	// not-approved is refused on output only, never recorded (docs/SPEC.md).
	for _, e := range []ErrorType{"", "timeout", "Check-Failed", "check_failed", "claimed ", "not-approved"} {
		if ValidErrorType(e) {
			t.Errorf("ValidErrorType(%q) = true, want false", e)
		}
	}

	results := []struct {
		r  Result
		e  ErrorType
		ok bool
	}{
		{ResultSuccess, "", true},
		{ResultSuccess, ErrorTypeCheckFailed, false},
		{ResultFailure, ErrorTypeCheckFailed, true},
		{ResultFailure, ErrorTypeConflict, true},
		{ResultFailure, ErrorTypeOutsideArea, true},
		{ResultFailure, "", false},
		{ResultFailure, ErrorTypeCrashed, false},
		{ResultError, ErrorTypeAgentFailed, true},
		{ResultError, ErrorTypeOutOfCredits, true},
		{ResultError, ErrorTypeCrashed, true},
		{ResultSkip, ErrorTypeBlockedBy, true},
		{ResultCancellation, ErrorTypeReleased, true},
		{ResultCancellation, ErrorTypeClaimed, false},
		{"timeout", "", false},
		{"", "", false},
	}
	for _, tt := range results {
		if got := ValidResult(tt.r, tt.e); got != tt.ok {
			t.Errorf("ValidResult(%q, %q) = %v, want %v", tt.r, tt.e, got, tt.ok)
		}
	}
}

func TestRecordRoundTrip(t *testing.T) {
	needGit(t)
	repo := newRepo(t)

	got, err := ReadLog(repo, testRun)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty log = %v, %v; want none", got, err)
	}

	want := []LogRecord{
		refusal("T1", "A"),
		{
			SeverityNumber: SeverityError, SeverityText: "ERROR",
			TraceID: TraceID(testRun), SpanID: SpanID("T2", 1),
			Attributes: map[string]string{"error.type": string(ErrorTypeCrashed)},
			Body:       "landing lock left behind\n\"quoted\" \x01",
		},
		{
			SeverityNumber: SeverityInfo, SeverityText: "INFO",
			TraceID: TraceID(testRun), SpanID: TaskSpanID("a/b c"),
			Attributes: map[string]string{
				"error.type":           string(ErrorTypeForced),
				"gen_ai.agent.id":      "B",
				"gen_ai.agent.name":    "codex",
				"mellifera.worker":     "T2-sonnet",
				"gen_ai.request.model": "m",
			},
		},
	}
	for _, r := range want {
		if err := AppendLog(repo, testRun, r); err != nil {
			t.Fatal(err)
		}
	}

	got, err = ReadLog(repo, testRun)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("read %d records, want %d", len(got), len(want))
	}
	for i := range want {
		if !reflect.DeepEqual(got[i].LogRecord, want[i]) {
			t.Errorf("record %d = %+v, want %+v", i, got[i].LogRecord, want[i])
		}
		if got[i].Time.IsZero() {
			t.Errorf("record %d has no time", i)
		}
	}

	// The chain lives under the run, apart from the tasks' claim refs.
	if out, _ := Git(repo, "for-each-ref", "--format=%(refname)", "refs/mellifera/"); out != "refs/mellifera/"+testRun+"/_log" {
		t.Errorf("refs = %q", out)
	}
	// Another run's log is separate.
	if other, err := ReadLog(repo, "r2"); err != nil || len(other) != 0 {
		t.Errorf("r2 log = %v, %v; want none", other, err)
	}
}

func TestRecordLogRace(t *testing.T) {
	needGit(t)
	repo := newRepo(t)

	const n = 10
	errs := make([]error, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs[i] = AppendLog(repo, testRun, refusal("a", fmt.Sprintf("agent-%d", i)))
		}()
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("agent-%d: %v", i, err)
		}
	}

	got, err := ReadLog(repo, testRun)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, r := range got {
		seen[r.Attributes["gen_ai.agent.id"]]++
	}
	if len(got) != n || len(seen) != n {
		t.Fatalf("kept %d records from %d agents, want %d each: %v", len(got), len(seen), n, seen)
	}
}

func TestRecordNoDoubleWrite(t *testing.T) {
	needGit(t)
	repo := newRepo(t)

	// Move the log after AppendLog reads it and before it updates it, once.
	calls := 0
	beforeLogUpdate = func() {
		calls++
		if calls != 1 {
			return
		}
		beforeLogUpdate = nil
		defer func() { beforeLogUpdate = func() { calls++ } }()
		if err := AppendLog(repo, testRun, refusal("a", "other")); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(func() { beforeLogUpdate = nil })

	if err := AppendLog(repo, testRun, refusal("a", "me")); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("hook ran %d times, want 2 (one lost race, one retry)", calls)
	}

	got, err := ReadLog(repo, testRun)
	if err != nil {
		t.Fatal(err)
	}
	var agents []string
	for _, r := range got {
		agents = append(agents, r.Attributes["gen_ai.agent.id"])
	}
	if want := []string{"other", "me"}; !reflect.DeepEqual(agents, want) {
		t.Fatalf("log agents = %v, want %v", agents, want)
	}
}

func TestRecordRefusesBadFields(t *testing.T) {
	needGit(t)

	tests := []struct {
		name string
		run  string
		edit func(r *LogRecord)
		want error
	}{
		{"unlisted error.type", testRun, func(r *LogRecord) { r.Attributes["error.type"] = "timeout" }, ErrBadRecord},
		{"attempt error.type as a log", testRun, func(r *LogRecord) { r.Attributes["error.type"] = string(ErrorTypeCheckFailed) }, ErrBadRecord},
		{"missing error.type", testRun, func(r *LogRecord) { delete(r.Attributes, "error.type") }, ErrBadRecord},
		{"unlisted result", testRun, func(r *LogRecord) { r.Attributes["mellifera.task.run.result"] = "timeout" }, ErrBadRecord},
		{"unlisted attribute", testRun, func(r *LogRecord) { r.Attributes["mellifera.mood"] = "good" }, ErrBadRecord},
		{"missing severity", testRun, func(r *LogRecord) { r.SeverityNumber = 0 }, ErrBadRecord},
		{"unlisted severity", testRun, func(r *LogRecord) { r.SeverityNumber = 5 }, ErrBadRecord},
		{"wrong severity for error.type", testRun, func(r *LogRecord) { r.SeverityNumber, r.SeverityText = SeverityError, "ERROR" }, ErrBadRecord},
		{"severity text mismatch", testRun, func(r *LogRecord) { r.SeverityText = "ERROR" }, ErrBadRecord},
		{"missing severity text", testRun, func(r *LogRecord) { r.SeverityText = "" }, ErrBadRecord},
		{"missing trace", testRun, func(r *LogRecord) { r.TraceID = "" }, ErrBadRecord},
		{"another run's trace", testRun, func(r *LogRecord) { r.TraceID = TraceID("r2") }, ErrBadRecord},
		{"missing span", testRun, func(r *LogRecord) { r.SpanID = "" }, ErrBadRecord},
		{"empty attribute", testRun, func(r *LogRecord) { r.Attributes["gen_ai.agent.id"] = "" }, ErrBadRecord},
		{"bad run", "a b", func(r *LogRecord) { r.TraceID = TraceID("a b") }, ErrBadRun},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newRepo(t)
			before := objects(t, repo)
			r := refusal("a", "A")
			tt.edit(&r)
			err := AppendLog(repo, tt.run, r)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if after := objects(t, repo); after != before {
				t.Errorf("objects went from %q to %q: something was written", before, after)
			}
			if out, _ := Git(repo, "for-each-ref", "refs/mellifera/"); strings.TrimSpace(out) != "" {
				t.Errorf("refs written: %q", out)
			}
		})
	}
}

// An approval is an INFO record with the plan's ID, version and approver,
// and, like the resource record, no error.type (docs/SPEC.md, approve).
func TestRecordApproval(t *testing.T) {
	needGit(t)
	r := ApprovalRecord(testRun, PlanVersion{PlanID: "pl_abc", Version: 2, ApprovedBy: "Eli"})
	want := LogRecord{
		SeverityNumber: SeverityInfo, SeverityText: "INFO",
		TraceID: TraceID(testRun), SpanID: TraceID(testRun),
		Attributes: map[string]string{
			"mellifera.plan.id": "pl_abc", "mellifera.plan.version": "2", "mellifera.approved_by": "Eli",
		},
		Body: "plan version 2 (pl_abc) approved by Eli",
	}
	if !reflect.DeepEqual(r, want) {
		t.Fatalf("ApprovalRecord = %+v, want %+v", r, want)
	}

	tests := []struct {
		name string
		edit func(r *LogRecord)
		want error // nil: written
	}{
		{"as made", func(*LogRecord) {}, nil},
		{"as a WARN", func(r *LogRecord) { r.SeverityNumber, r.SeverityText = SeverityWarn, "WARN" }, ErrBadRecord},
		{"with no approver", func(r *LogRecord) { delete(r.Attributes, "mellifera.approved_by") }, ErrBadRecord},
		{"with an error.type", func(r *LogRecord) { r.Attributes["error.type"] = string(ErrorTypeClaimed) }, ErrBadRecord},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newRepo(t)
			r := ApprovalRecord(testRun, PlanVersion{PlanID: "pl_abc", Version: 1, ApprovedBy: "Eli"})
			tt.edit(&r)
			err := AppendLog(repo, testRun, r)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.want != nil {
				return
			}
			got, err := ReadLog(repo, testRun)
			if err != nil || len(got) != 1 || !reflect.DeepEqual(got[0].LogRecord, r) {
				t.Errorf("read back %+v, %v; want %+v", got, err, r)
			}
		})
	}
}
