package work

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// benchPlan is a made-up plan of n tasks, each depending on up to three
// earlier ones, spread over 20 areas.
func benchPlan(n int) *graph.Graph {
	rnd := rand.New(rand.NewSource(1))
	g := graph.Graph{Version: 1, Plan: "Bench", Milestones: []graph.Milestone{{ID: "M1", Name: "m"}, {ID: "M2", Name: "m"}}}
	for i := range n {
		t := graph.Task{ID: fmt.Sprintf("T%d", i), Title: "t", Instructions: "i", Milestone: fmt.Sprintf("M%d", 1+rnd.Intn(2)),
			Effort: string("SML"[rnd.Intn(3)]), Intelligence: "low", DoneWhen: []string{"true"},
			Area: []string{fmt.Sprintf("a%d/", rnd.Intn(20))}}
		for range rnd.Intn(4) {
			if i > 0 {
				if d := fmt.Sprintf("T%d", rnd.Intn(i)); !slices.Contains(t.DependsOn, d) {
					t.DependsOn = append(t.DependsOn, d)
				}
			}
		}
		g.Tasks = append(g.Tasks, t)
	}
	return &g
}

// BenchmarkAnalyze times one worker call, process startup included.
func BenchmarkAnalyze(b *testing.B) {
	for _, n := range []int{5, 50, 500, 2000} {
		g := benchPlan(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for b.Loop() {
				if _, err := Analyze(g); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkAnalyzeAreaShapes isolates area contention from dependencies.
func BenchmarkAnalyzeAreaShapes(b *testing.B) {
	const n = 1000
	for _, shape := range []string{"disjoint", "shared"} {
		g := benchPlan(n)
		for i := range g.Tasks {
			t := &g.Tasks[i]
			t.DependsOn = nil
			t.Area = []string{"pkg/shared"}
			if shape == "disjoint" {
				t.Area = []string{"pkg/" + t.ID}
			}
		}
		b.Run(shape, func(b *testing.B) {
			for b.Loop() {
				if _, err := Analyze(g); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkEvaluate(b *testing.B) {
	for _, n := range []int{5, 50, 500, 2000} {
		g := benchPlan(n)
		st := map[string]graph.TaskStatus{"T0": graph.StatusPassed}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for b.Loop() {
				if _, err := evaluate(g, st); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
