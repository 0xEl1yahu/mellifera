package graph

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// benchPlan is a made-up plan of n tasks, each depending on up to three
// earlier ones, spread over 20 areas.
func benchPlan(b *testing.B, n int) *Graph {
	rnd := rand.New(rand.NewSource(1))
	g := Graph{Version: 1, Plan: "Bench", Milestones: []Milestone{{ID: "M1", Name: "m"}, {ID: "M2", Name: "m"}}}
	for i := range n {
		t := Task{ID: fmt.Sprintf("T%d", i), Title: "t", Instructions: "i", Milestone: fmt.Sprintf("M%d", 1+rnd.Intn(2)),
			Effort: string("SML"[rnd.Intn(3)]), Intelligence: "low", DoneWhen: []string{"true"},
			Area: []string{fmt.Sprintf("a%d/", rnd.Intn(20))}}
		for range rnd.Intn(4) {
			if i > 0 {
				if d := fmt.Sprintf("T%d", rnd.Intn(i)); !strings.Contains(strings.Join(t.DependsOn, ","), d) {
					t.DependsOn = append(t.DependsOn, d)
				}
			}
		}
		g.Tasks = append(g.Tasks, t)
	}
	return &g
}

func BenchmarkCompute(b *testing.B) {
	for _, n := range []int{50, 500, 2000} {
		g := benchPlan(b, n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for b.Loop() {
				if _, err := Compute(g); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
