package work

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// ClaimInfo is a task that is claimed right now.
type ClaimInfo struct {
	Task, Agent, Harness, Worker string
	Attempt                      int
	Worktree                     string
}

// Attempt is one try at a task, as `log` shows it. End is the zero time, and
// Result empty, while the attempt hasn't ended. The times are for showing
// only (docs/SPEC.md, Every attempt records).
type Attempt struct {
	Number                           int
	Agent, Harness, Worker           string
	Provider, Model                  string
	Worktree, Branch, PreviousBranch string
	Start, End                       time.Time
	Result                           Result
	ErrorType                        ErrorType
	Error                            string
	Steps                            []Step // the merge and each check land ran, in order
	// LandedRevision is the commit the run's branch moved to when the
	// attempt landed: "" if it didn't, or if land didn't record one.
	LandedRevision string
}

// TaskLog is one task's attempts, oldest first. A task not started has none.
type TaskLog struct {
	Task     string
	Attempts []Attempt
	Status   graph.TaskStatus // where the task stands: work's one rule, for report
}

// Totals count a run's tasks, attempts and refusals. NotStarted counts the
// tasks that can still be started: those with no records and those whose
// attempt ended with attempts left.
type Totals struct {
	Landed, Failed, Running, NotStarted int
	Attempts                            int
	Refusals                            map[ErrorType]int // WARN log records, by error.type
}

// Log is what `mellifera log` shows about a run.
type Log struct {
	Run       string
	Tasks     []TaskLog // in the plan's order, then any the plan doesn't have
	Records   []TimedRecord
	Totals    Totals // of the plan's tasks only
	Anomalies []Anomaly
	// Now is when the log was read, to show how long a running attempt has
	// run. Nothing is decided by it.
	Now time.Time
}

// AnomalyKind is what is wrong with a record (docs/SPEC.md, Reading
// imperfect records).
type AnomalyKind string

const (
	AnomalyDuplicate     AnomalyKind = "duplicate"
	AnomalyContradictory AnomalyKind = "contradictory"
	AnomalyOutOfOrder    AnomalyKind = "out-of-order"
	AnomalyUnreadable    AnomalyKind = "unreadable"
	AnomalyUnknownValue  AnomalyKind = "unknown-value"
	AnomalyIncomplete    AnomalyKind = "incomplete"
	AnomalyOrphaned      AnomalyKind = "orphaned"
	// AnomalyOldBuild: the run has claims but no record of which build made
	// them, so it was driven by a build that may not record its refusals.
	AnomalyOldBuild AnomalyKind = "old-build"
	// AnomalyMixedBuilds: more than one build wrote to the run.
	AnomalyMixedBuilds AnomalyKind = "mixed-builds"
)

// Anomaly is one problem with one record. Ref is the reference it was read
// from, and Index its place in that chain, oldest first from 0. Task is ""
// for the run's log.
type Anomaly struct {
	Kind   AnomalyKind
	Task   string
	Ref    string
	Index  int
	Detail string
}

// timedEvent is a claim event with its commit's committer date.
type timedEvent struct {
	Event
	Time           time.Time
	LandedRevision string // on a landed event, if land recorded it
}

// rawRecord is one commit of a chain: its message as written, and its
// committer date.
type rawRecord struct {
	Time time.Time
	Msg  string
}

// readRaw reads the chain at ref, oldest first, from one tip. A ref that
// doesn't exist has no records; one that can't be read as a chain gives the
// reason instead, and no error.
func readRaw(repo, ref string) ([]rawRecord, string, error) {
	tip, err := refTip(repo, ref)
	if err != nil || tip == "" {
		return nil, "", err
	}
	return readRawAt(repo, tip)
}

func readRawAt(repo, tip string) ([]rawRecord, string, error) {
	typ, err := Git(repo, "cat-file", "-t", tip)
	if err != nil {
		return nil, "", err
	}
	if typ != "commit" {
		return nil, fmt.Sprintf("points to a %s, not a record", typ), nil
	}
	list, bad, err := recordIDs(repo, tip)
	if err != nil || bad != "" {
		return nil, bad, err
	}
	// cat-file reads each commit whole, NUL bytes and all.
	out, err := GitWith(repo, nil, list+"\n", "cat-file", "--batch")
	if err != nil {
		return nil, "", err
	}
	return parseBatch(out), "", nil
}

func recordIDs(repo, tip string) (string, string, error) {
	list, err := Git(repo, "rev-list", "--reverse", tip)
	var ge *GitError
	if errors.As(err, &ge) && !errors.Is(err, ErrNotRepo) {
		return "", "its history can't be read", nil
	}
	return list, "", err
}

// parseBatch reads git cat-file --batch output: per object a line
// "<id> <type> <size>", then size bytes and a newline. It stops at anything
// else.
func parseBatch(out string) []rawRecord {
	var raws []rawRecord
	for out != "" {
		_, obj, rest, ok := batchObject(out)
		if !ok {
			break
		}
		raws = append(raws, parseCommit(obj))
		out = rest
	}
	return raws
}

func batchObject(out string) (oid, obj, rest string, ok bool) {
	head, body, ok := strings.Cut(out, "\n")
	f := strings.Fields(head)
	if !ok || len(f) != 3 {
		return "", "", "", false
	}
	n, err := strconv.Atoi(f[2])
	if err != nil || n < 0 || n > len(body) {
		return "", "", "", false
	}
	return f[0], body[:n], strings.TrimPrefix(body[n:], "\n"), true
}

type rawChain struct {
	records []rawRecord
	bad     string
	err     error
}

// readRawChains reads the histories selected by the captured tips. Git
// walks each history separately for ordering, and reads the resulting commit
// objects together. If a bulk response is incomplete, use the ordinary
// reader so a bad object cannot hide healthy records from another chain.
func readRawChains(repo string, tips []string) map[string]rawChain {
	fallback := func() map[string]rawChain {
		chains := make(map[string]rawChain, len(tips))
		for _, tip := range tips {
			raws, bad, err := readRawAt(repo, tip)
			chains[tip] = rawChain{raws, bad, err}
		}
		return chains
	}
	chains := make(map[string]rawChain, len(tips))
	if len(tips) == 0 {
		return chains
	}
	out, err := GitWith(repo, nil, strings.Join(tips, "\n")+"\n", "cat-file", "--batch-check=%(objectname) %(objecttype)")
	if err != nil {
		return fallback()
	}
	lists := make(map[string][]string, len(tips))
	want := map[string]bool{}
	var ids []string
	lines := strings.Split(out, "\n")
	if len(lines) != len(tips) {
		return fallback()
	}
	for i, tip := range tips {
		oid, kind, ok := strings.Cut(lines[i], " ")
		if !ok || oid != tip || kind == "missing" {
			return fallback()
		}
		if kind != "commit" {
			chains[tip] = rawChain{bad: fmt.Sprintf("points to a %s, not a record", kind)}
			continue
		}
		list, bad, err := recordIDs(repo, tip)
		if err != nil || bad != "" {
			chains[tip] = rawChain{bad: bad, err: err}
			continue
		}
		lists[tip] = strings.Split(list, "\n")
		for _, oid := range lists[tip] {
			if !want[oid] {
				want[oid] = true
				ids = append(ids, oid)
			}
		}
	}
	if len(ids) == 0 {
		return chains
	}
	out, err = GitWith(repo, nil, strings.Join(ids, "\n")+"\n", "cat-file", "--batch")
	if err != nil {
		return fallback()
	}
	records := make(map[string]rawRecord, len(ids))
	for _, id := range ids {
		oid, obj, rest, ok := batchObject(out)
		if !ok || oid != id {
			return fallback()
		}
		records[oid] = parseCommit(obj)
		out = rest
	}
	for tip, list := range lists {
		raws := make([]rawRecord, 0, len(list))
		for _, oid := range list {
			raws = append(raws, records[oid])
		}
		chains[tip] = rawChain{records: raws}
	}
	return chains
}

// parseCommit splits a commit object into its committer date and message,
// without the newline the writers end it with.
func parseCommit(obj string) rawRecord {
	head, msg, _ := strings.Cut(obj, "\n\n")
	var r rawRecord
	for _, l := range strings.Split(head, "\n") {
		if c, ok := strings.CutPrefix(l, "committer "); ok {
			r.Time = committerTime(c)
		}
	}
	r.Msg = strings.TrimSuffix(msg, "\n")
	return r
}

// committerTime reads "Name <email> <seconds> <+hhmm>", or gives the zero
// time.
func committerTime(c string) time.Time {
	i := strings.LastIndexByte(c, '>')
	f := strings.Fields(c[i+1:])
	if len(f) != 2 || len(f[1]) != 5 {
		return time.Time{}
	}
	secs, err1 := strconv.ParseInt(f[0], 10, 64)
	hh, err2 := strconv.Atoi(f[1][1:3])
	mm, err3 := strconv.Atoi(f[1][3:])
	if err1 != nil || err2 != nil || err3 != nil || (f[1][0] != '+' && f[1][0] != '-') {
		return time.Time{}
	}
	off := hh*3600 + mm*60
	if f[1][0] == '-' {
		off = -off
	}
	return time.Unix(secs, 0).In(time.FixedZone("", off))
}

// checker collects the anomalies of one chain.
type checker struct {
	task, ref string
	out       []Anomaly
}

func (c *checker) add(k AnomalyKind, i int, format string, a ...any) {
	c.out = append(c.out, Anomaly{Kind: k, Task: c.task, Ref: c.ref, Index: i, Detail: fmt.Sprintf(format, a...)})
}

// common checks what any record can get wrong before it is parsed: its time
// against the one before, and being the one before again. It reports
// whether the record is a duplicate.
func (c *checker) common(raws []rawRecord, i int) bool {
	if i == 0 {
		return false
	}
	prev, r := raws[i-1], raws[i]
	if !r.Time.IsZero() && r.Time.Before(prev.Time) {
		c.add(AnomalyOutOfOrder, i, "%s is earlier than record %d (%s)",
			r.Time.UTC().Format(time.RFC3339), i-1, prev.Time.UTC().Format(time.RFC3339))
	}
	if r.Msg == prev.Msg {
		c.add(AnomalyDuplicate, i, "same as record %d", i-1)
		return true
	}
	return false
}

// decode reads msg, a JSON object, into v, and returns the object's keys
// that v has no field for, sorted. It reports false for anything else.
func decode(msg string, v any) ([]string, bool) {
	var m map[string]json.RawMessage
	if json.Unmarshal([]byte(msg), &m) != nil || m == nil || json.Unmarshal([]byte(msg), v) != nil {
		return nil, false
	}
	known := map[string]bool{}
	t := reflect.TypeOf(v).Elem()
	for i := 0; i < t.NumField(); i++ {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		known[name] = true
	}
	var extra []string
	for k := range m {
		if !known[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	return extra, true
}

// unreadable says what a record that can't be read looks like.
func unreadable(msg string) string { return fmt.Sprintf("not a record: %.100q", msg) }

var states = map[State]bool{StateClaimed: true, StateLanded: true, StateFailed: true, StateReleased: true}

func listedResult(r Result) bool {
	_, ok := resultTypes[r]
	return ok
}

// chain is one task's records, read without failing on any of them.
type chain struct {
	shown     []timedEvent // readable, not duplicated: the attempts come from these
	status    []Event      // what decides the task's status (see forStatus)
	last      int          // the index of status's last event
	revision  string       // the landed revision of the landed event status counts
	anomalies []Anomaly
}

// afterReadTask, if set, runs each time a task's chain has been read. Tests
// use it to change a chain between two reads.
var afterReadTask func(task string)

// readTask reads the task's chain at ref. Only git itself failing is an
// error.
func readTask(repo, task, ref string) (chain, error) {
	raws, bad, err := readRaw(repo, ref)
	return taskChain(task, ref, rawChain{raws, bad, err})
}

func taskChain(task, ref string, raw rawChain) (chain, error) {
	raws, bad, err := raw.records, raw.bad, raw.err
	if err != nil {
		return chain{}, err
	}
	if afterReadTask != nil {
		afterReadTask(task)
	}
	if bad != "" {
		return chain{anomalies: []Anomaly{{Kind: AnomalyUnreadable, Task: task, Ref: ref, Detail: bad}}}, nil
	}
	return readEvents(task, ref, raws), nil
}

// readEvents reads a task's events, keeping every one it can and flagging
// each problem. A duplicate counts once; the first landed ends what counts
// for status.
func readEvents(task, ref string, raws []rawRecord) chain {
	c := chain{}
	ck := &checker{task: task, ref: ref}
	landed := false
	for i, r := range raws {
		if ck.common(raws, i) {
			continue
		}
		var e Event
		extra, ok := decode(r.Msg, &e)
		if !ok {
			ck.add(AnomalyUnreadable, i, "%s", unreadable(r.Msg))
			continue
		}
		for _, missing := range []struct {
			name string
			is   bool
		}{{"task", e.Task == ""}, {"agent", e.Agent == ""}, {"attempt", e.Attempt < 1}, {"state", e.State == ""}} {
			if missing.is {
				ck.add(AnomalyIncomplete, i, "missing %s", missing.name)
			}
		}
		rev := ""
		for _, k := range extra {
			if k == revisionKey && e.State == StateLanded {
				rev = revisionOf(r.Msg)
				continue
			}
			ck.add(AnomalyUnknownValue, i, "field %q is not listed", k)
		}
		if e.State != "" && !states[e.State] {
			ck.add(AnomalyUnknownValue, i, "state %q is not listed", e.State)
		}
		if e.Result != "" && !listedResult(e.Result) {
			ck.add(AnomalyUnknownValue, i, "result %q is not listed", e.Result)
		}
		if e.ErrorType != "" && !ValidErrorType(e.ErrorType) {
			ck.add(AnomalyUnknownValue, i, "error_type %q is not listed", e.ErrorType)
		}
		c.shown = append(c.shown, timedEvent{Event: e, Time: r.Time, LandedRevision: rev})
		open := len(c.status) > 0 && c.status[len(c.status)-1].State == StateClaimed
		switch {
		case landed:
			ck.add(AnomalyContradictory, i, "%s after landed", e.State)
			continue
		case e.State == StateLanded && !open:
			ck.add(AnomalyContradictory, i, "landed with no open claim")
		}
		landed = e.State == StateLanded
		if landed {
			c.revision = rev
		}
		c.status, c.last = append(c.status, forStatus(e)), i
	}
	c.anomalies = ck.out
	return c
}

// forStatus is e as the task's status counts it: an attempt ended with a
// value the spec doesn't list ends as an error that uses the attempt up.
func forStatus(e Event) Event {
	if e.State == StateClaimed || e.State == StateLanded {
		return e
	}
	if states[e.State] && (e.Result == "" || listedResult(e.Result)) &&
		(e.ErrorType == "" || ValidErrorType(e.ErrorType)) {
		return e
	}
	e.State, e.Result, e.ErrorType = StateReleased, ResultError, ErrorTypeAgentFailed
	return e
}

// readRecords reads the run's log records, keeping every one (an unreadable
// one with its message as the body) and flagging each problem. It also
// counts the refusals: WARN records, a duplicate once.
func readRecords(run, ref string, raws []rawRecord) ([]TimedRecord, []Anomaly, map[ErrorType]int) {
	ck := &checker{ref: ref}
	refusals := map[ErrorType]int{}
	var recs []TimedRecord
	for i, r := range raws {
		if ck.common(raws, i) {
			again := recs[len(recs)-1]
			again.Time = r.Time
			recs = append(recs, again)
			continue
		}
		var lr LogRecord
		extra, ok := decode(r.Msg, &lr)
		if !ok {
			ck.add(AnomalyUnreadable, i, "%s", unreadable(r.Msg))
			recs = append(recs, TimedRecord{LogRecord: LogRecord{Body: r.Msg}, Time: r.Time})
			continue
		}
		typ := ErrorType(lr.Attributes["error.type"])
		for _, missing := range []struct {
			name string
			is   bool
		}{
			{"severity_number", lr.SeverityNumber == 0}, {"severity_text", lr.SeverityText == ""},
			{"trace_id", lr.TraceID == ""}, {"span_id", lr.SpanID == ""}, {"error.type", typ == "" && !isResource(lr) && !isStep(lr) && !isApproval(lr)},
		} {
			if missing.is {
				ck.add(AnomalyIncomplete, i, "missing %s", missing.name)
			}
		}
		for _, k := range extra {
			ck.add(AnomalyUnknownValue, i, "field %q is not listed", k)
		}
		keys := make([]string, 0, len(lr.Attributes))
		for k := range lr.Attributes {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !attributes[k] {
				ck.add(AnomalyUnknownValue, i, "attribute %q is not listed", k)
			}
		}
		if _, ok := severityText[lr.SeverityNumber]; lr.SeverityNumber != 0 && !ok {
			ck.add(AnomalyUnknownValue, i, "severity_number %d is not listed", lr.SeverityNumber)
		}
		if typ != "" && !ValidErrorType(typ) {
			ck.add(AnomalyUnknownValue, i, "error.type %q is not listed", typ)
		}
		if v, ok := lr.Attributes["mellifera.schema.version"]; ok && v != "1" {
			ck.add(AnomalyUnknownValue, i, "mellifera.schema.version %q is not 1", v)
		}
		if v, ok := lr.Attributes["mellifera.task.run.result"]; ok && !listedResult(Result(v)) {
			ck.add(AnomalyUnknownValue, i, "mellifera.task.run.result %q is not listed", v)
		}
		if lr.SeverityNumber == SeverityWarn && typ != "" && typ != ErrorTypeCleanupFailed {
			refusals[typ]++ // a cleanup problem after a land is a WARN, but no refusal
		}
		recs = append(recs, TimedRecord{LogRecord: lr, Time: r.Time})
	}
	return recs, ck.out, refusals
}

// status says where a task with this history stands. A task with no events
// is pending.
func status(h []Event) graph.TaskStatus {
	if len(h) == 0 {
		return graph.StatusPending
	}
	switch h[len(h)-1].State {
	case StateLanded:
		return graph.StatusPassed
	case StateClaimed:
		return graph.StatusRunning
	}
	if usedAttempts(h) >= maxAttempts {
		return graph.StatusFailed
	}
	return graph.StatusPending
}

// Statuses reads the run's claims: a landed task is passed, a claimed one
// running, and one that has used both attempts failed. Any other task is
// pending, so it is left out of the map. Claims lists the claimed tasks in
// the plan's order. A record it can't use is skipped, never an error.
func Statuses(repo, run string, p *graph.Plan) (map[string]graph.TaskStatus, []ClaimInfo, error) {
	st, claims, _, err := readRun(repo, run, p)
	return st, claims, err
}

// readRun is Statuses, keeping each task's chain too. One ref listing
// selects the tip for each chain, so status, claim and action use the
// same records even if a writer advances a ref during the read.
func readRun(repo, run string, p *graph.Plan) (map[string]graph.TaskStatus, []ClaimInfo, map[string]chain, error) {
	repo, err := mainFolder(repo)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := checkRun(run); err != nil {
		return nil, nil, nil, err
	}
	refs, err := listGitRefs(repo, "refs/mellifera/"+run+"/")
	if err != nil {
		return nil, nil, nil, err
	}
	byRef := make(map[string]string, len(refs))
	for _, r := range refs {
		byRef[r.name] = r.oid
	}
	seen := map[string]bool{}
	var tips []string
	for _, t := range p.Tasks {
		tip := byRef[claimRef(run, t.ID)]
		if tip != "" && !seen[tip] {
			seen[tip] = true
			tips = append(tips, tip)
		}
	}
	raws := readRawChains(repo, tips)
	st := map[string]graph.TaskStatus{}
	var claims []ClaimInfo
	chains := map[string]chain{}
	for _, t := range p.Tasks {
		ref := claimRef(run, t.ID)
		c, err := taskChain(t.ID, ref, raws[byRef[ref]])
		if err != nil {
			return nil, nil, nil, err
		}
		chains[t.ID] = c
		s := status(c.status)
		if s == graph.StatusPending {
			continue
		}
		st[t.ID] = s
		if s == graph.StatusRunning {
			e := c.status[len(c.status)-1]
			claims = append(claims, ClaimInfo{
				Task: t.ID, Agent: e.Agent, Harness: e.Harness, Worker: e.Worker,
				Attempt: e.Attempt, Worktree: e.Worktree,
			})
		}
	}
	return st, claims, chains, nil
}

// revisionLanded returns the revision the task landed as in the run: the
// commit land moved the run's branch to. It is "" while the task hasn't
// landed, or if land didn't record one.
func revisionLanded(repo, run, task string) (string, error) {
	c, err := readTask(repo, task, claimRef(run, task))
	if err != nil || status(c.status) != graph.StatusPassed {
		return "", err
	}
	return c.revision, nil
}

// RunLog reads everything the log shows about the run: each task's attempts,
// the run's log records, the totals and every anomaly found on the way. Only
// git itself failing is an error.
func RunLog(repo, run string, p *graph.Plan) (*Log, error) {
	repo, err := mainFolder(repo)
	if err != nil {
		return nil, err
	}
	if err := checkRun(run); err != nil {
		return nil, err
	}
	l := &Log{Run: run, Now: time.Now(), Totals: Totals{Refusals: map[ErrorType]int{}}}
	inPlan := map[string]bool{}
	for _, t := range p.Tasks {
		inPlan[claimRef(run, t.ID)] = true
		ref := claimRef(run, t.ID)
		c, err := readTask(repo, t.ID, ref)
		if err != nil {
			return nil, err
		}
		l.Anomalies = append(l.Anomalies, c.anomalies...)
		s := status(c.status)
		switch s {
		case graph.StatusPassed:
			l.Totals.Landed++
		case graph.StatusFailed:
			l.Totals.Failed++
		case graph.StatusRunning:
			l.Totals.Running++
			wt := c.status[len(c.status)-1].Worktree
			if _, err := os.Stat(wt); wt != "" && errors.Is(err, fs.ErrNotExist) {
				l.Anomalies = append(l.Anomalies, Anomaly{Kind: AnomalyOrphaned, Task: t.ID, Ref: ref,
					Index: c.last, Detail: "worktree " + wt + " no longer exists"})
			}
		default:
			l.Totals.NotStarted++
		}
		tl := TaskLog{Task: t.ID, Attempts: attempts(c.shown), Status: s}
		l.Totals.Attempts += len(tl.Attempts)
		l.Tasks = append(l.Tasks, tl)
	}

	// Chains for tasks the plan doesn't have are kept, but not counted.
	prefix := "refs/mellifera/" + run + "/"
	out, err := Git(repo, "for-each-ref", "--format=%(refname)", prefix)
	if err != nil {
		return nil, err
	}
	for _, ref := range strings.Split(out, "\n") {
		if ref == "" || ref == logRef(run) || ref == planRef(run) || inPlan[ref] {
			continue
		}
		id, err := hex.DecodeString(strings.TrimPrefix(ref, prefix))
		if err != nil {
			l.Anomalies = append(l.Anomalies, Anomaly{Kind: AnomalyOrphaned, Ref: ref, Detail: "not a task's reference"})
			continue
		}
		task := string(id)
		l.Anomalies = append(l.Anomalies, Anomaly{Kind: AnomalyOrphaned, Task: task, Ref: ref,
			Detail: fmt.Sprintf("task %q is not in the plan", task)})
		c, err := readTask(repo, task, ref)
		if err != nil {
			return nil, err
		}
		l.Anomalies = append(l.Anomalies, c.anomalies...)
		l.Tasks = append(l.Tasks, TaskLog{Task: task, Attempts: attempts(c.shown), Status: status(c.status)})
	}

	raws, bad, err := readRaw(repo, logRef(run))
	if err != nil {
		return nil, err
	}
	if bad != "" {
		l.Anomalies = append(l.Anomalies, Anomaly{Kind: AnomalyUnreadable, Ref: logRef(run), Detail: bad})
		return l, nil
	}
	var an []Anomaly
	l.Records, an, l.Totals.Refusals = readRecords(run, logRef(run), raws)
	l.Anomalies = append(l.Anomalies, an...)
	l.Anomalies = append(l.Anomalies, buildAnomalies(l)...)
	attachSteps(l)
	return l, nil
}

// attempts turns a chain into attempts: each claimed event opens one, and
// the next event of any other state ends it.
func attempts(chain []timedEvent) []Attempt {
	var out []Attempt
	for _, te := range chain {
		if te.State == StateClaimed {
			out = append(out, Attempt{
				Number: te.Attempt, Agent: te.Agent, Harness: te.Harness, Worker: te.Worker,
				Provider: te.Provider, Model: te.Model, Worktree: te.Worktree,
				Branch: te.Branch, PreviousBranch: te.PreviousBranch, Start: te.Time,
			})
			continue
		}
		if len(out) == 0 || !out[len(out)-1].End.IsZero() {
			continue // an end with no open attempt: nothing to end
		}
		a := &out[len(out)-1]
		a.End, a.Error = te.Time, te.Error
		a.Result, a.ErrorType = endResult(te.Event)
		if te.State == StateLanded {
			a.LandedRevision = te.LandedRevision
		}
	}
	return out
}

// landReasons are the reasons land records on a failed event, which carries
// no result of its own.
var landReasons = map[string]ErrorType{
	"check failed": ErrorTypeCheckFailed,
	"conflict":     ErrorTypeConflict,
	"outside area": ErrorTypeOutsideArea,
}

// endResult is how the event that ended an attempt says it ended. One in a
// state the spec doesn't list is shown as written.
func endResult(e Event) (Result, ErrorType) {
	if e.Result != "" || !states[e.State] {
		return e.Result, e.ErrorType
	}
	if e.State == StateLanded {
		return ResultSuccess, ""
	}
	return ResultFailure, landReasons[e.Reason]
}

// buildAnomalies says when a run's records can't be trusted to be complete:
// claims with no record of which build made them (a build from before builds
// were recorded, which may not record refusals either), or more than one
// build writing to the run. An older build used partway through a newer run
// can't be told apart from here.
func buildAnomalies(l *Log) []Anomaly {
	var builds []string
	for _, r := range l.Records {
		if v := r.Attributes["mellifera.version"]; isResource(r.LogRecord) && !slices.Contains(builds, v) {
			builds = append(builds, v)
		}
	}
	claims := false
	for _, t := range l.Tasks {
		claims = claims || len(t.Attempts) > 0
	}
	var out []Anomaly
	if claims && len(builds) == 0 {
		out = append(out, Anomaly{Kind: AnomalyOldBuild, Ref: logRef(l.Run),
			Detail: "claims were made by a build that records no version; refusals may be missing"})
	}
	if len(builds) > 1 {
		out = append(out, Anomaly{Kind: AnomalyMixedBuilds, Ref: logRef(l.Run),
			Detail: "builds " + strings.Join(builds, ", ")})
	}
	return out
}

// attachSteps moves step records from the log's records onto the attempt
// they belong to. A step whose attempt isn't in the log stays a record.
func attachSteps(l *Log) {
	kept := l.Records[:0]
	for _, r := range l.Records {
		task, n, s, ok := stepOf(r.LogRecord)
		if ok && attachStep(l, task, n, s) {
			continue
		}
		kept = append(kept, r)
	}
	l.Records = kept
}

// attachStep adds s to the last attempt numbered n of task.
func attachStep(l *Log, task string, n int, s Step) bool {
	for ti := range l.Tasks {
		if l.Tasks[ti].Task != task {
			continue
		}
		as := l.Tasks[ti].Attempts
		for ai := len(as) - 1; ai >= 0; ai-- {
			if as[ai].Number == n {
				as[ai].Steps = append(as[ai].Steps, s)
				return true
			}
		}
	}
	return false
}
