package render

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/0xEl1yahu/mellifera/internal/work"
)

// sampleLog is a run with a task landed on its second attempt, one still
// running, one not started, and two refusals. The times are fixed.
func sampleLog() *work.Log {
	t0 := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	return &work.Log{
		Run: "rate-limits",
		Tasks: []work.TaskLog{
			{Task: "T1", Attempts: []work.Attempt{
				{
					Number: 1, Agent: "claude-code-7f3a", Harness: "claude-code", Worker: "T1-haiku",
					Provider: "anthropic", Model: "claude-haiku", Worktree: "/repo/.mellifera/rate-limits/5431",
					Branch: "mellifera-work/rate-limits/5431", Start: t0, End: t0.Add(95 * time.Second),
					Result: work.ResultFailure, ErrorType: work.ErrorTypeCheckFailed, Error: "go test ./...\nFAIL",
				},
				{
					Number: 2, Agent: "codex-91", Harness: "codex", Provider: "openai", Model: "gpt-6",
					Worktree: "/repo/.mellifera/rate-limits/5431-2", Branch: "mellifera-work/rate-limits/5431-2",
					PreviousBranch: "mellifera-work/rate-limits/5431",
					Start:          t0.Add(2 * time.Minute), End: t0.Add(7 * time.Minute), Result: work.ResultSuccess,
				},
			}},
			{Task: "T2", Attempts: []work.Attempt{
				{
					Number: 1, Agent: "codex-91", Harness: "codex", Worktree: "/repo/.mellifera/rate-limits/5432",
					Branch: "mellifera-work/rate-limits/5432", Start: t0.Add(8 * time.Minute),
				},
			}},
			{Task: "T3"},
		},
		Records: []work.TimedRecord{
			{
				LogRecord: work.LogRecord{
					SeverityNumber: work.SeverityWarn, SeverityText: "WARN", TraceID: "run:rate-limits",
					SpanID: "T2#1", Attributes: map[string]string{"error.type": "not-ready"}, Body: "T1 hasn't landed",
				},
				Time: t0.Add(time.Minute),
			},
			{
				LogRecord: work.LogRecord{
					SeverityNumber: work.SeverityWarn, SeverityText: "WARN", TraceID: "run:rate-limits",
					SpanID: "T3#1", Attributes: map[string]string{"error.type": "not-ready"}, Body: "T2 hasn't landed",
				},
				Time: t0.Add(9 * time.Minute),
			},
		},
		Totals: work.Totals{
			Landed: 1, Running: 1, NotStarted: 1, Attempts: 3,
			Refusals: map[work.ErrorType]int{work.ErrorTypeNotReady: 2},
		},
	}
}

func TestLog(t *testing.T) {
	tests := []struct {
		name   string
		render func(*bytes.Buffer, *work.Log) error
		log    *work.Log
		golden string
	}{
		{"json", func(b *bytes.Buffer, l *work.Log) error { return Log(b, l) }, sampleLog(), "testdata/log.json"},
		{"text", func(b *bytes.Buffer, l *work.Log) error { return LogText(b, l) }, sampleLog(), "testdata/log.txt"},
		{"json, empty run", func(b *bytes.Buffer, l *work.Log) error { return Log(b, l) }, &work.Log{Run: "r"}, "testdata/log_empty.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b bytes.Buffer
			if err := tt.render(&b, tt.log); err != nil {
				t.Fatal(err)
			}
			if want := read(t, tt.golden); b.String() != want {
				t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
			}
		})
	}
}

// Control codes and line breaks in what an agent wrote stay out of the text.
func TestLogTextKeepsControlCodesOut(t *testing.T) {
	l := sampleLog()
	l.Tasks[0].Attempts[0].Agent = "evil\x1b[31m\nagent"
	l.Tasks[0].Attempts[0].Worktree = "/tmp/a\tb\r"
	var b bytes.Buffer
	if err := LogText(&b, l); err != nil {
		t.Fatal(err)
	}
	for _, r := range b.String() {
		if r < ' ' && r != '\n' {
			t.Fatalf("control code %q in:\n%s", r, b.String())
		}
	}
	if !strings.Contains(b.String(), "evil[31m agent") {
		t.Errorf("text = %s", b.String())
	}
}

// Each attempt shows the steps its land ran: in JSON every step, in the
// table how many checks passed out of how many ran.
func TestLogSteps(t *testing.T) {
	l := sampleLog()
	l.Tasks[0].Attempts[0].Steps = []work.Step{
		{Name: "merge", Duration: 120 * time.Millisecond},
		{Name: "check", Command: "go test ./...", Duration: 3 * time.Second},
		{Name: "check", Command: "go vet ./...", ExitCode: 1, Duration: time.Second},
	}
	var b bytes.Buffer
	if err := Log(&b, l); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"steps": [`, `"name": "merge"`, `"command": "go vet ./..."`, `"exit_code": 1`, `"duration_ms": 3000`} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("JSON lacks %s:\n%s", want, b.String())
		}
	}
	b.Reset()
	if err := LogText(&b, l); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "CHECKS") || !strings.Contains(b.String(), " 1/2 ") {
		t.Errorf("table lacks a CHECKS column showing 1/2:\n%s", b.String())
	}
}

// The plan's approved versions are records in the log: the JSON keeps them
// with the rest, and the text lists them, oldest first, before the table.
func TestLogPlanVersions(t *testing.T) {
	l := sampleLog()
	for _, v := range []work.PlanVersion{{PlanID: "pl_aaa", Version: 1, ApprovedBy: "Eli"}, {PlanID: "pl_bbb", Version: 2, ApprovedBy: "Eli\x1b"}} {
		l.Records = append(l.Records, work.TimedRecord{LogRecord: work.ApprovalRecord("rate-limits", v)})
	}
	var b bytes.Buffer
	if err := Log(&b, l); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `"mellifera.approved_by": "Eli"`) || !strings.Contains(b.String(), `"mellifera.plan.version": "2"`) {
		t.Errorf("JSON lacks the approvals:\n%s", b.String())
	}
	b.Reset()
	if err := LogText(&b, l); err != nil {
		t.Fatal(err)
	}
	want := "Run rate-limits\n\nPlan versions\n  1  pl_aaa  approved by Eli\n  2  pl_bbb  approved by Eli\n\nTASK"
	if !strings.HasPrefix(b.String(), want) {
		t.Errorf("text:\n%s\nwant it to start:\n%s", b.String(), want)
	}
	// With no approvals, the section isn't shown.
	b.Reset()
	if err := LogText(&b, sampleLog()); err != nil || strings.Contains(b.String(), "Plan versions") {
		t.Errorf("text with no approvals: %v\n%s", err, b.String())
	}
}
