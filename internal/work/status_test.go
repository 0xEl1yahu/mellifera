package work

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

func TestClaimReadsBatch(t *testing.T) {
	needGit(t)
	for _, tc := range []struct {
		name string
		read func(string, *graph.Plan) error
	}{
		{"status", func(repo string, p *graph.Plan) error {
			_, _, err := Statuses(repo, testRun, p)
			return err
		}},
		{"start", func(repo string, p *graph.Plan) error {
			_, err := Start(repo, testRun, p, p.Tasks[0].ID, who("A"))
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			countRefs := func(size int) int {
				t.Helper()
				repo := commitRepo(t)
				p := &graph.Plan{Tasks: make([]graph.Planned, size)}
				for i := range p.Tasks {
					p.Tasks[i].ID = fmt.Sprintf("T%d", i)
					p.Tasks[i].Area = []string{fmt.Sprintf("src%d", i)}
				}
				trace := filepath.Join(t.TempDir(), "git.jsonl")
				t.Setenv("GIT_TRACE2_EVENT", trace)
				if err := tc.read(repo, p); err != nil {
					t.Fatal(err)
				}
				raw, err := os.ReadFile(trace)
				if err != nil {
					t.Fatal(err)
				}
				count := 0
				for line := range strings.SplitSeq(strings.TrimSpace(string(raw)), "\n") {
					var e struct {
						Event string
						Argv  []string
					}
					if err := json.Unmarshal([]byte(line), &e); err != nil {
						t.Fatal(err)
					}
					if e.Event == "start" {
						for _, arg := range e.Argv {
							if arg == "for-each-ref" {
								count++
							}
						}
					}
				}
				return count
			}
			small, large := countRefs(5), countRefs(500)
			if small == 0 || large != small {
				t.Fatalf("ref subprocesses grew with untouched plan size: 5 tasks = %d, 500 tasks = %d", small, large)
			}
		})
	}
}

func TestReadRunMixedClaimRefs(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	tasks := []string{"absent", "z", "broken", "a", "blob", "ended"}
	var p graph.Plan
	for _, id := range tasks {
		p.Tasks = append(p.Tasks, graph.Planned{Task: graph.Task{ID: id}})
	}
	for _, id := range []string{"z", "a", "ended"} {
		if err := Claim(repo, testRun, claimed(id, "A")); err != nil {
			t.Fatal(err)
		}
	}
	if err := Record(repo, testRun, "A", Event{Task: "ended", State: StateLanded}); err != nil {
		t.Fatal(err)
	}
	WriteRaw(t, repo, claimRef(testRun, "broken"), RawCommit{Msg: "{oops", Time: time.Unix(1, 0)})
	PointRef(t, repo, claimRef(testRun, "blob"), "not a commit")
	st, claims, chains, err := readRun(repo, testRun, &p)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]graph.TaskStatus{"z": graph.StatusRunning, "a": graph.StatusRunning, "ended": graph.StatusPassed}
	if !reflect.DeepEqual(st, want) || len(claims) != 2 || claims[0].Task != "z" || claims[1].Task != "a" {
		t.Fatalf("status = %v, claims = %+v; want %v, claims z then a", st, claims, want)
	}
	for _, id := range tasks {
		one, err := readTask(repo, id, claimRef(testRun, id))
		if err != nil || !reflect.DeepEqual(chains[id], one) {
			t.Errorf("batched %s = %+v; one at a time = %+v, %v", id, chains[id], one, err)
		}
	}
}

func TestStatuses(t *testing.T) {
	needGit(t)
	failLand := func(t *testing.T, repo string, p *graph.Plan, a string) {
		t.Helper()
		if err := Land(repo, testRun, p, "a", who(a)); !errors.Is(err, ErrCheckFailed) {
			t.Fatalf("land: err = %v, want ErrCheckFailed", err)
		}
	}
	tests := []struct {
		name   string
		steps  func(t *testing.T, repo string, p *graph.Plan)
		want   graph.TaskStatus
		claims []ClaimInfo // the claims of a, with Worktree left out
	}{
		{name: "no records", steps: func(*testing.T, string, *graph.Plan) {}, want: graph.StatusPending},
		{
			name: "claimed",
			steps: func(t *testing.T, repo string, p *graph.Plan) {
				w := Who{Agent: "A", Harness: "claude-code", Worker: "w1", Provider: "p", Model: "m"}
				if _, err := Start(repo, testRun, p, "a", w); err != nil {
					t.Fatal(err)
				}
			},
			want:   graph.StatusRunning,
			claims: []ClaimInfo{{Task: "a", Agent: "A", Harness: "claude-code", Worker: "w1", Attempt: 1}},
		},
		{
			name: "landed",
			steps: func(t *testing.T, repo string, p *graph.Plan) {
				wt, err := Start(repo, testRun, p, "a", who("A"))
				if err != nil {
					t.Fatal(err)
				}
				commitWork(t, wt, "src/new.txt", "new\n")
				if err := Land(repo, testRun, p, "a", who("A")); err != nil {
					t.Fatal(err)
				}
			},
			want: graph.StatusPassed,
		},
		{
			name: "failed with attempts left",
			steps: func(t *testing.T, repo string, p *graph.Plan) {
				wt, err := Start(repo, testRun, p, "a", who("A"))
				if err != nil {
					t.Fatal(err)
				}
				write(t, wt, "src/other.txt", "not it\n")
				failLand(t, repo, p, "A")
			},
			want: graph.StatusPending,
		},
		{
			name: "failed twice",
			steps: func(t *testing.T, repo string, p *graph.Plan) {
				for _, a := range []string{"A", "B"} {
					wt, err := Start(repo, testRun, p, "a", who(a))
					if err != nil {
						t.Fatal(err)
					}
					write(t, wt, "src/other.txt", "not it\n")
					failLand(t, repo, p, a)
				}
			},
			want: graph.StatusFailed,
		},
		{
			name: "released out of credits, twice",
			steps: func(t *testing.T, repo string, p *graph.Plan) {
				for i := 0; i < 3; i++ {
					if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
						t.Fatal(err)
					}
					err := Release(repo, testRun, p, "a", who("A"), ErrorTypeOutOfCredits, "429", false)
					if err != nil {
						t.Fatal(err)
					}
				}
			},
			want: graph.StatusPending, // out of credits uses no attempt
		},
		{
			name: "agent failed twice",
			steps: func(t *testing.T, repo string, p *graph.Plan) {
				for _, a := range []string{"A", "B"} {
					if _, err := Start(repo, testRun, p, "a", who(a)); err != nil {
						t.Fatal(err)
					}
					if err := Release(repo, testRun, p, "a", who(a), ErrorTypeAgentFailed, "stopped", false); err != nil {
						t.Fatal(err)
					}
				}
			},
			want: graph.StatusFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			// a's check passes only once src/new.txt exists.
			p := landPlan(t,
				graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"test -f src/new.txt"}},
				graph.Task{ID: "b", Area: []string{"docs"}})
			tt.steps(t, repo, p)
			st, claims, err := Statuses(repo, testRun, p)
			if err != nil {
				t.Fatal(err)
			}
			if got := st["a"]; got != tt.want {
				t.Errorf("status of a = %v, want %v", got, tt.want)
			}
			if _, ok := st["b"]; ok {
				t.Errorf("b has no records but is in the map: %v", st)
			}
			if _, ok := st["a"]; ok == (tt.want == graph.StatusPending) {
				t.Errorf("a is in the map = %v, but its status is %v", ok, tt.want)
			}
			if len(claims) != len(tt.claims) {
				t.Fatalf("claims = %+v, want %+v", claims, tt.claims)
			}
			for i, c := range claims {
				if c.Worktree == "" {
					t.Errorf("claim %+v has no worktree", c)
				}
				c.Worktree = ""
				if c != tt.claims[i] {
					t.Errorf("claim = %+v, want %+v", c, tt.claims[i])
				}
			}
		})
	}
}

func TestRunLog(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t,
		graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"test -f src/new.txt"}},
		graph.Task{ID: "b", Area: []string{"docs"}, DependsOn: []string{"a"}})

	first := Who{Agent: "A", Harness: "claude-code", Worker: "a-haiku", Provider: "anthropic", Model: "claude-haiku"}
	second := Who{Agent: "B", Harness: "codex", Provider: "openai", Model: "gpt-6"}

	// Attempt 1 runs out of credits, is claimed again as the same attempt,
	// and fails its check. Attempt 2 lands.
	wt1, err := Start(repo, testRun, p, "a", first)
	if err != nil {
		t.Fatal(err)
	}
	if err := Release(repo, testRun, p, "a", first, ErrorTypeOutOfCredits, "429", false); err != nil {
		t.Fatal(err)
	}
	wt1b, err := Start(repo, testRun, p, "a", first)
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt1b, "src/other.txt", "not it\n")
	if err := Land(repo, testRun, p, "a", who("A")); !errors.Is(err, ErrCheckFailed) {
		t.Fatalf("land: err = %v, want ErrCheckFailed", err)
	}
	// A refusal: b can't start before a has landed. start logs it.
	if _, err := Start(repo, testRun, p, "b", second); !errors.Is(err, ErrNotReady) {
		t.Fatalf("start b: err = %v, want ErrNotReady", err)
	}
	wt2, err := Start(repo, testRun, p, "a", second)
	if err != nil {
		t.Fatal(err)
	}
	commitWork(t, wt2, "src/new.txt", "new\n")
	if err := Land(repo, testRun, p, "a", who("B")); err != nil {
		t.Fatal(err)
	}

	l, err := RunLog(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	if l.Run != testRun || len(l.Tasks) != 2 || l.Tasks[0].Task != "a" || l.Tasks[1].Task != "b" {
		t.Fatalf("log = %+v", l)
	}
	if len(l.Tasks[1].Attempts) != 0 {
		t.Errorf("b was never started, but has attempts: %+v", l.Tasks[1].Attempts)
	}
	got := l.Tasks[0].Attempts
	if len(got) != 3 {
		t.Fatalf("a's attempts = %+v, want 3", got)
	}
	br := "mellifera-work/" + testRun + "/" + hexID("a")
	want := []Attempt{
		{Number: 1, Agent: "A", Harness: "claude-code", Worker: "a-haiku", Provider: "anthropic", Model: "claude-haiku",
			Worktree: wt1, Branch: br, Result: ResultError, ErrorType: ErrorTypeOutOfCredits, Error: "429"},
		{Number: 1, Agent: "A", Harness: "claude-code", Worker: "a-haiku", Provider: "anthropic", Model: "claude-haiku",
			Worktree: wt1b, Branch: br + "-2", PreviousBranch: br, Result: ResultFailure, ErrorType: ErrorTypeCheckFailed},
		{Number: 2, Agent: "B", Harness: "codex", Provider: "openai", Model: "gpt-6",
			Worktree: wt2, Branch: br + "-3", PreviousBranch: br + "-2", Result: ResultSuccess,
			LandedRevision: revParse(t, repo, testRunRef)},
	}
	for i, a := range got {
		if a.Start.IsZero() || a.End.IsZero() || a.End.Before(a.Start) {
			t.Errorf("attempt %d times = %v to %v", i, a.Start, a.End)
		}
		if i == 1 && !strings.Contains(a.Error, "src/new.txt") {
			t.Errorf("the failed check's error = %q, want the command", a.Error)
		}
		a.Start, a.End = time.Time{}, time.Time{}
		a.Steps = nil // TestLandRecordsSteps covers steps
		if i == 1 {
			a.Error = ""
		}
		if !reflect.DeepEqual(a, want[i]) {
			t.Errorf("attempt %d = %+v\nwant %+v", i, a, want[i])
		}
	}

	if len(nonResource(l.Records)) != 1 || nonResource(l.Records)[0].Attributes["error.type"] != string(ErrorTypeNotReady) {
		t.Errorf("records = %+v, want one not-ready refusal", nonResource(l.Records))
	}
	wantTotals := Totals{Landed: 1, NotStarted: 1, Attempts: 3, Refusals: map[ErrorType]int{ErrorTypeNotReady: 1}}
	if l.Totals.Landed != 1 || l.Totals.Failed != 0 || l.Totals.Running != 0 || l.Totals.NotStarted != 1 ||
		l.Totals.Attempts != 3 || len(l.Totals.Refusals) != 1 || l.Totals.Refusals[ErrorTypeNotReady] != 1 {
		t.Errorf("totals = %+v, want %+v", l.Totals, wantTotals)
	}
}

// Totals count refusals only: a WARN cleanup-failed record isn't one.
func TestTotalsCountRefusalsOnly(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	for _, typ := range []ErrorType{ErrorTypeClaimed, ErrorTypeCleanupFailed} {
		if err := AppendLog(repo, testRun, LogRecord{
			SeverityNumber: SeverityWarn, SeverityText: "WARN", TraceID: TraceID(testRun), SpanID: TaskSpanID("a"),
			Attributes: map[string]string{"error.type": string(typ)}, Body: string(typ),
		}); err != nil {
			t.Fatal(err)
		}
	}
	l, err := RunLog(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	if r := l.Totals.Refusals; len(r) != 1 || r[ErrorTypeClaimed] != 1 {
		t.Errorf("refusals = %v, want only claimed: 1", r)
	}
}

// An approved plan's chain, refs/mellifera/<run>/_plan, isn't a task's
// reference and isn't an orphan.
func TestRunLogSkipsPlanChain(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if _, _, err := approveRaw(repo, testRun, []byte(planJSON("A", "a")), "Eli"); err != nil {
		t.Fatal(err)
	}
	l, err := RunLog(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range l.Anomalies {
		if a.Kind == AnomalyOrphaned {
			t.Errorf("anomaly = %+v, want no orphaned for the plan chain", a)
		}
	}
}

// An approval record has no error.type, and isn't incomplete for it.
func TestApprovalRecordIsComplete(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	rec := ApprovalRecord(testRun, PlanVersion{PlanID: "pl_abc", Version: 1, ApprovedBy: "Eli"})
	if err := AppendLog(repo, testRun, rec); err != nil {
		t.Fatal(err)
	}
	l, err := RunLog(repo, testRun, p)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range l.Anomalies {
		if a.Kind == AnomalyIncomplete {
			t.Errorf("anomaly = %+v, want no incomplete for an approval", a)
		}
	}
}
