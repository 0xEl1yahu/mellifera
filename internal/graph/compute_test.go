package graph

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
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

func identify(t *testing.T, g *Graph) *Plan {
	t.Helper()
	p, err := Identify(g)
	if err != nil {
		t.Fatal(err)
	}
	return p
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
	p := identify(t, plan(t, "T1 M1 S x/; T2 M2 L < T1"))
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
	want := identify(t, load(t, raw))
	for name, text := range tests {
		if text == raw {
			t.Errorf("%s: the input didn't change", name)
		}
		if got := identify(t, load(t, text)); !reflect.DeepEqual(got, want) {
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
	before := identify(t, plan(t, tree))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := plan(t, tree)
			tt.edit(g)
			after := identify(t, load(t, encode(t, *g)))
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

// Identify fills only what names a plan: the tasks in order, each with its
// fingerprint, and the plan ID. The rest is the graph worker's; the corpus
// goldens check both together (work's TestAnalyzeMatchesGoldens).
func TestIdentify(t *testing.T) {
	cases := []struct {
		name, form string
	}{
		{"one task", "A M1 S"},
		{"chain", "A M1 S; B M1 M < A; C M2 L < B"},
		{"out of file order", "B M1 S < A; A M1 S"},
	}
	fp := regexp.MustCompile(`^tk_[0-9a-f]{12}$`)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := plan(t, c.form)
			id := identify(t, g)
			order, err := g.Order()
			if err != nil {
				t.Fatal(err)
			}
			if !regexp.MustCompile(`^pl_[0-9a-f]{12}$`).MatchString(id.ID) || id.Graph != g {
				t.Errorf("Identify = %s, %p; want a plan ID and %p", id.ID, id.Graph, g)
			}
			if len(id.Tasks) != len(order) {
				t.Fatalf("%d tasks, want %d", len(id.Tasks), len(order))
			}
			for i, got := range id.Tasks {
				task := g.Tasks[slices.IndexFunc(g.Tasks, func(t Task) bool { return t.ID == order[i] })]
				want := Planned{Task: task, Fingerprint: got.Fingerprint}
				if !reflect.DeepEqual(got, want) || !fp.MatchString(got.Fingerprint) {
					t.Errorf("task %d = %+v, want %+v with a fingerprint", i, got, want)
				}
			}
			if id.Waves != nil || id.CriticalPath != nil || id.Warnings != nil {
				t.Errorf("Identify filled more than identity: %+v", id)
			}
		})
	}
	if p, err := Identify(mk("T1:T2; T2:T1")); p != nil || !errors.Is(err, ErrCycle) {
		t.Errorf("Identify = %v, %v", p, err)
	}
}
