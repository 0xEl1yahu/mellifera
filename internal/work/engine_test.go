package work

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/rand"
	"os"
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

// goldenDir holds what plan and next print for each corpus plan, frozen
// from Go's scoring before it was deleted.
const goldenDir = "../render/testdata/corpus"

// goldenPlan is the part of a `plan FILE` golden that Analyze computes.
type goldenPlan struct {
	PlanID       string     `json:"plan_id"`
	CriticalPath []string   `json:"critical_path"`
	Waves        [][]string `json:"waves"`
	Warnings     []struct {
		Task    string `json:"task"`
		Field   string `json:"field"`
		Problem string `json:"problem"`
	} `json:"warnings"`
	Tasks []struct {
		ID             string   `json:"id"`
		Fingerprint    string   `json:"fingerprint"`
		Blocks         []string `json:"blocks"`
		LeadsTo        []string `json:"leads_to"`
		Wave           int      `json:"wave"`
		Priority       int      `json:"priority"`
		OnCriticalPath bool     `json:"on_critical_path"`
	} `json:"tasks"`
}

// readGolden decodes the golden name+ext into v; false if there is none.
func readGolden(t *testing.T, name, ext string, v any) bool {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(goldenDir, name+ext))
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatal(err)
	}
	return true
}

// same compares two lists, an empty one equal to none.
func same(a, b []string) bool { return len(a) == 0 && len(b) == 0 || slices.Equal(a, b) }

// chain1200 checks Analyze's plan of chain-1200, which has no rendered golden
// (its hashes are render's): one task per wave, every task critical.
func chain1200(t *testing.T, p *graph.Plan) {
	t.Helper()
	for i, task := range p.Tasks {
		id := fmt.Sprintf("T%d", i+1)
		if task.ID != id || task.Priority != i+1 || task.Wave != i+1 || !task.OnCriticalPath ||
			len(task.LeadsTo) != len(p.Tasks)-i-1 || !slices.Equal(p.Waves[i], []string{id}) || p.CriticalPath[i] != id {
			t.Fatalf("task %d: %+v", i, task)
		}
	}
	if len(p.Tasks) != 1200 || len(p.Waves) != 1200 || len(p.CriticalPath) != 1200 || p.Warnings != nil {
		t.Errorf("%d tasks, %d waves, %d critical, warnings %v", len(p.Tasks), len(p.Waves), len(p.CriticalPath), p.Warnings)
	}
}

// Compare the worker's wave assignments with the same path checks used by Go claims.
func TestAnalyzeShuffledDAGs(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	areas := []string{"a/", "a/b/", "a/b/c.go", "ab/", "d/", ".", "third/x/../a", "THIRD/a"}
	for trial := range 300 {
		g := benchPlan(1 + rnd.Intn(12))
		for i := range g.Tasks {
			task := &g.Tasks[i]
			task.Title = task.ID
			task.Area = []string{areas[rnd.Intn(len(areas))]}
			task.DependsOn = nil
			for j := range i {
				if rnd.Intn(4) == 0 {
					task.DependsOn = append(task.DependsOn, g.Tasks[j].ID)
				}
			}
		}
		rnd.Shuffle(len(g.Tasks), func(i, j int) { g.Tasks[i], g.Tasks[j] = g.Tasks[j], g.Tasks[i] })
		p, err := Analyze(g)
		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}
		if again, err := Analyze(g); err != nil || !reflect.DeepEqual(again, p) {
			t.Fatalf("trial %d: repeat analysis differed or failed (%v)", trial, err)
		}
		byID := make(map[string]graph.Planned)
		priorities := make(map[int]bool)
		for _, task := range p.Tasks {
			if task.Priority < 1 || task.Priority > len(g.Tasks) || priorities[task.Priority] {
				t.Fatalf("trial %d: invalid priority %d", trial, task.Priority)
			}
			priorities[task.Priority] = true
			for _, d := range task.DependsOn {
				if dep, ok := byID[d]; !ok || dep.Priority >= task.Priority || dep.Wave >= task.Wave {
					t.Fatalf("trial %d: %s must precede %s", trial, d, task.ID)
				}
			}
			byID[task.ID] = task
		}
		placed := make(map[string]bool)
		for w, ids := range p.Waves {
			for i, id := range ids {
				a := byID[id]
				if placed[id] || a.Wave != w+1 {
					t.Fatalf("trial %d: invalid placement of %s", trial, id)
				}
				placed[id] = true
				for _, other := range ids[:i] {
					b := byID[other]
					if graph.InArea(a.Area[0], b.Area) || graph.InArea(b.Area[0], a.Area) {
						t.Fatalf("trial %d: %s and %s overlap in wave %d", trial, id, other, w+1)
					}
				}
			}
		}
		if len(placed) != len(g.Tasks) || len(byID) != len(g.Tasks) {
			t.Fatalf("trial %d: incomplete schedule", trial)
		}
	}
}

func TestAnalyzeMatchesGoldens(t *testing.T) {
	for name, g := range corpusPlans(t) {
		t.Run(name, func(t *testing.T) {
			start := time.Now()
			got, err := Analyze(g)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%d tasks: Analyze took %v", len(g.Tasks), time.Since(start))
			var want goldenPlan
			if !readGolden(t, name, ".json", &want) {
				if name != "chain-1200" {
					t.Fatalf("no golden for %s", name)
				}
				chain1200(t, got)
				return
			}
			if got.ID != want.PlanID || !slices.Equal(got.CriticalPath, want.CriticalPath) ||
				!slices.EqualFunc(got.Waves, want.Waves, slices.Equal) {
				t.Errorf("plan %s, critical %v, waves %v; want %s, %v, %v", got.ID, got.CriticalPath, got.Waves, want.PlanID, want.CriticalPath, want.Waves)
			}
			if len(got.Warnings) != len(want.Warnings) || (got.Warnings == nil) != (len(want.Warnings) == 0) {
				t.Fatalf("warnings = %v, want %v", got.Warnings, want.Warnings)
			}
			for i, w := range want.Warnings {
				if got.Warnings[i] != (graph.Warning{Task: w.Task, Field: w.Field, Text: w.Problem}) {
					t.Errorf("warning %d = %+v, want %+v", i, got.Warnings[i], w)
				}
			}
			if len(got.Tasks) != len(want.Tasks) {
				t.Fatalf("%d tasks, want %d", len(got.Tasks), len(want.Tasks))
			}
			for i, w := range want.Tasks {
				task := got.Tasks[i]
				if task.ID != w.ID || task.Fingerprint != w.Fingerprint || !slices.Equal(task.Blocks, w.Blocks) ||
					!same(task.LeadsTo, w.LeadsTo) || task.Wave != w.Wave || task.Priority != w.Priority ||
					task.OnCriticalPath != w.OnCriticalPath {
					t.Errorf("task %d = %+v, want %+v", i, task, w)
				}
				// Blocks is always a list; LeadsTo is none when empty.
				if task.Blocks == nil || (task.LeadsTo == nil) != (len(w.LeadsTo) == 0) {
					t.Errorf("task %s: blocks %#v, leads_to %#v", task.ID, task.Blocks, task.LeadsTo)
				}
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

// The goldens' next is the first task in order passed.
func TestEvaluateMatchesGoldens(t *testing.T) {
	for name, g := range corpusPlans(t) {
		t.Run(name, func(t *testing.T) {
			p, err := Analyze(g)
			if err != nil {
				t.Fatal(err)
			}
			var want struct {
				Run  []string `json:"run"`
				Skip []string `json:"skip"`
				Done bool     `json:"done"`
			}
			if !readGolden(t, name, ".next.json", &want) {
				if name != "chain-1200" {
					t.Fatalf("no golden for %s", name)
				}
				want.Run = []string{"T2"} // its hashes are render's
			}
			run, skip, done, above, err := Evaluate(p, map[string]graph.TaskStatus{p.Tasks[0].ID: graph.StatusPassed})
			if err != nil {
				t.Fatal(err)
			}
			if !same(run, want.Run) || !same(skip, want.Skip) || done != want.Done || len(above) != 0 {
				t.Errorf("run %v, skip %v, done %v, failed above %v; want %v, %v, %v, none", run, skip, done, above, want.Run, want.Skip, want.Done)
			}
		})
	}
}

// Lean evaluation keeps Analyze's ranking and uses the first failed task in
// dependency order that reaches a pending task.
func TestEvaluateRankAndFailureOrder(t *testing.T) {
	for name, g := range corpusPlans(t) {
		if len(g.Tasks) > 500 {
			continue
		}
		t.Run(name, func(t *testing.T) {
			p, err := Analyze(g)
			if err != nil {
				t.Fatal(err)
			}
			wantRanked := make([]string, len(p.Tasks))
			for _, task := range p.Tasks {
				wantRanked[task.Priority-1] = task.ID
			}
			for i, st := range snapshots(p, int64(len(name)), 2) {
				wantAbove := map[string]string{}
				for _, task := range p.Tasks {
					if st[task.ID] != graph.StatusFailed {
						continue
					}
					for _, id := range task.LeadsTo {
						if st[id] == graph.StatusPending && wantAbove[id] == "" {
							wantAbove[id] = task.ID
						}
					}
				}
				got, err := evaluate(g, st)
				if err != nil {
					t.Fatalf("snapshot %d: %v", i, err)
				}
				if !slices.Equal(got.Ranked, wantRanked) || !maps.Equal(got.FailedAbove, wantAbove) {
					t.Errorf("snapshot %d: ranked %v, failed above %v; want %v, %v",
						i, got.Ranked, got.FailedAbove, wantRanked, wantAbove)
				}
			}
		})
	}
}

// stub writes a shell script standing in for the worker, and points the engine
// at it. It runs body for the worker, with $REAL the configured executable.
func stub(t *testing.T, body string) {
	t.Helper()
	real, err := EngineExecutable()
	if err != nil {
		t.Fatal(err)
	}
	script := fmt.Sprintf("#!/bin/sh\nREAL=%q\n%s\n", real, body)
	path := filepath.Join(t.TempDir(), "worker")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EngineWorkerEnv, path)
}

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
	type failure struct {
		name, body string
		evaluate   bool
		want       error
		stderr     string
	}
	cases := []failure{
		{name: "Rust gets only stdin", body: `[ "$#" = 0 ] || exit 9; exec "$REAL"`},
		{name: "wrong worker", body: `echo '{"protocol":1,"operation":null,"error":{"code":"wrong-version","message":"wrong worker"}}'`, want: ErrEngineProtocol},
		{name: "stub works", body: `exec "$REAL" "$@"`},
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
		{name: "missing ranking", evaluate: true, body: edit(`"ranked":\["A","B"\],`, ``), want: ErrEngineProtocol},
		{name: "incomplete ranking", evaluate: true, body: edit(`"ranked":\["A","B"\]`, `"ranked":["A"]`), want: ErrEngineProtocol},
		{name: "duplicated ranked id", evaluate: true, body: edit(`"ranked":\["A","B"\]`, `"ranked":["A","A"]`), want: ErrEngineProtocol},
		{name: "run and skip overlap", evaluate: true, body: edit(`"skip":\[\]`, `"skip":["A"]`), want: ErrEngineProtocol},
	}
	g := smallPlan(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stub(t, c.body)
			var err error
			if c.evaluate {
				p, cerr := graph.Identify(g)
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
	cases := []string{filepath.Join(t.TempDir(), "no-such-worker"), "no-such-worker-on-path"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv(EngineWorkerEnv, name)
			if _, err := Analyze(smallPlan(t)); !errors.Is(err, ErrEngineMissing) {
				t.Errorf("err = %v, want ErrEngineMissing", err)
			}
		})
	}
}
