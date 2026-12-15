package work

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// commitWork commits a file in the worktree, as an agent's work would be.
func commitWork(t *testing.T, wt, name, text string) {
	t.Helper()
	write(t, wt, name, text)
	if _, err := Git(wt, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	if _, err := GitWith(wt, testIdentity, "", "commit", "-q", "-m", "work"); err != nil {
		t.Fatal(err)
	}
}

func gone(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Stat(path)
	return errors.Is(err, os.ErrNotExist)
}

func TestAgentFailsMidway(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})

	wt1, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	commitWork(t, wt1, "src/half.txt", "half done\n")
	first := lastEvent(t, repo, p, "a")

	if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeAgentFailed, "agent stopped midway", false); err != nil {
		t.Fatal(err)
	}
	if !gone(t, wt1) {
		t.Fatal("release kept the worktree")
	}
	// The branch stays, so the failed attempt's diff is still there.
	if got, err := Git(repo, "show", first.Branch+":src/half.txt"); err != nil || got != "half done" {
		t.Fatalf("old branch's work = %q, %v", got, err)
	}
	rel := lastEvent(t, repo, p, "a")
	if rel.State != StateReleased || rel.Result != ResultError || rel.ErrorType != ErrorTypeAgentFailed ||
		rel.Reason != string(ErrorTypeAgentFailed) || rel.Error != "agent stopped midway" || rel.Attempt != 1 {
		t.Fatalf("release = %+v", rel)
	}

	// Any session may start the next attempt, in a fresh worktree.
	wt2, err := Start(repo, testRun, p, "a", who("B"))
	if err != nil {
		t.Fatal(err)
	}
	if wt2 == wt1 {
		t.Fatal("attempt 2 reused attempt 1's worktree")
	}
	if _, err := os.Stat(filepath.Join(wt2, "src", "a.txt")); err != nil {
		t.Fatalf("fresh worktree: %v", err)
	}
	if !gone(t, filepath.Join(wt2, "src", "half.txt")) {
		t.Fatal("attempt 2 started from attempt 1's work, not the run branch")
	}
	h, err := History(repo, testRun, "a")
	if err != nil || len(h) != 3 {
		t.Fatalf("history = %+v, %v", h, err)
	}
	second := h[2]
	key := hexID("a")
	if second.State != StateClaimed || second.Agent != "B" || second.Attempt != 2 ||
		second.PreviousBranch != first.Branch || second.Branch != "mellifera-work/"+testRun+"/"+key+"-2" ||
		!strings.HasSuffix(second.Worktree, key+"-2") || second.Worktree != wt2 {
		t.Fatalf("attempt 2 = %+v", second)
	}
	if got, err := Git(wt2, "symbolic-ref", "HEAD"); err != nil || got != "refs/heads/"+second.Branch {
		t.Fatalf("attempt 2 HEAD = %q, %v", got, err)
	}
	// The first attempt's end is kept as it was.
	if h[1] != rel {
		t.Fatalf("history[1] = %+v, want %+v", h[1], rel)
	}

	// A second failure uses up the retry: a third start is refused.
	if err := Release(repo, testRun, p, "a", who("B"), ErrorTypeAgentFailed, "again", false); err != nil {
		t.Fatal(err)
	}
	if _, err := Start(repo, testRun, p, "a", who("C")); !errors.Is(err, ErrNoAttemptsLeft) {
		t.Fatalf("third start: err = %v, want ErrNoAttemptsLeft", err)
	}
	if h, _ := History(repo, testRun, "a"); len(h) != 4 {
		t.Fatalf("the refusal recorded something: %+v", h)
	}
}

func TestOutOfCredits(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})

	anthropic := Who{Agent: "A", Harness: "claude-code", Provider: "anthropic", Model: "claude-sonnet-5-5"}
	if _, err := Start(repo, testRun, p, "a", anthropic); err != nil {
		t.Fatal(err)
	}
	if err := Release(repo, testRun, p, "a", anthropic, ErrorTypeOutOfCredits, "429: out of credits", false); err != nil {
		t.Fatal(err)
	}
	rel := lastEvent(t, repo, p, "a")
	if rel.Result != ResultError || rel.ErrorType != ErrorTypeOutOfCredits || rel.Provider != "anthropic" || rel.Attempt != 1 {
		t.Fatalf("release = %+v", rel)
	}

	// Out of credits doesn't use the attempt: switching provider, and even
	// running out again, the task is still on attempt 1.
	openai := Who{Agent: "A", Harness: "codex", Provider: "openai", Model: "gpt-6"}
	seen := map[string]bool{}
	for i := 0; i < 2; i++ {
		wt, err := Start(repo, testRun, p, "a", openai)
		if err != nil {
			t.Fatalf("start %d: %v", i+2, err)
		}
		if seen[wt] {
			t.Fatalf("start %d reused worktree %s", i+2, wt)
		}
		seen[wt] = true
		e := lastEvent(t, repo, p, "a")
		if e.State != StateClaimed || e.Attempt != 1 || e.Provider != "openai" {
			t.Fatalf("start %d = %+v, want attempt 1 with openai", i+2, e)
		}
		if err := Release(repo, testRun, p, "a", openai, ErrorTypeOutOfCredits, "out again", false); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReleaseReasons(t *testing.T) {
	needGit(t)
	tests := []struct {
		reason     ErrorType
		wantResult Result
		attemptTwo bool // the next start is attempt 2
	}{
		{ErrorTypeAgentFailed, ResultError, true},
		{ErrorTypeOutOfCredits, ResultError, false},
		{ErrorTypeBlockedBy, ResultSkip, false},
		{ErrorTypeReleased, ResultCancellation, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.reason), func(t *testing.T) {
			repo := commitRepo(t)
			p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
			if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
				t.Fatal(err)
			}
			if err := Release(repo, testRun, p, "a", who("A"), tt.reason, "", false); err != nil {
				t.Fatal(err)
			}
			e := lastEvent(t, repo, p, "a")
			if e.State != StateReleased || e.Result != tt.wantResult || e.ErrorType != tt.reason || e.Reason != string(tt.reason) {
				t.Fatalf("release = %+v", e)
			}
			if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
				t.Fatal(err)
			}
			want := 1
			if tt.attemptTwo {
				want = 2
			}
			if got := lastEvent(t, repo, p, "a").Attempt; got != want {
				t.Fatalf("next attempt = %d, want %d", got, want)
			}
		})
	}
}

func TestReleaseRefusals(t *testing.T) {
	needGit(t)
	tests := []struct {
		name   string
		id     string
		agent  string
		reason ErrorType
		start  bool
		want   error
	}{
		{name: "not the holder", id: "a", agent: "B", reason: ErrorTypeReleased, start: true, want: ErrNotHolder},
		{name: "a land failure's reason", id: "a", agent: "A", reason: ErrorTypeCheckFailed, start: true, want: ErrBadEvent},
		{name: "a refusal's reason", id: "a", agent: "A", reason: ErrorTypeClaimed, start: true, want: ErrBadEvent},
		{name: "no reason", id: "a", agent: "A", reason: "", start: true, want: ErrBadEvent},
		{name: "no agent", id: "a", agent: "", reason: ErrorTypeReleased, start: true, want: ErrBadEvent},
		{name: "not claimed", id: "a", agent: "A", reason: ErrorTypeReleased, want: ErrNotClaimed},
		{name: "unknown task", id: "zzz", agent: "A", reason: ErrorTypeReleased, want: ErrUnknownTask},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := commitRepo(t)
			p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
			var wt string
			if tt.start {
				var err error
				if wt, err = Start(repo, testRun, p, "a", who("A")); err != nil {
					t.Fatal(err)
				}
			}
			err := Release(repo, testRun, p, tt.id, who(tt.agent), tt.reason, "", false)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.start {
				if e := lastEvent(t, repo, p, "a"); e.State != StateClaimed {
					t.Fatalf("a refused release recorded %+v", e)
				}
				if gone(t, wt) {
					t.Fatal("a refused release removed the worktree")
				}
			}
		})
	}
}

func TestReleaseAlreadyReleased(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeReleased, "", false); err != nil {
		t.Fatal(err)
	}
	if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeReleased, "", false); !errors.Is(err, ErrNotClaimed) {
		t.Fatalf("second release: err = %v, want ErrNotClaimed", err)
	}
}

func TestReleaseForced(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Release(repo, testRun, p, "a", who("B"), ErrorTypeReleased, "stuck", true); err != nil {
		t.Fatal(err)
	}
	e := lastEvent(t, repo, p, "a")
	if e.State != StateReleased || e.Agent != "B" || e.Result != ResultCancellation {
		t.Fatalf("forced release = %+v", e)
	}
	if !gone(t, wt) {
		t.Fatal("forced release kept the worktree")
	}
	recs, err := logEvents(repo, testRun)
	if err != nil || len(recs) != 1 {
		t.Fatalf("log = %+v, %v", recs, err)
	}
	r := recs[0].LogRecord
	if r.SeverityNumber != SeverityInfo || r.Attributes["error.type"] != string(ErrorTypeForced) ||
		r.Attributes["gen_ai.agent.id"] != "B" || r.SpanID != SpanID("a", 1) ||
		!strings.Contains(r.Body, "A") || !strings.Contains(r.Body, "B") {
		t.Fatalf("forced record = %+v", r)
	}
}

func TestReleaseOwnClaimWithForce(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeReleased, "", true); err != nil {
		t.Fatal(err)
	}
	// Nothing was forced away from anyone, so nothing is logged.
	if recs, err := logEvents(repo, testRun); err != nil || len(recs) != 0 {
		t.Fatalf("log = %+v, %v", recs, err)
	}
}

func TestReleaseAfterLandFailure(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	// What land records on a refusal, with its old reason strings.
	for i, reason := range []string{"check failed", "conflict"} {
		e := lastEvent(t, repo, p, "a")
		e.State, e.Reason, e.Error = StateFailed, reason, "boom"
		if err := Record(repo, testRun, e.Agent, e); err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			break
		}
		if _, err := Start(repo, testRun, p, "a", who("B")); err != nil {
			t.Fatal(err)
		}
		if got := lastEvent(t, repo, p, "a").Attempt; got != 2 {
			t.Fatalf("after a land failure: attempt %d, want 2", got)
		}
	}
	if _, err := Start(repo, testRun, p, "a", who("C")); !errors.Is(err, ErrNoAttemptsLeft) {
		t.Fatalf("err = %v, want ErrNoAttemptsLeft", err)
	}
}

func TestReclaimRace(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeAgentFailed, "", false); err != nil {
		t.Fatal(err)
	}
	const n = 8
	errs := make(chan error, n)
	for i := range n {
		go func() {
			_, err := Start(repo, testRun, p, "a", who(string(rune('B'+i))))
			errs <- err
		}()
	}
	wins := 0
	for range n {
		err := <-errs
		switch {
		case err == nil:
			wins++
		case !errors.Is(err, ErrClaimed):
			t.Errorf("err = %v, want ErrClaimed", err)
		}
	}
	if wins != 1 {
		t.Fatalf("%d winners, want 1", wins)
	}
	if h, _ := History(repo, testRun, "a"); len(h) != 3 || h[2].Attempt != 2 {
		t.Fatalf("history = %+v", h)
	}
}

func TestReleaseThenStartFails(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := startPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	if err := Release(repo, testRun, p, "a", who("A"), ErrorTypeAgentFailed, "", false); err != nil {
		t.Fatal(err)
	}
	// Something already at the next worktree's path makes it fail.
	write(t, repo, filepath.Join(".mellifera", testRun, hexID("a")+"-2", "x"), "x\n")
	if _, err := Start(repo, testRun, p, "a", who("B")); err == nil {
		t.Fatal("start succeeded")
	}
	// The failed start takes back only its own claim: the history stays.
	h, err := History(repo, testRun, "a")
	if err != nil || len(h) != 2 || h[1].State != StateReleased {
		t.Fatalf("history = %+v, %v", h, err)
	}
}

// A release records who released and with what, so "out of credits" says
// whose provider and model ran out.
func TestReleaseRecordsProvider(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	if _, err := Start(repo, testRun, p, "a", who("A")); err != nil {
		t.Fatal(err)
	}
	w := Who{Agent: "A", Harness: "claude-code", Worker: "w2", Provider: "openai", Model: "gpt-6"}
	if err := Release(repo, testRun, p, "a", w, ErrorTypeOutOfCredits, "quota", false); err != nil {
		t.Fatal(err)
	}
	h, err := History(repo, testRun, "a")
	if err != nil {
		t.Fatal(err)
	}
	e := h[len(h)-1]
	if e.Provider != "openai" || e.Model != "gpt-6" || e.Worker != "w2" {
		t.Errorf("release event = %+v, want provider openai, model gpt-6, worker w2", e)
	}
}
