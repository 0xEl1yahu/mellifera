package work

import (
	"fmt"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// TaskBrief is what the harness hands the subagent it launches
// (docs/SPEC.md, brief).
type TaskBrief struct {
	Task, Title  string
	Attempt      int
	Instructions string
	Area         []string
	Worktree     string
	Branch       string
	DoneWhen     []string
	Dependencies []DependencyBrief
	Previous     *PreviousAttempt // on a retry only
}

// DependencyBrief is a task the brief's task depends on, what it creates
// and the revision it landed as ("" if none is recorded).
type DependencyBrief struct {
	Task     string
	Creates  []string
	Revision string
}

// PreviousAttempt is how the attempt before this one ended.
type PreviousAttempt struct {
	Attempt   int
	ErrorType ErrorType
	Error     string
}

// Brief builds the brief of a task that is claimed right now. A task that
// isn't gives ErrNotClaimed, and one the plan doesn't have ErrUnknownTask.
// It reads the claim and writes nothing.
func Brief(repo, run string, p *graph.Plan, id string) (*TaskBrief, error) {
	if err := checkRun(run); err != nil {
		return nil, err
	}
	repo, err := mainFolder(repo)
	if err != nil {
		return nil, err
	}
	byID := map[string]*graph.Planned{}
	for i := range p.Tasks {
		byID[p.Tasks[i].ID] = &p.Tasks[i]
	}
	task := byID[id]
	if task == nil {
		return nil, fmt.Errorf("%w: %q", ErrUnknownTask, id)
	}
	h, err := History(repo, run, id)
	if err != nil {
		return nil, err
	}
	n := len(h)
	if n == 0 || h[n-1].State != StateClaimed {
		return nil, fmt.Errorf("%w: %q", ErrNotClaimed, id)
	}
	claim := h[n-1]
	b := &TaskBrief{
		Task: id, Title: task.Title, Attempt: claim.Attempt, Instructions: task.Instructions,
		Area: task.Area, Worktree: claim.Worktree, Branch: claim.Branch, DoneWhen: task.DoneWhen,
	}
	for _, dep := range task.DependsOn {
		d := DependencyBrief{Task: dep}
		if t := byID[dep]; t != nil {
			d.Creates = t.Creates
		}
		if d.Revision, err = revisionLanded(repo, run, dep); err != nil {
			return nil, err
		}
		b.Dependencies = append(b.Dependencies, d)
	}
	// On a retry only: the event that used up the attempt before this one. A
	// restart of the same attempt (out of credits, released by hand) isn't one.
	for i := n - 2; i >= 0 && claim.Attempt > 1; i-- {
		if prev := h[i]; prev.Attempt == claim.Attempt-1 && usesAttempt(forStatus(prev)) {
			_, typ := endResult(prev)
			b.Previous = &PreviousAttempt{Attempt: prev.Attempt, ErrorType: typ, Error: prev.Error}
			break
		}
	}
	return b, nil
}
