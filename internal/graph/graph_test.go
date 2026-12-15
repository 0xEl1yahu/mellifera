package graph

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// ptr is for the optional fields, where "left out" and "zero" differ.
func ptr[T any](v T) *T { return &v }

// chain is a valid three-task graph: T1 ← T2 ← T3.
func chain() Graph {
	task := func(id string, deps ...string) Task {
		return Task{
			ID: id, Prompt: "Do " + id, DependsOn: deps, Milestone: "M1",
			Resources: &Resources{CPU: ptr(2.0), Memory: ptr("4GiB")},
		}
	}
	return Graph{
		Version:    1,
		Milestones: []Milestone{{ID: "M1", Name: "Greeter"}},
		Tasks:      []Task{task("T1"), task("T2", "T1"), task("T3", "T2")},
	}
}

func encode(t *testing.T, g Graph) string {
	t.Helper()
	b, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestLoadGood(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Graph) // changes chain()
	}{
		{"chain", func(g *Graph) {}},
		{"no milestone on a task", func(g *Graph) { g.Tasks[1].Milestone = "" }},
		{"no resources", func(g *Graph) { g.Tasks[0].Resources = nil }},
		{"cpu only", func(g *Graph) { g.Tasks[0].Resources.Memory = nil }},
		{"memory only", func(g *Graph) { g.Tasks[0].Resources.CPU = nil }},
		{"part of a cpu", func(g *Graph) { g.Tasks[0].Resources.CPU = ptr(0.5) }},
		{"every character an id may use", func(g *Graph) { g.Tasks[2].ID = "._-aZ09" }},
		{"ids the old containers reserved", func(g *Graph) { g.Tasks[2].ID = "integration" }},
		{"ids git wouldn't take as a branch", func(g *Graph) { g.Tasks[2].ID = "a..b.lock" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := chain()
			tt.edit(&want)
			raw := encode(t, want)
			g, err := Load(strings.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			if got := encode(t, *g); got != raw {
				t.Errorf("Load = %s\nwant   %s", got, raw)
			}
		})
	}
}

func TestLoadBad(t *testing.T) {
	good := encode(t, chain())
	tests := []struct {
		name string
		raw  string       // the file; if empty, edit is applied to chain()
		edit func(*Graph) // changes a valid graph
		want []error      // every one must be reported
	}{
		{name: "not json", raw: `{"version": 1,`, want: []error{ErrBadJSON}},
		{name: "two values", raw: good + good, want: []error{ErrBadJSON}},
		{name: "unknown field (typo)", raw: strings.Replace(good, `"depends_on"`, `"depends"`, 1), want: []error{ErrBadJSON}},
		{name: "wrong type", raw: strings.Replace(good, `"version":1`, `"version":"1"`, 1), want: []error{ErrBadJSON}},
		{name: "empty object", raw: `{}`, want: []error{ErrVersion, ErrMissingField}},

		{name: "version 2", edit: func(g *Graph) { g.Version = 2 }, want: []error{ErrVersion}},
		{name: "no tasks", edit: func(g *Graph) { g.Tasks = nil }, want: []error{ErrMissingField}},
		{name: "missing id", edit: func(g *Graph) { g.Tasks[0].ID = "" }, want: []error{ErrMissingField}},
		{name: "bad id", edit: func(g *Graph) { g.Tasks[2].ID = "T 3/x" }, want: []error{ErrBadID}},
		{name: "duplicate id", edit: func(g *Graph) { g.Tasks[2].ID = "T1" }, want: []error{ErrDuplicateID}},
		{name: "duplicate id by case", edit: func(g *Graph) { g.Tasks[2].ID = "t1" }, want: []error{ErrDuplicateID}},
		{name: "empty prompt", edit: func(g *Graph) { g.Tasks[1].Prompt = "" }, want: []error{ErrEmptyPrompt}},
		{name: "blank prompt", edit: func(g *Graph) { g.Tasks[1].Prompt = " \n\t" }, want: []error{ErrEmptyPrompt}},
		{name: "unknown dependency", edit: func(g *Graph) { g.Tasks[1].DependsOn = []string{"T9"} }, want: []error{ErrUnknownDependency}},
		{name: "repeated dependency", edit: func(g *Graph) { g.Tasks[1].DependsOn = []string{"T1", "T1"} }, want: []error{ErrDuplicateID}},
		{name: "self dependency", edit: func(g *Graph) { g.Tasks[0].DependsOn = []string{"T1"} }, want: []error{ErrCycle}},
		{name: "cycle", edit: func(g *Graph) { g.Tasks[0].DependsOn = []string{"T3"} }, want: []error{ErrCycle}},
		{name: "undeclared milestone", edit: func(g *Graph) { g.Tasks[0].Milestone = "M2" }, want: []error{ErrUndeclaredMilestone}},
		{name: "milestone without id", edit: func(g *Graph) { g.Milestones[0].ID = "" }, want: []error{ErrMissingField, ErrUndeclaredMilestone}},
		{name: "duplicate milestone", edit: func(g *Graph) { g.Milestones = append(g.Milestones, g.Milestones[0]) }, want: []error{ErrDuplicateID}},
		{name: "zero cpu", edit: func(g *Graph) { g.Tasks[0].Resources.CPU = ptr(0.0) }, want: []error{ErrBadResources}},
		{name: "negative cpu", edit: func(g *Graph) { g.Tasks[0].Resources.CPU = ptr(-1.0) }, want: []error{ErrBadResources}},
		{name: "memory without units", edit: func(g *Graph) { g.Tasks[0].Resources.Memory = ptr("4") }, want: []error{ErrBadResources}},
		{name: "memory in GB, not GiB", edit: func(g *Graph) { g.Tasks[0].Resources.Memory = ptr("4GB") }, want: []error{ErrBadResources}},
		{name: "no memory at all", edit: func(g *Graph) { g.Tasks[0].Resources.Memory = ptr("0GiB") }, want: []error{ErrBadResources}},
		{name: "two problems, both reported", edit: func(g *Graph) {
			g.Tasks[0].Milestone = "M9"
			g.Tasks[2].Prompt = ""
		}, want: []error{ErrUndeclaredMilestone, ErrEmptyPrompt}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := tt.raw
			if raw == "" {
				g := chain()
				tt.edit(&g)
				raw = encode(t, g)
			}
			g, err := Load(strings.NewReader(raw))
			if err == nil {
				t.Fatal("Load succeeded; want an error")
			}
			if g != nil {
				t.Errorf("Load returned a graph with its error")
			}
			for _, w := range tt.want {
				if !errors.Is(err, w) {
					t.Errorf("error %q\ndoes not report %q", err, w)
				}
			}
		})
	}
}

func TestLoadNamesTheProblem(t *testing.T) {
	g := chain()
	g.Tasks[1].Milestone = "M9"
	g.Tasks[2].Resources.CPU = ptr(0.0)
	_, err := Load(strings.NewReader(encode(t, g)))
	for _, want := range []string{`task "T2"`, `"M9"`, `task "T3"`, "cpu"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error %q doesn't mention %s", err, want)
		}
	}
}

func TestSortTasks(t *testing.T) {
	task := func(id string, deps ...string) Task { return Task{ID: id, DependsOn: deps} }
	tests := []struct {
		name  string
		tasks []Task
		order string // joined by " "
		cycle string // joined by " → "
	}{
		{"chain", []Task{task("T1"), task("T2", "T1"), task("T3", "T2")}, "T1 T2 T3", ""},
		{"chain, written backwards", []Task{task("T3", "T2"), task("T2", "T1"), task("T1")}, "T1 T2 T3", ""},
		{"independent, file order", []Task{task("B"), task("A"), task("C")}, "B A C", ""},
		{"diamond", []Task{task("D", "B", "C"), task("B", "A"), task("C", "A"), task("A")}, "A B C D", ""},
		{"self", []Task{task("T1", "T1")}, "", "T1 → T1"},
		{"loop of three", []Task{task("T1", "T3"), task("T2", "T1"), task("T3", "T2")}, "", "T1 → T3 → T2 → T1"},
		{"loop with a tail", []Task{task("A"), task("T4", "T2"), task("T2", "T3", "A"), task("T3", "T2")}, "", "T2 → T3 → T2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order, cycle := sortTasks(tt.tasks)
			if got := strings.Join(order, " "); got != tt.order {
				t.Errorf("order = %q, want %q", got, tt.order)
			}
			if got := strings.Join(cycle, " → "); got != tt.cycle {
				t.Errorf("cycle = %q, want %q", got, tt.cycle)
			}
		})
	}
}
