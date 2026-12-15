// Package render writes what graph computed: as the JSON a harness reads, or
// as a table of the waves for people. The JSON's field names are a contract
// (docs/SPEC.md).
package render

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"unicode"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

type planJSON struct {
	OK           bool          `json:"ok"`
	Version      int           `json:"version"`
	PlanID       string        `json:"plan_id"`
	Plan         string        `json:"plan"`
	CriticalPath []string      `json:"critical_path"`
	Waves        [][]string    `json:"waves"`
	Warnings     []problemJSON `json:"warnings"`
	Tasks        []taskJSON    `json:"tasks"` // in order: dependencies first
}

type taskJSON struct {
	ID             string           `json:"id"`
	Fingerprint    string           `json:"fingerprint"`
	Title          string           `json:"title"`
	Instructions   string           `json:"instructions"`
	Milestone      string           `json:"milestone"`
	Effort         string           `json:"effort"`
	Intelligence   string           `json:"intelligence"`
	Resources      *graph.Resources `json:"resources,omitempty"`
	Creates        []string         `json:"creates"`
	Area           []string         `json:"area"`
	DoneWhen       []string         `json:"done_when"`
	DependsOn      []string         `json:"depends_on"`
	Blocks         []string         `json:"blocks"`
	LeadsTo        []string         `json:"leads_to"`
	Wave           int              `json:"wave"`
	Priority       int              `json:"priority"`
	OnCriticalPath bool             `json:"on_critical_path"`
}

type problemsJSON struct {
	OK       bool          `json:"ok"`
	Errors   []problemJSON `json:"errors"`
	Warnings []problemJSON `json:"warnings"`
}

// problemJSON is one error or one warning. Task is empty when it's about the
// plan as a whole.
type problemJSON struct {
	Task    string `json:"task"`
	Field   string `json:"field"`
	Problem string `json:"problem"`
}

// JSON writes a valid plan.
func JSON(w io.Writer, p *graph.Plan) error {
	out := planJSON{
		OK: true, Version: p.Graph.Version, PlanID: p.ID, Plan: p.Graph.Plan,
		CriticalPath: p.CriticalPath, Waves: p.Waves, Warnings: []problemJSON{},
	}
	for _, x := range p.Warnings {
		out.Warnings = append(out.Warnings, problemJSON{x.Task, x.Field, x.Text})
	}
	for _, t := range p.Tasks {
		out.Tasks = append(out.Tasks, taskJSON{
			ID: t.ID, Fingerprint: t.Fingerprint, Title: t.Title, Instructions: t.Instructions,
			Milestone: t.Milestone, Effort: t.Effort, Intelligence: t.Intelligence, Resources: t.Resources,
			Creates: list(t.Creates), Area: list(t.Area), DoneWhen: list(t.DoneWhen),
			DependsOn: list(t.DependsOn), Blocks: list(t.Blocks), LeadsTo: list(t.LeadsTo),
			Wave: t.Wave, Priority: t.Priority, OnCriticalPath: t.OnCriticalPath,
		})
	}
	return write(w, out)
}

// Problems writes what's wrong with an invalid plan.
func Problems(w io.Writer, problems []graph.Problem) error {
	out := problemsJSON{Errors: []problemJSON{}, Warnings: []problemJSON{}}
	for _, p := range problems {
		out.Errors = append(out.Errors, problemJSON{p.Task, p.Field, p.Text})
	}
	return write(w, out)
}

func write(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // keep <, > and & readable in instructions
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// list makes an empty list [] rather than null.
func list(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// Text writes a valid plan as a table of its waves, for showing to Eli.
func Text(w io.Writer, p *graph.Plan) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%s in %s. Critical path: %s\n", line(p.Graph.Plan),
		count(len(p.Tasks), "task"), count(len(p.Waves), "wave"), strings.Join(p.CriticalPath, " → "))
	// The run doesn't wait for whole waves (mellifera next), so say so where
	// the waves are approved.
	fmt.Fprint(&b, "Waves show what can run side by side. During the run, each task starts as soon\nas what it needs has passed, so some may start earlier.\n\n")

	byID := map[string]graph.Planned{}
	for _, t := range p.Tasks {
		byID[t.ID] = t
	}
	table := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "WAVE\tTASK\tTITLE\tMILESTONE\tEFFORT\tINTELLIGENCE\tNEEDS")
	for i, wave := range p.Waves {
		for _, id := range wave {
			t := byID[id]
			needs := strings.Join(t.DependsOn, ", ")
			if needs == "" {
				needs = "–"
			}
			fmt.Fprintf(table, "%d\t%s\t%s\t%s\t%s\t%s\t%s\n", i+1, t.ID, line(t.Title), line(t.Milestone), t.Effort, t.Intelligence, needs)
		}
	}
	table.Flush() // can't fail: it writes to a strings.Builder

	fmt.Fprint(&b, "\nMilestones\n")
	for _, m := range p.Graph.Milestones {
		fmt.Fprintf(table, "  %s\t%s\n", line(m.ID), line(m.Name))
	}
	table.Flush()

	if len(p.Warnings) > 0 {
		fmt.Fprint(&b, "\nWarnings\n")
		for _, x := range p.Warnings {
			fmt.Fprintf(table, "  %s\t%s\n", x.Task, line(x.Text))
		}
		table.Flush()
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func count(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

// line fits text on one line: no line breaks, tabs or terminal control codes.
func line(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.Join(strings.Fields(s), " "))
}
