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

// NextActions works out each task's next action from the run's claims,
// following docs/SPEC.md's actions table: the first row that fits a task
// decides. Tasks that need nothing (landed, or waiting) are left out; the
// rest are listed by priority. Only git itself failing is an error.
func NextActions(repo, run string, p *graph.Plan) ([]Action, error) {
	st, _, err := Statuses(repo, run, p)
	if err != nil {
		return nil, err
	}
	repo, err = mainFolder(repo)
	if err != nil {
		return nil, err
	}
	ready := graph.Ready(p, st)
	skip := graph.NotRun(p.Graph, st)

	tasks := slices.Clone(p.Tasks)
	slices.SortFunc(tasks, func(a, b graph.Planned) int { return a.Priority - b.Priority })
	var out []Action
	for _, t := range tasks {
		c, err := readTask(repo, t.ID, claimRef(run, t.ID))
		if err != nil {
			return nil, err
		}
		if a, ok := action(run, t, c.status, st, ready, skip, p); ok {
			out = append(out, a)
		}
	}
	return out, nil
}

// action is the first row of the table that fits task t, with history h.
// ok is false when the task needs nothing.
func action(run string, t graph.Planned, h []Event, st map[string]graph.TaskStatus, ready, skip []string, p *graph.Plan) (Action, bool) {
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
		a.Do, a.Why = DoSkip, "not started, downstream of failed task "+failedAbove(id, st, p)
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

// failedAbove names the first failed task, in order, whose leads_to holds
// id.
func failedAbove(id string, st map[string]graph.TaskStatus, p *graph.Plan) string {
	for _, t := range p.Tasks {
		if st[t.ID] == graph.StatusFailed && slices.Contains(t.LeadsTo, id) {
			return t.ID
		}
	}
	return ""
}
