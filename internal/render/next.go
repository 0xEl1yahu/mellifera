package render

import (
	"io"

	"github.com/0xEl1yahu/mellifera/internal/work"
)

// nextJSON is what `mellifera next` writes (docs/SPEC.md, "next").
type nextJSON struct {
	OK      bool         `json:"ok"`
	Run     []string     `json:"run"`
	Skip    []string     `json:"skip"`
	Done    bool         `json:"done"`
	Claims  []NextClaim  `json:"claims"`
	Actions []actionJSON `json:"actions"`
}

// NextClaim is a task that is claimed right now.
type NextClaim struct {
	Task     string `json:"task"`
	Agent    string `json:"agent"`
	Attempt  int    `json:"attempt"`
	Worktree string `json:"worktree"`
}

// actionJSON is one task's next action (docs/SPEC.md, `next --run`: actions).
type actionJSON struct {
	Task     string   `json:"task"`
	Do       string   `json:"do"`
	Why      string   `json:"why"`
	Commands []string `json:"commands"`
}

// Next writes what to start now, what to skip, and whether the plan is done.
func Next(w io.Writer, run, skip []string, done bool) error {
	return NextWithClaims(w, run, skip, done, nil, nil)
}

// NextWithClaims is Next with the tasks that are claimed right now and each
// task's next action.
func NextWithClaims(w io.Writer, run, skip []string, done bool, claims []NextClaim, actions []work.Action) error {
	if claims == nil {
		claims = []NextClaim{}
	}
	out := nextJSON{OK: true, Run: list(run), Skip: list(skip), Done: done, Claims: claims, Actions: []actionJSON{}}
	for _, a := range actions {
		out.Actions = append(out.Actions, actionJSON{Task: a.Task, Do: string(a.Do), Why: a.Why, Commands: list(a.Commands)})
	}
	return write(w, out)
}
