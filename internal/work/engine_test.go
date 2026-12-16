package work

import (
	"errors"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

const corpusDir = "../graph/testdata/corpus"

// corpusPlans loads every valid plan in the graph corpus, by name.
func corpusPlans(t *testing.T) map[string]*graph.Graph {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(corpusDir, "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no corpus: %v", err)
	}
	out := map[string]*graph.Graph{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		g, err := graph.Load(strings.NewReader(string(raw)))
		if err != nil {
			continue // the invalid ones
		}
		out[strings.TrimSuffix(filepath.Base(f), ".json")] = g
	}
	for _, want := range []string{"chain-1200", "generated-005", "generated-500", "diamond"} {
		if out[want] == nil {
			t.Fatalf("corpus plan %s missing", want)
		}
	}
	return out
}

func TestAnalyzeMatchesCompute(t *testing.T) {
	for name, g := range corpusPlans(t) {
		t.Run(name, func(t *testing.T) {
			want, err := graph.Compute(g)
			if err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			got, err := Analyze(g)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%d tasks: Analyze took %v", len(g.Tasks), time.Since(start))
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Analyze differs from Compute\n got %+v\nwant %+v", got, want)
			}
		})
	}
}

// snapshots are run states for p: nothing started, the first task passed or
// failed, and random mixes.
func snapshots(p *graph.Plan, seed int64, random int) []map[string]graph.TaskStatus {
	first := p.Tasks[0].ID
	out := []map[string]graph.TaskStatus{
		{},
		{first: graph.StatusPassed},
		{first: graph.StatusFailed},
		{first: graph.StatusRunning},
	}
	rnd := rand.New(rand.NewSource(seed))
	for range random {
		st := map[string]graph.TaskStatus{}
		for _, t := range p.Tasks {
			if s := graph.TaskStatus(rnd.Intn(6)); s <= graph.StatusFailed {
				st[t.ID] = s
			}
		}
		out = append(out, st)
	}
	return out
}

func TestEvaluateMatchesViews(t *testing.T) {
	for name, g := range corpusPlans(t) {
		t.Run(name, func(t *testing.T) {
			p, err := graph.Compute(g)
			if err != nil {
				t.Fatal(err)
			}
			random := 6
			if len(p.Tasks) > 500 {
				random = 2
			}
			for i, st := range snapshots(p, int64(len(name)), random) {
				run, skip, done, above, err := Evaluate(p, st)
				if err != nil {
					t.Fatalf("snapshot %d: %v", i, err)
				}
				wantSkip := graph.NotRun(g, st)
				wantAbove := map[string]string{}
				for _, id := range wantSkip {
					wantAbove[id] = graph.FailedAbove(p, st, id)
				}
				if want := graph.Ready(p, st); !slices.Equal(run, want) {
					t.Errorf("snapshot %d: run = %v, want %v", i, run, want)
				}
				if !slices.Equal(skip, wantSkip) {
					t.Errorf("snapshot %d: skip = %v, want %v", i, skip, wantSkip)
				}
				if want := graph.Done(p, st); done != want {
					t.Errorf("snapshot %d: done = %v, want %v", i, done, want)
				}
				if !maps.Equal(above, wantAbove) {
					t.Errorf("snapshot %d: failed_above = %v, want %v", i, above, wantAbove)
				}
			}
		})
	}
}

// AnalyzeEvaluate's plan is Analyze's, and its answer is Evaluate's.
func TestAnalyzeEvaluateMatchesBoth(t *testing.T) {
	for name, g := range corpusPlans(t) {
		if len(g.Tasks) > 500 {
			continue
		}
		t.Run(name, func(t *testing.T) {
			p, err := Analyze(g)
			if err != nil {
				t.Fatal(err)
			}
			for i, st := range snapshots(p, int64(len(name)), 2) {
				wantRun, wantSkip, wantDone, wantAbove, err := Evaluate(p, st)
				if err != nil {
					t.Fatal(err)
				}
				got, run, skip, done, above, err := AnalyzeEvaluate(g, st)
				if err != nil {
					t.Fatalf("snapshot %d: %v", i, err)
				}
				if !reflect.DeepEqual(got, p) {
					t.Errorf("snapshot %d: plan differs from Analyze's", i)
				}
				if !slices.Equal(run, wantRun) || !slices.Equal(skip, wantSkip) || done != wantDone || !maps.Equal(above, wantAbove) {
					t.Errorf("snapshot %d: %v %v %v %v, want %v %v %v %v", i, run, skip, done, above, wantRun, wantSkip, wantDone, wantAbove)
				}
			}
		})
	}
}

// stub writes a shell script standing in for Python, and points the engine
// at it. It runs body for the worker, with $REAL the real python3.
func stub(t *testing.T, body string) {
	t.Helper()
	real, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal(err)
	}
	script := fmt.Sprintf("#!/bin/sh\nREAL=%q\n%s\n", real, body)
	path := filepath.Join(t.TempDir(), "python")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnginePythonEnv, path)
}

// tooOld is a worker body that runs the real worker on a Python that says
// it's 3.12. The worker's source is the last of its arguments, after -c.
const tooOld = `exec "$REAL" -I -B -S -c 'import sys; sys.version_info = (3, 12, 9); exec(sys.argv[1])' "$5"`

// edit is a worker body that runs the real worker and rewrites its output.
func edit(from, to string) string {
	return fmt.Sprintf(`"$REAL" "$@" | sed 's/%s/%s/'`, from, to)
}

func smallPlan(t *testing.T) *graph.Graph {
	t.Helper()
	g, err := graph.Load(strings.NewReader(`{"version":1,"plan":"Small","milestones":[{"id":"M1","name":"m"}],
"tasks":[{"id":"A","title":"a","instructions":"do","milestone":"M1","effort":"S","intelligence":"low","area":["a/"],"done_when":["true"]},
{"id":"B","title":"b","instructions":"do","depends_on":["A"],"milestone":"M1","effort":"S","intelligence":"low","area":["b/"],"done_when":["true"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestEngineFailures(t *testing.T) {
	cases := []struct {
		name, body string
		evaluate   bool
		want       error
		stderr     string
	}{
		{name: "stub works", body: `exec "$REAL" "$@"`},
		{name: "too old", body: tooOld, want: ErrEngineVersion, stderr: "Python 3.12 is too old"},
		{name: "too old, evaluate", evaluate: true, body: tooOld, want: ErrEngineVersion},
		{name: "only the worker runs, with -I -B -S -c", body: `[ "$4" = "-c" ] || { echo "args: $*" >&2; exit 9; }; exec "$REAL" "$@"`},
		{name: "non-zero exit", body: "echo boom >&2; exit 3", want: ErrEngineFailed, stderr: "boom"},
		{name: "truncated JSON", body: `printf '{"protocol":1,'`, want: ErrEngineFailed},
		{name: "two objects", body: `out=$("$REAL" "$@"); echo "$out"; echo "$out"`, want: ErrEngineFailed},
		{name: "error response", body: `echo '{"protocol":1,"operation":"analyze","error":{"code":"cycle","message":"no"}}'`, want: ErrEngineFailed},
		{name: "wrong protocol", body: edit(`"protocol":1`, `"protocol":2`), want: ErrEngineProtocol},
		{name: "operation not echoed", body: edit(`"operation":"analyze"`, `"operation":null`), want: ErrEngineProtocol},
		{name: "unknown field", body: edit(`"warnings"`, `"extra":1,"warnings"`), want: ErrEngineProtocol},
		{name: "missing field", body: edit(`,"on_critical_path":true`, ``), want: ErrEngineProtocol},
		{name: "unknown id", body: edit(`"order":\["A","B"\]`, `"order":["A","Z"]`), want: ErrEngineProtocol},
		{name: "duplicated id", body: edit(`"order":\["A","B"\]`, `"order":["A","A"]`), want: ErrEngineProtocol},
		{name: "run and skip overlap", evaluate: true, body: edit(`"skip":\[\]`, `"skip":["A"]`), want: ErrEngineProtocol},
	}
	g := smallPlan(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stub(t, c.body)
			var err error
			if c.evaluate {
				p, cerr := graph.Compute(g)
				if cerr != nil {
					t.Fatal(cerr)
				}
				_, _, _, _, err = Evaluate(p, nil)
			} else {
				_, err = Analyze(g)
			}
			if !errors.Is(err, c.want) || (c.want == nil) != (err == nil) {
				t.Fatalf("err = %v, want %v", err, c.want)
			}
			var ee *EngineError
			if c.stderr != "" && (!errors.As(err, &ee) || !strings.Contains(ee.Stderr, c.stderr)) {
				t.Errorf("stderr not carried: %v", err)
			}
		})
	}
}

func TestEngineMissing(t *testing.T) {
	cases := []string{filepath.Join(t.TempDir(), "no-such-python"), "no-such-python-on-path"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv(EnginePythonEnv, name)
			if _, err := Analyze(smallPlan(t)); !errors.Is(err, ErrEngineMissing) {
				t.Errorf("err = %v, want ErrEngineMissing", err)
			}
		})
	}
}
