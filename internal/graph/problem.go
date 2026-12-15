package graph

import "errors"

// Problem is one thing wrong with a plan. Load returns every Problem it finds,
// joined, and so does Compute; Problems takes them apart again.
type Problem struct {
	Task  string // the task's ID; empty if it isn't about a task with one
	Field string // the input field, like "depends_on" or "milestones[1].id"
	Text  string // what's wrong, for people
	Kind  error  // what's wrong, for errors.Is: one of the Err values below
}

func (p Problem) Error() string {
	s := p.Text
	if p.Field != "" {
		s = p.Field + ": " + s
	}
	if p.Task != "" {
		s = "task " + p.Task + ": " + s
	}
	return s
}

func (p Problem) Unwrap() error { return p.Kind }

// The kinds of problem.
var (
	ErrBadJSON             = errors.New("not valid JSON")
	ErrWrongType           = errors.New("wrong type")
	ErrUnknownField        = errors.New("unknown field")
	ErrVersion             = errors.New("unsupported version")
	ErrMissingField        = errors.New("missing or empty")
	ErrNotOneLine          = errors.New("not one line")
	ErrBadID               = errors.New("bad id")
	ErrDuplicateID         = errors.New("duplicate")
	ErrUnknownDependency   = errors.New("unknown dependency")
	ErrCycle               = errors.New("cycle")
	ErrUndeclaredMilestone = errors.New("undeclared milestone")
	ErrBadEffort           = errors.New("bad effort")
	ErrBadIntelligence     = errors.New("bad intelligence")
	ErrEmptyDoneWhen       = errors.New("empty done_when")
	ErrBadResources        = errors.New("bad resources")
	ErrBadArea             = errors.New("bad area")

	ErrDuplicateFingerprint = errors.New("duplicate fingerprint") // from Compute
)

// Problems lists the Problems in an error from Load or Compute, in the order found. It's
// empty if err is about something else, such as a failed read.
func Problems(err error) []Problem {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		var out []Problem
		for _, e := range joined.Unwrap() {
			out = append(out, Problems(e)...)
		}
		return out
	}
	var p Problem
	if errors.As(err, &p) {
		return []Problem{p}
	}
	return nil
}
