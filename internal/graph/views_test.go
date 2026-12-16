package graph

import (
	"errors"
	"strconv"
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

// sts builds a status map from "A=passed B=failed"; missing tasks are Pending.
func sts(t *testing.T, form string) map[string]TaskStatus {
	t.Helper()
	names := map[string]TaskStatus{
		"pending": StatusPending, "running": StatusRunning, "passed": StatusPassed,
		"failed": StatusFailed,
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
		{"ties go to the file: Z is earlier than W", "X; Y; Z:X,Y; W:X", "X Y Z W"},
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
	// NotRun stays safe on such a graph: nothing is blocked.
	if n := NotRun(mk("T1:T2; T2:T1"), nil); n != nil {
		t.Errorf("on a cycle: NotRun = %q", n)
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

// mkPlan builds a Plan by hand from tasks separated by ";", each
// "ID:dep,dep@path,path#N". Dependencies, area and priority are all optional;
// priority defaults to the task's place in the list.
func mkPlan(form string) *Plan {
	p := &Plan{}
	for i, part := range strings.Split(form, ";") {
		part, prio, _ := strings.Cut(strings.TrimSpace(part), "#")
		part, area, _ := strings.Cut(part, "@")
		id, deps, _ := strings.Cut(part, ":")
		t := Planned{Priority: i + 1}
		t.ID = id
		if deps != "" {
			t.DependsOn = strings.Split(deps, ",")
		}
		if area != "" {
			t.Area = strings.Split(area, ",")
		}
		if prio != "" {
			t.Priority, _ = strconv.Atoi(prio)
		}
		p.Tasks = append(p.Tasks, t)
	}
	return p
}

func TestReady(t *testing.T) {
	tests := []struct {
		name, plan, st, want string
	}{
		{"nothing run: the starting tasks", "B; A; C:A", "", "B A"},
		{"most important first", "A#3; B#1; C#2", "", "B C A"},
		{"chain, first passed", "T1; T2:T1; T3:T2", "T1=passed", "T2"},
		{"running is not ready", "T1; T2:T1", "T1=running", ""},
		{"a running task isn't started again", "T1; T2", "T1=running", "T2"},
		{"diamond, one parent passed", diamond, "A=passed B=passed", "C"},
		{"diamond, both parents passed", diamond, "A=passed B=passed C=passed", "D"},
		{"failed parent: child waits", diamond, "A=passed B=failed C=passed", ""},
		{"failed task isn't started again", "T1; T2:T1", "T1=failed", ""},
		{"all passed", "T1; T2:T1", "T1=passed T2=passed", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := join(Ready(mkPlan(tt.plan), sts(t, tt.st))); got != tt.want {
				t.Errorf("Ready = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReadySharedArea(t *testing.T) {
	tests := []struct {
		name, plan, st, want string
	}{
		{"running task shares the area", "A@pkg/x; B@pkg/x", "A=running", ""},
		{"running task's folder holds the area", "A@pkg; B@pkg/x", "A=running", ""},
		{"running task elsewhere", "A@pkg/x; B@pkg/y", "A=running", "B"},
		{"more important task chosen first", "A@pkg/x; B@pkg/x", "", "A"},
		{"priority decides, not file order", "A@pkg/x#2; B@pkg/x#1", "", "B"},
		{"the skipped task doesn't block a third", "A@pkg/x; B@pkg/x,pkg/y; C@pkg/y", "", "A C"},
		{"no area overlaps nothing", "A; B", "A=running", "B"},
		{"passed task frees its area", "A@pkg/x; B:A@pkg/x", "A=passed", "B"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := join(Ready(mkPlan(tt.plan), sts(t, tt.st))); got != tt.want {
				t.Errorf("Ready = %q, want %q", got, tt.want)
			}
		})
	}
}

// Skip wins over run: a task in NotRun is never Ready, even when its direct
// dependencies passed.
func TestSkipWinsOverRun(t *testing.T) {
	tests := []struct {
		name, plan, st, wantReady, wantSkip string
	}{
		{"render testdata snapshot", "T1; T2:T1; T3:T1; T4:T2,T3; T5:T1", "T1=failed T2=passed T3=passed", "", "T4 T5"},
		{"failed middle, downstream task has passed parents", "A; B:A; C; D:B,C", "A=passed B=failed C=passed", "", "D"},
		{"independent branch still runs", "A; B:A; X; Y:X", "A=failed X=passed", "Y", "B"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, st := mkPlan(tt.plan), sts(t, tt.st)
			if got := join(Ready(p, st)); got != tt.wantReady {
				t.Errorf("Ready = %q, want %q", got, tt.wantReady)
			}
			if got := join(NotRun(mk(tt.plan), st)); got != tt.wantSkip {
				t.Errorf("NotRun = %q, want %q", got, tt.wantSkip)
			}
		})
	}
}

func TestDone(t *testing.T) {
	tests := []struct {
		name, plan, st string
		want           bool
	}{
		{"nothing started", "T1; T2:T1", "", false},
		{"one running", "T1; T2", "T1=running T2=passed", false},
		{"all passed", "T1; T2:T1", "T1=passed T2=passed", true},
		{"a failure, the rest skipped", diamond, "A=passed B=failed C=passed", true},
		{"a failure and everything downstream skipped", "T1; T2:T1", "T1=failed", true},
		{"waiting on a running task's area", "A@pkg/x; B@pkg/x", "A=running", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Done(mkPlan(tt.plan), sts(t, tt.st)); got != tt.want {
				t.Errorf("Done = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNotRun(t *testing.T) {
	tests := []struct {
		name, graph, st, want string
	}{
		{"nothing failed", diamond, "A=passed", ""},
		{"failed middle of a chain", "T1; T2:T1; T3:T2", "T1=passed T2=failed", "T3"},
		{"transitive", "T1; T2:T1; T3:T2; T4:T3", "T1=failed", "T2 T3 T4"},
		{"diamond, one parent failed", diamond, "A=passed B=failed C=passed", "D"},
		{"independent branch unaffected", "A; B:A; X; Y:X", "A=failed X=passed", "B"},
		{"retry passed: clears by itself", "T1; T2:T1; T3:T2", "T1=passed T2=passed", ""},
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

// FailedAbove names why a task is NotRun: the first failed task, in order,
// that leads to it.
func TestFailedAbove(t *testing.T) {
	tests := []struct {
		name, graph, st, id, want string
	}{
		{"a failed parent", "T1; T2:T1", "T1=failed", "T2", "T1"},
		{"a failed task further up", "T1; T2:T1; T3:T2", "T1=failed", "T3", "T1"},
		{"two failed: the first in order", "A; B; C:A,B", "A=failed B=failed", "C", "A"},
		{"nothing failed above", "T1; T2:T1", "T1=passed", "T2", ""},
		{"a failed task elsewhere", "A; B; C:A", "B=failed", "C", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := Compute(mk(tt.graph))
			if err != nil {
				t.Fatal(err)
			}
			if got := FailedAbove(p, sts(t, tt.st), tt.id); got != tt.want {
				t.Errorf("FailedAbove = %q, want %q", got, tt.want)
			}
		})
	}
}
