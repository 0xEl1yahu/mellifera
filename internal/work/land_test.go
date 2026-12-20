package work

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// landPlan is startPlan, but keeps each task's done_when ("true" if none).
func landPlan(t *testing.T, tasks ...graph.Task) *graph.Plan {
	t.Helper()
	g := graph.Graph{Version: 1, Plan: "Test", Milestones: []graph.Milestone{{ID: "M1", Name: "Thin slice"}}}
	for _, task := range tasks {
		task.Title, task.Instructions, task.Milestone = task.ID, "Do it", "M1"
		task.Effort, task.Intelligence = "S", "low"
		if len(task.DoneWhen) == 0 {
			task.DoneWhen = []string{"true"}
		}
		g.Tasks = append(g.Tasks, task)
	}
	raw, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := graph.Load(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	p, err := Analyze(loaded)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// testRunRef is the run's branch for testRun.
const testRunRef = "refs/heads/mellifera-work/" + testRun + "/run"

func revParse(t *testing.T, repo, ref string) string {
	t.Helper()
	out, err := Git(repo, "rev-parse", "--verify", ref)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// commitToRun commits a file straight onto the run branch, as another land
// would.
func commitToRun(t *testing.T, repo string, p *graph.Plan, name, text string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "side")
	if _, err := Git(repo, "worktree", "add", "--detach", dir, testRunRef); err != nil {
		t.Fatal(err)
	}
	write(t, dir, name, text)
	if _, err := Git(dir, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	if _, err := GitWith(dir, testIdentity, "", "commit", "-q", "-m", "side"); err != nil {
		t.Fatal(err)
	}
	if _, err := Git(repo, "update-ref", testRunRef, revParse(t, dir, "HEAD")); err != nil {
		t.Fatal(err)
	}
	if _, err := Git(repo, "worktree", "remove", "--force", dir); err != nil {
		t.Fatal(err)
	}
}

func lastEvent(t *testing.T, repo string, p *graph.Plan, id string) Event {
	t.Helper()
	h, err := History(repo, testRun, id)
	if err != nil || len(h) == 0 {
		t.Fatalf("history = %+v, %v", h, err)
	}
	return h[len(h)-1]
}

func TestLandClean(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"test -f src/new.txt"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	claim := lastEvent(t, repo, p, "a")
	write(t, wt, "src/new.txt", "new\n")

	if err := Land(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatalf("land: %v", err)
	}
	if got, err := Git(repo, "show", testRunRef+":src/new.txt"); err != nil || got != "new" {
		t.Fatalf("run branch src/new.txt = %q, %v", got, err)
	}
	want := claim
	want.State = StateLanded
	if got := lastEvent(t, repo, p, "a"); got != want {
		t.Fatalf("last event = %+v, want %+v", got, want)
	}
	if _, err := os.Stat(wt); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("worktree still there: %v", err)
	}
	if _, err := Git(repo, "rev-parse", "--verify", "-q", "refs/heads/"+claim.Branch); err == nil {
		t.Fatal("task branch still there")
	}
	if out, _ := Git(repo, "worktree", "list", "--porcelain"); strings.Contains(out, "-land") {
		t.Fatalf("temporary worktree left behind:\n%s", out)
	}
}

func TestLandRefusals(t *testing.T) {
	needGit(t)
	tests := []struct {
		name   string
		task   graph.Task
		setup  func(t *testing.T, repo, wt string, p *graph.Plan)
		want   error
		reason string // "" means nothing is recorded
		check  func(t *testing.T, err error, e Event)
	}{
		{
			name: "outside area", task: graph.Task{ID: "a", Area: []string{"src"}},
			setup: func(t *testing.T, repo, wt string, p *graph.Plan) {
				write(t, wt, "src/ok.txt", "ok\n")
				write(t, wt, "docs/x.txt", "x\n")
			},
			want: ErrOutsideArea, reason: "outside-area",
			check: func(t *testing.T, err error, e Event) {
				var oe *OutsideAreaError
				if !errors.As(err, &oe) || len(oe.Files) != 1 || oe.Files[0] != "docs/x.txt" {
					t.Fatalf("err = %#v, want docs/x.txt", err)
				}
				if !strings.Contains(e.Error, "docs/x.txt") {
					t.Fatalf("recorded error %q doesn't name the file", e.Error)
				}
			},
		},
		{
			name: "conflict", task: graph.Task{ID: "a", Area: []string{"src"}},
			setup: func(t *testing.T, repo, wt string, p *graph.Plan) {
				write(t, wt, "src/a.txt", "mine\n")
				commitToRun(t, repo, p, "src/a.txt", "theirs\n")
			},
			want: ErrConflict, reason: "conflict",
			check: func(t *testing.T, err error, e Event) {
				var ce *ConflictError
				if !errors.As(err, &ce) || len(ce.Files) != 1 || ce.Files[0] != "src/a.txt" {
					t.Fatalf("err = %#v, want src/a.txt", err)
				}
				if !strings.Contains(e.Error, "src/a.txt") {
					t.Fatalf("recorded error %q doesn't name the file", e.Error)
				}
			},
		},
		{
			name: "check failed",
			task: graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"true", "echo boom; exit 3"}},
			setup: func(t *testing.T, repo, wt string, p *graph.Plan) {
				write(t, wt, "src/new.txt", "new\n")
			},
			want: ErrCheckFailed, reason: "check-failed",
			check: func(t *testing.T, err error, e Event) {
				var fe *CheckFailedError
				if !errors.As(err, &fe) || fe.Command != "echo boom; exit 3" || fe.ExitCode != 3 || fe.Output != "boom\n" {
					t.Fatalf("err = %#v", err)
				}
				for _, part := range []string{"echo boom; exit 3", "3", "boom"} {
					if !strings.Contains(e.Error, part) {
						t.Fatalf("recorded error %q is missing %q", e.Error, part)
					}
				}
			},
		},
		{
			name: "not the holder", task: graph.Task{ID: "a", Area: []string{"src"}},
			setup: func(t *testing.T, repo, wt string, p *graph.Plan) {
				write(t, wt, "src/new.txt", "new\n")
			},
			want: ErrNotHolder,
		},
		{
			name: "dirty main folder in the area", task: graph.Task{ID: "a", Area: []string{"src"}},
			setup: func(t *testing.T, repo, wt string, p *graph.Plan) {
				write(t, wt, "src/new.txt", "new\n")
				write(t, repo, "src/a.txt", "changed\n")
			},
			want: ErrDirtyArea,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			p := landPlan(t, tt.task)
			wt, err := Start(repo, testRun, p, "a", who("A"))
			if err != nil {
				t.Fatal(err)
			}
			claim := lastEvent(t, repo, p, "a")
			tt.setup(t, repo, wt, p)
			before := revParse(t, repo, testRunRef)

			agent := "A"
			if tt.want == ErrNotHolder {
				agent = "B"
			}
			err = Land(repo, testRun, p, "a", who(agent))
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if after := revParse(t, repo, testRunRef); after != before {
				t.Fatal("a refusal moved the run branch")
			}
			if _, err := os.Stat(wt); err != nil {
				t.Fatalf("a refusal removed the worktree: %v", err)
			}
			if _, err := Git(repo, "rev-parse", "--verify", "refs/heads/"+claim.Branch); err != nil {
				t.Fatalf("a refusal removed the task branch: %v", err)
			}
			if out, _ := Git(repo, "worktree", "list", "--porcelain"); strings.Contains(out, "-land") {
				t.Fatalf("temporary worktree left behind:\n%s", out)
			}
			e := lastEvent(t, repo, p, "a")
			if tt.reason == "" {
				if e != claim {
					t.Fatalf("recorded %+v, want nothing new", e)
				}
				return
			}
			want := claim
			want.State, want.Reason, want.Error = StateFailed, tt.reason, e.Error
			want.Result, want.ErrorType = ResultFailure, ErrorType(tt.reason)
			if e != want || e.Error == "" {
				t.Fatalf("last event = %+v, want %+v with an error", e, want)
			}
			if tt.check != nil {
				tt.check(t, err, e)
			}
		})
	}
}

func TestLandNotClaimed(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if err := Land(repo, testRun, p, "a", who("A")); !errors.Is(err, ErrNotClaimed) {
		t.Fatalf("err = %v, want ErrNotClaimed", err)
	}
	if err := Land(repo, testRun, p, "zzz", who("A")); !errors.Is(err, ErrUnknownTask) {
		t.Fatalf("err = %v, want ErrUnknownTask", err)
	}
}

func TestLandPlanChanged(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	claim := lastEvent(t, repo, p, "a")
	before := revParse(t, repo, testRunRef)

	// A changed task also changes the plan's ID, so mimic the plan still
	// naming the same run but the task's fingerprint having moved on.
	changed := *p
	changed.Tasks = append([]graph.Planned(nil), p.Tasks...)
	changed.Tasks[0].Fingerprint = "tk_000000000000"
	if err := Land(repo, testRun, &changed, "a", who("A")); !errors.Is(err, ErrPlanChanged) {
		t.Fatalf("err = %v, want ErrPlanChanged", err)
	}
	if e := lastEvent(t, repo, p, "a"); e != claim {
		t.Fatalf("recorded %+v, want nothing new", e)
	}
	if after := revParse(t, repo, testRunRef); after != before {
		t.Fatal("the run branch moved")
	}
}

func TestLandRace(t *testing.T) {
	needGit(t)
	repo, signals := commitRepo(t), t.TempDir()
	started := filepath.Join(signals, "a")
	gate := filepath.Join(signals, "go")
	checkedB := filepath.Join(signals, "b")
	p := landPlan(t,
		graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{
			"test -f src/new.txt && printf a >> " + started + " && while [ ! -f " + gate + " ]; do sleep 0.05; done",
		}},
		graph.Task{ID: "b", Area: []string{"lib"}, DoneWhen: []string{
			"test -f lib/new.txt && printf b >> " + checkedB,
		}},
	)
	for _, task := range []struct{ id, dir string }{{"a", "src"}, {"b", "lib"}} {
		wt, err := Start(repo, testRun, p, task.id, who("agent-"+task.id))
		if err != nil {
			t.Fatal(err)
		}
		write(t, wt, task.dir+"/new.txt", task.id+"\n")
	}

	runBefore := revParse(t, repo, testRunRef)
	bClaim := claimRef(testRun, "b")
	bBefore := revParse(t, repo, bClaim)
	bBranch := lastEvent(t, repo, p, "b").Branch
	bHead := revParse(t, repo, bBranch)
	done := make(chan error, 1)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		done <- Land(repo, testRun, p, "a", who("agent-a"))
	}()
	t.Cleanup(func() {
		if err := os.WriteFile(gate, nil, 0o644); err != nil {
			t.Error(err)
			return
		}
		<-finished
	})
	waitForLandingCheck(t, started, done)

	if err := Land(repo, testRun, p, "b", who("agent-b")); !errors.Is(err, ErrLandRunning) {
		t.Fatalf("contending land = %v, want ErrLandRunning", err)
	}
	if revParse(t, repo, testRunRef) != runBefore || revParse(t, repo, bClaim) != bBefore || revParse(t, repo, bBranch) != bHead {
		t.Fatal("contending land changed the run branch, task branch, or claim")
	}
	if _, err := os.Stat(checkedB); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("contending check ran: %v", err)
	}

	if err := os.WriteFile(gate, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := Land(repo, testRun, p, "b", who("agent-b")); err != nil {
		t.Fatal(err)
	}

	for _, task := range []struct{ id, file, count string }{
		{"a", "src/new.txt", started}, {"b", "lib/new.txt", checkedB},
	} {
		if got, err := Git(repo, "show", testRunRef+":"+task.file); err != nil || got != task.id {
			t.Fatalf("run branch %s = %q, %v", task.file, got, err)
		}
		h, err := History(repo, testRun, task.id)
		if err != nil || len(h) != 2 || h[0].State != StateClaimed || h[1].State != StateLanded || h[1].Attempt != 1 {
			t.Fatalf("%s history = %+v, %v; want one successful attempt", task.id, h, err)
		}
		if count, err := os.ReadFile(task.count); err != nil || string(count) != task.id {
			t.Fatalf("check for %s ran %d times, want once: %v", task.id, len(count), err)
		}
	}
}

// An agent that leaves the task's branch in its worktree must not lose its
// work: land refuses, records nothing, and keeps the worktree.
func TestLandWrongBranch(t *testing.T) {
	tests := []struct {
		name  string
		leave []string // git arguments run in the worktree
	}{
		{"another branch", []string{"switch", "-q", "-c", "fix"}},
		{"detached", []string{"switch", "-q", "--detach"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			needGit(t)
			repo := commitRepo(t)
			p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
			wt, err := Start(repo, testRun, p, "a", who("A"))
			if err != nil {
				t.Fatal(err)
			}
			before := revParse(t, repo, testRunRef)
			if _, err := Git(wt, tt.leave...); err != nil {
				t.Fatal(err)
			}
			write(t, wt, "src/new.txt", "new\n")

			if err := Land(repo, testRun, p, "a", who("A")); !errors.Is(err, ErrWrongBranch) {
				t.Fatalf("err = %v, want ErrWrongBranch", err)
			}
			if got := revParse(t, repo, testRunRef); got != before {
				t.Fatal("the run branch moved")
			}
			if got := lastEvent(t, repo, p, "a"); got.State != StateClaimed {
				t.Fatalf("last event = %+v, want still claimed", got)
			}
			if _, err := os.Stat(filepath.Join(wt, "src/new.txt")); err != nil {
				t.Fatalf("the work is gone: %v", err)
			}
		})
	}
}

// A worktree with no work in it, such as a retry whose earlier work never
// reached it, is refused without running the checks or using the attempt.
func TestLandNothingToLand(t *testing.T) {
	tests := []struct {
		name  string
		retry bool // the claim is a second attempt, after agent-failed
	}{
		{name: "first attempt"},
		{name: "retry", retry: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			needGit(t)
			repo := commitRepo(t)
			// A check that passes on the run branch: had land run it, the
			// empty attempt would have landed.
			p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
			wt, err := Start(repo, testRun, p, "a", who("A"))
			if err != nil {
				t.Fatal(err)
			}
			if tt.retry {
				if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeAgentFailed, "gave up", false); err != nil {
					t.Fatal(err)
				}
				if wt, err = Start(repo, testRun, p, "a", who("A")); err != nil {
					t.Fatal(err)
				}
			}
			claim := lastEvent(t, repo, p, "a")
			before := revParse(t, repo, testRunRef)

			if err := Land(repo, testRun, p, "a", who("A")); !errors.Is(err, ErrNothingToLand) {
				t.Fatalf("err = %v, want ErrNothingToLand", err)
			}
			if got := revParse(t, repo, testRunRef); got != before {
				t.Fatal("the run branch moved")
			}
			if got := lastEvent(t, repo, p, "a"); got.State != StateClaimed || got.Attempt != claim.Attempt {
				t.Fatalf("last event = %+v, want still claimed as attempt %d", got, claim.Attempt)
			}

			// The same claim lands once there is work.
			write(t, wt, "src/new.txt", "new\n")
			if err := Land(repo, testRun, p, "a", who("A")); err != nil {
				t.Fatalf("land with work: %v", err)
			}
			if got := lastEvent(t, repo, p, "a"); got.State != StateLanded || got.Attempt != claim.Attempt {
				t.Fatalf("last event = %+v, want landed as attempt %d", got, claim.Attempt)
			}
		})
	}
}

// Agents usually run mellifera from inside their worktree. That must work
// the same as running it from the main folder.
func TestFromInsideAWorktree(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t,
		graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"test -f src/new.txt"}},
		graph.Task{ID: "b", Area: []string{"docs"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	// Uncommitted work in the task's own area, inside its worktree.
	write(t, wt, "src/new.txt", "new\n")

	// Starting another task from inside a's worktree gets b's own worktree,
	// branched from the run branch, not from a's.
	wtB, err := Start(wt, testRun, p, "b", who("B"))
	if err != nil {
		t.Fatalf("start from inside a worktree: %v", err)
	}
	if base, _ := Git(wtB, "rev-parse", "HEAD"); base != revParse(t, repo, testRunRef) {
		t.Fatalf("b starts at %s, not the run branch", base)
	}
	if err := Land(wt, testRun, p, "a", who("A")); err != nil {
		t.Fatalf("land from inside its worktree: %v", err)
	}
	if got, err := Git(repo, "show", testRunRef+":src/new.txt"); err != nil || got != "new" {
		t.Fatalf("run branch src/new.txt = %q, %v", got, err)
	}
}

// The repo's own hooks and signing settings are for people's commits, not
// for the commits and merges mellifera makes: a hook that fails, or signing
// that can't run, must not stop a land.
func TestLandIgnoresHooksAndSigning(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	for _, hook := range []string{"pre-commit", "commit-msg", "pre-merge-commit", "post-checkout"} {
		write(t, repo, ".git/hooks/"+hook, "#!/bin/sh\nexit 1\n")
		if err := os.Chmod(filepath.Join(repo, ".git/hooks", hook), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, kv := range [][2]string{{"commit.gpgsign", "true"}, {"gpg.program", "false"}} {
		if _, err := Git(repo, "config", kv[0], kv[1]); err != nil {
			t.Fatal(err)
		}
	}
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"test -f src/new.txt"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	write(t, wt, "src/new.txt", "new\n")
	if err := Land(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatalf("land: %v", err)
	}
}

// The holder landing the same task several times at once, as a harness
// retrying after a timeout might, must merge it once and record it once.
// The others are told a land is already running, or that it has landed.
func TestLandTwiceAtOnce(t *testing.T) {
	needGit(t)
	for range 3 {
		repo := commitRepo(t)
		p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"sleep 0.2", "test -f src/new.txt"}})
		wt, err := Start(repo, testRun, p, "a", who("A"))
		if err != nil {
			t.Fatal(err)
		}
		write(t, wt, "src/new.txt", "new\n")
		before := revParse(t, repo, testRunRef)

		const n = 5
		errs := make([]error, n)
		var wg sync.WaitGroup
		begin := make(chan struct{})
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-begin
				errs[i] = Land(repo, testRun, p, "a", who("A"))
			}()
		}
		close(begin)
		wg.Wait()

		for i, err := range errs {
			if err != nil && !errors.Is(err, ErrAlreadyLanded) && !errors.Is(err, ErrLandRunning) {
				t.Fatalf("land %d: %v", i, err)
			}
		}
		h, err := History(repo, testRun, "a")
		if err != nil {
			t.Fatal(err)
		}
		landed := 0
		for _, e := range h {
			if e.State == StateLanded {
				landed++
			}
		}
		if landed != 1 || h[len(h)-1].State != StateLanded {
			t.Fatalf("history = %+v; want exactly one landed, last", h)
		}
		// One merge on top of where the run branch was.
		if parent, _ := Git(repo, "rev-parse", testRunRef+"^1"); parent != before {
			t.Fatalf("run branch isn't one merge on top of %s", before)
		}
		if out, _ := Git(repo, "worktree", "list", "--porcelain"); strings.Contains(out, "-land") {
			t.Fatalf("temporary worktree left behind:\n%s", out)
		}
	}
}

// TestLandAfterPlanEdit edits one task mid-run: the unchanged task still
// lands, and the changed one is refused.
func TestLandAfterPlanEdit(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	tasks := []graph.Task{{ID: "a", Area: []string{"src"}}, {ID: "b", Area: []string{"docs"}}}
	p := landPlan(t, tasks...)
	for _, task := range tasks {
		wt, err := Start(repo, testRun, p, task.ID, who("A"))
		if err != nil {
			t.Fatalf("start %s: %v", task.ID, err)
		}
		write(t, wt, task.Area[0]+"/new.txt", "new\n")
	}

	// Edit b's instructions: a new plan, with a new plan_id.
	g := graph.Graph{Version: 1, Plan: "Test", Milestones: []graph.Milestone{{ID: "M1", Name: "Thin slice"}}}
	for _, task := range tasks {
		task.Title, task.Instructions, task.Milestone = task.ID, "Do it", "M1"
		task.Effort, task.Intelligence, task.DoneWhen = "S", "low", []string{"true"}
		if task.ID == "b" {
			task.Instructions = "Do it differently"
		}
		g.Tasks = append(g.Tasks, task)
	}
	raw, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := graph.Load(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	edited, err := Analyze(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if edited.ID == p.ID {
		t.Fatal("editing a task kept the plan_id")
	}

	if err := Land(repo, testRun, edited, "a", who("A")); err != nil {
		t.Fatalf("land a: %v", err)
	}
	if err := Land(repo, testRun, edited, "b", who("A")); !errors.Is(err, ErrPlanChanged) {
		t.Fatalf("land b: err = %v, want ErrPlanChanged", err)
	}
}

// land records the revision the run's branch moved to, on the landed event,
// and it is the final merge even when another land moved the branch first
// and land merged again. brief and the log read it back.
func TestLandRecordsLandedRevision(t *testing.T) {
	needGit(t)
	tests := []struct {
		name  string
		moved bool // another land moves the run's branch just before the first commit
	}{
		{"clean", false},
		{"another land moved the branch first", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			p := landPlan(t,
				graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"test -f src/new.txt"}},
				graph.Task{ID: "b", Area: []string{"lib"}, DependsOn: []string{"a"}},
			)
			wt, err := Start(repo, testRun, p, "a", who("A"))
			if err != nil {
				t.Fatal(err)
			}
			write(t, wt, "src/new.txt", "new\n")
			side := ""
			if tt.moved {
				beforeLandCommit = func() {
					if side == "" {
						commitToRun(t, repo, p, "other.txt", "other\n")
						side = revParse(t, repo, testRunRef)
					}
				}
				defer func() { beforeLandCommit = nil }()
			}

			if err := Land(repo, testRun, p, "a", who("A")); err != nil {
				t.Fatalf("land: %v", err)
			}
			tip := revParse(t, repo, testRunRef)
			if tt.moved && revParse(t, repo, tip+"^1") != side {
				t.Fatalf("run branch %s isn't a merge onto the other land's %s", tip, side)
			}
			got, err := revisionLanded(repo, testRun, "a")
			if err != nil || got != tip {
				t.Fatalf("landed revision = %q, %v, want the run branch tip %s", got, err, tip)
			}

			l, err := RunLog(repo, testRun, p)
			if err != nil {
				t.Fatal(err)
			}
			if as := l.Tasks[0].Attempts; len(as) != 1 || as[0].LandedRevision != tip {
				t.Fatalf("log attempts = %+v, want one landed as %s", as, tip)
			}
			for _, a := range l.Anomalies {
				t.Errorf("anomaly: %+v", a)
			}

			if _, err := Start(repo, testRun, p, "b", who("B")); err != nil {
				t.Fatal(err)
			}
			b, err := Brief(repo, testRun, p, "b")
			if err != nil {
				t.Fatal(err)
			}
			if d := b.Dependencies; len(d) != 1 || d[0].Task != "a" || d[0].Revision != tip {
				t.Fatalf("brief dependencies = %+v, want a landed as %s", d, tip)
			}
		})
	}
}
