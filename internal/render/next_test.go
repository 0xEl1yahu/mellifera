package render

import (
	"bytes"
	"testing"
)

func TestNext(t *testing.T) {
	tests := []struct {
		name      string
		run, skip []string
		done      bool
		claims    []NextClaim
		golden    string // a file in testdata to compare with, or ""
		want      string // used when golden is ""
	}{
		{name: "some to run, one skipped", run: []string{"T2", "T3"}, skip: []string{"T4"}, golden: "testdata/next.json"},
		{name: "nil lists and done", done: true, want: `{
  "ok": true,
  "run": [],
  "skip": [],
  "done": true,
  "claims": []
}
`},
		{
			name: "with claims", run: []string{"T3"}, skip: []string{},
			claims: []NextClaim{
				{Task: "T1", Agent: "claude-code-7f3a", Attempt: 1, Worktree: "/repo/.mellifera/r1/5431"},
				{Task: "T2", Agent: "codex-91", Attempt: 2, Worktree: "/repo/.mellifera/r1/5432-3"},
			},
			golden: "testdata/next_claims.json",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := tt.want
			if tt.golden != "" {
				want = read(t, tt.golden)
			}
			var b bytes.Buffer
			if err := NextWithClaims(&b, tt.run, tt.skip, tt.done, tt.claims); err != nil {
				t.Fatal(err)
			}
			if b.String() != want {
				t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
			}
			// Next is NextWithClaims with no claims.
			if tt.claims == nil {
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
