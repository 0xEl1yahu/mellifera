package render

import (
	"bytes"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/work"
)

func TestNext(t *testing.T) {
	tests := []struct {
		name      string
		run, skip []string
		done      bool
		claims    []NextClaim
		actions   []work.Action
		golden    string // a file in testdata to compare with, or ""
		want      string // used when golden is ""
	}{
		{name: "some to run, one skipped", run: []string{"T2", "T3"}, skip: []string{"T4"}, golden: "testdata/next.json"},
		{name: "nil lists and done", done: true, want: `{
  "ok": true,
  "run": [],
  "skip": [],
  "done": true,
  "claims": [],
  "actions": []
}
`},
		{
			name: "with claims", run: []string{"T3"}, skip: []string{},
			claims: []NextClaim{
				{Task: "T1", Agent: "claude-code-7f3a", Attempt: 1, Worktree: "/repo/.mellifera/r1/5431"},
				{Task: "T2", Agent: "codex-91", Attempt: 2, Worktree: "/repo/.mellifera/r1/5432-3"},
			},
			want: `{
  "ok": true,
  "run": [
    "T3"
  ],
  "skip": [],
  "done": false,
  "claims": [
    {
      "task": "T1",
      "agent": "claude-code-7f3a",
      "attempt": 1,
      "worktree": "/repo/.mellifera/r1/5431"
    },
    {
      "task": "T2",
      "agent": "codex-91",
      "attempt": 2,
      "worktree": "/repo/.mellifera/r1/5432-3"
    }
  ],
  "actions": []
}
`,
		},
		{
			name: "with actions", run: []string{"T3"},
			claims: []NextClaim{{Task: "T1", Agent: "claude-code-r1", Attempt: 1, Worktree: "/repo/.mellifera/r1/5431"}},
			actions: []work.Action{
				{Task: "T1", Do: work.DoLand, Why: "running, attempt 1 of 2: land once its subagent says it's finished",
					Commands: []string{"mellifera land T1 --run r1"}},
				{Task: "T2", Do: work.DoRetry, Why: "check-failed, attempt 1 of 2",
					Commands: []string{"mellifera start T2 --run r1", "mellifera brief T2 --run r1"}},
				{Task: "T4", Do: work.DoSkip, Why: "not started, downstream of failed task T2"},
			},
			golden: "testdata/next_actions.json",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := tt.want
			if tt.golden != "" {
				want = read(t, tt.golden)
			}
			var b bytes.Buffer
			if err := NextWithClaims(&b, tt.run, tt.skip, tt.done, tt.claims, tt.actions); err != nil {
				t.Fatal(err)
			}
			if b.String() != want {
				t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
			}
			// Next is NextWithClaims with no claims and no actions.
			if tt.claims == nil && tt.actions == nil {
				var old bytes.Buffer
				if err := Next(&old, tt.run, tt.skip, tt.done); err != nil {
					t.Fatal(err)
				}
				if old.String() != want {
					t.Errorf("Next:\n%s\nwant:\n%s", old.String(), want)
				}
			}
		})
	}
}
