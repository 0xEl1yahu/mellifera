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

// Ready lists the Pending tasks whose dependencies have all passed, most
// important first. A task in NotRun is never listed: skip wins over run. A task is left out if its area overlaps a running task or
// one already listed.
func Ready(p *Plan, st map[string]TaskStatus) []string {
	var busy [][]string // areas of running and chosen tasks
	for _, t := range p.Tasks {
		if st[t.ID] == StatusRunning {
			busy = append(busy, t.Area)
		}
	}
	tasks := slices.Clone(p.Tasks)
	slices.SortFunc(tasks, func(a, b Planned) int { return a.Priority - b.Priority })
	skipped := downstreamOfFailed(p, st)
	var out []string
	for _, t := range tasks {
		if !pending(st, t.ID) || !allPassed(st, t.DependsOn) || skipped[t.ID] {
			continue
		}
		if slices.ContainsFunc(busy, func(a []string) bool { _, hit := sharedArea(t.Area, a); return hit }) {
			continue
		}
		out = append(out, t.ID)
		busy = append(busy, t.Area)
	}
	return out
}

// downstreamOfFailed marks the tasks with a Failed task anywhere upstream (the
// NotRun set, read from a Plan's tasks, which are in order).
func downstreamOfFailed(p *Plan, st map[string]TaskStatus) map[string]bool {
	out := map[string]bool{}
	failedAbove := map[string]bool{} // failed, or downstream of a failure
	for _, t := range p.Tasks {
		blocked := slices.ContainsFunc(t.DependsOn, func(d string) bool { return failedAbove[d] })
		if blocked {
			out[t.ID] = true
		}
		failedAbove[t.ID] = blocked || st[t.ID] == StatusFailed
	}
	return out
}

// Done reports whether a run has nothing left to start: no task is Ready and
// none is Running. A Running task may yet free an area or pass, so it keeps the
// run open.
func Done(p *Plan, st map[string]TaskStatus) bool {
	if slices.ContainsFunc(p.Tasks, func(t Planned) bool { return st[t.ID] == StatusRunning }) {
		return false
	}
	return len(Ready(p, st)) == 0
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

// FailedAbove names the first task of p, in order, that has Failed and
// leads to id: the reason id is in NotRun. "" if there is none.
func FailedAbove(p *Plan, st map[string]TaskStatus, id string) string {
	for _, t := range p.Tasks {
		if st[t.ID] == StatusFailed && slices.Contains(t.LeadsTo, id) {
			return t.ID
		}
	}
	return ""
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

func allPassed(st map[string]TaskStatus, ids []string) bool {
	return !slices.ContainsFunc(ids, func(d string) bool { return st[d] != StatusPassed })
}
