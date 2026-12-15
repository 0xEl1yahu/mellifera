// Package graph loads and checks a task graph, and computes what follows from
// it: run order, who waits on whom, and what's ready. It is pure: no
// processes, network or files (AGENTS.md R7).
package graph

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// Version is the only graph file version this code reads.
const Version = 1

// Milestone is a deliverable that tasks serve, declared once at the top.
type Milestone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Task is one unit of work: a prompt for one agent session.
type Task struct {
	ID        string     `json:"id"`
	Prompt    string     `json:"prompt"`
	DependsOn []string   `json:"depends_on"` // empty: a starting task
	Milestone string     `json:"milestone"`  // optional; declared if set
	Resources *Resources `json:"resources,omitempty"`
}

// Resources are optional hints about what a task needs. Either may be left
// out, so both are pointers: a cpu of 0 is a mistake, no cpu isn't.
type Resources struct {
	CPU    *float64 `json:"cpu,omitempty"`
	Memory *string  `json:"memory,omitempty"` // a whole number and a unit: 512MiB, 2GiB
}

// Graph is a loaded, valid task graph. Tasks keep their file order.
type Graph struct {
	Version    int         `json:"version"`
	Milestones []Milestone `json:"milestones"`
	Tasks      []Task      `json:"tasks"`
}

// What can be wrong with a graph. Every problem Load reports wraps one of
// these, so callers check with errors.Is.
var (
	ErrBadJSON             = errors.New("not a valid graph file")
	ErrVersion             = errors.New("unsupported version")
	ErrMissingField        = errors.New("missing")
	ErrEmptyPrompt         = errors.New("empty prompt")
	ErrBadID               = errors.New("bad id")
	ErrDuplicateID         = errors.New("duplicate")
	ErrUnknownDependency   = errors.New("unknown dependency")
	ErrCycle               = errors.New("cycle")
	ErrUndeclaredMilestone = errors.New("undeclared milestone")
	ErrBadResources        = errors.New("bad resources")
)

// Load reads one graph and checks it, reporting every problem at once
// (errors.Join). On any problem it returns no graph. Unknown fields are
// refused, so a typo can't silently drop a setting.
func Load(r io.Reader) (*Graph, error) {
	var g Graph
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&g); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadJSON, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%w: more than one JSON value", ErrBadJSON)
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	return &g, nil
}

// check validates g, reporting every problem.
func (g *Graph) check() error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }

	if g.Version != Version {
		add("%w %d: this mellifera reads version %d", ErrVersion, g.Version, Version)
	}

	milestones := map[string]bool{}
	for i, m := range g.Milestones {
		switch {
		case m.ID == "":
			add("milestones[%d]: %w: id", i, ErrMissingField)
		case milestones[m.ID]:
			add("milestone %q: %w id", m.ID, ErrDuplicateID)
		}
		milestones[m.ID] = true
	}

	if len(g.Tasks) == 0 {
		add("%w: tasks (a graph needs at least one)", ErrMissingField)
	}
	ids := map[string]int{} // how many tasks use each ID
	for _, t := range g.Tasks {
		ids[t.ID]++
	}
	// T1 and t1 are too easy to mix up, so IDs must differ by more than case.
	firstByCase := map[string]string{} // lower-cased ID → the first task's ID
	for i, t := range g.Tasks {
		name := fmt.Sprintf("task %q", t.ID)
		switch {
		case t.ID == "":
			name = fmt.Sprintf("tasks[%d]", i)
			add("%s: %w: id", name, ErrMissingField)
		case !idRE.MatchString(t.ID):
			add("%s: %w: use only letters, digits, '.', '_' and '-'", name, ErrBadID)
		}
		if t.ID != "" {
			key := strings.ToLower(t.ID)
			switch first, seen := firstByCase[key]; {
			case !seen:
				firstByCase[key] = t.ID
			case first == t.ID:
				add("%s: %w id", name, ErrDuplicateID)
			default:
				add("%s: %w id: same as %q apart from case", name, ErrDuplicateID, first)
			}
		}

		if strings.TrimSpace(t.Prompt) == "" {
			add("%s: %w", name, ErrEmptyPrompt)
		}

		seen := map[string]bool{}
		for _, d := range t.DependsOn {
			switch {
			case seen[d]:
				add("%s: %w dependency %q", name, ErrDuplicateID, d)
			case ids[d] == 0:
				add("%s: %w %q: no task has that id", name, ErrUnknownDependency, d)
			}
			seen[d] = true
		}

		if t.Milestone != "" && !milestones[t.Milestone] {
			add("%s: %w %q: declare it under milestones", name, ErrUndeclaredMilestone, t.Milestone)
		}
		if r := t.Resources; r != nil {
			if r.CPU != nil && *r.CPU <= 0 {
				add("%s: %w: cpu must be above 0", name, ErrBadResources)
			}
			if r.Memory != nil && !memoryRE.MatchString(*r.Memory) {
				add("%s: %w: memory %q: want a whole number and a unit, like 512MiB or 2GiB", name, ErrBadResources, *r.Memory)
			}
		}
	}

	// Order only a graph whose IDs and dependencies are sound; otherwise a
	// cycle report would be about a graph that doesn't exist.
	if len(errs) == 0 {
		if _, err := g.Order(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// sortTasks orders tasks dependencies first, by Kahn's algorithm: start from
// the tasks with no dependencies, and add each task once its last dependency
// is placed. Ties keep file order: starting tasks in file order, then a FIFO
// queue, visiting each task's dependants in file order. O(V + E).
//
// If some tasks can never be placed, they sit on or after a cycle; sortTasks
// returns one cycle among them, first task repeated at the end, and no order.
// It assumes IDs are unique and every dependency exists.
func sortTasks(tasks []Task) (order, cycle []string) {
	waiting := make(map[string]int, len(tasks))         // unplaced dependencies left
	dependants := make(map[string][]string, len(tasks)) // the reverse of depends_on
	var queue []string
	for _, t := range tasks {
		waiting[t.ID] = len(t.DependsOn)
		for _, d := range t.DependsOn {
			dependants[d] = append(dependants[d], t.ID)
		}
		if len(t.DependsOn) == 0 {
			queue = append(queue, t.ID)
		}
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		order = append(order, id)
		for _, d := range dependants[id] {
			waiting[d]--
			if waiting[d] == 0 {
				queue = append(queue, d)
			}
		}
	}
	if len(order) == len(tasks) {
		return order, nil
	}
	return nil, findCycle(tasks, waiting)
}

// findCycle walks from the first unplaced task along unplaced dependencies.
// Every unplaced task has at least one, so the walk must revisit a task; the
// loop from that task back to itself is a cycle.
func findCycle(tasks []Task, waiting map[string]int) []string {
	deps := make(map[string][]string, len(tasks))
	start := ""
	for _, t := range tasks {
		deps[t.ID] = t.DependsOn
		if start == "" && waiting[t.ID] > 0 {
			start = t.ID
		}
	}
	pos := map[string]int{} // index of each task on the path
	var path []string
	for id := start; ; {
		if i, ok := pos[id]; ok {
			return append(path[i:], id)
		}
		pos[id] = len(path)
		path = append(path, id)
		for _, d := range deps[id] {
			if waiting[d] > 0 {
				id = d
				break
			}
		}
	}
}

// idRE is what a task ID may be made of.
var idRE = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// memoryRE is an amount of memory above zero, with its unit.
var memoryRE = regexp.MustCompile(`^[1-9][0-9]*(KiB|MiB|GiB|TiB)$`)
