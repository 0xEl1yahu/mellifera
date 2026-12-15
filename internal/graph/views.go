package graph

import (
	"fmt"
	"slices"
	"strings"
)

// TaskStatus is where a task stands in a run. A status map holds only facts;
// a task missing from it is Pending.
type TaskStatus int

// The statuses carry a Status prefix: a constant NotRun can't share the
// package with the function NotRun.
const (
	StatusPending TaskStatus = iota
	StatusRunning
	StatusPassed // its checks passed; not merged yet
	StatusMerged
	StatusFailed
	// StatusNotRun is never stored: NotRun computes it from failures upstream.
	StatusNotRun
)

// Order lists every task, dependencies first, by Kahn's algorithm. It's
// deterministic: starting tasks in file order, then a FIFO queue visiting each
// task's dependants in file order. A graph from Load always has an order; a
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

// Blocks lists the tasks waiting on id: those with id in depends_on, in file
// order. It's depends_on read backwards, so it's computed, never stored.
func (g *Graph) Blocks(id string) []string {
	var out []string
	for _, t := range g.Tasks {
		if slices.Contains(t.DependsOn, id) {
			out = append(out, t.ID)
		}
	}
	return out
}

// Ready lists, in order, the Pending tasks whose dependencies have all
// merged: ready means merged, not just passed.
func Ready(g *Graph, st map[string]TaskStatus) []string {
	var out []string
	for _, t := range ordered(g) {
		if pending(st, t.ID) && allMerged(st, t.DependsOn) {
			out = append(out, t.ID)
		}
	}
	return out
}

// NotRun lists, in order, the Pending tasks with a Failed task anywhere
// upstream. They can't run until that task passes on a retry; then they drop
// off this list by themselves, since nothing about them was stored.
func NotRun(g *Graph, st map[string]TaskStatus) []string {
	var out []string
	failedAbove := map[string]bool{} // failed, or downstream of a failure
	for _, t := range ordered(g) {   // dependencies are seen first
		blocked := slices.ContainsFunc(t.DependsOn, func(d string) bool { return failedAbove[d] })
		if blocked && pending(st, t.ID) {
			out = append(out, t.ID)
		}
		failedAbove[t.ID] = blocked || st[t.ID] == StatusFailed
	}
	return out
}

// Unlocks lists the Pending tasks for which id is the only dependency not yet
// merged: what becomes ready when id merges. In file order; empty if id has
// already merged.
func Unlocks(g *Graph, st map[string]TaskStatus, id string) []string {
	if st[id] == StatusMerged {
		return nil
	}
	var out []string
	for _, t := range g.Tasks {
		if !pending(st, t.ID) || !slices.Contains(t.DependsOn, id) {
			continue
		}
		others := slices.DeleteFunc(slices.Clone(t.DependsOn), func(d string) bool { return d == id })
		if allMerged(st, others) {
			out = append(out, t.ID)
		}
	}
	return out
}

// ordered returns g's tasks in Order, or nil if g has none (a hand-built
// graph that Load would refuse).
func ordered(g *Graph) []Task {
	order, err := g.Order()
	if err != nil {
		return nil
	}
	byID := make(map[string]Task, len(g.Tasks))
	for _, t := range g.Tasks {
		byID[t.ID] = t
	}
	out := make([]Task, len(order))
	for i, id := range order {
		out[i] = byID[id]
	}
	return out
}

func pending(st map[string]TaskStatus, id string) bool { return st[id] == StatusPending }

func allMerged(st map[string]TaskStatus, ids []string) bool {
	return !slices.ContainsFunc(ids, func(d string) bool { return st[d] != StatusMerged })
}
