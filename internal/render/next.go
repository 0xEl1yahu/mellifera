package render

import (
	"io"
)

// nextJSON is what `mellifera next` writes (docs/SPEC.md, "next").
type nextJSON struct {
	OK     bool        `json:"ok"`
	Run    []string    `json:"run"`
	Skip   []string    `json:"skip"`
	Done   bool        `json:"done"`
	Claims []NextClaim `json:"claims"`
}

// NextClaim is a task that is claimed right now.
type NextClaim struct {
	Task     string `json:"task"`
	Agent    string `json:"agent"`
	Attempt  int    `json:"attempt"`
	Worktree string `json:"worktree"`
}

// Next writes what to start now, what to skip, and whether the plan is done.
func Next(w io.Writer, run, skip []string, done bool) error {
	return NextWithClaims(w, run, skip, done, nil)
}

// NextWithClaims is Next with the tasks that are claimed right now.
func NextWithClaims(w io.Writer, run, skip []string, done bool, claims []NextClaim) error {
	if claims == nil {
		claims = []NextClaim{}
	}
	return write(w, nextJSON{OK: true, Run: list(run), Skip: list(skip), Done: done, Claims: claims})
}
