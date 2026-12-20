package work

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Result is how an attempt ended (docs/SPEC.md, Runs, agents and telemetry),
// stored as mellifera.task.run.result.
type Result string

const (
	ResultSuccess      Result = "success"
	ResultFailure      Result = "failure"
	ResultError        Result = "error"
	ResultSkip         Result = "skip"
	ResultCancellation Result = "cancellation"
)

// ErrorType is a record's error.type. The list is closed: a harness acts on
// these values, so nothing else is ever written.
type ErrorType string

const (
	// An attempt's work didn't pass (result failure).
	ErrorTypeCheckFailed ErrorType = "check-failed"
	ErrorTypeConflict    ErrorType = "conflict"
	ErrorTypeOutsideArea ErrorType = "outside-area"
	// Something other than the work broke (result error).
	ErrorTypeAgentFailed  ErrorType = "agent-failed"
	ErrorTypeOutOfCredits ErrorType = "out-of-credits"
	ErrorTypeCrashed      ErrorType = "crashed" // also clean's ERROR log record
	// Never started (result skip), and released by hand (result cancellation).
	ErrorTypeBlockedBy ErrorType = "blocked-by"
	ErrorTypeReleased  ErrorType = "released"
	// Refusals: a command refused and nothing changed (WARN log records).
	ErrorTypeClaimed             ErrorType = "claimed"
	ErrorTypeNotHolder           ErrorType = "not-holder"
	ErrorTypeNotReady            ErrorType = "not-ready"
	ErrorTypeDirtyArea           ErrorType = "dirty-area"
	ErrorTypeWrongBranch         ErrorType = "wrong-branch"
	ErrorTypeNothingToLand       ErrorType = "nothing-to-land"
	ErrorTypeLandRunning         ErrorType = "land-running"
	ErrorTypeAlreadyLanded       ErrorType = "already-landed"
	ErrorTypeNoAttemptsLeft      ErrorType = "no-attempts-left"
	ErrorTypePlanChanged         ErrorType = "plan-changed"
	ErrorTypeAreaInOtherRun      ErrorType = "area-in-other-run"
	ErrorTypeAreaInUse           ErrorType = "area-in-use"
	ErrorTypeRunBranchCheckedOut ErrorType = "run-branch-checked-out"
	// land landed but couldn't clean up (WARN), and a claim forced away (INFO).
	ErrorTypeCleanupFailed ErrorType = "cleanup-failed"
	ErrorTypeForced        ErrorType = "forced"
)

// resultTypes lists the error types each result allows ("" for none).
var resultTypes = map[Result][]ErrorType{
	ResultSuccess:      {""},
	ResultFailure:      {ErrorTypeCheckFailed, ErrorTypeConflict, ErrorTypeOutsideArea},
	ResultError:        {ErrorTypeAgentFailed, ErrorTypeOutOfCredits, ErrorTypeCrashed},
	ResultSkip:         {ErrorTypeBlockedBy},
	ResultCancellation: {ErrorTypeReleased},
}

// logTypes gives each log record's error type its severity.
var logTypes = map[ErrorType]Severity{
	ErrorTypeClaimed:             SeverityWarn,
	ErrorTypeNotHolder:           SeverityWarn,
	ErrorTypeNotReady:            SeverityWarn,
	ErrorTypeDirtyArea:           SeverityWarn,
	ErrorTypeWrongBranch:         SeverityWarn,
	ErrorTypeNothingToLand:       SeverityWarn,
	ErrorTypeLandRunning:         SeverityWarn,
	ErrorTypeAlreadyLanded:       SeverityWarn,
	ErrorTypeNoAttemptsLeft:      SeverityWarn,
	ErrorTypePlanChanged:         SeverityWarn,
	ErrorTypeAreaInOtherRun:      SeverityWarn,
	ErrorTypeAreaInUse:           SeverityWarn,
	ErrorTypeRunBranchCheckedOut: SeverityWarn,
	ErrorTypeCleanupFailed:       SeverityWarn,
	ErrorTypeCrashed:             SeverityError,
	ErrorTypeForced:              SeverityInfo,
}

// ValidErrorType reports whether e is one of the values the spec lists.
func ValidErrorType(e ErrorType) bool {
	if _, ok := logTypes[e]; ok {
		return true
	}
	for _, types := range resultTypes {
		for _, t := range types {
			if t != "" && t == e {
				return true
			}
		}
	}
	return false
}

// ValidResult reports whether an attempt may end with result r and error
// type e ("" for success).
func ValidResult(r Result, e ErrorType) bool {
	for _, t := range resultTypes[r] {
		if t == e {
			return true
		}
	}
	return false
}

// Severity is a log record's OpenTelemetry severity number.
type Severity int

const (
	SeverityInfo  Severity = 9
	SeverityWarn  Severity = 13
	SeverityError Severity = 17
)

var severityText = map[Severity]string{
	SeverityInfo: "INFO", SeverityWarn: "WARN", SeverityError: "ERROR",
}

// TraceID is the run's trace: "run:<run>".
func TraceID(run string) string { return "run:" + run }

// TaskSpanID is a task's span: "task:<id>".
func TaskSpanID(task string) string { return "task:" + task }

// SpanID is one attempt at a task: "<id>#<attempt>".
func SpanID(task string, attempt int) string { return task + "#" + strconv.Itoa(attempt) }

// LinkKind says why one span links to another (mellifera.link).
type LinkKind string

const (
	LinkDependsOn LinkKind = "depends_on" // the task needed the other one
	LinkArea      LinkKind = "area"       // it waited for a shared area
)

// Link points from an attempt to the span it waited for.
type Link struct {
	SpanID string
	Kind   LinkKind
}

// Valid reports whether the link names a span and a listed kind.
func (l Link) Valid() bool {
	return l.SpanID != "" && (l.Kind == LinkDependsOn || l.Kind == LinkArea)
}

// ErrBadRecord means a record has a field the spec doesn't list, or lacks
// one it needs. Nothing was written.
var ErrBadRecord = errors.New("bad record")

// ErrLogMoved means the run's log kept changing under us.
var ErrLogMoved = errors.New("log changed while recording")

// LogRecord is one entry in a run's log: a refusal, a failed cleanup, a
// crash found or a forced claim, tied to the span it's about.
type LogRecord struct {
	SeverityNumber Severity          `json:"severity_number"`
	SeverityText   string            `json:"severity_text"`
	TraceID        string            `json:"trace_id"`
	SpanID         string            `json:"span_id"`
	Attributes     map[string]string `json:"attributes"`
	Body           string            `json:"body"`
}

// TimedRecord is a log record read back, with its commit's committer date.
// The time is for showing only; nothing may decide anything by it.
type TimedRecord struct {
	LogRecord
	Time time.Time
}

// attributes are the attribute keys the spec names.
var attributes = map[string]bool{
	"error.type":                 true,
	"gen_ai.agent.name":          true,
	"gen_ai.agent.id":            true,
	"mellifera.worker":           true,
	"gen_ai.provider.name":       true,
	"gen_ai.request.model":       true,
	"mellifera.intelligence":     true,
	"mellifera.task.fingerprint": true,
	"mellifera.plan.id":          true,
	"mellifera.plan.version":     true,
	"mellifera.approved_by":      true,
	"mellifera.worktree.path":    true,
	"vcs.ref.head.name":          true,
	"mellifera.base.revision":    true,
	"mellifera.landed.revision":  true,
	"mellifera.task.run.result":  true,
	"mellifera.version":          true,
	"mellifera.schema.version":   true,
	"mellifera.run.name":         true,
	"mellifera.step.name":        true,
	"mellifera.check.command":    true,
	"mellifera.check.exit_code":  true,
	"mellifera.step.duration_ms": true,
}

// check refuses a log record for run that the spec wouldn't list.
func (r LogRecord) check(run string) error {
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%w: %s", ErrBadRecord, fmt.Sprintf(format, a...))
	}
	text, ok := severityText[r.SeverityNumber]
	if !ok {
		return bad("severity_number %d is not 9, 13 or 17", r.SeverityNumber)
	}
	if r.SeverityText != text {
		return bad("severity_text %q, want %q", r.SeverityText, text)
	}
	if r.TraceID != TraceID(run) {
		return bad("trace_id %q, want %q", r.TraceID, TraceID(run))
	}
	if r.SpanID == "" {
		return bad("no span_id")
	}
	for k, v := range r.Attributes {
		if !attributes[k] {
			return bad("attribute %q is not listed", k)
		}
		if v == "" {
			return bad("attribute %q is empty", k)
		}
	}
	if isResource(r) || isStep(r) || isApproval(r) {
		return nil // the records without an error.type
	}
	e := ErrorType(r.Attributes["error.type"])
	sev, ok := logTypes[e]
	if !ok {
		return bad("error.type %q is not a log record's", e)
	}
	if sev != r.SeverityNumber {
		return bad("error.type %q is severity %d, not %d", e, sev, r.SeverityNumber)
	}
	if res, ok := r.Attributes["mellifera.task.run.result"]; ok {
		if _, listed := resultTypes[Result(res)]; !listed {
			return bad("result %q is not listed", res)
		}
	}
	return nil
}

// isApproval reports whether r records an approval of the run's plan: an
// INFO record that, like the resource record, has no error.type.
func isApproval(r LogRecord) bool {
	return r.Attributes["mellifera.approved_by"] != "" && r.Attributes["error.type"] == "" &&
		r.SeverityNumber == SeverityInfo
}

// ApprovalRecord is the log record of version v of run's plan being
// approved (docs/SPEC.md, approve), tied to the run's own span.
func ApprovalRecord(run string, v PlanVersion) LogRecord {
	return LogRecord{
		SeverityNumber: SeverityInfo, SeverityText: "INFO",
		TraceID: TraceID(run), SpanID: TraceID(run),
		Attributes: map[string]string{
			"mellifera.plan.id":      v.PlanID,
			"mellifera.plan.version": strconv.Itoa(v.Version),
			"mellifera.approved_by":  v.ApprovedBy,
		},
		Body: fmt.Sprintf("plan version %d (%s) approved by %s", v.Version, v.PlanID, v.ApprovedBy),
	}
}

// logRef is the run's log chain. Task refs are hex, which has no '_', so
// the two can't clash.
func logRef(run string) string { return "refs/mellifera/" + run + "/_log" }

// beforeLogUpdate, if set, runs between reading the log's tip and moving it.
// Tests use it to lose a race.
var beforeLogUpdate func()

// AppendLog adds r to the run's log, which any agent in the run may add to.
// r is checked first, and nothing is written if it fails. The ref moves only
// from the tip that was read; if another agent moved it first, AppendLog
// builds the record again on the new tip and retries, so each record lands
// once.
func AppendLog(repo, run string, r LogRecord) error {
	if err := checkRun(run); err != nil {
		return err
	}
	if err := r.check(run); err != nil {
		return err
	}
	msg, err := json.Marshal(r)
	if err != nil {
		return err
	}
	ref := logRef(run)
	for try := 0; try < 64; try++ {
		old, err := refTip(repo, ref)
		if err != nil {
			return err
		}
		commit, err := writeRecord(repo, msg, old)
		if err != nil {
			return err
		}
		if beforeLogUpdate != nil {
			beforeLogUpdate()
		}
		if _, err := Git(repo, "update-ref", ref, commit, old); err == nil {
			return nil
		}
		time.Sleep(time.Millisecond)
	}
	return fmt.Errorf("%w: run %q", ErrLogMoved, run)
}

// ReadLog returns the run's log records, oldest first, read from one tip.
// A run with no log has no records.
func ReadLog(repo, run string) ([]TimedRecord, error) {
	if err := checkRun(run); err != nil {
		return nil, err
	}
	head, err := refTip(repo, logRef(run))
	if err != nil || head == "" {
		return nil, err
	}
	out, err := Git(repo, "log", "-z", "--reverse", "--format=%cI%n%B", head)
	if err != nil {
		return nil, err
	}
	var recs []TimedRecord
	for _, c := range strings.Split(out, "\x00") {
		if c = strings.TrimSpace(c); c == "" {
			continue
		}
		date, msg, _ := strings.Cut(c, "\n")
		var tr TimedRecord
		if tr.Time, err = time.Parse(time.RFC3339, date); err != nil {
			return nil, fmt.Errorf("log %q: bad date %q: %w", run, date, err)
		}
		if err := json.Unmarshal([]byte(strings.TrimSpace(msg)), &tr.LogRecord); err != nil {
			return nil, fmt.Errorf("log %q: bad record %q: %w", run, msg, err)
		}
		recs = append(recs, tr)
	}
	return recs, nil
}

// refTip returns the commit ref points to, or "" when it doesn't exist.
func refTip(repo, ref string) (string, error) {
	out, err := Git(repo, "for-each-ref", "--format=%(objectname)", ref)
	if err != nil {
		return "", err
	}
	commit, _, _ := strings.Cut(out, "\n")
	return commit, nil
}

// writeRecord stores msg as a commit on the empty tree, with parent as its
// parent if given, and returns the commit.
func writeRecord(repo string, msg []byte, parent string) (string, error) {
	tree, err := Git(repo, "mktree")
	if err != nil {
		return "", err
	}
	args := []string{"commit-tree", tree}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	return GitWith(repo, identity, string(msg)+"\n", args...)
}

// revisionKey is the key a landed event keeps its landed revision under
// (mellifera.landed.revision): the commit the run's branch moved to.
const revisionKey = "landed_revision"

// revisionEvent is a landed event with its landed revision.
type revisionEvent struct {
	Event
	LandedRevision string `json:"landed_revision,omitempty"`
}

// revisionWrite stores the landed event e, with the revision the run's
// branch moves to, as a commit on parent, and returns the commit.
func revisionWrite(repo string, e Event, revision, parent string) (string, error) {
	msg, err := json.Marshal(revisionEvent{Event: e, LandedRevision: revision})
	if err != nil {
		return "", err
	}
	return writeRecord(repo, msg, parent)
}

// revisionOf reads the landed revision out of an event's message, or ""
// when it has none.
func revisionOf(msg string) string {
	var r struct {
		LandedRevision string `json:"landed_revision"`
	}
	if json.Unmarshal([]byte(msg), &r) != nil {
		return ""
	}
	return r.LandedRevision
}
