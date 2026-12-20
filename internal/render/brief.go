package render

import (
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/0xEl1yahu/mellifera/internal/work"
)

type briefJSON struct {
	OK           bool             `json:"ok"`
	Task         string           `json:"task"`
	Title        string           `json:"title"`
	Attempt      int              `json:"attempt"`
	Instructions string           `json:"instructions"`
	Area         []string         `json:"area"`
	Worktree     string           `json:"worktree"`
	Branch       string           `json:"branch"`
	DoneWhen     []string         `json:"done_when"`
	Dependencies []dependencyJSON `json:"dependencies"`
	Previous     *previousJSON    `json:"previous,omitempty"`     // on a retry only
	EarlierWork  *earlierWorkJSON `json:"earlier_work,omitempty"` // on a later claim, while its work is there
}

type earlierWorkJSON struct {
	Worktree string `json:"worktree,omitempty"`
	Branch   string `json:"branch,omitempty"`
	Commit   string `json:"commit,omitempty"`
}

type dependencyJSON struct {
	Task     string   `json:"task"`
	Creates  []string `json:"creates"`
	Revision string   `json:"landed_revision,omitempty"` // left out when none is recorded
}

type previousJSON struct {
	Attempt   int    `json:"attempt"`
	ErrorType string `json:"error.type"`
	Error     string `json:"error"`
}

// Brief writes the subagent's brief as JSON.
func Brief(w io.Writer, b *work.TaskBrief) error {
	out := briefJSON{
		OK: true, Task: b.Task, Title: b.Title, Attempt: b.Attempt, Instructions: b.Instructions,
		Area: list(b.Area), Worktree: b.Worktree, Branch: b.Branch, DoneWhen: list(b.DoneWhen),
		Dependencies: []dependencyJSON{},
	}
	for _, d := range b.Dependencies {
		out.Dependencies = append(out.Dependencies, dependencyJSON{Task: d.Task, Creates: list(d.Creates), Revision: d.Revision})
	}
	if p := b.Previous; p != nil {
		out.Previous = &previousJSON{Attempt: p.Attempt, ErrorType: string(p.ErrorType), Error: p.Error}
	}
	if e := b.EarlierWork; e != nil {
		out.EarlierWork = &earlierWorkJSON{Worktree: e.Worktree, Branch: e.Branch, Commit: e.Commit}
	}
	return write(w, out)
}

// briefRules end every brief (docs/SPEC.md, brief).
var briefRules = []string{
	"Work only in the worktree above, never in the main folder.",
	"Change only the paths in your area. If the work needs more, stop and say so.",
	"Say when you are finished.",
	"Do not run `land`: the harness does.",
}

// BriefText writes the brief as a prompt to paste to a subagent.
func BriefText(w io.Writer, b *work.TaskBrief) error {
	var s strings.Builder
	fmt.Fprintf(&s, "Task %s: %s (attempt %d)\n", line(b.Task), line(b.Title), b.Attempt)
	fmt.Fprintf(&s, "\nInstructions\n%s\n", block(b.Instructions))
	fmt.Fprintf(&s, "\nWork here\n  worktree: %s\n  branch: %s\n", line(b.Worktree), line(b.Branch))
	s.WriteString("\nYou may change only these paths\n")
	for _, a := range b.Area {
		fmt.Fprintf(&s, "  - %s\n", line(a))
	}
	s.WriteString("\nChecks that run when it lands, in order\n")
	for i, c := range b.DoneWhen {
		fmt.Fprintf(&s, "  %d. %s\n", i+1, line(c))
	}
	if len(b.Dependencies) > 0 {
		s.WriteString("\nTasks it depends on\n")
		for _, d := range b.Dependencies {
			creates := "nothing listed"
			if len(d.Creates) > 0 {
				creates = line(strings.Join(d.Creates, ", "))
			}
			fmt.Fprintf(&s, "  - %s creates: %s\n", line(d.Task), creates)
			if d.Revision != "" {
				fmt.Fprintf(&s, "    landed revision: %s\n", line(d.Revision))
			}
		}
	}
	if p := b.Previous; p != nil {
		fmt.Fprintf(&s, "\nThe previous attempt (%d) ended with %s\n%s\n", p.Attempt, line(string(p.ErrorType)), block(p.Error))
	}
	if e := b.EarlierWork; e != nil {
		s.WriteString("\nEarlier work on this task, not in your worktree\n")
		if e.Worktree != "" {
			fmt.Fprintf(&s, "  worktree: %s\n", line(e.Worktree))
		}
		if e.Branch != "" {
			fmt.Fprintf(&s, "  branch: %s at %s\n", line(e.Branch), line(e.Commit))
		}
	}
	s.WriteString("\nRules\n")
	for _, r := range briefRules {
		fmt.Fprintf(&s, "  - %s\n", r)
	}
	_, err := io.WriteString(w, s.String())
	return err
}

// block keeps the line breaks of a longer text, and drops its tabs, carriage
// returns and terminal control codes.
func block(s string) string {
	s = strings.TrimRight(s, "\n")
	return strings.Map(func(r rune) rune {
		if r == '\n' || !unicode.IsControl(r) {
			return r
		}
		return -1
	}, s)
}
