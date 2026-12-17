package work

import (
	"fmt"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// Do is what a task needs next (docs/SPEC.md, `next --run`: actions).
type Do string

const (
	DoGiveUp         Do = "give-up"
	DoSkip           Do = "skip"
	DoStart          Do = "start"
	DoLand           Do = "land"
	DoWidenArea      Do = "widen-area"
	DoSwitchProvider Do = "switch-provider"
	DoRetry          Do = "retry"
)

// Action is one task's next step: what to do, why, and the exact mellifera
// commands for it, which take identity flags from MELLIFERA_*.
type Action struct {
	Task     string
	Do       Do
	Why      string
	Commands []string
}

// Next is where a run stands and what to start, skip and do.
type Next struct {
	Statuses    map[string]graph.TaskStatus
	Claims      []ClaimInfo
	Actions     []Action
	Run, Skip   []string // tasks to start now, and tasks that won't run
	Done        bool
	FailedAbove map[string]string // for each skipped task, the failed one above it
}

// NextActions works out each task's next action from the run's claims,
// following docs/SPEC.md's actions table: the first row that fits a task
// decides. Tasks that need nothing (landed, or waiting) are left out; the
// rest are listed by priority. It reads the statuses and claims too, all
// from one read of each task's records (see readRun), so they agree.
// The graph worker supplies the ranking and scheduling decisions in one call.
func NextActions(repo, run string, p *graph.Plan) (*Next, error) {
	st, claims, chains, err := readRun(repo, run, p)
	if err != nil {
		return nil, err
	}
	result, err := evaluate(p.Graph, st)
	if err != nil {
		return nil, err
	}

	tasks := make(map[string]graph.Planned, len(p.Tasks))
	for _, t := range p.Tasks {
		tasks[t.ID] = t
	}
	ready := make(map[string]bool, len(result.Run))
	for _, id := range result.Run {
		ready[id] = true
	}
	skip := make(map[string]bool, len(result.Skip))
	for _, id := range result.Skip {
		skip[id] = true
	}
	var out []Action
	for _, id := range result.Ranked {
		if a, ok := action(run, tasks[id], chains[id].status, st, ready, skip, result.FailedAbove); ok {
			out = append(out, a)
		}
	}
	return &Next{Statuses: st, Claims: claims, Actions: out,
		Run: orNil(result.Run), Skip: orNil(result.Skip), Done: result.Done, FailedAbove: result.FailedAbove}, nil
}

// action is the first row of the table that fits task t, with history h.
// ok is false when the task needs nothing.
func action(run string, t graph.Planned, h []Event, st map[string]graph.TaskStatus, ready, skip map[string]bool, above map[string]string) (Action, bool) {
	id := t.ID
	cmd := func(verb, rest string) string { return fmt.Sprintf("mellifera %s %s --run %s%s", verb, id, run, rest) }
	start := []string{cmd("start", ""), cmd("brief", "")}
	a := Action{Task: id}
	var last Event
	if len(h) > 0 {
		last = h[len(h)-1]
	}
	typ := lastType(last)
	tries := fmt.Sprintf("attempt %d of %d", last.Attempt, maxAttempts)

	switch {
	case st[id] == graph.StatusPassed:
		return a, false
	case st[id] == graph.StatusFailed:
		a.Do, a.Why = DoGiveUp, fmt.Sprintf("%s, %s, no attempts left", typ, tries)
	case skip[id]:
		a.Do, a.Why = DoSkip, "not started, downstream of failed task "+above[id]
	case last.State == StateClaimed && last.Fingerprint != t.Fingerprint:
		a.Do, a.Why = DoStart, fmt.Sprintf("claimed, %s, %s", ErrorTypePlanChanged, tries)
		a.Commands = append([]string{cmd("release", " --reason "+string(ErrorTypeReleased))}, start...)
	case last.State == StateClaimed:
		a.Do, a.Why = DoLand, fmt.Sprintf("running, %s: land once its subagent says it's finished", tries)
		a.Commands = []string{cmd("land", "")}
	case len(h) > 0 && typ == ErrorTypeOutsideArea:
		a.Do = DoWidenArea
		a.Why = fmt.Sprintf("%s, %s: edit the draft to widen %s's area, then approve with Eli's yes", typ, tries, id)
		a.Commands = append([]string{fmt.Sprintf("mellifera approve --run %s --by NAME", run)}, start...)
	case !ready[id]:
		return a, false // waiting on a dependency or a running task's area
	case len(h) == 0:
		a.Do, a.Why, a.Commands = DoStart, "not started", start
	case typ == ErrorTypeOutOfCredits:
		a.Do, a.Commands = DoSwitchProvider, start
		a.Why = fmt.Sprintf("%s, %s: set MELLIFERA_PROVIDER and MELLIFERA_MODEL to another provider first", typ, tries)
	case typ == ErrorTypeReleased || typ == ErrorTypeBlockedBy:
		a.Do, a.Why, a.Commands = DoStart, fmt.Sprintf("%s, %s", typ, tries), start
	default: // check-failed, agent-failed, conflict, and any other: as agent-failed
		a.Do, a.Why, a.Commands = DoRetry, fmt.Sprintf("%s, %s", typ, tries), start
	}
	return a, true
}

// lastType is the error.type the event ended its attempt with. A land
// failure from before error_type was recorded has only its reason.
func lastType(e Event) ErrorType {
	if e.ErrorType != "" {
		return e.ErrorType
	}
	_, typ := endResult(e)
	return typ
}
