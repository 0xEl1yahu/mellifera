package graph

import (
	"fmt"
	"strings"
)

// TaskStatus is where a task stands in a run. A status map holds only facts;
// a task missing from it is Pending.
type TaskStatus int

// The statuses a task can have in a run.
const (
	StatusPending TaskStatus = iota
	StatusRunning
	StatusPassed
	StatusFailed
)

// Order lists every task, dependencies first, by Kahn's algorithm. It's
// deterministic: whenever several tasks are ready to be placed, the one that
// comes earliest in the file goes first (a min-heap on file position, not a
// FIFO queue), and placing a task releases its dependants in file order. A graph from Load always has an order; a
// graph built by hand may not (ErrDuplicateID, ErrUnknownDependency, ErrCycle).
func (g *Graph) Order() ([]string, error) {
	ids := make(map[string]bool, len(g.Tasks))
	for _, t := range g.Tasks {
		if ids[t.ID] {
			return nil, fmt.Errorf("task %q: %w id", t.ID, ErrDuplicateID)
		}
		ids[t.ID] = true
	}
	for _, t := range g.Tasks {
		for _, d := range t.DependsOn {
			if !ids[d] {
				return nil, fmt.Errorf("task %q: %w %q", t.ID, ErrUnknownDependency, d)
			}
		}
	}
	order, cycle := sortTasks(g.Tasks)
	if cycle != nil {
		return nil, fmt.Errorf("%w: %s (each depends on the next)", ErrCycle, strings.Join(cycle, " → "))
	}
	return order, nil
}
