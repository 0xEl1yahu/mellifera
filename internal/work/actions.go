package work

import (
	"fmt"
	"slices"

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

// Next is where a run stands: the plan, worked out by the graph worker, and
// what to start, skip and do.
type Next struct {
	Plan        *graph.Plan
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
// from one read of each task's records (see readRun), so they agree. p
// needs only graph.Identify's fields: the plan it hands back is the worker's,
// from the one call this makes. Only git itself failing is an error.
func NextActions(repo, run string, p *graph.Plan) (*Next, error) {
	st, claims, chains, err := readRun(repo, run, p)
	if err != nil {
		return nil, err
	}
	planned, ready, skip, done, above, err := AnalyzeEvaluate(p.Graph, st)
	if err != nil {
		return nil, err
	}

	tasks := slices.Clone(planned.Tasks)
	for i := range tasks { // the caller's fingerprints are the ones the claims are held to
		for _, t := range p.Tasks {
			if t.ID == tasks[i].ID {
				tasks[i].Fingerprint = t.Fingerprint
			}
		}
	}
	slices.SortFunc(tasks, func(a, b graph.Planned) int { return a.Priority - b.Priority })
	var out []Action
	for _, t := range tasks {
		if a, ok := action(run, t, chains[t.ID].status, st, ready, skip, above); ok {
			out = append(out, a)
		}
	}
	return &Next{Plan: planned, Statuses: st, Claims: claims, Actions: out,
		Run: ready, Skip: skip, Done: done, FailedAbove: above}, nil
}

// action is the first row of the table that fits task t, with history h.
// ok is false when the task needs nothing.
func action(run string, t graph.Planned, h []Event, st map[string]graph.TaskStatus, ready, skip []string, above map[string]string) (Action, bool) {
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
	runnable := slices.Contains(ready, id)

	switch {
	case st[id] == graph.StatusPassed:
		return a, false
	case st[id] == graph.StatusFailed:
		a.Do, a.Why = DoGiveUp, fmt.Sprintf("%s, %s, no attempts left", typ, tries)
	case slices.Contains(skip, id):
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
	case !runnable:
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
