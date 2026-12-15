package render

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/0xEl1yahu/mellifera/internal/work"
)

// logOut is the part of Log's JSON these tests look at.
type logOut struct {
	Records []struct {
		Body      string `json:"body"`
		Truncated bool   `json:"truncated"`
	} `json:"records"`
	Anomalies []struct {
		Kind, Task, Ref, Detail string
		Index                   int
	} `json:"anomalies"`
}

// both renders l as JSON and text, checks the JSON is valid and the text is
// UTF-8 with no control codes, and returns them.
func both(t *testing.T, l *work.Log) (string, string) {
	t.Helper()
	var j, x bytes.Buffer
	if err := Log(&j, l); err != nil {
		t.Fatal(err)
	}
	if !json.Valid(j.Bytes()) {
		t.Fatalf("invalid JSON:\n%.2000s", j.String())
	}
	if err := LogText(&x, l); err != nil {
		t.Fatal(err)
	}
	if !utf8.ValidString(x.String()) {
		t.Fatalf("text isn't UTF-8: %q", x.String())
	}
	for _, r := range x.String() {
		if r != '\n' && unicode.IsControl(r) {
			t.Fatalf("control code %q in:\n%s", r, x.String())
		}
	}
	return j.String(), x.String()
}

func withBody(body string) *work.Log {
	l := &work.Log{Run: "r"}
	l.Records = []work.TimedRecord{{LogRecord: work.LogRecord{Body: body}}}
	return l
}

func TestLogNoisy(t *testing.T) {
	const max = 64 << 10
	tests := []struct {
		name      string
		body      string
		want      string
		truncated bool
	}{
		{"short", "ok", "ok", false},
		{"exactly 64 KiB", strings.Repeat("a", max), strings.Repeat("a", max), false},
		{"1 MiB", strings.Repeat("a", 1<<20) + "END", strings.Repeat("a", max-3) + "END", true},
		// The cut falls inside "é": the half character is dropped too.
		{"cut inside a character", "é" + strings.Repeat("b", max-1), strings.Repeat("b", max-1), true},
		{"control codes and bad bytes", "a\x00b\x1b[31mc\nd\xff", "a\x00b\x1b[31mc\nd�", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			js, _ := both(t, withBody(tt.body))
			var out logOut
			if err := json.Unmarshal([]byte(js), &out); err != nil {
				t.Fatal(err)
			}
			r := out.Records[0]
			if r.Body != tt.want || r.Truncated != tt.truncated {
				t.Errorf("body of %d bytes, truncated %v; want %d bytes, truncated %v",
					len(r.Body), r.Truncated, len(tt.want), tt.truncated)
			}
			if strings.Contains(js, `"truncated"`) != tt.truncated {
				t.Errorf("JSON says truncated only when cut:\n%.300s", js)
			}
		})
	}
}

// Many refusals are counted in the text and all kept in the JSON.
func TestLogManyRefusals(t *testing.T) {
	l := &work.Log{Run: "r", Totals: work.Totals{Refusals: map[work.ErrorType]int{"claimed": 10000}}}
	for i := range 10000 {
		l.Records = append(l.Records, work.TimedRecord{LogRecord: work.LogRecord{
			SeverityNumber: work.SeverityWarn, SeverityText: "WARN", SpanID: "a#1",
			Attributes: map[string]string{"error.type": "claimed"}, Body: fmt.Sprintf("refusal %d", i),
		}})
	}
	js, text := both(t, l)
	var out logOut
	if err := json.Unmarshal([]byte(js), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Records) != 10000 {
		t.Errorf("JSON has %d records, want 10000", len(out.Records))
	}
	if !regexp.MustCompile(`(?m)^  claimed +10000$`).MatchString(text) || strings.Count(text, "\n") > 12 {
		t.Errorf("text:\n%s", text)
	}
}

func TestLogAnomalies(t *testing.T) {
	l := withBody("x")
	l.Anomalies = []work.Anomaly{
		{Kind: work.AnomalyDuplicate, Task: "T1", Ref: "refs/mellifera/r/5431", Index: 2, Detail: "same as record 1"},
		{Kind: work.AnomalyUnreadable, Ref: "refs/mellifera/r/_log", Index: 0, Detail: "not a record: \"\x1b[2J\nboom\x00\""},
	}
	js, text := both(t, l)
	var out logOut
	if err := json.Unmarshal([]byte(js), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Anomalies) != 2 || out.Anomalies[0].Kind != "duplicate" || out.Anomalies[0].Task != "T1" ||
		out.Anomalies[0].Ref != "refs/mellifera/r/5431" || out.Anomalies[0].Index != 2 ||
		out.Anomalies[1].Detail != l.Anomalies[1].Detail {
		t.Errorf("anomalies = %+v", out.Anomalies)
	}
	want := "\nAnomalies\n" +
		"  duplicate   T1  refs/mellifera/r/5431#2  same as record 1\n" +
		"  unreadable  –   refs/mellifera/r/_log#0  not a record: \"[2J boom\"\n"
	if !strings.Contains(text, want) {
		t.Errorf("text:\n%s\nwant it to hold:\n%s", text, want)
	}

	// With none, neither output mentions them.
	js, text = both(t, withBody("x"))
	if strings.Contains(js, "anomalies") || strings.Contains(text, "Anomalies") {
		t.Errorf("no anomalies, but:\n%s\n%s", js, text)
	}
}

// A running attempt shows how long it has run, when the log knows when it
// was read.
func TestLogRunningFor(t *testing.T) {
	t0 := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	l := &work.Log{Run: "r", Now: t0.Add(90 * time.Second), Tasks: []work.TaskLog{
		{Task: "T1", Attempts: []work.Attempt{{Number: 1, Agent: "A", Start: t0}}},
	}}
	_, text := both(t, l)
	if !regexp.MustCompile(`(?m)^T1 +1 +running .* 1m30s so far$`).MatchString(text) {
		t.Errorf("text:\n%s", text)
	}
}
