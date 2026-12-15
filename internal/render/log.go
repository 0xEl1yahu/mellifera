package render

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
	"time"
	"unicode/utf8"

	"github.com/0xEl1yahu/mellifera/internal/work"
)

// The JSON keys that exist in the spec's attribute table are used as they
// are written there (docs/SPEC.md, Runs, agents and telemetry).

type logJSON struct {
	OK        bool          `json:"ok"`
	Run       string        `json:"run"`
	Tasks     []taskLogJSON `json:"tasks"`
	Records   []recordJSON  `json:"records"`
	Totals    totalsJSON    `json:"totals"`
	Anomalies []anomalyJSON `json:"anomalies,omitempty"`
}

type taskLogJSON struct {
	Task     string        `json:"task"`
	Attempts []attemptJSON `json:"attempts"`
}

type attemptJSON struct {
	Attempt        int        `json:"attempt"`
	AgentID        string     `json:"gen_ai.agent.id"`
	AgentName      string     `json:"gen_ai.agent.name"`
	Worker         string     `json:"mellifera.worker"`
	Provider       string     `json:"gen_ai.provider.name"`
	Model          string     `json:"gen_ai.request.model"`
	Worktree       string     `json:"mellifera.worktree.path"`
	Branch         string     `json:"vcs.ref.head.name"`
	PreviousBranch string     `json:"previous_branch"`
	StartTime      string     `json:"start_time"`
	EndTime        string     `json:"end_time"` // "" while the attempt is running
	Result         string     `json:"mellifera.task.run.result"`
	ErrorType      string     `json:"error.type"`
	Error          string     `json:"error"`
	Steps          []stepJSON `json:"steps,omitempty"`
}

// stepJSON is one step a land ran for an attempt: the merge or a check.
type stepJSON struct {
	Name       string `json:"name"`
	Command    string `json:"command,omitempty"`
	ExitCode   int    `json:"exit_code"`
	DurationMS int64  `json:"duration_ms"`
}

type recordJSON struct {
	Time           string            `json:"time"`
	SeverityNumber int               `json:"severity_number"`
	SeverityText   string            `json:"severity_text"`
	TraceID        string            `json:"trace_id"`
	SpanID         string            `json:"span_id"`
	Attributes     map[string]string `json:"attributes"`
	Body           string            `json:"body"`
	Truncated      bool              `json:"truncated,omitempty"` // only the body's end is kept
}

type anomalyJSON struct {
	Kind   string `json:"kind"`
	Task   string `json:"task"`
	Ref    string `json:"ref"`
	Index  int    `json:"index"`
	Detail string `json:"detail"`
}

// maxBody is how much of a body is kept: its last 64 KiB (docs/SPEC.md,
// Reading imperfect records).
const maxBody = 64 << 10

// tail keeps the last maxBody bytes of body, from the first whole
// character, and reports whether it cut anything.
func tail(body string) (string, bool) {
	if len(body) <= maxBody {
		return body, false
	}
	body = body[len(body)-maxBody:]
	// A character is at most 4 bytes, so at most 3 belong to one cut in half.
	for i := 0; i < utf8.UTFMax-1 && body != "" && !utf8.RuneStart(body[0]); i++ {
		body = body[1:]
	}
	return body, true
}

type totalsJSON struct {
	TasksLanded     int            `json:"tasks_landed"`
	TasksFailed     int            `json:"tasks_failed"`
	TasksRunning    int            `json:"tasks_running"`
	TasksNotStarted int            `json:"tasks_not_started"`
	Attempts        int            `json:"attempts"`
	Refusals        map[string]int `json:"refusals"` // by error.type
}

// when writes a time as UTC, or "" for the zero time.
func when(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// Log writes a run's log as JSON.
func Log(w io.Writer, l *work.Log) error {
	out := logJSON{
		OK: true, Run: l.Run, Tasks: []taskLogJSON{}, Records: []recordJSON{},
		Totals: totalsJSON{
			TasksLanded: l.Totals.Landed, TasksFailed: l.Totals.Failed,
			TasksRunning: l.Totals.Running, TasksNotStarted: l.Totals.NotStarted,
			Attempts: l.Totals.Attempts, Refusals: map[string]int{},
		},
	}
	for e, n := range l.Totals.Refusals {
		out.Totals.Refusals[string(e)] = n
	}
	for _, t := range l.Tasks {
		tj := taskLogJSON{Task: t.Task, Attempts: []attemptJSON{}}
		for _, a := range t.Attempts {
			tj.Attempts = append(tj.Attempts, attemptJSON{
				Attempt: a.Number, AgentID: a.Agent, AgentName: a.Harness, Worker: a.Worker,
				Provider: a.Provider, Model: a.Model, Worktree: a.Worktree, Branch: a.Branch,
				PreviousBranch: a.PreviousBranch, StartTime: when(a.Start), EndTime: when(a.End),
				Result: string(a.Result), ErrorType: string(a.ErrorType), Error: a.Error,
				Steps: steps(a.Steps),
			})
		}
		out.Tasks = append(out.Tasks, tj)
	}
	for _, r := range l.Records {
		attrs := r.Attributes
		if attrs == nil {
			attrs = map[string]string{}
		}
		body, cut := tail(r.Body)
		out.Records = append(out.Records, recordJSON{
			Time: when(r.Time), SeverityNumber: int(r.SeverityNumber), SeverityText: r.SeverityText,
			TraceID: r.TraceID, SpanID: r.SpanID, Attributes: attrs, Body: body, Truncated: cut,
		})
	}
	for _, a := range l.Anomalies {
		out.Anomalies = append(out.Anomalies, anomalyJSON{
			Kind: string(a.Kind), Task: a.Task, Ref: a.Ref, Index: a.Index, Detail: a.Detail,
		})
	}
	return write(w, out)
}

// LogText writes a run's log: the plan's approved versions, if any, a table
// of tasks and attempts, the refusals counted by error type, any anomalies,
// then the totals.
func LogText(w io.Writer, l *work.Log) error {
	var b strings.Builder
	fmt.Fprintf(&b, "Run %s\n\n", line(l.Run))
	table := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	// The plan's approved versions, from their approval records.
	approvals := 0
	for _, r := range l.Records {
		a := r.Attributes
		if a["mellifera.approved_by"] == "" || a["error.type"] != "" {
			continue
		}
		if approvals++; approvals == 1 {
			fmt.Fprint(&b, "Plan versions\n")
		}
		fmt.Fprintf(table, "  %s\t%s\tapproved by %s\n", dash(line(a["mellifera.plan.version"])),
			dash(line(a["mellifera.plan.id"])), line(a["mellifera.approved_by"]))
	}
	if approvals > 0 {
		table.Flush()
		fmt.Fprintln(&b)
	}
	fmt.Fprintln(table, "TASK\tATTEMPT\tRESULT\tERROR_TYPE\tAGENT\tMODEL\tCHECKS\tWORKTREE\tDURATION")
	for _, t := range l.Tasks {
		if len(t.Attempts) == 0 {
			fmt.Fprintf(table, "%s\t–\tnot started\t–\t–\t–\t–\t–\t–\n", line(t.Task))
		}
		for _, a := range t.Attempts {
			result, duration := string(a.Result), "–"
			switch {
			case a.End.IsZero():
				result, duration = "running", "running"
				if !l.Now.IsZero() && !a.Start.IsZero() && !l.Now.Before(a.Start) {
					duration = l.Now.Sub(a.Start).Round(time.Second).String() + " so far"
				}
			case !a.End.Before(a.Start):
				duration = a.End.Sub(a.Start).Round(time.Second).String()
			}
			fmt.Fprintf(table, "%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", line(t.Task), a.Number,
				dash(line(result)), dash(line(string(a.ErrorType))), dash(line(a.Agent)),
				dash(line(a.Model)), checks(a.Steps), dash(line(a.Worktree)), duration)
		}
	}
	table.Flush() // can't fail: it writes to a strings.Builder

	fmt.Fprint(&b, "\nRefusals\n")
	if len(l.Totals.Refusals) == 0 {
		fmt.Fprintln(&b, "  none")
	}
	types := make([]string, 0, len(l.Totals.Refusals))
	for e := range l.Totals.Refusals {
		types = append(types, string(e))
	}
	sort.Strings(types)
	for _, e := range types {
		fmt.Fprintf(table, "  %s\t%d\n", dash(line(e)), l.Totals.Refusals[work.ErrorType(e)])
	}
	table.Flush()

	if len(l.Anomalies) > 0 {
		fmt.Fprint(&b, "\nAnomalies\n")
		for _, a := range l.Anomalies {
			fmt.Fprintf(table, "  %s\t%s\t%s#%d\t%s\n", line(string(a.Kind)), dash(line(a.Task)),
				line(a.Ref), a.Index, line(a.Detail))
		}
		table.Flush()
	}

	t := l.Totals
	fmt.Fprintf(&b, "\nTotals\n  tasks: %d landed, %d failed, %d running, %d not started\n  attempts: %d\n",
		t.Landed, t.Failed, t.Running, t.NotStarted, t.Attempts)
	_, err := io.WriteString(w, b.String())
	return err
}

// dash stands for a value that is missing.
func dash(s string) string {
	if s == "" {
		return "–"
	}
	return s
}

func steps(ss []work.Step) []stepJSON {
	var out []stepJSON
	for _, s := range ss {
		out = append(out, stepJSON{Name: s.Name, Command: s.Command, ExitCode: s.ExitCode, DurationMS: s.Duration.Milliseconds()})
	}
	return out
}

// checks is how many of an attempt's checks passed, of how many ran, or "–"
// if none ran.
func checks(ss []work.Step) string {
	passed, ran := 0, 0
	for _, s := range ss {
		if s.Name == "check" {
			ran++
			if s.ExitCode == 0 {
				passed++
			}
		}
	}
	if ran == 0 {
		return "–"
	}
	return fmt.Sprintf("%d/%d", passed, ran)
}
