package render

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/work"
)

func sampleBrief() *work.TaskBrief {
	return &work.TaskBrief{
		Task: "T3", Title: "Add the limiter", Attempt: 2,
		Instructions: "Add a token bucket in internal/limit.\nKeep it free of the clock.",
		Area:         []string{"internal/limit", "docs/limit.md"},
		Worktree:     "/repo/.mellifera/rate-limits/5433", Branch: "mellifera-work/rate-limits/5433",
		DoneWhen: []string{"gofmt -l .", "go test ./internal/limit/"},
		Dependencies: []work.DependencyBrief{
			{Task: "T1", Creates: []string{"internal/limit/limit.go"}, Revision: "3f1c9a2b7d4e5f60718293a4b5c6d7e8f9012345"},
			{Task: "T2"},
		},
		Previous: &work.PreviousAttempt{
			Attempt: 1, ErrorType: work.ErrorTypeCheckFailed, Error: "go test ./internal/limit/\nFAIL",
		},
		EarlierWork: &work.EarlierWork{
			Worktree: "/repo/.mellifera/rate-limits/5432", Branch: "mellifera-work/rate-limits/5432",
			Commit: "9e8d7c6b5a4f3e2d1c0b9a8f7e6d5c4b3a291807",
		},
	}
}

func TestBriefText(t *testing.T) {
	var b bytes.Buffer
	if err := BriefText(&b, sampleBrief()); err != nil {
		t.Fatal(err)
	}
	if want := read(t, "testdata/brief.txt"); b.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestBriefTextFirstAttemptNoDependencies(t *testing.T) {
	br := sampleBrief()
	br.Previous, br.Dependencies, br.EarlierWork = nil, nil, nil
	var b bytes.Buffer
	if err := BriefText(&b, br); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"previous attempt", "depends on", "Earlier work"} {
		if strings.Contains(b.String(), gone) {
			t.Errorf("%q in a brief that has none:\n%s", gone, b.String())
		}
	}
}

// Control codes in what an agent wrote stay out of the prompt.
func TestBriefTextKeepsControlCodesOut(t *testing.T) {
	br := sampleBrief()
	br.Previous.Error = "bad\x1b[31m\ttext\r\nnext"
	var b bytes.Buffer
	if err := BriefText(&b, br); err != nil {
		t.Fatal(err)
	}
	for _, r := range b.String() {
		if r < ' ' && r != '\n' {
			t.Fatalf("control code %q in:\n%s", r, b.String())
		}
	}
}

func TestBriefJSON(t *testing.T) {
	tests := []struct {
		name string
		edit func(*work.TaskBrief)
		want map[string]any // keys checked after decoding
		gone []string
	}{
		{"retry", func(*work.TaskBrief) {}, map[string]any{
			"ok": true, "task": "T3", "attempt": float64(2), "worktree": "/repo/.mellifera/rate-limits/5433",
			"previous": map[string]any{"attempt": float64(1), "error.type": "check-failed", "error": "go test ./internal/limit/\nFAIL"},
			"earlier_work": map[string]any{
				"worktree": "/repo/.mellifera/rate-limits/5432", "branch": "mellifera-work/rate-limits/5432",
				"commit": "9e8d7c6b5a4f3e2d1c0b9a8f7e6d5c4b3a291807",
			},
			"dependencies": []any{
				map[string]any{"task": "T1", "creates": []any{"internal/limit/limit.go"}, "landed_revision": "3f1c9a2b7d4e5f60718293a4b5c6d7e8f9012345"},
				map[string]any{"task": "T2", "creates": []any{}},
			},
		}, nil},
		{"first attempt", func(b *work.TaskBrief) { b.Previous, b.Dependencies, b.EarlierWork = nil, nil, nil }, map[string]any{
			"dependencies": []any{}, "area": []any{"internal/limit", "docs/limit.md"},
		}, []string{"previous", "earlier_work"}},
		{"earlier work left only a worktree", func(b *work.TaskBrief) {
			b.EarlierWork = &work.EarlierWork{Worktree: "/repo/.mellifera/rate-limits/5432"}
		}, map[string]any{
			"earlier_work": map[string]any{"worktree": "/repo/.mellifera/rate-limits/5432"},
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			br := sampleBrief()
			tt.edit(br)
			var b bytes.Buffer
			if err := Brief(&b, br); err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(b.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			for k, want := range tt.want {
				gj, _ := json.Marshal(got[k])
				wj, _ := json.Marshal(want)
				if string(gj) != string(wj) {
					t.Errorf("%s = %s, want %s", k, gj, wj)
				}
			}
			for _, k := range tt.gone {
				if _, ok := got[k]; ok {
					t.Errorf("%s is present", k)
				}
			}
			for _, k := range []string{"title", "instructions", "branch", "done_when"} {
				if _, ok := got[k]; !ok {
					t.Errorf("%s is missing", k)
				}
			}
		})
	}
}
