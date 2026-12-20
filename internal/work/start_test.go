package work

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

func TestStartChecksEarlierSamePlanRecords(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}}, graph.Task{ID: "b", Area: []string{"docs"}})
	e := claimed("a", "A")
	e.Area = "src"
	msg, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	ref := claimRef(testRun, "a")
	WriteRaw(t, repo, ref,
		RawCommit{Msg: "{oops", Time: time.Unix(1, 0)},
		RawCommit{Msg: string(msg), Time: time.Unix(2, 0)})
	_, err = Start(repo, testRun, p, "b", who("B"))
	var ue *UnreadableClaimError
	if !errors.As(err, &ue) || ue.Task != "a" || ue.Index != 1 {
		t.Fatalf("start b = %v; want a refusal pointing at a's first record", err)
	}
}

// startPlan loads and computes a plan from tasks given as id, area and
// dependencies.
func startPlan(t *testing.T, tasks ...graph.Task) *graph.Plan {
	t.Helper()
	g := graph.Graph{Version: 1, Plan: "Test", Milestones: []graph.Milestone{{ID: "M1", Name: "Thin slice"}}}
	for _, task := range tasks {
		task.Title, task.Instructions, task.Milestone = task.ID, "Do it", "M1"
		task.Effort, task.Intelligence, task.DoneWhen = "S", "low", []string{"true"}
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

// commitRepo is a repo with one commit holding src/a.txt.
func commitRepo(t *testing.T) string {
	t.Helper()
	repo := newRepo(t)
	write(t, repo, "src/a.txt", "a\n")
	if _, err := Git(repo, "add", "."); err != nil {
		t.Fatal(err)
	}
	if _, err := GitWith(repo, testIdentity, "", "commit", "-q", "-m", "first"); err != nil {
		t.Fatal(err)
	}
	return repo
}

func write(t *testing.T, repo, name, text string) {
	t.Helper()
	path := filepath.Join(repo, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// claimExists reports whether the task has a claim.
func claimExists(t *testing.T, repo string, p *graph.Plan, id string) bool {
	t.Helper()
	h, err := History(repo, testRun, id)
	if err != nil {
		t.Fatal(err)
	}
	return len(h) > 0
}

func TestStartTask(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})

	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(wt, "src", "a.txt")); err != nil {
		t.Fatalf("worktree is missing the repo's files: %v", err)
	}
	key := hex.EncodeToString([]byte("a"))
	wantBranch := "mellifera-work/" + testRun + "/" + key
	// Not --abbrev-ref: the claim ref has the same short name, so git
	// would print heads/<name>.
	if got, err := Git(wt, "symbolic-ref", "HEAD"); err != nil || got != "refs/heads/"+wantBranch {
		t.Fatalf("worktree HEAD = %q, %v; want refs/heads/%s", got, err, wantBranch)
	}
	if _, err := Git(repo, "rev-parse", "--verify", "refs/heads/mellifera-work/"+testRun+"/run"); err != nil {
		t.Fatalf("run branch missing: %v", err)
	}
	top, err := Git(repo, "rev-parse", "--show-toplevel")
	if err != nil {
		t.Fatal(err)
	}
	// The temporary folder may be a symlink (macOS), so compare real paths.
	real, err := filepath.EvalSymlinks(wt)
	if err != nil {
		t.Fatal(err)
	}
	// Worktrees live in .mellifera/ at the repo's root, not inside .git,
	// where many test tools won't look.
	if want := filepath.Join(top, ".mellifera", testRun) + string(filepath.Separator); !strings.HasPrefix(real, want) {
		t.Fatalf("worktree %q is not inside %q", real, want)
	}
	// ...and git ignores that folder, so the main folder stays clean.
	if st, err := Git(repo, "status", "--porcelain", "--ignored=no", "-uall"); err != nil || st != "" {
		t.Fatalf("main folder status = %q, %v; want clean", st, err)
	}
	h, err := History(repo, testRun, "a")
	if err != nil || len(h) != 1 {
		t.Fatalf("history = %+v, %v", h, err)
	}
	want := Event{
		Task: "a", Fingerprint: p.Tasks[0].Fingerprint, Agent: "A", Harness: "claude-code", Provider: "anthropic", Model: "claude-sonnet-5-5", Worktree: wt,
		Branch: wantBranch, Attempt: 1, State: StateClaimed, Area: "src",
	}
	if h[0] != want {
		t.Fatalf("claim = %+v, want %+v", h[0], want)
	}
}

func TestStartRefusals(t *testing.T) {
	needGit(t)
	deps := func() *graph.Plan {
		return startPlan(t,
			graph.Task{ID: "a", Area: []string{"src"}},
			graph.Task{ID: "b", Area: []string{"lib"}, DependsOn: []string{"a"}},
		)
	}
	tests := []struct {
		name  string
		plan  *graph.Plan
		id    string
		agent string
		setup func(t *testing.T, repo string, p *graph.Plan)
		want  error
		check func(t *testing.T, err error)
	}{
		{
			name: "unknown task", plan: deps(), id: "zzz", agent: "A", want: ErrUnknownTask,
		},
		{
			name: "dependency not landed", plan: deps(), id: "b", agent: "A", want: ErrNotReady,
			check: func(t *testing.T, err error) {
				var ne *NotReadyError
				if !errors.As(err, &ne) || ne.Task != "b" || ne.Dependency != "a" {
					t.Fatalf("err = %#v, want b waiting on a", err)
				}
			},
		},
		{
			name: "dependency claimed but not landed", plan: deps(), id: "b", agent: "A", want: ErrNotReady,
			setup: func(t *testing.T, repo string, p *graph.Plan) {
				if _, err := Start(repo, testRun, p, "a", who("B")); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "claimed by another agent", plan: deps(), id: "a", agent: "A", want: ErrClaimed,
			setup: func(t *testing.T, repo string, p *graph.Plan) {
				if _, err := Start(repo, testRun, p, "a", who("B")); err != nil {
					t.Fatal(err)
				}
			},
			check: func(t *testing.T, err error) {
				var ce *ClaimedError
				if !errors.As(err, &ce) || ce.Agent != "B" {
					t.Fatalf("err = %#v, want held by B", err)
				}
			},
		},
		{
			name: "modified file in the area", plan: deps(), id: "a", agent: "A", want: ErrDirtyArea,
			setup: func(t *testing.T, repo string, p *graph.Plan) { write(t, repo, "src/a.txt", "changed\n") },
			check: func(t *testing.T, err error) {
				var de *DirtyAreaError
				if !errors.As(err, &de) || len(de.Files) != 1 || de.Files[0] != "src/a.txt" {
					t.Fatalf("err = %#v, want src/a.txt", err)
				}
			},
		},
		{
			name: "untracked file in the area", plan: deps(), id: "a", agent: "A", want: ErrDirtyArea,
			setup: func(t *testing.T, repo string, p *graph.Plan) { write(t, repo, "src/deep/new.txt", "new\n") },
			check: func(t *testing.T, err error) {
				var de *DirtyAreaError
				if !errors.As(err, &de) || len(de.Files) != 1 || de.Files[0] != "src/deep/new.txt" {
					t.Fatalf("err = %#v, want src/deep/new.txt", err)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			if tt.setup != nil {
				tt.setup(t, repo, tt.plan)
			}
			before := claimExists(t, repo, tt.plan, tt.id)
			_, err := Start(repo, testRun, tt.plan, tt.id, who(tt.agent))
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.check != nil {
				tt.check(t, err)
			}
			if tt.id != "zzz" && !before && claimExists(t, repo, tt.plan, tt.id) {
				t.Fatal("a refusal left a claim behind")
			}
		})
	}
}

func TestStartDependencyLanded(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t,
		graph.Task{ID: "a", Area: []string{"src"}},
		graph.Task{ID: "b", Area: []string{"lib"}, DependsOn: []string{"a"}},
	)
	if _, err := Start(repo, testRun, p, "b", who("A")); !errors.Is(err, ErrNotReady) {
		t.Fatalf("before landing: err = %v, want ErrNotReady", err)
	}
	if _, err := Start(repo, testRun, p, "a", who("B")); err != nil {
		t.Fatal(err)
	}
	if err := Record(repo, testRun, "B", Event{Task: "a", State: StateLanded}); err != nil {
		t.Fatal(err)
	}
	wt, err := Start(repo, testRun, p, "b", who("A"))
	if err != nil {
		t.Fatalf("after landing: %v", err)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Fatal(err)
	}
}

func TestStartTwice(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})

	first, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	// Work in the worktree must not stop a second start.
	write(t, first, "src/work.txt", "work\n")
	second, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	if second != first {
		t.Fatalf("second start = %q, want %q", second, first)
	}
	if h, err := History(repo, testRun, "a"); err != nil || len(h) != 1 {
		t.Fatalf("history = %+v, %v; want one event", h, err)
	}
}

func TestStartDirtyOutsideArea(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	write(t, repo, "docs/notes.txt", "untracked\n")
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatalf("a change outside the area refused the start: %v", err)
	}
}

func TestStartFromSubfolder(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	write(t, repo, "src/a.txt", "changed\n")
	if _, err := Start(filepath.Join(repo, "src"), testRun, p, "a", who("A")); !errors.Is(err, ErrDirtyArea) {
		t.Fatalf("err = %v, want ErrDirtyArea", err)
	}
}

func TestStartWorktreeFails(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})

	top, err := Git(repo, "rev-parse", "--show-toplevel")
	if err != nil {
		t.Fatal(err)
	}
	// A non-empty file where the worktree should go.
	blocker := filepath.Join(top, ".mellifera", testRun, hex.EncodeToString([]byte("a")))
	write(t, blocker, "", "in the way\n")

	_, err = Start(repo, testRun, p, "a", who("A"))
	var ge *GitError
	if !errors.As(err, &ge) {
		t.Fatalf("err = %v, want a *GitError", err)
	}
	if claimExists(t, repo, p, "a") {
		t.Fatal("a failed start left its claim behind")
	}
	// Once the blocker is gone, the task can start.
	if err := os.Remove(blocker); err != nil {
		t.Fatal(err)
	}
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatalf("start after the failure: %v", err)
	}
}

func TestStartNoCommits(t *testing.T) {
	needGit(t)
	repo := newRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	_, err := Start(repo, testRun, p, "a", who("A"))
	if !errors.Is(err, ErrNoCommits) {
		t.Fatalf("err = %v, want ErrNoCommits", err)
	}
	if claimExists(t, repo, p, "a") {
		t.Fatal("a refusal left a claim behind")
	}
}

// The same agent starting the same task several times at once, as a harness
// retrying after a timeout might, must end with one claim and one worktree.
func TestStartTwiceAtOnce(t *testing.T) {
	needGit(t)
	for range 5 {
		repo := commitRepo(t)
		p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
		const n = 10
		var wg sync.WaitGroup
		paths := make([]string, n)
		errs := make([]error, n)
		begin := make(chan struct{})
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-begin
				paths[i], errs[i] = Start(repo, testRun, p, "a", who("A"))
			}()
		}
		close(begin)
		wg.Wait()
		h, err := History(repo, testRun, "a")
		if err != nil || len(h) != 1 {
			t.Fatalf("history = %+v, %v; want the claim, once", h, err)
		}
		for i := range n {
			if errs[i] == nil && paths[i] != h[0].Worktree {
				t.Fatalf("start %d returned %q, want %q", i, paths[i], h[0].Worktree)
			}
		}
		if _, err := os.Stat(h[0].Worktree); err != nil {
			t.Fatalf("worktree missing: %v", err)
		}
	}
}

// The holder starting its task again gets its worktree back, even if the
// main folder has since become dirty in the task's area (the spec: "The same
// agent starting the same task again gets the same worktree back").
func TestStartAgainWithDirtyArea(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	first, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, repo, "src/stray.txt", "stray\n")
	again, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil || again != first {
		t.Fatalf("start again = %q, %v; want %q", again, err, first)
	}
	// Anyone else is still refused for the dirty area or the claim.
	if _, err := Start(repo, testRun, p, "a", who("B")); err == nil {
		t.Fatal("another agent's start succeeded")
	}
}

// A repo whose git folder isn't named .git (a submodule, or a clone made with
// --separate-git-dir) is a normal repo, not a bare one.
func TestStartSeparateGitDir(t *testing.T) {
	needGit(t)
	root := t.TempDir()
	repo, gitDir := filepath.Join(root, "work"), filepath.Join(root, "elsewhere.git")
	if _, err := Git(root, "init", "-q", "--separate-git-dir", gitDir, repo); err != nil {
		t.Fatal(err)
	}
	write(t, repo, "src/a.txt", "a\n")
	if _, err := Git(repo, "add", "."); err != nil {
		t.Fatal(err)
	}
	if _, err := GitWith(repo, testIdentity, "", "commit", "-q", "-m", "first"); err != nil {
		t.Fatal(err)
	}
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}, DoneWhen: []string{"test -f src/new.txt"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	write(t, wt, "src/new.txt", "new\n")
	if err := Land(wt, testRun, p, "a", who("A")); err != nil {
		t.Fatalf("land: %v", err)
	}
}

// who is a session with a harness and nothing else.
func who(agent string) Who {
	return Who{Agent: agent, Harness: "claude-code", Provider: "anthropic", Model: "claude-sonnet-5-5"}
}

// A start records every field of Who on the claim.
func TestStartRecordsWho(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	w := Who{Agent: "s1", Harness: "claude-code", Worker: "T2-sonnet", Provider: "anthropic", Model: "claude-sonnet-5-5"}
	if _, err := Start(repo, testRun, p, "a", w); err != nil {
		t.Fatal(err)
	}
	h, err := History(repo, testRun, "a")
	if err != nil || len(h) != 1 {
		t.Fatalf("history = %v, %v", h, err)
	}
	got := Who{Agent: h[0].Agent, Harness: h[0].Harness, Worker: h[0].Worker, Provider: h[0].Provider, Model: h[0].Model}
	if got != w {
		t.Errorf("claim has %+v, want %+v", got, w)
	}
	raw, err := json.Marshal(h[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"agent":"s1"`, `"harness":"claude-code"`, `"worker":"T2-sonnet"`, `"provider":"anthropic"`, `"model":"claude-sonnet-5-5"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("event JSON %s lacks %s", raw, want)
		}
	}
}

// The session holds the claim: the same session may start again with a
// different worker, and another session is refused.
func TestStartHolderIsTheSession(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	first, err := Start(repo, testRun, p, "a", Who{Agent: "s1", Harness: "h", Worker: "w1", Provider: "p", Model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	again, err := Start(repo, testRun, p, "a", Who{Agent: "s1", Harness: "h", Worker: "w2", Provider: "p", Model: "m"})
	if err != nil || again != first {
		t.Fatalf("same session, other worker = %q, %v; want %q", again, err, first)
	}
	if _, err := Start(repo, testRun, p, "a", Who{Agent: "s2", Harness: "h", Worker: "w1", Provider: "p", Model: "m"}); !errors.Is(err, ErrClaimed) {
		t.Fatalf("other session: err = %v, want ErrClaimed", err)
	}
}

// A land by the same session with a different worker is allowed; another
// session is refused.
func TestLandBySessionNotWorker(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	wt, err := Start(repo, testRun, p, "a", Who{Agent: "s1", Harness: "h", Worker: "w1", Provider: "p", Model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	write(t, wt, "src/new.txt", "new\n")
	if err := Land(repo, testRun, p, "a", who("s2")); !errors.Is(err, ErrNotHolder) {
		t.Fatalf("other session: err = %v, want ErrNotHolder", err)
	}
	// Land takes only the session, so the worker can't matter.
	if err := Land(repo, testRun, p, "a", who("s1")); err != nil {
		t.Fatalf("same session: %v", err)
	}
}

func TestStartChecksWho(t *testing.T) {
	needGit(t)
	tests := []struct {
		name string
		who  Who
	}{
		{"no agent", Who{Harness: "h"}},
		{"no harness", Who{Agent: "s1", Provider: "p", Model: "m"}},
		{"no model", Who{Agent: "s1", Harness: "h", Provider: "p"}},
		{"no provider", Who{Agent: "s1", Harness: "h", Model: "m"}},
		{"harness with a space", Who{Agent: "s1", Harness: "claude code", Provider: "p", Model: "m"}},
		{"harness with a slash", Who{Agent: "s1", Harness: "a/b", Provider: "p", Model: "m"}},
		{"harness starting with a dash", Who{Agent: "s1", Harness: "-x", Provider: "p", Model: "m"}},
		{"harness with dots", Who{Agent: "s1", Harness: "a..b", Provider: "p", Model: "m"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
			if _, err := Start(repo, testRun, p, "a", tt.who); !errors.Is(err, ErrBadEvent) {
				t.Fatalf("err = %v, want ErrBadEvent", err)
			}
			if claimExists(t, repo, p, "a") {
				t.Error("a refused start left a claim")
			}
		})
	}
}

// Suspend y after the initial area check, start x, then let y publish from
// its stale snapshot. A real overlap must be refused in either run, and
// unrelated or ended work must still allow the start.
func TestStartAreaAdmission(t *testing.T) {
	needGit(t)
	tests := []struct {
		name     string
		first    string
		second   string
		otherRun bool
		retry    bool
		finish   bool
		removed  bool
		want     error
	}{
		{name: "same run child", first: "internal/api", second: "internal/api/v2", want: ErrAreaInUse},
		{name: "same run parent", first: "internal/api/v2", second: "internal/api", want: ErrAreaInUse},
		{name: "different runs", first: "internal/api", second: "internal/api/v2", otherRun: true, want: ErrAreaInOtherRun},
		{name: "overlapping retry", first: "internal/api", second: "internal/api/v2", otherRun: true, retry: true, want: ErrAreaInOtherRun},
		{name: "disjoint retry", first: "internal/api", second: "internal/apix", retry: true},
		{name: "removed by approval", first: "internal/api", second: "internal/api/v2", removed: true, want: ErrAreaInUse},
		{name: "same prefix, different folder", first: "internal/api", second: "internal/apix"},
		{name: "intervening release", first: "internal/api", second: "internal/api", finish: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			x, y := graph.Task{ID: "x", Area: []string{tt.first}}, graph.Task{ID: "y", Area: []string{tt.second}}
			p := startPlan(t, x, y)
			xPlan, yPlan := p, p
			xRun := testRun
			if tt.otherRun {
				xRun = "older"
				xPlan = startPlan(t, x)
			}
			if tt.otherRun || tt.removed {
				yPlan = startPlan(t, y)
			}
			if tt.retry {
				if _, err := Start(repo, testRun, yPlan, "y", who("B")); err != nil {
					t.Fatal(err)
				}
				if err := Record(repo, testRun, "B", Event{Task: "y", Attempt: 1, State: StateReleased}); err != nil {
					t.Fatal(err)
				}
			}

			ready, resume := make(chan struct{}), make(chan struct{})
			var once sync.Once
			beforeStartClaim = func(e Event) {
				if e.Task == "y" {
					once.Do(func() {
						close(ready)
						<-resume
					})
				}
			}
			defer func() { beforeStartClaim = nil }()
			done := make(chan error, 1)
			go func() {
				_, err := Start(repo, testRun, yPlan, "y", who("B"))
				done <- err
			}()
			select {
			case <-ready:
			case err := <-done:
				t.Fatalf("start y stopped before publishing its claim: %v", err)
			}
			xPath, xErr := Start(repo, xRun, xPlan, "x", who("A"))
			var finishErr error
			if xErr == nil && tt.finish {
				finishErr = Record(repo, xRun, "A", Event{Task: "x", State: StateReleased})
			}
			close(resume)
			err := <-done
			if xErr != nil || finishErr != nil {
				t.Fatalf("start x: %v; finish x: %v", xErr, finishErr)
			}
			if tt.want == nil {
				if err != nil {
					t.Fatalf("start y: %v", err)
				}
				h, err := History(repo, testRun, "y")
				wantLen := 1
				if tt.retry {
					wantLen = 3
				}
				if err != nil || len(h) != wantLen || h[len(h)-1].State != StateClaimed {
					t.Fatalf("history y = %+v, %v; want %d events ending in a claim", h, err, wantLen)
				}
				return
			}
			if !errors.Is(err, tt.want) {
				t.Fatalf("start y = %v, want %v", err, tt.want)
			}
			var same *AreaInUseError
			var other *AreaInOtherRunError
			if tt.otherRun {
				if !errors.As(err, &other) || other.Run != xRun || other.Other != "x" {
					t.Fatalf("start y = %v, want an overlap naming x in %q", err, xRun)
				}
			} else if !errors.As(err, &same) || same.Other != "x" || same.Shared != "internal/api/v2" {
				t.Fatalf("start y = %v, want an overlap naming x and internal/api/v2", err)
			}
			h, err := History(repo, testRun, "y")
			if err != nil || (!tt.retry && len(h) != 0) || (tt.retry && (len(h) != 2 || h[1].State != StateReleased)) {
				t.Fatalf("refused start changed y's history: %+v, %v", h, err)
			}
			recs, err := logEvents(repo, testRun)
			wantType := ErrorTypeAreaInUse
			if tt.otherRun {
				wantType = ErrorTypeAreaInOtherRun
			}
			if err != nil || len(recs) != 1 || recs[0].SeverityText != "WARN" ||
				recs[0].Attributes["error.type"] != string(wantType) {
				t.Fatalf("log = %+v, %v; want one WARN %s", recs, err, wantType)
			}
			again, err := Start(repo, xRun, xPlan, "x", who("A"))
			if err != nil || again != xPath {
				t.Errorf("holder restarting x = %q, %v; want %q", again, err, xPath)
			}
		})
	}

	t.Run("partially visible ref transaction", func(t *testing.T) {
		repo := commitRepo(t)
		firstRef := claimRef(testRun, "x")
		revision, err := writeAdmissionRevision(repo, firstRef)
		if err != nil {
			t.Fatal(err)
		}
		// Publish only x's admission revision, as a reader could see it
		// during a transaction. The next writer samples x's missing ref.
		if _, err := Git(repo, "update-ref", startAdmissionRef, revision); err != nil {
			t.Fatal(err)
		}
		admission, err := readStartAdmission(repo)
		if err != nil || admission.claim != firstRef || admission.tip != "" {
			t.Fatalf("admission = %+v, %v; want x's absent claim", admission, err)
		}
		if err := Claim(repo, testRun, claimed("x", "A")); err != nil {
			t.Fatal(err)
		}
		secondRef := claimRef(testRun, "y")
		next, err := writeAdmissionRevision(repo, secondRef)
		if err != nil {
			t.Fatal(err)
		}
		commit, err := writeEvent(repo, claimed("y", "B"), "")
		if err != nil {
			t.Fatal(err)
		}
		if err := admission.publish(repo, next, secondRef, commit, ""); !errors.Is(err, errAdmissionMoved) {
			t.Fatalf("publish = %v, want a stale admission", err)
		}
		if current, err := refTip(repo, startAdmissionRef); err != nil || current != revision {
			t.Fatalf("admission ref = %q, %v; want %q", current, err, revision)
		}
		if current, err := refTip(repo, secondRef); err != nil || current != "" {
			t.Fatalf("ref for refused y = %q, %v; want no ref", current, err)
		}
	})
}
