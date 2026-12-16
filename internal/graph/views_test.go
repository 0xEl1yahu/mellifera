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
}
