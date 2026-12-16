package graph

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

// ptr is for the optional fields, where "left out" and "zero" differ.
func ptr[T any](v T) *T { return &v }

// chain is a valid three-task graph: T1 ← T2 ← T3.
func chain() Graph {
	task := func(id string, deps ...string) Task {
		return Task{
			ID: id, Title: "Title " + id, Instructions: "Do " + id,
			DependsOn: append([]string{}, deps...), Milestone: "M1",
			Effort: "S", Intelligence: "standard",
			Resources: &Resources{CPU: ptr(2.0), Memory: ptr("4GiB")},
			Creates:   []string{id + ".go"}, Area: []string{"internal/" + id + "/"},
			DoneWhen: []string{"go test ./..."},
		}
	}
	return Graph{
		Version:    1,
		Plan:       "Greet people",
		Milestones: []Milestone{{ID: "M1", Name: "Greeter"}, {ID: "M2", Name: "More greetings"}},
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

// specExample is the input example in docs/SPEC.md, read from the file so the
// two can't drift apart.
func specExample(t *testing.T) string {
	t.Helper()
	spec, err := os.ReadFile("../../docs/SPEC.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(spec), "```json\n")
	example, _, ok := strings.Cut(rest, "```")
	if !ok {
		t.Fatal("docs/SPEC.md has no JSON example")
	}
	return example
}

func TestLoadSpecExample(t *testing.T) {
	g, err := Load(strings.NewReader(specExample(t)))
	if err != nil {
		t.Fatal(err)
	}
	want := Graph{
		Version: 1,
		Plan:    "Add rate limiting to the API",
		Milestones: []Milestone{
			{ID: "M1", Name: "Thin slice: one endpoint limited, proven"},
			{ID: "M2", Name: "All endpoints, configurable"},
		},
		Tasks: []Task{{
			ID: "T1", Title: "Token bucket",
			Instructions: "Implement a token bucket in internal/limit with table tests.",
			DependsOn:    []string{}, Milestone: "M1", Effort: "S", Intelligence: "standard",
			Resources: &Resources{CPU: ptr(1.0), Memory: ptr("2GiB")},
			Creates:   []string{"internal/limit/bucket.go", "go:limit.Bucket"},
			Area:      []string{"internal/limit/"},
			DoneWhen:  []string{"go test ./internal/limit/..."},
		}},
	}
	if got, want := encode(t, *g), encode(t, want); got != want {
		t.Errorf("Load = %s\nwant   %s", got, want)
	}
}

func TestLoadGood(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Graph) // changes chain()
	}{
		{"chain", func(g *Graph) {}},
		{"no resources", func(g *Graph) { g.Tasks[0].Resources = nil }},
		{"cpu only", func(g *Graph) { g.Tasks[0].Resources.Memory = nil }},
		{"memory only", func(g *Graph) { g.Tasks[0].Resources.CPU = nil }},
		{"part of a cpu", func(g *Graph) { g.Tasks[0].Resources.CPU = ptr(0.5) }},
		{"every effort and intelligence", func(g *Graph) {
			g.Tasks[0].Effort, g.Tasks[1].Effort = "M", "L"
			g.Tasks[0].Intelligence, g.Tasks[1].Intelligence = "low", "high"
		}},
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

// The lists the spec doesn't call required may be left out. They load as
// empty lists, so leaving one out and writing [] mean the same.
func TestLoadOptionalLists(t *testing.T) {
	raw := `{"version":1,"plan":"p","milestones":[{"id":"M1","name":"m"}],"tasks":[
		{"id":"T1","title":"t","instructions":"i","milestone":"M1","effort":"S","intelligence":"low","area":["x/"],"done_when":["true"]}]}`
	g, err := Load(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for name, list := range map[string][]string{"depends_on": g.Tasks[0].DependsOn, "creates": g.Tasks[0].Creates} {
		if list == nil || len(list) != 0 {
			t.Errorf("%s = %#v, want an empty list", name, list)
		}
	}
}

// problem is what a test expects of one Problem.
type problem struct {
	task, field string
	kind        error
}

// problems unpacks what Load returned.
func problems(err error) []problem {
	var out []problem
	for _, p := range Problems(err) {
		out = append(out, problem{p.Task, p.Field, p.Kind})
	}
	return out
}

func TestLoadBad(t *testing.T) {
	good := encode(t, chain())
	swap := func(old, new string) string {
		if !strings.Contains(good, old) {
			t.Fatalf("%s isn't in %s", old, good)
		}
		return strings.Replace(good, old, new, 1)
	}
	tests := []struct {
		name string
		raw  string       // the input; if empty, edit is applied to chain()
		edit func(*Graph) // changes a valid graph
		want []problem    // exactly these, in this order
	}{
		// Bad JSON.
		{name: "not json", raw: `{"version": 1,`, want: []problem{{"", "", ErrBadJSON}}},
		{name: "nothing", raw: ` `, want: []problem{{"", "", ErrBadJSON}}},
		{name: "two values", raw: good + good, want: []problem{{"", "", ErrBadJSON}}},
		{name: "a stray bracket after", raw: good + `}`, want: []problem{{"", "", ErrBadJSON}}},
		{name: "not an object", raw: `[]`, want: []problem{{"", "", ErrWrongType}}},

		// Unknown fields and wrong types, at every level.
		{name: "unknown field", raw: swap(`"version"`, `"verbose":true,"version"`), want: []problem{{"", "verbose", ErrUnknownField}}},
		{name: "unknown milestone field", raw: swap(`"name"`, `"due":"soon","name"`), want: []problem{{"", "milestones[0].due", ErrUnknownField}}},
		{name: "unknown task field", raw: swap(`"title"`, `"model":"x","title"`), want: []problem{{"T1", "model", ErrUnknownField}}},
		{name: "unknown resources field", raw: swap(`"cpu"`, `"pids":512,"cpu"`), want: []problem{{"T1", "resources.pids", ErrUnknownField}}},
		{name: "field in the wrong case", raw: swap(`"area"`, `"Area"`), want: []problem{{"T1", "Area", ErrUnknownField}, {"T1", "area", ErrMissingField}}},
		{name: "blocks is computed, not stored", raw: swap(`"title"`, `"blocks":["T2"],"title"`), want: []problem{{"T1", "blocks", ErrUnknownField}}},
		{name: "wrong type", raw: swap(`"version":1`, `"version":"1"`), want: []problem{{"", "version", ErrWrongType}}},
		{name: "wrong type in a task", raw: swap(`"effort":"S"`, `"effort":1`), want: []problem{{"T1", "effort", ErrWrongType}}},
		{name: "a string for a list", raw: swap(`"done_when":["go test ./..."]`, `"done_when":"go test ./..."`), want: []problem{{"T1", "done_when", ErrWrongType}}},
		{name: "wrong type in resources", raw: swap(`"cpu":2`, `"cpu":"2"`), want: []problem{{"T1", "resources.cpu", ErrWrongType}}},
		{name: "a task that isn't an object", raw: swap(`"tasks":[`, `"tasks":["T0",`), want: []problem{{"", "tasks[0]", ErrWrongType}}},
		{name: "several, all reported", raw: strings.Replace(swap(`"title"`, `"model":"x","title"`), `"plan"`, `"paln"`, 1), want: []problem{
			{"", "paln", ErrUnknownField}, {"T1", "model", ErrUnknownField}, {"", "plan", ErrMissingField},
		}},

		// The plan and its milestones.
		{name: "empty object", raw: `{}`, want: []problem{
			{"", "version", ErrVersion}, {"", "plan", ErrMissingField}, {"", "milestones", ErrMissingField}, {"", "tasks", ErrMissingField},
		}},
		{name: "version 2", edit: func(g *Graph) { g.Version = 2 }, want: []problem{{"", "version", ErrVersion}}},
		{name: "no plan", edit: func(g *Graph) { g.Plan = " " }, want: []problem{{"", "plan", ErrMissingField}}},
		{name: "plan on two lines", edit: func(g *Graph) { g.Plan = "a\nb" }, want: []problem{{"", "plan", ErrNotOneLine}}},
		{name: "no tasks", edit: func(g *Graph) { g.Tasks = nil }, want: []problem{{"", "tasks", ErrMissingField}}},
		{name: "milestone without id", edit: func(g *Graph) { g.Milestones[1].ID = "" }, want: []problem{{"", "milestones[1].id", ErrMissingField}}},
		{name: "duplicate milestone", edit: func(g *Graph) { g.Milestones[1].ID = "M1" }, want: []problem{{"", "milestones[1].id", ErrDuplicateID}}},

		// Required fields.
		{name: "no id", edit: func(g *Graph) { g.Tasks[2].ID = "" }, want: []problem{{"", "tasks[2].id", ErrMissingField}}},
		{name: "no title", edit: func(g *Graph) { g.Tasks[1].Title = "" }, want: []problem{{"T2", "title", ErrMissingField}}},
		{name: "blank title", edit: func(g *Graph) { g.Tasks[1].Title = " \n\t" }, want: []problem{{"T2", "title", ErrMissingField}}},
		{name: "no instructions", edit: func(g *Graph) { g.Tasks[1].Instructions = "" }, want: []problem{{"T2", "instructions", ErrMissingField}}},
		{name: "no milestone", edit: func(g *Graph) { g.Tasks[1].Milestone = "" }, want: []problem{{"T2", "milestone", ErrMissingField}}},
		{name: "no effort", edit: func(g *Graph) { g.Tasks[1].Effort = "" }, want: []problem{{"T2", "effort", ErrMissingField}}},
		{name: "no intelligence", edit: func(g *Graph) { g.Tasks[1].Intelligence = "" }, want: []problem{{"T2", "intelligence", ErrMissingField}}},
		{name: "no area", edit: func(g *Graph) { g.Tasks[1].Area = nil }, want: []problem{{"T2", "area", ErrMissingField}}},
		{name: "blank area path", edit: func(g *Graph) { g.Tasks[1].Area = []string{"internal/", " "} }, want: []problem{{"T2", "area", ErrMissingField}}},
		{name: "absolute area path", edit: func(g *Graph) { g.Tasks[1].Area = []string{"/internal/api"} }, want: []problem{{"T2", "area", ErrBadArea}}},
		{name: "area path leaving the repo", edit: func(g *Graph) { g.Tasks[1].Area = []string{"../other"} }, want: []problem{{"T2", "area", ErrBadArea}}},
		{name: "area path with a glob", edit: func(g *Graph) { g.Tasks[1].Area = []string{"src/*.go"} }, want: []problem{{"T2", "area", ErrBadArea}}},
		{name: "area path with a character class", edit: func(g *Graph) { g.Tasks[1].Area = []string{"src/[ab]"} }, want: []problem{{"T2", "area", ErrBadArea}}},

		// IDs and dependencies.
		{name: "bad id", edit: func(g *Graph) { g.Tasks[2].ID = "T 3/x" }, want: []problem{{"T 3/x", "id", ErrBadID}}},
		{name: "duplicate id", edit: func(g *Graph) { g.Tasks[2].ID = "T1" }, want: []problem{{"T1", "id", ErrDuplicateID}}},
		{name: "duplicate id by case", edit: func(g *Graph) { g.Tasks[2].ID = "t1" }, want: []problem{{"t1", "id", ErrDuplicateID}}},
		{name: "unknown dependency", edit: func(g *Graph) { g.Tasks[1].DependsOn = []string{"T9"} }, want: []problem{{"T2", "depends_on", ErrUnknownDependency}}},
		{name: "dependency in the wrong case", edit: func(g *Graph) { g.Tasks[1].DependsOn = []string{"t1"} }, want: []problem{{"T2", "depends_on", ErrUnknownDependency}}},
		{name: "repeated dependency", edit: func(g *Graph) { g.Tasks[1].DependsOn = []string{"T1", "T1"} }, want: []problem{{"T2", "depends_on", ErrDuplicateID}}},
		{name: "self dependency", edit: func(g *Graph) { g.Tasks[0].DependsOn = []string{"T1"} }, want: []problem{{"T1", "depends_on", ErrCycle}}},
		{name: "cycle", edit: func(g *Graph) { g.Tasks[0].DependsOn = []string{"T3"} }, want: []problem{{"T1", "depends_on", ErrCycle}}},

		// Values.
		{name: "undeclared milestone", edit: func(g *Graph) { g.Tasks[0].Milestone = "M9" }, want: []problem{{"T1", "milestone", ErrUndeclaredMilestone}}},
		{name: "bad effort", edit: func(g *Graph) { g.Tasks[0].Effort = "XL" }, want: []problem{{"T1", "effort", ErrBadEffort}}},
		{name: "effort in the wrong case", edit: func(g *Graph) { g.Tasks[0].Effort = "s" }, want: []problem{{"T1", "effort", ErrBadEffort}}},
		{name: "a model name for intelligence", edit: func(g *Graph) { g.Tasks[0].Intelligence = "opus" }, want: []problem{{"T1", "intelligence", ErrBadIntelligence}}},
		{name: "no done_when", edit: func(g *Graph) { g.Tasks[0].DoneWhen = nil }, want: []problem{{"T1", "done_when", ErrEmptyDoneWhen}}},
		{name: "blank done_when command", edit: func(g *Graph) { g.Tasks[0].DoneWhen = []string{"go test ./...", " "} }, want: []problem{{"T1", "done_when", ErrEmptyDoneWhen}}},
		{name: "zero cpu", edit: func(g *Graph) { g.Tasks[0].Resources.CPU = ptr(0.0) }, want: []problem{{"T1", "resources.cpu", ErrBadResources}}},
		{name: "negative cpu", edit: func(g *Graph) { g.Tasks[0].Resources.CPU = ptr(-1.0) }, want: []problem{{"T1", "resources.cpu", ErrBadResources}}},
		{name: "memory without units", edit: func(g *Graph) { g.Tasks[0].Resources.Memory = ptr("4") }, want: []problem{{"T1", "resources.memory", ErrBadResources}}},
		{name: "memory in GB, not GiB", edit: func(g *Graph) { g.Tasks[0].Resources.Memory = ptr("4GB") }, want: []problem{{"T1", "resources.memory", ErrBadResources}}},
		{name: "no memory at all", edit: func(g *Graph) { g.Tasks[0].Resources.Memory = ptr("0GiB") }, want: []problem{{"T1", "resources.memory", ErrBadResources}}},

		// Every problem at once.
		{name: "a cycle doesn't hide the rest", edit: func(g *Graph) {
			g.Tasks[0].DependsOn = []string{"T3", "T9"}
			g.Tasks[1].Effort = "XL"
		}, want: []problem{{"T1", "depends_on", ErrUnknownDependency}, {"T2", "effort", ErrBadEffort}, {"T1", "depends_on", ErrCycle}}},
		{name: "many in one task", edit: func(g *Graph) {
			g.Tasks[2] = Task{ID: "T3", Milestone: "M9", Effort: "XL", Intelligence: "opus"}
		}, want: []problem{
			{"T3", "title", ErrMissingField}, {"T3", "instructions", ErrMissingField},
			{"T3", "milestone", ErrUndeclaredMilestone}, {"T3", "effort", ErrBadEffort},
			{"T3", "intelligence", ErrBadIntelligence}, {"T3", "area", ErrMissingField}, {"T3", "done_when", ErrEmptyDoneWhen},
		}},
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
			if g != nil {
				t.Errorf("Load returned a graph with its error")
			}
			if got := problems(err); !slices.Equal(got, tt.want) {
				t.Errorf("problems = %v\nwant       %v\nerror: %v", got, tt.want, err)
			}
			for _, w := range tt.want {
				if !errors.Is(err, w.kind) {
					t.Errorf("errors.Is(err, %v) = false", w.kind)
				}
			}
		})
	}
}

func TestProblemText(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Graph)
		text string // the Problem's text
		err  string // the same, as an error on its own
	}{
		{"the spec's example", func(g *Graph) { g.Tasks[2].DependsOn = []string{"T9"} },
			"unknown task T9", "task T3: depends_on: unknown task T9"},
		{"a cycle names its loop", func(g *Graph) { g.Tasks[0].DependsOn = []string{"T3"} },
			"cycle: T1 → T3 → T2 → T1 (each depends on the next)", "task T1: depends_on: cycle: T1 → T3 → T2 → T1 (each depends on the next)"},
		{"a near miss", func(g *Graph) { g.Tasks[1].DependsOn = []string{"t1"} },
			"unknown task t1 (did you mean T1?)", "task T2: depends_on: unknown task t1 (did you mean T1?)"},
		{"not about one task", func(g *Graph) { g.Version = 7 },
			"unsupported version 7: must be 1", "version: unsupported version 7: must be 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := chain()
			tt.edit(&g)
			_, err := Load(strings.NewReader(encode(t, g)))
			ps := Problems(err)
			if len(ps) != 1 || ps[0].Text != tt.text || ps[0].Error() != tt.err {
				t.Errorf("got %v\nwant text  %q\nwant error %q", err, tt.text, tt.err)
			}
		})
	}
}

type brokenReader struct{}

var errBroken = errors.New("disk on fire")

func (brokenReader) Read([]byte) (int, error) { return 0, errBroken }

// Failing to read isn't a problem with the plan, and callers can tell.
func TestLoadCannotRead(t *testing.T) {
	g, err := Load(brokenReader{})
	if g != nil || !errors.Is(err, errBroken) || len(Problems(err)) != 0 {
		t.Errorf("Load = %v, %v; problems %v", g, err, Problems(err))
	}
}

// Whitespace around an area path is ignored by every check, so a path that is
// absolute or leaves the repo once trimmed is refused however it is padded.
func TestAreaTrimmedBeforeChecks(t *testing.T) {
	const absolute = "use a path relative to the repo's root, without a leading /"
	tests := []struct {
		name string
		area string
		want string // the reason badArea gives, or "" if accepted
	}{
		{"leading space before an absolute path", " /etc", absolute},
		{"leading tab before an absolute path", "\t/etc", absolute},
		{"leading spaces before a path that leaves the repo", "  ../x", "it leaves the repo"},
		{"trailing slash is accepted", " x/", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := badArea(tt.area); got != tt.want {
				t.Errorf("badArea(%q) = %q, want %q", tt.area, got, tt.want)
			}
		})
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
