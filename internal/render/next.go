package render

import (
	"io"
)

// nextJSON is what `mellifera next` writes (docs/SPEC.md, "next").
type nextJSON struct {
	OK   bool     `json:"ok"`
	Run  []string `json:"run"`
	Skip []string `json:"skip"`
	Done bool     `json:"done"`
}

// Next writes what to start now, what to skip, and whether the plan is done.
func Next(w io.Writer, run, skip []string, done bool) error {
	return write(w, nextJSON{OK: true, Run: list(run), Skip: list(skip), Done: done})
}
