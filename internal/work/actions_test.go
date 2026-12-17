package work

import (
	"reflect"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// actionsPlan is a, then b which needs a, and c on its own area.
func actionsPlan(t *testing.T, aChecks ...string) *graph.Plan {
	t.Helper()
	return landPlan(t,
		graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: aChecks},
		graph.Task{ID: "b", Area: []string{"lib"}, DependsOn: []string{"a"}},
		graph.Task{ID: "c", Area: []string{"doc"}},
	)
}

// startA starts a as agent A, writing name into its worktree.
func startA(t *testing.T, repo string, p *graph.Plan, name string) {
	t.Helper()
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, name, "new\n")
}

// landDep starts a and lands it, ignoring the land's refusal.
func landDep(t *testing.T, repo string, p *graph.Plan, name string) {
	t.Helper()
	startA(t, repo, p, name)
	_ = Land(repo, testRun, p, "a", who("A"))
}

// releaseA starts a and releases it with reason.
func releaseA(t *testing.T, repo string, p *graph.Plan, reason ErrorType) {
	t.Helper()
	startA(t, repo, p, "src/new.txt")
	if err := Release(repo, testRun, p, "a", who("A"), reason, "", false); err != nil {
		t.Fatal(err)
	}
}

// crashA starts a and records its attempt as crashed. A release can't name
// crashed as its reason, so this writes the record the way a crash leaves it.
func crashA(t *testing.T, repo string, p *graph.Plan) {
	t.Helper()
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	e := lastEvent(t, repo, p, "a")
	e.State, e.Result, e.ErrorType = StateReleased, ResultError, ErrorTypeCrashed
	if err := Record(repo, testRun, "A", e); err != nil {
		t.Fatal(err)
	}
}

func cmds(lines ...string) []string { return lines }

var (
	startA0 = "mellifera start a --run " + testRun
	briefA  = "mellifera brief a --run " + testRun
)

// One case per row of docs/SPEC.md's actions table, in its order.
func TestNextActions(t *testing.T) {
	needGit(t)
	tests := []struct {
		name   string
		checks []string // a's done_when
		setup  func(t *testing.T, repo string, p *graph.Plan)
		// changed gives a a new fingerprint after setup, as approving
		// again mid-run would.
		changed bool
		task    string
		want    *Action // nil: no action
	}{
		{
			name:  "landed",
			setup: func(t *testing.T, repo string, p *graph.Plan) { landDep(t, repo, p, "src/new.txt") },
			task:  "a",
		},
		{
			name:   "no attempts left",
			checks: []string{"false"},
			setup: func(t *testing.T, repo string, p *graph.Plan) {
				landDep(t, repo, p, "src/new.txt")
				landDep(t, repo, p, "src/new2.txt")
			},
			task: "a",
			want: &Action{Task: "a", Do: DoGiveUp, Why: "check-failed, attempt 2 of 2, no attempts left"},
		},
		{
			name:   "downstream of a failed task",
			checks: []string{"false"},
			setup: func(t *testing.T, repo string, p *graph.Plan) {
				landDep(t, repo, p, "src/new.txt")
				landDep(t, repo, p, "src/new2.txt")
			},
			task: "b",
			want: &Action{Task: "b", Do: DoSkip, Why: "not started, downstream of failed task a"},
		},
		{
			name:    "claimed, fingerprint changed",
			setup:   func(t *testing.T, repo string, p *graph.Plan) { startA(t, repo, p, "src/new.txt") },
			changed: true,
			task:    "a",
			want: &Action{Task: "a", Do: DoStart, Why: "claimed, plan-changed, attempt 1 of 2",
				Commands: cmds("mellifera release a --run "+testRun+" --reason released", startA0, briefA)},
		},
		{
			name:  "claimed",
			setup: func(t *testing.T, repo string, p *graph.Plan) { startA(t, repo, p, "src/new.txt") },
			task:  "a",
			want: &Action{Task: "a", Do: DoLand, Why: "running, attempt 1 of 2: land once its subagent says it's finished",
				Commands: cmds("mellifera land a --run " + testRun)},
		},
		{
			name:  "outside area",
			setup: func(t *testing.T, repo string, p *graph.Plan) { landDep(t, repo, p, "lib/new.txt") },
			task:  "a",
			want: &Action{Task: "a", Do: DoWidenArea,
				Why:      "outside-area, attempt 1 of 2: edit the draft to widen a's area, then approve with Eli's yes",
				Commands: cmds("mellifera approve --run "+testRun+" --by NAME", startA0, briefA)},
		},
		{
			name:  "out of credits",
			setup: func(t *testing.T, repo string, p *graph.Plan) { releaseA(t, repo, p, ErrorTypeOutOfCredits) },
			task:  "a",
			want: &Action{Task: "a", Do: DoSwitchProvider,
				Why:      "out-of-credits, attempt 1 of 2: set MELLIFERA_PROVIDER and MELLIFERA_MODEL to another provider first",
				Commands: cmds(startA0, briefA)},
		},
		{
			name:   "check failed",
			checks: []string{"false"},
			setup:  func(t *testing.T, repo string, p *graph.Plan) { landDep(t, repo, p, "src/new.txt") },
			task:   "a",
			want:   &Action{Task: "a", Do: DoRetry, Why: "check-failed, attempt 1 of 2", Commands: cmds(startA0, briefA)},
		},
		{
			name:  "agent failed",
			setup: func(t *testing.T, repo string, p *graph.Plan) { releaseA(t, repo, p, ErrorTypeAgentFailed) },
			task:  "a",
			want:  &Action{Task: "a", Do: DoRetry, Why: "agent-failed, attempt 1 of 2", Commands: cmds(startA0, briefA)},
		},
		{
			name:  "not started",
			setup: func(t *testing.T, repo string, p *graph.Plan) {},
			task:  "a",
			want:  &Action{Task: "a", Do: DoStart, Why: "not started", Commands: cmds(startA0, briefA)},
		},
		{
			name:  "released by hand",
			setup: func(t *testing.T, repo string, p *graph.Plan) { releaseA(t, repo, p, ErrorTypeReleased) },
			task:  "a",
			want:  &Action{Task: "a", Do: DoStart, Why: "released, attempt 1 of 2", Commands: cmds(startA0, briefA)},
		},
		{
			name:  "blocked by",
			setup: func(t *testing.T, repo string, p *graph.Plan) { releaseA(t, repo, p, ErrorTypeBlockedBy) },
			task:  "a",
			want:  &Action{Task: "a", Do: DoStart, Why: "blocked-by, attempt 1 of 2", Commands: cmds(startA0, briefA)},
		},
		{
			name:  "waiting on a dependency",
			setup: func(t *testing.T, repo string, p *graph.Plan) { startA(t, repo, p, "src/new.txt") },
			task:  "b",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			p := actionsPlan(t, tt.checks...)
			tt.setup(t, repo, p)
			if tt.changed {
				changed := *p
				changed.Tasks = append([]graph.Planned(nil), p.Tasks...)
				for i := range changed.Tasks {
					if changed.Tasks[i].ID == "a" {
						changed.Tasks[i].Fingerprint = "tk_000000000000"
					}
				}
				p = &changed
			}
			n, err := NextActions(repo, testRun, p)
			if err != nil {
				t.Fatal(err)
			}
			got := n.Actions
			var mine *Action
			for i := range got {
				if got[i].Task == tt.task {
					mine = &got[i]
				}
			}
			if !reflect.DeepEqual(mine, tt.want) {
				t.Fatalf("%s's action = %+v, want %+v\nall: %+v", tt.task, mine, tt.want, got)
			}
		})
	}
}

// A crashed attempt uses up an attempt, as agent-failed does: one crash
// leaves a retry, and two leave a failed task that next gives up on.
func TestCrashedUsesAttempt(t *testing.T) {
	needGit(t)
	tests := []struct {
		name    string
		crashes int
		status  graph.TaskStatus
		want    *Action
	}{
		{
			name:    "one crash leaves a retry",
			crashes: 1,
			status:  graph.StatusPending,
			want:    &Action{Task: "a", Do: DoRetry, Why: "crashed, attempt 1 of 2", Commands: cmds(startA0, briefA)},
		},
		{
			name:    "two crashes leave no attempts",
			crashes: 2,
			status:  graph.StatusFailed,
			want:    &Action{Task: "a", Do: DoGiveUp, Why: "crashed, attempt 2 of 2, no attempts left"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			p := actionsPlan(t)
			for range tt.crashes {
				crashA(t, repo, p)
			}
			st, _, err := Statuses(repo, testRun, p)
			if err != nil {
				t.Fatal(err)
			}
			if st["a"] != tt.status {
				t.Errorf("a's status = %v, want %v", st["a"], tt.status)
			}
			n, err := NextActions(repo, testRun, p)
			if err != nil {
				t.Fatal(err)
			}
			got := n.Actions
			var mine *Action
			for i := range got {
				if got[i].Task == "a" {
					mine = &got[i]
				}
			}
			if !reflect.DeepEqual(mine, tt.want) {
				t.Fatalf("a's action = %+v, want %+v\nall: %+v", mine, tt.want, got)
			}
		})
	}
}

// Actions are listed in the tasks' priority order, and a task whose area a
// more important one takes this round waits.
func TestNextActionsOrder(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t,
		graph.Task{ID: "x", Area: []string{"doc"}},
		graph.Task{ID: "y", Area: []string{"src"}},
		graph.Task{ID: "z", Area: []string{"src/deep"}, DependsOn: []string{"x"}},
		graph.Task{ID: "w", Area: []string{"src/a.txt"}},
	)
	n, err := NextActions(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	got := n.Actions
	prio := map[string]int{}
	for _, t := range p.Tasks {
		prio[t.ID] = t.Priority
	}
	var ids []string
	for i, a := range got {
		ids = append(ids, a.Task)
		if i > 0 && prio[got[i-1].Task] > prio[a.Task] {
			t.Fatalf("actions %v not in priority order %v", ids, prio)
		}
	}
	ready, _, _, _, err := Evaluate(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids, ready) {
		t.Fatalf("actions for %v, want the ready tasks %v", ids, ready)
	}
}

// One next reads each task once, so its statuses, claims and actions agree
// even when a task changes while it reads: here a release slips in right
// after the first read of a, and all three still say a is running.
func TestNextActionsOneRead(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	reads := 0
	afterReadTask = func(string) {
		if reads++; reads == 1 {
			if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeOutOfCredits, "", false); err != nil {
				t.Fatal(err)
			}
		}
	}
	defer func() { afterReadTask = nil }()
	n, err := NextActions(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	st, claims, acts := n.Statuses, n.Claims, n.Actions
	if reads != 1 {
		t.Errorf("a was read %d times, want once", reads)
	}
	if st["a"] != graph.StatusRunning || len(claims) != 1 || len(acts) != 1 || acts[0].Do != DoLand {
		t.Errorf("status %v, claims %+v, actions %+v: want running, its claim, land", st["a"], claims, acts)
	}
}
