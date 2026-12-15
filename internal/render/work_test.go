package render

import (
	"bytes"
	"testing"
)

func TestWork(t *testing.T) {
	tests := []struct {
		name string
		do   func(*bytes.Buffer) error
		want string
	}{
		{"started", func(b *bytes.Buffer) error { return Started(b, "T1", "/r/wt", "mellifera-work/pl_x/74") },
			"{\n  \"ok\": true,\n  \"task\": \"T1\",\n  \"worktree\": \"/r/wt\",\n  \"branch\": \"mellifera-work/pl_x/74\"\n}\n"},
		{"landed", func(b *bytes.Buffer) error { return Landed(b, "T1") },
			"{\n  \"ok\": true,\n  \"task\": \"T1\",\n  \"landed\": true\n}\n"},
		{"refused", func(b *bytes.Buffer) error { return Refused(b, "T1", "claim", "task is already claimed") },
			"{\n  \"ok\": false,\n  \"errors\": [\n    {\n      \"task\": \"T1\",\n      \"field\": \"claim\",\n      \"problem\": \"task is already claimed\"\n    }\n  ],\n  \"warnings\": []\n}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b bytes.Buffer
			if err := tt.do(&b); err != nil {
				t.Fatal(err)
			}
			if b.String() != tt.want {
				t.Errorf("got %q, want %q", b.String(), tt.want)
			}
		})
	}
}
