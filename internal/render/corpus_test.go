package render

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

var updateCorpusGoldens = flag.Bool("update-corpus-goldens", false, "rewrite testdata/corpus from the graph corpus")

// corpusOutputs renders a corpus plan the way `mellifera plan FILE`,
// `plan FILE --text` and `next FILE --passed <first task in order>` do. A
// plan with problems has no next output.
func corpusOutputs(t *testing.T, raw []byte) (js, txt, next string, valid bool) {
	t.Helper()
	g, err := graph.Load(bytes.NewReader(raw))
	var p *graph.Plan
	if err == nil {
		p, err = graph.Compute(g)
	}
	var b bytes.Buffer
	if problems := graph.Problems(err); len(problems) > 0 {
		if err := Problems(&b, problems); err != nil {
			t.Fatal(err)
		}
		return b.String(), b.String(), "", false
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := JSON(&b, p); err != nil {
		t.Fatal(err)
	}
	js = b.String()
	b.Reset()
	if err := Text(&b, p); err != nil {
		t.Fatal(err)
	}
	txt = b.String()
	b.Reset()
	st := map[string]graph.TaskStatus{p.Tasks[0].ID: graph.StatusPassed}
	if err := NextWithClaims(&b, graph.Ready(p, st), graph.NotRun(p.Graph, st), graph.Done(p, st), nil, nil); err != nil {
		t.Fatal(err)
	}
	return js, txt, b.String(), true
}

// corpusSkipped lists corpus files with no rendered golden: rendered output is
// quadratic in chain length; the parity trial compares it live against Go.
var corpusSkipped = map[string]bool{"chain-1200": true}

// TestCorpusGoldens freezes what plan, plan --text and next print for every
// file in the graph corpus, so a port can be compared with it byte for byte.
func TestCorpusGoldens(t *testing.T) {
	files, err := filepath.Glob("../graph/testdata/corpus/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no corpus files: %v", err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		if corpusSkipped[name] {
			continue
		}
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			js, txt, next, valid := corpusOutputs(t, raw)
			tests := []struct{ ext, got string }{{".json", js}, {".txt", txt}}
			if valid {
				tests = append(tests, struct{ ext, got string }{".next.json", next})
			}
			for _, tt := range tests {
				golden := filepath.Join("testdata", "corpus", name+tt.ext)
				if *updateCorpusGoldens {
					if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(golden, []byte(tt.got), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				if want := read(t, golden); tt.got != want {
					t.Errorf("%s differs from the golden (run with -update-corpus-goldens if on purpose)", golden)
				}
			}
		})
	}
}
