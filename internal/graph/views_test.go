package graph

import (
	"errors"
	"strings"
	"testing"
)

// mk builds a graph from a short form: tasks separated by ";", each "ID" or
// "ID:dep,dep". "A; B:A; C:A; D:B,C" is a diamond.
func mk(form string) *Graph {
	g := &Graph{Version: 1}
	for _, part := range strings.Split(form, ";") {
		id, deps, _ := strings.Cut(strings.TrimSpace(part), ":")
		t := Task{ID: id}
		if deps != "" {
			t.DependsOn = strings.Split(deps, ",")
		}
		g.Tasks = append(g.Tasks, t)
	}
	return g
}

// sts builds a status map from "A=merged B=failed"; missing tasks are Pending.
func sts(t *testing.T, form string) map[string]TaskStatus {
	t.Helper()
	names := map[string]TaskStatus{
		"pending": StatusPending, "running": StatusRunning, "passed": StatusPassed,
		"merged": StatusMerged, "failed": StatusFailed,
	}
	st := map[string]TaskStatus{}
	for _, f := range strings.Fields(form) {
		id, name, _ := strings.Cut(f, "=")
		s, ok := names[name]
		if !ok {
			t.Fatalf("bad status %q", f)
		}
		st[id] = s
	}
	return st
}

func join(ids []string) string { return strings.Join(ids, " ") }

const diamond = "A; B:A; C:A; D:B,C"

func TestOrder(t *testing.T) {
	tests := []struct {
		name, graph, want string
	}{
		{"chain", "T1; T2:T1; T3:T2", "T1 T2 T3"},
		{"chain written backwards", "T3:T2; T2:T1; T1", "T1 T2 T3"},
		{"independent keep file order", "B; A; C", "B A C"},
		{"diamond", diamond, "A B C D"},
		{"diamond written backwards", "D:B,C; C:A; B:A; A", "A C B D"},
		{"FIFO: W is freed before Z", "X; Y; Z:X,Y; W:X", "X Y W Z"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := mk(tt.graph).Order()
			if err != nil || join(got) != tt.want {
				t.Errorf("Order = %q, %v; want %q", join(got), err, tt.want)
			}
		})
	}
}

func TestOrderOfABadGraph(t *testing.T) {
	tests := []struct {
		graph string
		want  error
	}{
		{"T1:T3; T2:T1; T3:T2", ErrCycle},
		{"T1:T1", ErrCycle},
		{"T1; T2:T9", ErrUnknownDependency},
		{"T1; T1", ErrDuplicateID},
	}
	for _, tt := range tests {
		got, err := mk(tt.graph).Order()
		if !errors.Is(err, tt.want) || got != nil {
			t.Errorf("Order(%q) = %q, %v; want %v", tt.graph, got, err, tt.want)
		}
	}
	// The views stay safe on such a graph: nothing is ready or blocked.
	bad := mk("T1:T2; T2:T1")
	if r, n := Ready(bad, nil), NotRun(bad, nil); r != nil || n != nil {
		t.Errorf("on a cycle: Ready = %q, NotRun = %q", r, n)
	}
}

func TestBlocks(t *testing.T) {
	g := mk(diamond)
	for id, want := range map[string]string{"A": "B C", "B": "D", "C": "D", "D": "", "nope": ""} {
		if got := join(g.Blocks(id)); got != want {
			t.Errorf("Blocks(%s) = %q, want %q", id, got, want)
		}
	}
}

func TestReady(t *testing.T) {
	tests := []struct {
		name, graph, st, want string
	}{
		{"nothing run: the starting tasks", "B; A; C:A", "", "B A"},
		{"chain, first merged", "T1; T2:T1; T3:T2", "T1=merged", "T2"},
		{"passed is not merged", "T1; T2:T1", "T1=passed", ""},
		{"running is not ready", "T1; T2:T1", "T1=running", ""},
		{"diamond, one parent merged", diamond, "A=merged B=merged", "C"},
		{"diamond, both parents merged", diamond, "A=merged B=merged C=merged", "D"},
		{"failed parent: child waits", diamond, "A=merged B=failed C=merged", ""},
		{"all merged", "T1; T2:T1", "T1=merged T2=merged", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := join(Ready(mk(tt.graph), sts(t, tt.st))); got != tt.want {
				t.Errorf("Ready = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNotRun(t *testing.T) {
	tests := []struct {
		name, graph, st, want string
	}{
		{"nothing failed", diamond, "A=merged", ""},
		{"failed middle of a chain", "T1; T2:T1; T3:T2", "T1=merged T2=failed", "T3"},
		{"transitive", "T1; T2:T1; T3:T2; T4:T3", "T1=failed", "T2 T3 T4"},
		{"diamond, one parent failed", diamond, "A=merged B=failed C=merged", "D"},
		{"independent branch unaffected", "A; B:A; X; Y:X", "A=failed X=merged", "B"},
		{"retry passed: clears by itself", "T1; T2:T1; T3:T2", "T1=merged T2=merged", ""},
		{"a failed task isn't NotRun itself", "T1; T2:T1", "T1=failed T2=failed", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := join(NotRun(mk(tt.graph), sts(t, tt.st))); got != tt.want {
				t.Errorf("NotRun = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUnlocks(t *testing.T) {
	tests := []struct {
		name, graph, st, id, want string
	}{
		{"chain", "T1; T2:T1; T3:T2", "", "T1", "T2"},
		{"not transitive", "T1; T2:T1; T3:T2", "", "T2", "T3"},
		{"diamond: other parent not merged", diamond, "A=merged", "B", ""},
		{"diamond: other parent merged", diamond, "A=merged C=merged", "B", "D"},
		{"diamond: failed parent's fix unlocks D", diamond, "A=merged B=failed C=merged", "B", "D"},
		{"two children", diamond, "", "A", "B C"},
		{"already merged unlocks nothing", "T1; T2:T1", "T1=merged", "T1", ""},
		{"child not pending", "T1; T2:T1", "T2=failed", "T1", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := join(Unlocks(mk(tt.graph), sts(t, tt.st), tt.id)); got != tt.want {
				t.Errorf("Unlocks(%s) = %q, want %q", tt.id, got, tt.want)
			}
		})
	}
}
