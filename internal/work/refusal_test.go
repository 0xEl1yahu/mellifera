package work

import (
	"errors"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

func TestRefusalsRecorded(t *testing.T) {
	needGit(t)
	task := func() *graph.Plan {
		return landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	}
	deps := func() *graph.Plan {
		return landPlan(t,
			graph.Task{ID: "a", Area: []string{"src"}},
			graph.Task{ID: "b", Area: []string{"lib"}, DependsOn: []string{"a"}},
		)
	}
	// started makes B hold a, with some work to land.
	started := func(t *testing.T, repo string, p *graph.Plan) string {
		wt, err := StartAs(repo, testRun, p, "a", who("B"))
		if err != nil {
			t.Fatal(err)
		}
		write(t, wt, "src/new.txt", "new\n")
		return wt
	}
	tests := []struct {
		name  string
		plan  *graph.Plan
		setup func(t *testing.T, repo string, p *graph.Plan)
		act   func(repo string, p *graph.Plan) error
		want  error
		typ   ErrorType
		agent string
		named bool // the record names the harness (start knows it, land doesn't)
	}{
		{
			name: "claimed", plan: task(), want: ErrClaimed, typ: ErrorTypeClaimed, agent: "A", named: true,
			setup: func(t *testing.T, repo string, p *graph.Plan) { started(t, repo, p) },
			act: func(repo string, p *graph.Plan) error {
				_, err := StartAs(repo, testRun, p, "a", who("A"))
				return err
			},
		},
		{
			name: "not ready", plan: deps(), want: ErrNotReady, typ: ErrorTypeNotReady, agent: "A", named: true,
			act: func(repo string, p *graph.Plan) error {
				_, err := StartAs(repo, testRun, p, "b", who("A"))
				return err
			},
		},
		{
			name: "start dirty area", plan: task(), want: ErrDirtyArea, typ: ErrorTypeDirtyArea, agent: "A", named: true,
			setup: func(t *testing.T, repo string, p *graph.Plan) { write(t, repo, "src/a.txt", "changed\n") },
			act: func(repo string, p *graph.Plan) error {
				_, err := StartAs(repo, testRun, p, "a", who("A"))
				return err
			},
		},
		{
			name: "no attempts left", plan: task(), want: ErrNoAttemptsLeft, typ: ErrorTypeNoAttemptsLeft, agent: "A", named: true,
			setup: func(t *testing.T, repo string, p *graph.Plan) {
				for i := 0; i < maxAttempts; i++ {
					if _, err := StartAs(repo, testRun, p, "a", who("B")); err != nil {
						t.Fatal(err)
					}
					if err := Release(repo, testRun, p, "a", who("B"), ErrorTypeAgentFailed, "broke", false); err != nil {
						t.Fatal(err)
					}
				}
			},
			act: func(repo string, p *graph.Plan) error {
				_, err := StartAs(repo, testRun, p, "a", who("A"))
				return err
			},
		},
		{
			name: "not holder", plan: task(), want: ErrNotHolder, typ: ErrorTypeNotHolder, agent: "A",
			setup: func(t *testing.T, repo string, p *graph.Plan) { started(t, repo, p) },
			act:   func(repo string, p *graph.Plan) error { return Land(repo, testRun, p, "a", "A") },
		},
		{
			name: "already landed", plan: task(), want: ErrAlreadyLanded, typ: ErrorTypeAlreadyLanded, agent: "B",
			setup: func(t *testing.T, repo string, p *graph.Plan) {
				started(t, repo, p)
				if err := Land(repo, testRun, p, "a", "B"); err != nil {
					t.Fatal(err)
				}
			},
			act: func(repo string, p *graph.Plan) error { return Land(repo, testRun, p, "a", "B") },
		},
		{
			name: "plan changed", plan: task(), want: ErrPlanChanged, typ: ErrorTypePlanChanged, agent: "B",
			setup: func(t *testing.T, repo string, p *graph.Plan) { started(t, repo, p) },
			act: func(repo string, p *graph.Plan) error {
				changed := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"true", "true"}})
				return Land(repo, testRun, changed, "a", "B")
			},
		},
		{
			name: "land dirty area", plan: task(), want: ErrDirtyArea, typ: ErrorTypeDirtyArea, agent: "B",
			setup: func(t *testing.T, repo string, p *graph.Plan) {
				started(t, repo, p)
				write(t, repo, "src/a.txt", "changed\n")
			},
			act: func(repo string, p *graph.Plan) error { return Land(repo, testRun, p, "a", "B") },
		},
		{
			name: "wrong branch", plan: task(), want: ErrWrongBranch, typ: ErrorTypeWrongBranch, agent: "B",
			setup: func(t *testing.T, repo string, p *graph.Plan) {
				wt := started(t, repo, p)
				if _, err := Git(wt, "checkout", "-q", "--detach"); err != nil {
					t.Fatal(err)
				}
			},
			act: func(repo string, p *graph.Plan) error { return Land(repo, testRun, p, "a", "B") },
		},
		{
			name: "land running", plan: task(), want: ErrLandRunning, typ: ErrorTypeLandRunning, agent: "B",
			setup: func(t *testing.T, repo string, p *graph.Plan) {
				started(t, repo, p)
				empty, err := Git(repo, "mktree")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := Git(repo, "update-ref", "refs/mellifera-landing/"+testRun+"/"+hexID("a"), empty, ""); err != nil {
					t.Fatal(err)
				}
			},
			act: func(repo string, p *graph.Plan) error { return Land(repo, testRun, p, "a", "B") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			if tt.setup != nil {
				tt.setup(t, repo, tt.plan)
			}
			before, err := ReadLog(repo, testRun)
			if err != nil {
				t.Fatal(err)
			}
			if err := tt.act(repo, tt.plan); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			log, err := ReadLog(repo, testRun)
			if err != nil {
				t.Fatal(err)
			}
			if len(log) != len(before)+1 {
				t.Fatalf("log has %d records, want %d: %+v", len(log), len(before)+1, log)
			}
			r := log[len(log)-1]
			span := "a" // the task refused; "b" for not ready
			if tt.typ == ErrorTypeNotReady {
				span = "b"
			}
			if r.SeverityNumber != SeverityWarn || r.SeverityText != "WARN" {
				t.Fatalf("severity = %d %s, want WARN", r.SeverityNumber, r.SeverityText)
			}
			if r.TraceID != TraceID(testRun) || r.SpanID != TaskSpanID(span) {
				t.Fatalf("ids = %s %s", r.TraceID, r.SpanID)
			}
			if got := r.Attributes["error.type"]; got != string(tt.typ) {
				t.Fatalf("error.type = %q, want %q", got, tt.typ)
			}
			if got := r.Attributes["gen_ai.agent.id"]; got != tt.agent {
				t.Fatalf("gen_ai.agent.id = %q, want %q", got, tt.agent)
			}
			name, has := r.Attributes["gen_ai.agent.name"]
			if has != tt.named || (has && name != "claude-code") {
				t.Fatalf("gen_ai.agent.name = %q (present %v), want present %v", name, has, tt.named)
			}
			if r.Body == "" {
				t.Fatal("empty body")
			}
		})
	}
}

func TestRefusalNotLoggedForUsageErrors(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if _, err := StartAs(repo, testRun, p, "zzz", who("A")); !errors.Is(err, ErrUnknownTask) {
		t.Fatalf("err = %v", err)
	}
	if err := Land(repo, testRun, p, "a", "A"); !errors.Is(err, ErrNotClaimed) {
		t.Fatalf("err = %v", err)
	}
	if log, err := ReadLog(repo, testRun); err != nil || len(log) != 0 {
		t.Fatalf("log = %+v, %v", log, err)
	}
}

func TestLandFailureResult(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"exit 3"}})
	wt, err := StartAs(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	if err := Land(repo, testRun, p, "a", "A"); !errors.Is(err, ErrCheckFailed) {
		t.Fatalf("err = %v, want check failed", err)
	}
	e := lastEvent(t, repo, p, "a")
	if e.State != StateFailed || e.Result != ResultFailure || e.ErrorType != ErrorTypeCheckFailed ||
		e.Reason != string(ErrorTypeCheckFailed) {
		t.Fatalf("event = %+v, want failed, failure, check-failed", e)
	}
	if !ValidResult(e.Result, e.ErrorType) {
		t.Fatalf("%s with %s isn't a valid result", e.Result, e.ErrorType)
	}
}
