package graph

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

var updateCorpus = flag.Bool("update-corpus", false, "rewrite testdata/corpus")

const corpusDir = "testdata/corpus"

// corpusCase is one plan input of the frozen corpus. A later port must give
// the same results for every file in it, byte for byte.
type corpusCase struct {
	name    string
	graph   Graph
	invalid bool
}

// ct builds a task with the plain fields filled in, for a corpus case.
func ct(id, milestone, effort string, deps []string, area ...string) Task {
	return Task{ID: id, Title: "t " + id, Instructions: "do " + id, DependsOn: deps,
		Milestone: milestone, Effort: effort, Intelligence: "low",
		Creates: []string{}, Area: area, DoneWhen: []string{"true"}}
}

func cplan(name string, ms []string, tasks ...Task) Graph {
	g := Graph{Version: Version, Plan: name, Tasks: tasks}
	for _, m := range ms {
		g.Milestones = append(g.Milestones, Milestone{ID: m, Name: "milestone " + m})
	}
	if tasks == nil {
		g.Tasks = []Task{}
	}
	return g
}

// generated makes a plan of n tasks from a fixed seed: nested folders,
// several areas per task, several milestones, dependencies on earlier tasks.
func generated(n int, seed int64) Graph {
	rnd := rand.New(rand.NewSource(seed))
	tops := []string{"cmd", "internal", "docs", "pkg", "web"}
	subs := []string{"a", "b", "c", "d", "e", "f"}
	g := cplan(fmt.Sprintf("Generated %d", n), []string{"M1", "M2", "M3"})
	for i := range n {
		var deps []string
		if i > 0 {
			for range rnd.Intn(4) {
				if d := fmt.Sprintf("T%d", 1+rnd.Intn(i)); !slices.Contains(deps, d) {
					deps = append(deps, d)
				}
			}
		}
		var area []string
		for range 1 + rnd.Intn(3) {
			a := tops[rnd.Intn(len(tops))] + "/"
			if rnd.Intn(2) == 0 {
				a += subs[rnd.Intn(len(subs))] + "/"
			}
			if rnd.Intn(3) == 0 {
				a += fmt.Sprintf("f%d.go", rnd.Intn(4))
			}
			area = append(area, a)
		}
		g.Tasks = append(g.Tasks, ct(fmt.Sprintf("T%d", i+1), fmt.Sprintf("M%d", 1+rnd.Intn(3)),
			string("SML"[rnd.Intn(3)]), deps, area...))
	}
	return g
}

func corpusChain(n int) Graph {
	g := cplan("Chain", []string{"M1"})
	for i := 1; i <= n; i++ {
		var deps []string
		if i > 1 {
			deps = []string{fmt.Sprintf("T%d", i-1)}
		}
		g.Tasks = append(g.Tasks, ct(fmt.Sprintf("T%d", i), "M1", "S", deps, fmt.Sprintf("c%d/", i%7)))
	}
	return g
}

func corpus() []corpusCase {
	m1, m12, m123 := []string{"M1"}, []string{"M1", "M2"}, []string{"M1", "M2", "M3"}
	none := []string(nil)
	cases := []corpusCase{
		{name: "chain", graph: cplan("Chain", m1,
			ct("A", "M1", "S", none, "a/"), ct("B", "M1", "S", []string{"A"}, "b/"), ct("C", "M1", "S", []string{"B"}, "c/"))},
		{name: "diamond", graph: cplan("Diamond", m1,
			ct("A", "M1", "S", none, "a/"), ct("B", "M1", "M", []string{"A"}, "b/"),
			ct("C", "M1", "L", []string{"A"}, "c/"), ct("D", "M1", "S", []string{"B", "C"}, "d/"))},
		{name: "disconnected", graph: cplan("Disconnected", m12,
			ct("A", "M1", "S", none, "a/"), ct("B", "M1", "S", []string{"A"}, "a2/"),
			ct("C", "M2", "M", none, "c/"), ct("D", "M2", "L", none, "d/"))},
		{name: "ties-ready-outranks-queued", graph: cplan("Ties", m1,
			ct("E", "M1", "S", []string{"R"}, "e/"), ct("Q", "M1", "S", none, "q/"), ct("R", "M1", "S", none, "r/"),
			ct("S", "M1", "S", none, "s/"))},
		{name: "critical-path-abc", graph: cplan("Critical path", m12,
			ct("A", "M1", "S", none, "x/"), ct("B", "M2", "L", none, "y/"), ct("C", "M2", "S", none, "x/", "y/"))},
		{name: "greedy-packing", graph: cplan("Greedy packing", m1,
			ct("A", "M1", "S", none, "x/"), ct("D", "M1", "S", none, "z/"),
			ct("B", "M1", "S", none, "x/", "y/"), ct("C", "M1", "S", none, "y/", "z/"))},
		{name: "kept-out-two-waves", graph: cplan("Kept out twice", m1,
			ct("A", "M1", "S", none, "x/"), ct("B", "M1", "S", none, "x/"), ct("C", "M1", "S", none, "x/"),
			ct("D", "M1", "S", none, "w/"))},
		{name: "alternating-areas-warning", graph: cplan("Alternating areas", m1,
			ct("A", "M1", "S", none, "x/a"), ct("B", "M1", "S", none, "y/"), ct("D", "M1", "S", none, "x/b"),
			ct("C", "M1", "S", none, "x/", "y/"))},
		{name: "one-area", graph: cplan("One area", m1,
			ct("A", "M1", "S", none, "src/"), ct("B", "M1", "M", none, "src/"), ct("C", "M1", "L", []string{"A"}, "src/"),
			ct("D", "M1", "S", none, "src/"))},
		{name: "chain-1200", graph: corpusChain(1200)},
		{name: "unicode-and-case-areas", graph: cplan("Unicode areas", m1,
			ct("A", "M1", "S", none, "Dokumente/"), ct("B", "M1", "S", none, "dokumente/"),
			ct("C", "M1", "S", none, "Übung/"), ct("D", "M1", "S", none, "übung/"),
			ct("E", "M1", "S", none, "日本語/", "ǅ/"), ct("F", "M1", "S", none, "ǆ/"))},
		{name: "dot-area", graph: cplan("Dot area", m1,
			ct("A", "M1", "S", none, "."), ct("B", "M1", "S", none, "a/"), ct("C", "M1", "S", none, "b/"))},
		{name: "go-files-with-and-without-tests", graph: cplan("Go files", m1,
			ct("A", "M1", "S", none, "pkg/a.go"), ct("B", "M1", "S", none, "pkg/b.go", "pkg/b_test.go"),
			ct("C", "M1", "S", none, "pkg/c_test.go"), ct("D", "M1", "S", none, "pkg/"),
			ct("E", "M1", "S", none, "other/e.go", "other/"))},
		{name: "three-milestones-large-in-first", graph: cplan("Milestones", m123,
			ct("A", "M1", "L", none, "a/"), ct("B", "M1", "S", none, "b/"), ct("C", "M2", "S", []string{"A"}, "c/"),
			ct("D", "M2", "M", []string{"B"}, "d/"), ct("E", "M3", "S", []string{"C", "D"}, "e/"),
			ct("F", "M3", "L", none, "f/"))},
	}
	for _, n := range []int{5, 20, 50, 200, 500} {
		cases = append(cases, corpusCase{name: fmt.Sprintf("generated-%03d", n), graph: generated(n, int64(n))})
	}
	bad := func(name string, tasks ...Task) corpusCase {
		return corpusCase{name: name, invalid: true, graph: cplan("Invalid", m1, tasks...)}
	}
	return append(cases,
		bad("invalid-cycle-of-3", ct("A", "M1", "S", []string{"C"}, "a/"), ct("B", "M1", "S", []string{"A"}, "b/"),
			ct("C", "M1", "S", []string{"B"}, "c/")),
		bad("invalid-two-cycles", ct("A", "M1", "S", []string{"B"}, "a/"), ct("B", "M1", "S", []string{"A"}, "b/"),
			ct("C", "M1", "S", []string{"D"}, "c/"), ct("D", "M1", "S", []string{"C"}, "d/")),
		bad("invalid-unknown-dependency", ct("A", "M1", "S", []string{"Z"}, "a/")),
		bad("invalid-duplicate-id-ignoring-case", ct("A", "M1", "S", none, "a/"), ct("a", "M1", "S", none, "b/")),
		bad("invalid-leading-space-absolute-area", ct("A", "M1", "S", none, " /etc")),
		bad("invalid-empty-area", ct("A", "M1", "S", none, "")),
	)
}

func TestCorpus(t *testing.T) {
	cases := corpus()
	seen := map[string]bool{}
	for _, c := range cases {
		if seen[c.name] {
			t.Fatalf("duplicate corpus name %s", c.name)
		}
		seen[c.name] = true
		t.Run(c.name, func(t *testing.T) {
			raw, err := json.MarshalIndent(c.graph, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			raw = append(raw, '\n')
			file := filepath.Join(corpusDir, c.name+".json")
			if *updateCorpus {
				if err := os.MkdirAll(corpusDir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, raw, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("read corpus file (run with -update-corpus to create it): %v", err)
			}
			if !bytes.Equal(raw, want) {
				t.Errorf("%s drifted; rerun with -update-corpus if intended", file)
			}

			g, err := Load(bytes.NewReader(want))
			if c.invalid {
				var p Problem
				if err == nil || !errors.As(err, &p) {
					t.Fatalf("Load = %v, want a Problem", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if _, err := Identify(g); err != nil {
				t.Fatalf("Identify: %v", err)
			}
		})
	}
	// Every file on disk must belong to a case.
	files, err := os.ReadDir(corpusDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if name := f.Name(); !seen[name[:len(name)-len(".json")]] {
			t.Errorf("stray corpus file %s", name)
		}
	}
}
