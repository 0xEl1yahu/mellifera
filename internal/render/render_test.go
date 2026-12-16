package render

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
	"github.com/0xEl1yahu/mellifera/internal/work"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func plan(t *testing.T, input string) *graph.Plan {
	t.Helper()
	g, err := graph.Load(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	p, err := work.Analyze(g)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// The golden files are the contract with every harness: if one of these fails,
// a field, a value or the layout changed, and that needs to be on purpose.
func TestGolden(t *testing.T) {
	input := read(t, "testdata/input.json")
	tests := []struct {
		name, golden string
		write        func(*bytes.Buffer) error
	}{
		{"plan as JSON", "testdata/plan.json", func(b *bytes.Buffer) error { return JSON(b, plan(t, input)) }},
		{"plan as text", "testdata/plan.txt", func(b *bytes.Buffer) error { return Text(b, plan(t, input)) }},
		{"problems", "testdata/invalid.json", func(b *bytes.Buffer) error {
			bad := strings.Replace(input, `"version": 1`, `"version": 2`, 1)
			before, after, _ := strings.Cut(bad, `"id": "T3"`)
			bad = before + `"id": "T3"` + strings.Replace(after, `["T1"]`, `["T9"]`, 1)
			_, err := graph.Load(strings.NewReader(bad))
			return Problems(b, graph.Problems(err))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := read(t, tt.golden)
			for range 20 { // the same input, the same output
				var b bytes.Buffer
				if err := tt.write(&b); err != nil {
					t.Fatal(err)
				}
				if b.String() != want {
					t.Fatalf("got:\n%s\nwant %s:\n%s", b.String(), tt.golden, want)
				}
			}
		})
	}
}

func decode(t *testing.T, raw string) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	return v
}

func names(v any) []string { return slices.Sorted(maps.Keys(v.(map[string]any))) }

// The field names must be the ones in docs/SPEC.md's output examples.
func TestFieldNamesMatchTheSpec(t *testing.T) {
	blocks := strings.Split(read(t, "../../docs/SPEC.md"), "```json\n")
	if len(blocks) != 4 {
		t.Fatalf("docs/SPEC.md has %d JSON examples, want 3: input, valid output, invalid output", len(blocks)-1)
	}
	example := func(i int) map[string]any {
		raw, _, _ := strings.Cut(blocks[i], "```")
		return decode(t, raw)
	}
	valid, invalid := example(2), example(3)

	var b bytes.Buffer
	if err := JSON(&b, plan(t, read(t, "testdata/input.json"))); err != nil {
		t.Fatal(err)
	}
	got := decode(t, b.String())
	if g, w := names(got), names(valid); !slices.Equal(g, w) {
		t.Errorf("plan fields = %q, want %q", g, w)
	}
	// T2, like the spec's example task, has no resources.
	if g, w := names(got["tasks"].([]any)[1]), names(valid["tasks"].([]any)[0]); !slices.Equal(g, w) {
		t.Errorf("task fields = %q, want %q", g, w)
	}

	b.Reset()
	if err := Problems(&b, []graph.Problem{{Task: "T3", Field: "depends_on", Text: "unknown task T9"}}); err != nil {
		t.Fatal(err)
	}
	if got := decode(t, b.String()); !jsonEqual(t, got, invalid) {
		t.Errorf("problems = %v, want the spec's example %v", got, invalid)
	}
}

func jsonEqual(t *testing.T, a, b any) bool {
	t.Helper()
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	if errX != nil || errY != nil {
		t.Fatal(errX, errY)
	}
	return bytes.Equal(x, y)
}

// Empty lists are [], never null, so a harness can loop over them unchecked.
func TestNoNulls(t *testing.T) {
	const least = `{"version":1,"plan":"p","milestones":[{"id":"M1"}],"tasks":[
		{"id":"T1","title":"t","instructions":"i","milestone":"M1","effort":"S","intelligence":"low","area":["x/"],"done_when":["true"]}]}`
	var b bytes.Buffer
	if err := JSON(&b, plan(t, least)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "null") {
		t.Errorf("null in %s", b.String())
	}
}

// A title can't break the table or send the terminal control codes.
func TestTextKeepsToOneLine(t *testing.T) {
	p := plan(t, strings.Replace(read(t, "testdata/input.json"), `"Token bucket"`, `"Token\n\tbucket"`, 1))
	p.Tasks[0].Title += "\x1b[31m"
	var b bytes.Buffer
	if err := Text(&b, p); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "1     T1    Token bucket[31m ") {
		t.Errorf("got:\n%s", b.String())
	}
}
