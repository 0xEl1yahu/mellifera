package work

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// A claim with a record that can't be read can't be acted on safely: start,
// land and release refuse it clearly, naming where to look, instead of
// guessing or failing with a parse error; clean keeps its work.
func TestUnreadableClaim(t *testing.T) {
	needGit(t)
	repo := commitRepo(t)
	p := landPlan(t, graph.Task{ID: "a", Area: []string{"src"}})
	wt, err := Start(repo, testRun, p, "a", who("A"))
	if err != nil {
		t.Fatal(err)
	}
	WriteRaw(t, repo, claimRef(testRun, "a"), RawCommit{Msg: "{oops", Time: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)})

	for name, act := range map[string]func() error{
		"start again": func() error { _, err := Start(repo, testRun, p, "a", who("A")); return err },
		"land":        func() error { return Land(repo, testRun, p, "a", who("A")) },
		"release":     func() error { return Release(repo, testRun, p, "a", who("A"), ErrorTypeReleased, "", false) },
	} {
		err := act()
		var ue *UnreadableClaimError
		if !errors.Is(err, ErrUnreadableClaim) || !errors.As(err, &ue) || ue.Task != "a" || ue.Index != 2 ||
			!strings.Contains(err.Error(), "mellifera log") {
			t.Errorf("%s: err = %v, want ErrUnreadableClaim for a, record 2, pointing at mellifera log", name, err)
		}
	}

	c, err := Clean(repo, testRun, true)
	if err != nil {
		t.Fatalf("clean: %v", err)
	}
	kept := false
	for _, k := range c.Kept {
		kept = kept || (k.Path == wt && strings.Contains(k.Why, "unreadable"))
	}
	if !kept {
		t.Errorf("clean --force didn't keep the worktree of an unreadable claim: %+v", c)
	}
}
