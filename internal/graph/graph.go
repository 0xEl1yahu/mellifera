// Package graph loads and checks a task graph, and computes what follows from
// it: run order, who waits on whom, and what's ready. It is pure: no
// processes, network or files (AGENTS.md R7).
package graph

import (
	"container/heap"
	"fmt"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Version is the only graph file version this code reads.
const Version = 1

// Milestone is a deliverable that tasks serve, declared once at the top.
type Milestone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Task is one unit of work for one agent session.
type Task struct {
	ID           string     `json:"id"` // a label for people; unique ignoring case
	Title        string     `json:"title"`
	Instructions string     `json:"instructions"`
	DependsOn    []string   `json:"depends_on"` // empty: a starting task
	Milestone    string     `json:"milestone"`
	Effort       string     `json:"effort"`       // S, M or L: a size, not a time
	Intelligence string     `json:"intelligence"` // low, standard or high: a tier, not a model
	Resources    *Resources `json:"resources,omitempty"`
	Creates      []string   `json:"creates"`
	Area         []string   `json:"area"` // the paths it touches
	DoneWhen     []string   `json:"done_when"`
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
	Plan       string      `json:"plan"`
	Milestones []Milestone `json:"milestones"`
	Tasks      []Task      `json:"tasks"`
}

// Load reads one plan and checks it, reporting every problem at once
// (errors.Join of Problems). On any problem it returns no graph. Unknown
// fields are refused, so a typo can't silently drop a setting.
func Load(r io.Reader) (*Graph, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("reading the plan: %w", err)
	}
	c := checker{broken: map[string]bool{}}
	if c.decode(raw) {
		c.check()
	}
	if err := c.result(); err != nil {
		return nil, err
	}
	return &c.g, nil
}

// check holds the decoded plan against every rule in docs/SPEC.md.
func (c *checker) check() {
	g := &c.g
	if g.Version != Version {
		c.add(noTask, "version", ErrVersion, "unsupported version %d: must be %d", g.Version, Version)
	}
	switch {
	case blank(g.Plan):
		c.add(noTask, "plan", ErrMissingField, "missing or empty: say in one line what the plan is for")
	case strings.ContainsAny(g.Plan, "\r\n"):
		c.add(noTask, "plan", ErrNotOneLine, "must be one line")
	}

	if len(g.Milestones) == 0 {
		c.add(noTask, "milestones", ErrMissingField, "missing or empty: declare at least one; the first is the thin slice")
	}
	milestones := map[string]bool{}
	for i, m := range g.Milestones {
		field := fmt.Sprintf("milestones[%d].id", i)
		switch {
		case blank(m.ID):
			c.add(noTask, field, ErrMissingField, "missing or empty")
		case milestones[m.ID]:
			c.add(noTask, field, ErrDuplicateID, "duplicate milestone %s", m.ID)
		}
		milestones[m.ID] = true
	}

	if len(g.Tasks) == 0 {
		c.add(noTask, "tasks", ErrMissingField, "missing or empty: a plan needs at least one task")
	}
	// T1 and t1 are too easy to mix up, so IDs must differ by more than case.
	firstByCase := map[string]string{} // lower-cased ID → the first task's ID
	ids := map[string]bool{}
	duplicates := false
	for i, t := range g.Tasks {
		ids[t.ID] = true
		key := strings.ToLower(t.ID)
		first, seen := firstByCase[key]
		switch {
		case t.ID == "":
			c.add(i, "id", ErrMissingField, "missing or empty")
			continue
		case !idRE.MatchString(t.ID):
			c.add(i, "id", ErrBadID, "bad id: use only letters, digits, '.', '_' and '-'")
		case seen && first == t.ID:
			c.add(i, "id", ErrDuplicateID, "duplicate id")
		case seen:
			c.add(i, "id", ErrDuplicateID, "duplicate id: same as %s apart from case", first)
		}
		duplicates = duplicates || first == t.ID
		if !seen {
			firstByCase[key] = t.ID
		}
	}
	delete(ids, "") // nothing can depend on a task with no ID

	for i, t := range g.Tasks {
		if blank(t.Title) {
			c.add(i, "title", ErrMissingField, "missing or empty")
		}
		if blank(t.Instructions) {
			c.add(i, "instructions", ErrMissingField, "missing or empty")
		}

		seen := map[string]bool{}
		for _, d := range t.DependsOn {
			near := firstByCase[strings.ToLower(d)]
			switch {
			case seen[d]:
				c.add(i, "depends_on", ErrDuplicateID, "duplicate dependency %s", d)
			case !ids[d] && near != "":
				c.add(i, "depends_on", ErrUnknownDependency, "unknown task %s (did you mean %s?)", d, near)
			case !ids[d]:
				c.add(i, "depends_on", ErrUnknownDependency, "unknown task %s", d)
			}
			seen[d] = true
		}

		switch {
		case blank(t.Milestone):
			c.add(i, "milestone", ErrMissingField, "missing or empty")
		case !milestones[t.Milestone]:
			c.add(i, "milestone", ErrUndeclaredMilestone, "undeclared milestone %s", t.Milestone)
		}
		switch t.Effort {
		case "S", "M", "L":
		case "":
			c.add(i, "effort", ErrMissingField, "missing or empty: want S, M or L")
		default:
			c.add(i, "effort", ErrBadEffort, "bad effort %q: want S, M or L", t.Effort)
		}
		switch t.Intelligence {
		case "low", "standard", "high":
		case "":
			c.add(i, "intelligence", ErrMissingField, "missing or empty: want low, standard or high")
		default:
			c.add(i, "intelligence", ErrBadIntelligence, "bad intelligence %q: want low, standard or high", t.Intelligence)
		}
		if r := t.Resources; r != nil {
			if r.CPU != nil && *r.CPU <= 0 {
				c.add(i, "resources.cpu", ErrBadResources, "must be above 0")
			}
			if r.Memory != nil && !memoryRE.MatchString(*r.Memory) {
				c.add(i, "resources.memory", ErrBadResources, "bad memory %q: want a whole number and a unit, like 512MiB or 2GiB", *r.Memory)
			}
		}
		// Mellifera keeps parallel tasks apart, and lands them, by their area:
		// a task with none could never land.
		if len(t.Area) == 0 || slices.ContainsFunc(t.Area, blank) {
			c.add(i, "area", ErrMissingField, "needs at least one path the task will change, and no empty ones")
		}
		for _, a := range t.Area {
			if why := badArea(a); why != "" {
				c.add(i, "area", ErrBadArea, "bad area path %q: %s", a, why)
			}
		}
		if len(t.DoneWhen) == 0 || slices.ContainsFunc(t.DoneWhen, blank) {
			c.add(i, "done_when", ErrEmptyDoneWhen, "needs at least one command that proves the task, and no empty ones")
		}
	}

	// With duplicate IDs there's no telling which task a dependency means, so
	// a cycle found then might not exist.
	if !duplicates {
		c.checkCycle(ids)
	}
}

// checkCycle reports one loop, if there is one. It skips dependencies that
// don't exist: they're reported already, and can't be part of a loop.
func (c *checker) checkCycle(ids map[string]bool) {
	var tasks []Task
	index := map[string]int{}
	for i, t := range c.g.Tasks {
		if t.ID == "" {
			continue
		}
		index[t.ID] = i
		deps := slices.DeleteFunc(slices.Clone(t.DependsOn), func(d string) bool { return !ids[d] })
		tasks = append(tasks, Task{ID: t.ID, DependsOn: deps})
	}
	if _, cycle := sortTasks(tasks); cycle != nil {
		c.add(index[cycle[0]], "depends_on", ErrCycle, "cycle: %s (each depends on the next)", strings.Join(cycle, " → "))
	}
}

// badArea says why an area path could never match a file in the repo, or ""
// if it's fine. Paths are relative to the repo's root, as git prints them, and
// match by folder: no patterns.
func badArea(a string) string {
	p := strings.TrimSpace(a)
	clean := path.Clean(p)
	switch {
	case blank(a):
		return "" // reported as missing
	case strings.HasPrefix(p, "/"):
		return "use a path relative to the repo's root, without a leading /"
	case clean == ".." || strings.HasPrefix(clean, "../"):
		return "it leaves the repo"
	case strings.ContainsAny(p, "*?["):
		return "patterns aren't supported: name the folder or file"
	}
	return ""
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

// sortTasks orders tasks dependencies first, by Kahn's algorithm: start from
// the tasks with no dependencies, and add each task once its last dependency
// is placed. Ties go to the file: of the tasks ready at the same time, the one
// earliest in the file comes first. O((V + E) log V).
//
// If some tasks can never be placed, they sit on or after a cycle; sortTasks
// returns one cycle among them, first task repeated at the end, and no order.
// It assumes IDs are unique and every dependency exists.
func sortTasks(tasks []Task) (order, cycle []string) {
	waiting := make(map[string]int, len(tasks))         // unplaced dependencies left
	dependants := make(map[string][]string, len(tasks)) // the reverse of depends_on
	index := make(map[string]int, len(tasks))           // place in the file
	ready := &fileQueue{}                               // ready tasks, by place in the file
	for i, t := range tasks {
		index[t.ID] = i
		waiting[t.ID] = len(t.DependsOn)
		for _, d := range t.DependsOn {
			dependants[d] = append(dependants[d], t.ID)
		}
		if len(t.DependsOn) == 0 {
			heap.Push(ready, i)
		}
	}
	for ready.Len() > 0 {
		id := tasks[heap.Pop(ready).(int)].ID
		order = append(order, id)
		for _, d := range dependants[id] {
			waiting[d]--
			if waiting[d] == 0 {
				heap.Push(ready, index[d])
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

// fileQueue holds tasks by their place in the file, earliest first.
type fileQueue []int

func (q fileQueue) Len() int           { return len(q) }
func (q fileQueue) Less(i, j int) bool { return q[i] < q[j] }
func (q fileQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *fileQueue) Push(x any)        { *q = append(*q, x.(int)) }
func (q *fileQueue) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}
