package graph

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// plan loads a plan from a short form: tasks separated by ";", each
// "ID milestone effort [area,area] [< dep,dep]". M1 is the thin slice.
// "A M1 S x/; B M2 L < A" is two tasks, the second needing the first.
func plan(t *testing.T, form string) *Graph {
	t.Helper()
	g := Graph{Version: 1, Plan: "Test", Milestones: []Milestone{{ID: "M1", Name: "Thin slice"}, {ID: "M2", Name: "The rest"}}}
	for _, part := range strings.Split(form, ";") {
		left, deps, hasDeps := strings.Cut(part, "<")
		f := strings.Fields(left)
		task := Task{ID: f[0], Title: f[0], Instructions: "Do it", Milestone: f[1], Effort: f[2], Intelligence: "low", DoneWhen: []string{"true"}}
		task.Area = []string{"t/" + f[0] + "/"} // area is required: one of its own
		if len(f) > 3 {
			task.Area = strings.Split(f[3], ",")
		}
		if hasDeps {
			task.DependsOn = strings.Split(strings.TrimSpace(deps), ",")
		}
		g.Tasks = append(g.Tasks, task)
	}
	return load(t, encode(t, g))
}

func load(t *testing.T, raw string) *Graph {
	t.Helper()
	g, err := Load(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func compute(t *testing.T, g *Graph) *Plan {
	t.Helper()
	p, err := Compute(g)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCompute(t *testing.T) {
	tests := []struct {
		name, form string
		waves      string // each wave's tasks, by priority; waves split by " | "
		priority   string // every task, most important first
		critical   string
		warnings   []string // "task: field: text"
	}{
		{name: "one task", form: "A M1 S", waves: "A", priority: "A", critical: "A"},
		{name: "chain", form: "A M1 S; B M1 S < A; C M1 S < B",
			waves: "A | B | C", priority: "A B C", critical: "A B C"},
		{name: "fan", form: "A M1 S; B M2 S < A; C M2 L < A; D M2 M < A",
			waves: "A | C D B", priority: "A C D B", critical: "A C"},
		{name: "diamond", form: "A M1 S; B M1 S < A; C M1 M < A; D M1 S < B,C",
			waves: "A | C B | D", priority: "A C B D", critical: "A C D"},
		{name: "written backwards", form: "C M1 S < B; B M1 S < A; A M1 S",
			waves: "A | B | C", priority: "A B C", critical: "A B C"},

		// Priority, one rule at a time.
		{name: "the thin slice ranks first, however small", form: "A M2 L; B M1 S; C M2 L < A",
			waves: "B A | C", priority: "B A C", critical: "A C"},
		{name: "but never over what it depends on", form: "A M2 S; B M1 S < A",
			waves: "A | B", priority: "A B", critical: "A B"},
		{name: "what the thin slice needs is part of the thin slice", form: "A M2 S; X M2 L; B M1 S < A",
			waves: "A X | B", priority: "A B X", critical: "X"},
		{name: "then the longest chain by effort", form: "A M1 S; B M1 M; C M1 S < A; D M1 M < B",
			waves: "B A | D C", priority: "B A D C", critical: "B D"},
		{name: "then how many tasks it leads to", form: "A M1 S; B M1 S; C M1 S < A; D M1 S < B; E M1 S < B",
			waves: "B A | C D E", priority: "B A C D E", critical: "A C"},
		{name: "then file order", form: "B M1 S; A M1 S; C M1 S",
			waves: "B A C", priority: "B A C", critical: "B"},

		// The critical path goes by effort, not by the number of tasks.
		{name: "one large task beats two small ones", form: "A M1 S; B M1 S < A; C M1 S < B; D M2 L < A",
			waves: "A | B D | C", priority: "A B C D", critical: "A D"},
		{name: "M is 2, so two M tie with one L, and file order decides", form: "A M2 M; B M2 M < A; C M2 L",
			waves: "A C | B", priority: "A C B", critical: "A B"},

		// Shared areas.
		{name: "same area", form: "A M1 S x/; B M1 S x/",
			waves: "A | B", priority: "A B", critical: "A B",
			warnings: []string{"B: area: moved from wave 1 to wave 2: shares x/ with A"}},
		{name: "the less important one moves, not the later one", form: "A M2 S x/; B M1 S x/",
			waves: "B | A", priority: "B A", critical: "B A",
			warnings: []string{"A: area: moved from wave 1 to wave 2: shares x/ with B"}},
		{name: "one area inside another", form: "A M1 S internal/api/v2; B M1 S internal/",
			waves: "A | B", priority: "A B", critical: "A B",
			warnings: []string{"B: area: moved from wave 1 to wave 2: shares internal/ with A"}},
		{name: "same folder, different case", form: "A M1 S Internal/api; B M1 S internal/API/v2",
			waves: "A | B", priority: "A B", critical: "A B",
			warnings: []string{"B: area: moved from wave 1 to wave 2: shares internal/API/v2 with A"}},
		{name: "same start, different folder", form: "A M1 S internal/api; B M1 S internal/apix",
			waves: "A B", priority: "A B", critical: "A"},
		{name: "same path, written differently", form: "A M1 S ./x//y/; B M1 S x/y",
			waves: "A | B", priority: "A B", critical: "A B",
			warnings: []string{"B: area: moved from wave 1 to wave 2: shares x/y with A"}},
		{name: "the whole repo", form: "A M1 S .; B M1 S x/",
			waves: "A | B", priority: "A B", critical: "A B",
			warnings: []string{"B: area: moved from wave 1 to wave 2: shares x/ with A"}},
		{name: "any of several areas", form: "A M1 S x/,y/; B M1 S z/,y/a.md",
			waves: "A | B", priority: "A B", critical: "A B",
			warnings: []string{"B: area: moved from wave 1 to wave 2: shares y/a.md with A"}},
		{name: "a task only moves for one that stays", form: "A M1 S x/; B M1 S x/,y/; C M1 S y/",
			waves: "A C | B", priority: "A B C", critical: "A B",
			warnings: []string{"B: area: moved from wave 1 to wave 2: shares x/ with A"}},
		{name: "moved twice, warned once", form: "A M1 S x/; B M1 S x/; C M1 S x/",
			waves: "A | B | C", priority: "A B C", critical: "A B C",
			warnings: []string{
				"B: area: moved from wave 1 to wave 2: shares x/ with A",
				"C: area: moved from wave 1 to wave 3: shares x/ with A, B"}},
		{name: "moved for two different areas", form: "A M1 S x/; B M1 S x/,y/; C M1 S x/,y/",
			waves: "A | B | C", priority: "A B C", critical: "A B C",
			warnings: []string{
				"B: area: moved from wave 1 to wave 2: shares x/ with A",
				"C: area: moved from wave 1 to wave 3: shares x/ with A, B"}},
		{name: "moved for one area, then another", form: "A M1 S x/; B M1 S x/,y/; C M1 S y/,x/",
			waves: "A | B | C", priority: "A B C", critical: "A B C",
			warnings: []string{
				"B: area: moved from wave 1 to wave 2: shares x/ with A",
				"C: area: moved from wave 1 to wave 3: shares x/ with A; y/ with B"}},
		{name: "what depends on a moved task moves too, without a warning", form: "A M2 L x/; B M2 S x/; C M2 S < B",
			waves: "A | B | C", priority: "A B C", critical: "A B C",
			warnings: []string{"B: area: moved from wave 1 to wave 2: shares x/ with A"}},
		{name: "kept out by two tasks in one wave: every blocker counts", form: "A M1 S x/; B M2 L y/; C M2 S x/,y/",
			waves: "A B | C", priority: "A B C", critical: "B C",
			warnings: []string{"C: area: moved from wave 1 to wave 2: shares x/ with A; y/ with B"}},
		{name: "sharing across waves is fine", form: "A M1 S x/; B M1 S x/ < A",
			waves: "A | B", priority: "A B", critical: "A B"},

		{name: "a Go file without its tests", form: "A M1 S internal/work/land.go,internal/work/start.go,internal/work/start_test.go",
			waves: "A", priority: "A", critical: "A",
			warnings: []string{"A: area: lists internal/work/land.go but not internal/work/land_test.go: changing a file usually changes its tests"}},
		{name: "a folder covers its tests", form: "A M1 S internal/work/",
			waves: "A", priority: "A", critical: "A"},
		{name: "a large task in the thin slice", form: "A M1 L; B M2 L",
			waves: "A B", priority: "A B", critical: "A",
			warnings: []string{"A: effort: large task in the first milestone (M1): the thin slice should be small"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := compute(t, plan(t, tt.form))
			var waves []string
			for _, w := range p.Waves {
				waves = append(waves, join(w))
			}
			if got := strings.Join(waves, " | "); got != tt.waves {
				t.Errorf("waves = %q, want %q", got, tt.waves)
			}
			byPriority := slices.Clone(p.Tasks)
			slices.SortFunc(byPriority, func(a, b Planned) int { return a.Priority - b.Priority })
			var ids []string
			for i, task := range byPriority {
				ids = append(ids, task.ID)
				if task.Priority != i+1 {
					t.Errorf("%s has priority %d, want %d", task.ID, task.Priority, i+1)
				}
				if !slices.Contains(p.Waves[task.Wave-1], task.ID) {
					t.Errorf("%s says it's in wave %d, but that's %q", task.ID, task.Wave, p.Waves[task.Wave-1])
				}
				if on := slices.Contains(p.CriticalPath, task.ID); task.OnCriticalPath != on {
					t.Errorf("%s: OnCriticalPath = %v, want %v", task.ID, task.OnCriticalPath, on)
				}
			}
			if got := join(ids); got != tt.priority {
				t.Errorf("priority = %q, want %q", got, tt.priority)
			}
			if got := join(p.CriticalPath); got != tt.critical {
				t.Errorf("critical path = %q, want %q", got, tt.critical)
			}
			var warnings []string
			for _, w := range p.Warnings {
				warnings = append(warnings, fmt.Sprintf("%s: %s: %s", w.Task, w.Field, w.Text))
			}
			if !slices.Equal(warnings, tt.warnings) {
				t.Errorf("warnings = %q\nwant       %q", warnings, tt.warnings)
			}
		})
	}
}

func TestCriticalPathCountsEveryBlocker(t *testing.T) {
	p := compute(t, plan(t, "A M1 S x/; B M2 L y/; C M2 S x/,y/"))
	if got := join(p.CriticalPath); got != "B C" {
		t.Errorf("critical path = %q, want %q", got, "B C")
	}
}

func TestComputeLinks(t *testing.T) {
	// A diamond with a tail, written out of order.
	p := compute(t, plan(t, "E M1 S < D; D M1 S < B,C; C M1 S < A; B M1 S < A; A M1 S"))
	want := []struct{ id, blocks, leadsTo string }{ // in order
		{"A", "C B", "C B D E"}, {"C", "D", "D E"}, {"B", "D", "D E"}, {"D", "E", "E"}, {"E", "", ""},
	}
	if len(p.Tasks) != len(want) {
		t.Fatalf("%d tasks, want %d", len(p.Tasks), len(want))
	}
	for i, w := range want {
		got := p.Tasks[i]
		if got.ID != w.id || join(got.Blocks) != w.blocks || join(got.LeadsTo) != w.leadsTo {
			t.Errorf("task %d = %s, blocks %q, leads to %q; want %+v", i, got.ID, got.Blocks, got.LeadsTo, w)
		}
	}
}

// prints maps each task to its fingerprint.
func prints(p *Plan) map[string]string {
	out := map[string]string{}
	for _, t := range p.Tasks {
		out[t.ID] = t.Fingerprint
	}
	return out
}

// T1 leads to T2 and T3, and T3 leads to T4.
const tree = "T1 M1 S; T2 M1 S < T1; T3 M1 S < T1; T4 M1 S < T3"

// The definition, spelled out: anything that changes it changes every
// fingerprint people have already seen.
func TestFingerprintDefinition(t *testing.T) {
	sum := func(prefix, s string) string {
		h := sha256.Sum256([]byte(s))
		return prefix + hex.EncodeToString(h[:])[:12]
	}
	p := compute(t, plan(t, "T1 M1 S x/; T2 M2 L < T1"))
	t1 := sum("tk_", `{"area":["x/"],"creates":[],"depends_on":[],"done_when":["true"],"effort":"S","id":"T1","instructions":"Do it","intelligence":"low","milestone":"M1","title":"T1"}`+"\n")
	t2 := sum("tk_", `{"area":["t/T2/"],"creates":[],"depends_on":["T1"],"done_when":["true"],"effort":"L","id":"T2","instructions":"Do it","intelligence":"low","milestone":"M2","title":"T2"}`+"\n"+t1+"\n")
	if got, want := prints(p), map[string]string{"T1": t1, "T2": t2}; !reflect.DeepEqual(got, want) {
		t.Errorf("fingerprints = %v, want %v", got, want)
	}
	id := sum("pl_", `{"milestones":[{"id":"M1","name":"Thin slice"},{"id":"M2","name":"The rest"}],"plan":"Test"}`+"\n"+t1+"\n"+t2+"\n")
	if p.ID != id {
		t.Errorf("plan ID = %s, want %s", p.ID, id)
	}
	if !regexp.MustCompile(`^tk_[0-9a-f]{12}$`).MatchString(t1) {
		t.Errorf("fingerprint %q isn't tk_ and 12 hex characters", t1)
	}
}

func TestFingerprintIgnoresFormatting(t *testing.T) {
	raw := encode(t, *plan(t, tree))
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatal(err)
	}
	reordered, err := json.MarshalIndent(v, "", "\t") // a map's keys come out sorted
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]string{
		"new key order and indents": string(reordered),
		"empty lists left out":      strings.NewReplacer(`"creates":[],`, "", `"depends_on":[],`, "").Replace(raw),
		"escaped letters":           strings.ReplaceAll(raw, "Do it", "\\"+"u0044o it"),
	}
	want := compute(t, load(t, raw))
	for name, text := range tests {
		if text == raw {
			t.Errorf("%s: the input didn't change", name)
		}
		if got := compute(t, load(t, text)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: the plan changed", name)
		}
	}
}

func TestFingerprintChanges(t *testing.T) {
	on := func(i int, edit func(*Task)) func(*Graph) { return func(g *Graph) { edit(&g.Tasks[i]) } }
	t3 := "T3 T4"
	tests := []struct {
		name string
		edit func(*Graph)
		want string // the tasks whose fingerprints change
	}{
		{"nothing", func(g *Graph) {}, ""},
		{"T3's title", on(2, func(t *Task) { t.Title = "x" }), t3},
		{"T3's instructions", on(2, func(t *Task) { t.Instructions = "x" }), t3},
		{"T3's milestone", on(2, func(t *Task) { t.Milestone = "M2" }), t3},
		{"T3's effort", on(2, func(t *Task) { t.Effort = "M" }), t3},
		{"T3's intelligence", on(2, func(t *Task) { t.Intelligence = "high" }), t3},
		{"T3's resources", on(2, func(t *Task) { t.Resources = &Resources{CPU: ptr(1.0)} }), t3},
		{"T3's creates", on(2, func(t *Task) { t.Creates = []string{"x"} }), t3},
		{"T3's area", on(2, func(t *Task) { t.Area = []string{"x"} }), t3},
		{"T3's done_when", on(2, func(t *Task) { t.DoneWhen = []string{"x"} }), t3},
		{"T3's dependencies", on(2, func(t *Task) { t.DependsOn = []string{"T1", "T2"} }), t3},
		{"T1, which leads to the rest", on(0, func(t *Task) { t.Title = "x" }), "T1 T2 T3 T4"},
		{"T4, at the end", on(3, func(t *Task) { t.Title = "x" }), "T4"},
		{"the plan line", func(g *Graph) { g.Plan = "x" }, ""},
		{"a milestone's name", func(g *Graph) { g.Milestones[1].Name = "x" }, ""},
	}
	before := compute(t, plan(t, tree))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := plan(t, tree)
			tt.edit(g)
			after := compute(t, load(t, encode(t, *g)))
			var changed []string
			for _, task := range g.Tasks {
				if prints(before)[task.ID] != prints(after)[task.ID] {
					changed = append(changed, task.ID)
				}
			}
			if got := join(changed); got != tt.want {
				t.Errorf("changed = %q, want %q", got, tt.want)
			}
			if same := before.ID == after.ID; same != (tt.name == "nothing") {
				t.Errorf("plan ID unchanged = %v", same)
			}
		})
	}
}

// Labels are unique and part of the hash, so a real clash needs a SHA-256
// collision. The check takes fingerprints as given, which makes it testable.
func TestDuplicateFingerprint(t *testing.T) {
	tasks := []Task{{ID: "T1"}, {ID: "T2"}, {ID: "T3"}}
	if err := checkFingerprints(tasks, map[string]string{"T1": "tk_a", "T2": "tk_b", "T3": "tk_c"}); err != nil {
		t.Errorf("all different: %v", err)
	}
	err := checkFingerprints(tasks, map[string]string{"T1": "tk_a", "T2": "tk_b", "T3": "tk_a"})
	if ps := Problems(err); len(ps) != 1 || ps[0].Task != "T3" || !errors.Is(err, ErrDuplicateFingerprint) {
		t.Errorf("T1 and T3 the same: %v", err)
	}
}

func TestComputeRefusesABadGraph(t *testing.T) {
	if p, err := Compute(mk("T1:T2; T2:T1")); p != nil || !errors.Is(err, ErrCycle) {
		t.Errorf("Compute = %v, %v", p, err)
	}
}

// The promises that hold for every plan, on many made-up ones.
func TestComputeAlways(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	areas := []string{"a/", "a/b/", "a/b/c.go", "ab/", "d/", "."}
	for range 300 {
		var form []string
		n := 1 + rnd.Intn(12)
		for i := range n {
			task := fmt.Sprintf("T%d M%d %c %s", i, 1+rnd.Intn(2), "SML"[rnd.Intn(3)], areas[rnd.Intn(len(areas))])
			var deps []string
			for d := range i {
				if rnd.Intn(4) == 0 {
					deps = append(deps, fmt.Sprintf("T%d", d))
				}
			}
			if deps != nil {
				task += " < " + strings.Join(deps, ",")
			}
			form = append(form, task)
		}
		rnd.Shuffle(n, func(i, j int) { form[i], form[j] = form[j], form[i] })
		text := strings.Join(form, "; ")
		p := compute(t, plan(t, text))
		if again := compute(t, plan(t, text)); !reflect.DeepEqual(p, again) {
			t.Fatalf("%s\ngave two different plans", text)
		}

		byID := map[string]Planned{}
		placed := 0
		for _, task := range p.Tasks {
			for _, d := range task.DependsOn {
				if dep := byID[d]; dep.Priority > task.Priority {
					t.Fatalf("%s\n%s (priority %d) ranks below %s (priority %d), which depends on it", text, d, dep.Priority, task.ID, task.Priority)
				}
			}
			for _, d := range task.DependsOn {
				if dep, seen := byID[d]; !seen || dep.Wave >= task.Wave {
					t.Fatalf("%s\n%s (wave %d) comes before its dependency %s", text, task.ID, task.Wave, d)
				}
			}
			byID[task.ID] = task
		}
		for _, wave := range p.Waves {
			placed += len(wave)
			for i, a := range wave {
				for _, b := range wave[i+1:] {
					if _, clash := sharedArea(byID[a].Area, byID[b].Area); clash {
						t.Fatalf("%s\n%s and %s share an area and a wave", text, a, b)
					}
				}
			}
		}
		if placed != n || len(byID) != n {
			t.Fatalf("%s\n%d tasks in waves and %d in order, want %d", text, placed, len(byID), n)
		}
	}
}

// Identify fills only what names a plan, the same as Compute fills it.
func TestIdentify(t *testing.T) {
	cases := []struct {
		name, form string
	}{
		{"one task", "A M1 S"},
		{"chain", "A M1 S; B M1 M < A; C M2 L < B"},
		{"out of file order", "B M1 S < A; A M1 S"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := plan(t, c.form)
			id, err := Identify(g)
			if err != nil {
				t.Fatal(err)
			}
			full := compute(t, g)
			if id.ID != full.ID || id.Graph != g {
				t.Errorf("Identify = %s, %p; Compute = %s, %p", id.ID, id.Graph, full.ID, g)
			}
			for i, got := range id.Tasks {
				want := Planned{Task: full.Tasks[i].Task, Fingerprint: full.Tasks[i].Fingerprint}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("task %d = %+v, want %+v", i, got, want)
				}
			}
			if len(id.Tasks) != len(full.Tasks) || id.Waves != nil || id.CriticalPath != nil || id.Warnings != nil {
				t.Errorf("Identify filled more than identity: %+v", id)
			}
		})
	}
	if p, err := Identify(mk("T1:T2; T2:T1")); p != nil || !errors.Is(err, ErrCycle) {
		t.Errorf("Identify = %v, %v", p, err)
	}
}
