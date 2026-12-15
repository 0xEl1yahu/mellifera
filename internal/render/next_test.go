package render

import (
	"bytes"
	"testing"
)

func TestNext(t *testing.T) {
	tests := []struct {
		name      string
		run, skip []string
		done      bool
		golden    string // a file in testdata to compare with, or ""
		want      string // used when golden is ""
	}{
		{name: "some to run, one skipped", run: []string{"T2", "T3"}, skip: []string{"T4"}, golden: "testdata/next.json"},
		{name: "nil lists and done", done: true, want: `{
  "ok": true,
  "run": [],
  "skip": [],
  "done": true
}
`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := tt.want
			if tt.golden != "" {
				want = read(t, tt.golden)
			}
			var b bytes.Buffer
			if err := Next(&b, tt.run, tt.skip, tt.done); err != nil {
				t.Fatal(err)
			}
			if b.String() != want {
				t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
			}
		})
	}
}
