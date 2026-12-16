package graph

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
)

// Plan is everything that follows from a valid graph.
type Plan struct {
	ID           string // pl_ and 12 hex characters
	Graph        *Graph
	CriticalPath []string
	Waves        [][]string // each wave's tasks, most important first
	Warnings     []Warning
	Tasks        []Planned // in order: dependencies first
}

// Planned is a task and what's computed about it.
type Planned struct {
	Task
	Fingerprint    string   // tk_ and 12 hex characters
	Blocks         []string // the tasks waiting directly on this one, in file order
	LeadsTo        []string // everything downstream, in order
	Wave           int      // from 1
	Priority       int      // from 1, the most important
	OnCriticalPath bool
}

// Warning is something worth knowing that doesn't make a plan wrong.
type Warning struct {
	Task, Field, Text string
}

// Compute works out everything in docs/SPEC.md's "Computed" table. A graph
// from Load only fails if two tasks share a fingerprint; one built by hand
// may also have no order.
func Compute(g *Graph) (*Plan, error) {
	p, err := Identify(g)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*Planned, len(p.Tasks))
	pos := make(map[string]int, len(p.Tasks)) // place in the order
	for i := range p.Tasks {
		byID[p.Tasks[i].ID] = &p.Tasks[i]
		pos[p.Tasks[i].ID] = i
	}
	// blocks is depends_on read backwards, built once, in file order.
	for _, t := range g.Tasks {
		byID[t.ID].Blocks = []string{}
	}
	for _, t := range g.Tasks {
		for _, d := range t.DependsOn {
			byID[d].Blocks = append(byID[d].Blocks, t.ID)
		}
	}

	// chain is each task's effort plus the longest chain of effort after it.
	chain := make(map[string]int, len(p.Tasks))
	for i := len(p.Tasks) - 1; i >= 0; i-- { // what depends on a task first
		t := &p.Tasks[i]
		downstream := map[string]bool{}
		longest := 0
		for _, id := range t.Blocks {
			longest = max(longest, chain[id])
			downstream[id] = true
			for _, d := range byID[id].LeadsTo {
				downstream[d] = true
			}
		}
		chain[t.ID] = weight[t.Effort] + longest
		for id := range downstream {
			t.LeadsTo = append(t.LeadsTo, id)
		}
		slices.SortFunc(t.LeadsTo, func(a, b string) int { return cmp.Compare(pos[a], pos[b]) })
	}

	ranked := rank(g, byID, chain)
	for i, t := range ranked {
		t.Priority = i + 1
	}
	var moved map[string]string
	var waited map[string][]string
	p.Waves, moved, waited = waves(ranked, byID)

	p.CriticalPath = criticalPath(g, byID, p.Waves, waited)
	for _, id := range p.CriticalPath {
		byID[id].OnCriticalPath = true
	}

	for _, t := range p.Tasks {
		if text := moved[t.ID]; text != "" {
			p.Warnings = append(p.Warnings, Warning{t.ID, "area", text})
		}
		for _, f := range untested(t.Area) {
			p.Warnings = append(p.Warnings, Warning{t.ID, "area",
				fmt.Sprintf("lists %s but not %s: changing a file usually changes its tests", f, strings.TrimSuffix(f, ".go")+"_test.go")})
		}
		if t.Effort == "L" && t.Milestone == g.Milestones[0].ID {
			p.Warnings = append(p.Warnings, Warning{t.ID, "effort",
				fmt.Sprintf("large task in the first milestone (%s): the thin slice should be small", t.Milestone)})
		}
	}
	return p, nil
}

// Identify names a graph: it fills the plan's ID and, in order, each task
// and its fingerprint, and nothing else. It fails as Compute does.
func Identify(g *Graph) (*Plan, error) {
	order, err := g.Order()
	if err != nil {
		return nil, err
	}
	p := &Plan{Graph: g, Tasks: make([]Planned, len(order))}
	byID := make(map[string]*Planned, len(order))
	for i, id := range order {
		byID[id] = &p.Tasks[i]
	}
	for _, t := range g.Tasks {
		byID[t.ID].Task = t
	}
	prints := make(map[string]string, len(order))
	for i := range p.Tasks { // dependencies first, so their prints are ready
		t := &p.Tasks[i]
		if t.Fingerprint, err = fingerprint(t.Task, prints); err != nil {
			return nil, err
		}
		prints[t.ID] = t.Fingerprint
	}
	if err := checkFingerprints(g.Tasks, prints); err != nil {
		return nil, err
	}
	if p.ID, err = planID(g, prints); err != nil {
		return nil, err
	}
	return p, nil
}

// weight is how much each effort counts for in a chain.
var weight = map[string]int{"S": 1, "M": 2, "L": 4}

// criticalPath follows the longest chain of effort from its start to its end.
// A link is a dependency, or a wait for a shared area: a task moved to a
// later wave can't start until the tasks that kept it out have finished. Ties
// go to the task that comes first in the file.
func criticalPath(g *Graph, byID map[string]*Planned, waves [][]string, waited map[string][]string) []string {
	file := make(map[string]int, len(g.Tasks)) // place in the file
	for i, t := range g.Tasks {
		file[t.ID] = i
	}
	// after lists what follows each task: what it blocks and what waited for
	// it, in file order.
	after := make(map[string][]string, len(g.Tasks))
	for _, t := range g.Tasks {
		for _, before := range waited[t.ID] {
			after[before] = append(after[before], t.ID)
		}
	}
	for _, t := range g.Tasks {
		next := slices.Clone(byID[t.ID].Blocks)
		for _, id := range after[t.ID] {
			if !slices.Contains(next, id) {
				next = append(next, id)
			}
		}
		slices.SortStableFunc(next, func(a, b string) int { return cmp.Compare(file[a], file[b]) })
		after[t.ID] = next
	}
	// chain: a task's effort plus the longest chain after it. Every link goes
	// to a later wave, so the last wave first is an order that works.
	chain := make(map[string]int, len(g.Tasks))
	for w := len(waves) - 1; w >= 0; w-- {
		for _, id := range waves[w] {
			longest := 0
			for _, next := range after[id] {
				longest = max(longest, chain[next])
			}
			chain[id] = weight[byID[id].Effort] + longest
		}
	}
	var out []string
	next := make([]string, len(g.Tasks))
	for i, t := range g.Tasks {
		next[i] = t.ID
	}
	for len(next) > 0 {
		longest := next[0]
		for _, id := range next[1:] {
			if chain[id] > chain[longest] {
				longest = id
			}
		}
		out = append(out, longest)
		next = after[longest]
	}
	return out
}

// rank lists every task, most important first: by milestone, then the longest
// chain, then how many tasks it leads to, then file order.
//
// A task's milestone here is the earliest among it and everything it leads
// to: what the thin slice needs is part of the thin slice. So a dependency
// never ranks below a task that needs it: its milestone is as early, and its
// chain is longer.
func rank(g *Graph, byID map[string]*Planned, chain map[string]int) []*Planned {
	index := make(map[string]int, len(g.Milestones))
	for i, m := range g.Milestones {
		index[m.ID] = i
	}
	milestone := make(map[string]int, len(g.Tasks))
	for _, t := range g.Tasks {
		m := index[t.Milestone]
		for _, id := range byID[t.ID].LeadsTo {
			m = min(m, index[byID[id].Milestone])
		}
		milestone[t.ID] = m
	}
	out := make([]*Planned, len(g.Tasks))
	for i, t := range g.Tasks {
		out[i] = byID[t.ID]
	}
	slices.SortStableFunc(out, func(a, b *Planned) int {
		return cmp.Or(
			cmp.Compare(milestone[a.ID], milestone[b.ID]),
			cmp.Compare(chain[b.ID], chain[a.ID]),
			cmp.Compare(len(b.LeadsTo), len(a.LeadsTo)),
		)
	})
	return out
}

// waves sets each task's wave and returns the waves, plus a message for every
// task that a shared area moved to a later one.
//
// It fills one wave at a time. A task is due once all its dependencies are in
// earlier waves. The due tasks are taken most important first, and one that
// shares an area with a task already in the wave waits for the next, and every
// such task is named as a blocker. The first
// due task always gets in, so this ends.
//
// waited lists, for each moved task, the tasks that kept it out.
func waves(ranked []*Planned, byID map[string]*Planned) (out [][]string, moved map[string]string, waited map[string][]string) {
	waited = map[string][]string{}
	due := map[string]int{}         // the wave each task was first due in
	why := map[string]string{}      // what kept a task out, like "x/ with A, B; y/ with C"
	lastArea := map[string]string{} // the last area named in why
	for placed := 0; placed < len(ranked); {
		n := len(out) + 1
		var wave []*Planned
		for _, t := range ranked {
			if t.Wave != 0 || slices.ContainsFunc(t.DependsOn, func(d string) bool {
				return byID[d].Wave == 0 || byID[d].Wave == n
			}) {
				continue
			}
			if due[t.ID] == 0 {
				due[t.ID] = n
			}
			kept := false
			for _, other := range wave {
				if area, ok := sharedArea(t.Area, other.Area); ok {
					switch {
					case why[t.ID] == "":
						why[t.ID] = area + " with " + other.ID
					case area == lastArea[t.ID]:
						why[t.ID] += ", " + other.ID
					default:
						why[t.ID] += "; " + area + " with " + other.ID
					}
					lastArea[t.ID] = area
					waited[t.ID] = append(waited[t.ID], other.ID)
					kept = true
				}
			}
			if kept {
				continue
			}
			t.Wave = n
			wave = append(wave, t)
		}
		ids := make([]string, len(wave))
		for i, t := range wave {
			ids[i] = t.ID
		}
		out = append(out, ids)
		placed += len(wave)
	}
	moved = map[string]string{}
	for id, areas := range why {
		moved[id] = fmt.Sprintf("moved from wave %d to wave %d: shares %s", due[id], byID[id].Wave, areas)
	}
	return out, moved, waited
}

// sharedArea finds the first of mine that overlaps one of theirs: the same
// path, or one inside the other. It compares whole folder names, so
// internal/api doesn't overlap internal/apix.
func sharedArea(mine, theirs []string) (string, bool) {
	for _, m := range mine {
		for _, t := range theirs {
			if !blank(m) && !blank(t) && (inside(m, t) || inside(t, m)) {
				return m, true
			}
		}
	}
	return "", false
}

// inside reports whether path a is b, or somewhere under it. Case is ignored
// on every system: on macOS and Windows, Src/ and src/ are one folder, and the
// same plan must give the same answer everywhere. Ignoring it only ever keeps
// tasks apart that might not have needed to be.
func inside(a, b string) bool {
	a, b = strings.ToLower(path.Clean(a)), strings.ToLower(path.Clean(b))
	return a == b || b == "." || strings.HasPrefix(a, strings.TrimSuffix(b, "/")+"/")
}

// fingerprint names a task by its content and its dependencies' fingerprints,
// the way git names commits. prints must already hold the dependencies'.
func fingerprint(t Task, prints map[string]string) (string, error) {
	deps := make([]string, len(t.DependsOn))
	for i, d := range t.DependsOn {
		deps[i] = prints[d]
	}
	return hash("tk_", t, deps)
}

// planID names a plan by its line, its milestones and every task.
func planID(g *Graph, prints map[string]string) (string, error) {
	tasks := make([]string, len(g.Tasks))
	for i, t := range g.Tasks {
		tasks[i] = prints[t.ID]
	}
	return hash("pl_", map[string]any{"plan": g.Plan, "milestones": g.Milestones}, tasks)
}

// hash is prefix and the first 12 hex characters of SHA-256 over v's canonical
// JSON, then each of the fingerprints it builds on, one per line.
func hash(prefix string, v any, prints []string) (string, error) {
	// Canonical means sorted keys and no spare whitespace. Going through any
	// turns structs into maps, and maps are written with their keys sorted.
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return "", err
	}
	if raw, err = json.Marshal(decoded); err != nil {
		return "", err
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\n", raw)
	for _, p := range prints {
		fmt.Fprintln(h, p)
	}
	return prefix + hex.EncodeToString(h.Sum(nil))[:12], nil
}

// checkFingerprints refuses two tasks with the same fingerprint, since the
// harness tracks work by it.
func checkFingerprints(tasks []Task, prints map[string]string) error {
	var errs []error
	first := map[string]string{} // fingerprint → the first task's ID
	for _, t := range tasks {
		fp := prints[t.ID]
		if other, seen := first[fp]; seen {
			errs = append(errs, Problem{Task: t.ID, Text: "same fingerprint as " + other, Kind: ErrDuplicateFingerprint})
			continue
		}
		first[fp] = t.ID
	}
	return errors.Join(errs...)
}

// untested lists the Go files in an area whose test file isn't in it, by
// name only (a folder covers its tests): a task that changes a file usually
// has to change its tests, and leaving them out of the area gets the land
// refused.
func untested(area []string) []string {
	var out []string
	for _, a := range area {
		if !strings.HasSuffix(a, ".go") || strings.HasSuffix(a, "_test.go") {
			continue
		}
		if test := strings.TrimSuffix(a, ".go") + "_test.go"; !InArea(test, area) {
			out = append(out, a)
		}
	}
	return out
}
