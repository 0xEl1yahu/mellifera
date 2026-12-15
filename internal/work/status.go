package work

import (
	"encoding/json"
	"fmt"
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
}

// TaskLog is one task's attempts, oldest first. A task not started has none.
type TaskLog struct {
	Task     string
	Attempts []Attempt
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
	Run     string
	Tasks   []TaskLog // in the plan's order
	Records []TimedRecord
	Totals  Totals
}

// timedEvent is a claim event with its commit's committer date.
type timedEvent struct {
	Event
	Time time.Time
}

// readChain returns the task's events, oldest first, each with its commit
// time, read from one tip. This is the one place that reads claim chains.
func readChain(repo, run, task string) ([]timedEvent, error) {
	if err := checkRun(run); err != nil {
		return nil, err
	}
	head, err := refTip(repo, claimRef(run, task))
	if err != nil || head == "" {
		return nil, err
	}
	out, err := Git(repo, "log", "-z", "--reverse", "--format=%cI%n%B", head)
	if err != nil {
		return nil, err
	}
	var events []timedEvent
	for _, c := range strings.Split(out, "\x00") {
		if c = strings.TrimSpace(c); c == "" {
			continue
		}
		date, msg, _ := strings.Cut(c, "\n")
		var te timedEvent
		if te.Time, err = time.Parse(time.RFC3339, date); err != nil {
			return nil, fmt.Errorf("claim %q: bad date %q: %w", task, date, err)
		}
		if err := json.Unmarshal([]byte(strings.TrimSpace(msg)), &te.Event); err != nil {
			return nil, fmt.Errorf("claim %q: bad event %q: %w", task, msg, err)
		}
		events = append(events, te)
	}
	return events, nil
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

func events(te []timedEvent) []Event {
	h := make([]Event, len(te))
	for i, e := range te {
		h[i] = e.Event
	}
	return h
}

// Statuses reads the run's claims: a landed task is passed, a claimed one
// running, and one that has used both attempts failed. Any other task is
// pending, so it is left out of the map. Claims lists the claimed tasks in
// the plan's order.
func Statuses(repo, run string, p *graph.Plan) (map[string]graph.TaskStatus, []ClaimInfo, error) {
	repo, err := mainFolder(repo)
	if err != nil {
		return nil, nil, err
	}
	st := map[string]graph.TaskStatus{}
	var claims []ClaimInfo
	for _, t := range p.Tasks {
		te, err := readChain(repo, run, t.ID)
		if err != nil {
			return nil, nil, err
		}
		h := events(te)
		s := status(h)
		if s == graph.StatusPending {
			continue
		}
		st[t.ID] = s
		if s == graph.StatusRunning {
			e := h[len(h)-1]
			claims = append(claims, ClaimInfo{
				Task: t.ID, Agent: e.Agent, Harness: e.Harness, Worker: e.Worker,
				Attempt: e.Attempt, Worktree: e.Worktree,
			})
		}
	}
	return st, claims, nil
}

// RunLog reads everything the log shows about the run: each task's attempts,
// the run's log records and the totals.
func RunLog(repo, run string, p *graph.Plan) (*Log, error) {
	repo, err := mainFolder(repo)
	if err != nil {
		return nil, err
	}
	l := &Log{Run: run, Totals: Totals{Refusals: map[ErrorType]int{}}}
	for _, t := range p.Tasks {
		te, err := readChain(repo, run, t.ID)
		if err != nil {
			return nil, err
		}
		switch status(events(te)) {
		case graph.StatusPassed:
			l.Totals.Landed++
		case graph.StatusFailed:
			l.Totals.Failed++
		case graph.StatusRunning:
			l.Totals.Running++
		default:
			l.Totals.NotStarted++
		}
		tl := TaskLog{Task: t.ID, Attempts: attempts(te)}
		l.Totals.Attempts += len(tl.Attempts)
		l.Tasks = append(l.Tasks, tl)
	}
	if l.Records, err = ReadLog(repo, run); err != nil {
		return nil, err
	}
	for _, r := range l.Records {
		if r.SeverityNumber == SeverityWarn {
			l.Totals.Refusals[ErrorType(r.Attributes["error.type"])]++
		}
	}
	return l, nil
}

// attempts turns a chain into attempts: each claimed event opens one, and
// the next landed, failed or released event ends it.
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

// endResult is how the event that ended an attempt says it ended.
func endResult(e Event) (Result, ErrorType) {
	if e.Result != "" {
		return e.Result, e.ErrorType
	}
	if e.State == StateLanded {
		return ResultSuccess, ""
	}
	return ResultFailure, landReasons[e.Reason]
}
