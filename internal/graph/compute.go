package graph

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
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

// Identify names a graph: it fills the plan's ID and, in order, each task
// and its fingerprint, and nothing else. A graph from Load only fails if two
// tasks share a fingerprint; one built by hand may also have no order.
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
