package render

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/0xEl1yahu/mellifera/internal/graph"
	"github.com/0xEl1yahu/mellifera/internal/work"
)

// The report is built from the log's records only (docs/SPEC.md, `mellifera
// report`): what Mellifera saw, never what an agent claimed.

type reportJSON struct {
	OK           bool          `json:"ok"`
	Run          string        `json:"run"`
	Built        []builtJSON   `json:"built"`
	ChecksPassed []checkJSON   `json:"checks_passed"`
	Failed       []failedJSON  `json:"failed"`
	Skipped      []skippedJSON `json:"skipped"`
	Anomalies    []anomalyJSON `json:"anomalies,omitempty"`
}

type builtJSON struct {
	Task    string   `json:"task"`
	Creates []string `json:"creates"`
}

type checkJSON struct {
	Task     string `json:"task"`
	Command  string `json:"command"`
	ExitCode int    `json:"exit_code"`
}

type failedJSON struct {
	Task     string              `json:"task"`
	Attempts []failedAttemptJSON `json:"attempts"`
}

type failedAttemptJSON struct {
	Attempt   int    `json:"attempt"`
	ErrorType string `json:"error.type"`
	Error     string `json:"error"`
}

type skippedJSON struct {
	Task    string `json:"task"`
	Because string `json:"because"` // the failed task it needs
}

// maxAttempts is how many attempts a task has: the first try and one retry.
const maxAttempts = 2

// usesAttempt reports whether an ended attempt used one up: a land that
// failed, or a release for agent-failed. Out of credits, blocked by and
// released by hand don't.
func usesAttempt(a work.Attempt) bool {
	return a.Result == work.ResultFailure || a.ErrorType == work.ErrorTypeAgentFailed
}

// taskStatus says where a task stands from its attempts.
func taskStatus(as []work.Attempt) graph.TaskStatus {
	used := 0
	for _, a := range as {
		switch {
		case a.Result == work.ResultSuccess:
			return graph.StatusPassed
		case a.End.IsZero():
			return graph.StatusRunning
		case usesAttempt(a):
			used++
		}
	}
	if used >= maxAttempts {
		return graph.StatusFailed
	}
	return graph.StatusPending
}

// buildReport sorts the plan's tasks into the report's sections, in the
// plan's order. Tasks the plan doesn't have are left to the anomalies.
func buildReport(l *work.Log, p *graph.Plan) reportJSON {
	r := reportJSON{
		OK: true, Run: l.Run, Built: []builtJSON{}, ChecksPassed: []checkJSON{},
		Failed: []failedJSON{}, Skipped: []skippedJSON{},
	}
	attempts := map[string][]work.Attempt{}
	for _, t := range l.Tasks {
		attempts[t.Task] = t.Attempts
	}
	st := map[string]graph.TaskStatus{}
	for _, t := range p.Tasks {
		as := attempts[t.ID]
		st[t.ID] = taskStatus(as)
		for _, a := range as {
			for _, s := range a.Steps {
				if s.Name == "check" && s.ExitCode == 0 {
					r.ChecksPassed = append(r.ChecksPassed, checkJSON{Task: t.ID, Command: s.Command, ExitCode: s.ExitCode})
				}
			}
		}
		switch st[t.ID] {
		case graph.StatusPassed:
			r.Built = append(r.Built, builtJSON{Task: t.ID, Creates: list(t.Creates)})
		case graph.StatusFailed:
			f := failedJSON{Task: t.ID, Attempts: []failedAttemptJSON{}}
			for _, a := range as {
				if !a.End.IsZero() {
					f.Attempts = append(f.Attempts, failedAttemptJSON{Attempt: a.Number, ErrorType: string(a.ErrorType), Error: a.Error})
				}
			}
			r.Failed = append(r.Failed, f)
		}
	}
	for _, id := range graph.NotRun(p.Graph, st) {
		for _, f := range p.Tasks { // the first failed task, in order, that leads to it
			if st[f.ID] == graph.StatusFailed && slices.Contains(f.LeadsTo, id) {
				r.Skipped = append(r.Skipped, skippedJSON{Task: id, Because: f.ID})
				break
			}
		}
	}
	for _, a := range l.Anomalies {
		r.Anomalies = append(r.Anomalies, anomalyJSON{
			Kind: string(a.Kind), Task: a.Task, Ref: a.Ref, Index: a.Index, Detail: a.Detail,
		})
	}
	return r
}

// Report writes the end-of-run report as JSON.
func Report(w io.Writer, l *work.Log, p *graph.Plan) error {
	return write(w, buildReport(l, p))
}

// errorLines is how many of an error's last lines the text keeps.
const errorLines = 20

// ReportText writes the report as short lists, with each error cut to its
// last errorLines lines.
func ReportText(w io.Writer, l *work.Log, p *graph.Plan) error {
	r := buildReport(l, p)
	var b strings.Builder
	fmt.Fprintf(&b, "Report for run %s\n", line(r.Run))

	section := func(name string, n int) bool {
		fmt.Fprintf(&b, "\n%s\n", name)
		if n == 0 {
			fmt.Fprintln(&b, "  none")
		}
		return n > 0
	}
	section("Built", len(r.Built))
	for _, t := range r.Built {
		fmt.Fprintf(&b, "  %s", line(t.Task))
		if len(t.Creates) > 0 {
			fmt.Fprintf(&b, "  creates %s", line(strings.Join(t.Creates, ", ")))
		}
		fmt.Fprintln(&b)
	}
	section("Checks passed", len(r.ChecksPassed))
	for _, c := range r.ChecksPassed {
		fmt.Fprintf(&b, "  %s  %s\n", line(c.Task), line(c.Command))
	}
	section("Failed", len(r.Failed))
	for _, f := range r.Failed {
		fmt.Fprintf(&b, "  %s\n", line(f.Task))
		for _, a := range f.Attempts {
			fmt.Fprintf(&b, "    attempt %d  %s\n", a.Attempt, dash(line(a.ErrorType)))
			for _, l := range lastLines(a.Error, errorLines) {
				fmt.Fprintf(&b, "      %s\n", l)
			}
		}
	}
	section("Skipped", len(r.Skipped))
	for _, s := range r.Skipped {
		fmt.Fprintf(&b, "  %s  because %s failed\n", line(s.Task), line(s.Because))
	}
	if len(r.Anomalies) > 0 {
		fmt.Fprint(&b, "\nAnomalies\n")
		for _, a := range r.Anomalies {
			fmt.Fprintf(&b, "  %s  %s  %s#%d  %s\n", line(a.Kind), dash(line(a.Task)), line(a.Ref), a.Index, line(a.Detail))
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// lastLines is the last n lines of an error, each made safe to print. If it
// cuts any, its first line says how many.
func lastLines(s string, n int) []string {
	ls := strings.Split(strings.ReplaceAll(strings.TrimRight(s, "\r\n"), "\r\n", "\n"), "\n")
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	if len(ls) > n {
		out = append(out, fmt.Sprintf("(%d earlier lines cut)", len(ls)-n))
		ls = ls[len(ls)-n:]
	}
	for _, l := range ls {
		out = append(out, line(l))
	}
	return out
}
