package render

import "io"

type startedJSON struct {
	OK       bool   `json:"ok"`
	Task     string `json:"task"`
	Worktree string `json:"worktree"`
	Branch   string `json:"branch"`
}

type landedJSON struct {
	OK     bool   `json:"ok"`
	Task   string `json:"task"`
	Landed bool   `json:"landed"`
}

// Started writes the result of a successful start.
func Started(w io.Writer, task, worktree, branch string) error {
	return write(w, startedJSON{OK: true, Task: task, Worktree: worktree, Branch: branch})
}

// Landed writes the result of a successful land.
func Landed(w io.Writer, task string) error {
	return write(w, landedJSON{OK: true, Task: task, Landed: true})
}

// Refused writes why start or land refused a task, in the same shape as the
// errors of an invalid plan. field names what refused it.
func Refused(w io.Writer, task, field, problem string) error {
	return write(w, problemsJSON{
		Errors:   []problemJSON{{Task: task, Field: field, Problem: problem}},
		Warnings: []problemJSON{},
	})
}
