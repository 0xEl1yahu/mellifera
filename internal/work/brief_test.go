package work

import (
	"errors"
	"reflect"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

func briefPlan(t *testing.T) *graph.Plan {
	t.Helper()
	return landPlan(t,
		graph.Task{ID: "a", Area: []string{"src"}, Creates: []string{"src/a.txt", "src/b.txt"}},
		graph.Task{ID: "b", DependsOn: []string{"a"}, Area: []string{"src", "docs"}, DoneWhen: []string{"go vet ./...", "true"}},
	)
}

// landA records task a as landed, so b can start.
func landA(t *testing.T, repo string, p *graph.Plan) {
	t.Helper()
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	h, err := History(repo, testRun, "a")
	if err != nil {
		t.Fatal(err)
	}
	e := h[len(h)-1]
	e.State = StateLanded
	if err := Record(repo, testRun, "A", e); err != nil {
		t.Fatal(err)
	}
}

// A claimed task's brief holds its plan fields, its claim's place and what
// each dependency creates.
func TestBrief(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := briefPlan(t)
	landA(t, repo, p)
	wt, err := Start(repo, testRun, p, "b", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	h, err := History(repo, testRun, "b")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Brief(repo, testRun, p, "b")
	if err != nil {
		t.Fatal(err)
	}
	want := &TaskBrief{
		Task: "b", Title: "b", Attempt: 1, Instructions: "Do it",
		Area: []string{"src", "docs"}, Worktree: wt, Branch: h[0].Branch,
		DoneWhen:     []string{"go vet ./...", "true"},
		Dependencies: []DependencyBrief{{Task: "a", Creates: []string{"src/a.txt", "src/b.txt"}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

// A task with nothing to depend on has no dependencies, never nil lists.
func TestBriefNoDependencies(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := briefPlan(t)
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	got, err := Brief(repo, testRun, p, "a")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Dependencies) != 0 || got.Previous != nil {
		t.Errorf("dependencies %v, previous %v; want none", got.Dependencies, got.Previous)
	}
}

// Only a task that is claimed right now has a brief.
func TestBriefRefusals(t *testing.T) {
	needGit(t)
	tests := []struct {
		name  string
		setup func(t *testing.T, repo string, p *graph.Plan)
		id    string
		want  error
	}{
		{"never started", func(*testing.T, string, *graph.Plan) {}, "a", ErrNotClaimed},
		{"released", func(t *testing.T, repo string, p *graph.Plan) {
			if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
				t.Fatal(err)
			}
			if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeAgentFailed, "x", false); err != nil {
				t.Fatal(err)
			}
		}, "a", ErrNotClaimed},
		{"not in the plan", func(*testing.T, string, *graph.Plan) {}, "zzz", ErrUnknownTask},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			p := briefPlan(t)
			tt.setup(t, repo, p)
			if _, err := Brief(repo, testRun, p, tt.id); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

// On a retry the brief carries how the attempt before it ended.
func TestBriefPrevious(t *testing.T) {
	needGit(t)
	tests := []struct {
		name string
		end  func(t *testing.T, repo string, p *graph.Plan)
		want *PreviousAttempt
	}{
		{"agent failed", func(t *testing.T, repo string, p *graph.Plan) {
			if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeAgentFailed, "stopped midway", false); err != nil {
				t.Fatal(err)
			}
		}, &PreviousAttempt{Attempt: 1, ErrorType: ErrorTypeAgentFailed, Error: "stopped midway"}},
		{"land failed", func(t *testing.T, repo string, p *graph.Plan) {
			h, err := History(repo, testRun, "a")
			if err != nil {
				t.Fatal(err)
			}
			e := h[len(h)-1]
			e.State, e.Reason, e.Error = StateFailed, "check failed", "go test ./...\nFAIL"
			if err := Record(repo, testRun, "A", e); err != nil {
				t.Fatal(err)
			}
		}, &PreviousAttempt{Attempt: 1, ErrorType: ErrorTypeCheckFailed, Error: "go test ./...\nFAIL"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			p := briefPlan(t)
			if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
				t.Fatal(err)
			}
			tt.end(t, repo, p)
			if _, err := Start(repo, testRun, p, "a", who("B")); err != nil {
				t.Fatal(err)
			}
			got, err := Brief(repo, testRun, p, "a")
			if err != nil {
				t.Fatal(err)
			}
			if got.Attempt != 2 || !reflect.DeepEqual(got.Previous, tt.want) {
				t.Errorf("attempt %d, previous %+v; want 2, %+v", got.Attempt, got.Previous, tt.want)
			}
		})
	}
}

// previous is only on a retry (docs/SPEC.md, brief): a restart of the same
// attempt, after out-of-credits or a release by hand, has none of its own,
// and a retry names the attempt before it, not the restart in between.
func TestBriefPreviousOnlyOnRetry(t *testing.T) {
	needGit(t)
	agentFailed := &PreviousAttempt{Attempt: 1, ErrorType: ErrorTypeAgentFailed, Error: "stopped"}
	tests := []struct {
		name        string
		ends        []ErrorType // how each attempt so far ended, in order
		wantAttempt int
		want        *PreviousAttempt
	}{
		{"restart after out of credits", []ErrorType{ErrorTypeOutOfCredits}, 1, nil},
		{"restart after a release by hand", []ErrorType{ErrorTypeReleased}, 1, nil},
		{"retry", []ErrorType{ErrorTypeAgentFailed}, 2, agentFailed},
		{"retry restarted after out of credits",
			[]ErrorType{ErrorTypeAgentFailed, ErrorTypeOutOfCredits}, 2, agentFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			p := briefPlan(t)
			for _, end := range tt.ends {
				if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
					t.Fatal(err)
				}
				text := ""
				if end == ErrorTypeAgentFailed {
					text = "stopped"
				}
				if err := Release(repo, testRun, p, "a", who("A"), end, text, false); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
				t.Fatal(err)
			}
			got, err := Brief(repo, testRun, p, "a")
			if err != nil {
				t.Fatal(err)
			}
			if got.Attempt != tt.wantAttempt || !reflect.DeepEqual(got.Previous, tt.want) {
				t.Errorf("attempt %d, previous %+v; want %d, %+v", got.Attempt, got.Previous, tt.wantAttempt, tt.want)
			}
		})
	}
}

// A later claim of a task is told where the claim before it left its work,
// which its own new worktree doesn't have: the worktree while it's on disk,
// and the branch's commit while the branch holds work the run's lacks.
func TestBriefEarlierWork(t *testing.T) {
	needGit(t)
	tests := []struct {
		name    string
		end     func(t *testing.T, repo, wt string, p *graph.Plan) // ends the first claim
		hasWT   bool
		hasTip  bool
		noClaim bool // no second claim: the first one's brief
	}{
		{name: "first claim", noClaim: true},
		{name: "retry after a failed land", end: func(t *testing.T, repo, wt string, p *graph.Plan) {
			write(t, wt, "src/new.txt", "new\n")
			if err := Land(repo, testRun, p, "a", who("A")); !errors.Is(err, ErrCheckFailed) {
				t.Fatalf("land: err = %v, want ErrCheckFailed", err)
			}
		}, hasWT: true, hasTip: true},
		// release removes the worktree and keeps the branch.
		{name: "restart after a release, work committed", end: func(t *testing.T, repo, wt string, p *graph.Plan) {
			commitWork(t, wt, "src/new.txt", "new\n")
			if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeReleased, "", false); err != nil {
				t.Fatal(err)
			}
		}, hasTip: true},
		{name: "restart after a release, nothing committed", end: func(t *testing.T, repo, wt string, p *graph.Plan) {
			if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeReleased, "", false); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "earlier work removed", end: func(t *testing.T, repo, wt string, p *graph.Plan) {
			write(t, wt, "src/new.txt", "new\n")
			if err := Land(repo, testRun, p, "a", who("A")); !errors.Is(err, ErrCheckFailed) {
				t.Fatalf("land: err = %v, want ErrCheckFailed", err)
			}
			branch := lastEvent(t, repo, p, "a").Branch
			if _, err := Git(repo, "worktree", "remove", "--force", wt); err != nil {
				t.Fatal(err)
			}
			if _, err := Git(repo, "branch", "-D", branch); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"false"}})
			wt, err := Start(repo, testRun, p, "a", who("A"))
			if err != nil {
				t.Fatal(err)
			}
			first := lastEvent(t, repo, p, "a").Branch
			if !tt.noClaim {
				tt.end(t, repo, wt, p)
				if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
					t.Fatal(err)
				}
			}
			got, err := Brief(repo, testRun, p, "a")
			if err != nil {
				t.Fatal(err)
			}
			var want *EarlierWork
			if tt.hasWT || tt.hasTip {
				want = &EarlierWork{}
			}
			if tt.hasWT {
				want.Worktree = wt
			}
			if tt.hasTip {
				want.Branch, want.Commit = first, revParse(t, repo, "refs/heads/"+first)
			}
			if !reflect.DeepEqual(got.EarlierWork, want) {
				t.Errorf("earlier work = %+v, want %+v", got.EarlierWork, want)
			}
		})
	}
}
