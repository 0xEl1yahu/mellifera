package render

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
	"github.com/0xEl1yahu/mellifera/internal/work"
)

var updateCorpusGoldens = flag.Bool("update-corpus-goldens", false, "rewrite testdata/corpus from the graph corpus")

// corpusOutputs renders a corpus plan the way `mellifera plan FILE`,
// `plan FILE --text` and `next FILE --passed <first task in order>` do,
// through the graph worker. A plan with problems has no next output.
func corpusOutputs(t *testing.T, raw []byte) (js, txt, next string, valid bool) {
	t.Helper()
	g, err := graph.Load(bytes.NewReader(raw))
	var p *graph.Plan
	if err == nil {
		p, err = work.Analyze(g)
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
	run, skip, done, _, err := work.Evaluate(p, st)
	if err != nil {
		t.Fatal(err)
	}
	if err := NextWithClaims(&b, run, skip, done, nil, nil); err != nil {
		t.Fatal(err)
	}
	return js, txt, b.String(), true
}

// corpusHashed lists corpus files whose outputs are kept as SHA-256 hashes,
// in testdata/corpus/<name>.sha256, instead of rendered goldens: rendered
// output is quadratic in chain length (chain-1200's is 12 MB).
var corpusHashed = map[string]bool{"chain-1200": true}

// corpusHashLabels name the lines of a .sha256 file, in order: the command
// whose output each hash is of (the next line's first task is T1).
var corpusHashLabels = []string{"plan", "plan --text", "next --passed T1"}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// readHashes reads a .sha256 file: one "<label> <hash>" line per output.
func readHashes(t *testing.T, path string) map[string]string {
	t.Helper()
	out := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(read(t, path)))
	for sc.Scan() {
		i := strings.LastIndexByte(sc.Text(), ' ')
		if i < 0 {
			t.Fatalf("%s: bad line %q", path, sc.Text())
		}
		out[sc.Text()[:i]] = sc.Text()[i+1:]
	}
	return out
}

// TestCorpusGoldens freezes what plan, plan --text and next print for every
// file in the graph corpus, so a port can be compared with it byte for byte.
func TestCorpusGoldens(t *testing.T) {
	files, err := filepath.Glob("../graph/testdata/corpus/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no corpus files: %v", err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			js, txt, next, valid := corpusOutputs(t, raw)
			if corpusHashed[name] {
				checkHashes(t, filepath.Join("testdata", "corpus", name+".sha256"), []string{js, txt, next})
				return
			}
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

// checkHashes compares outputs, labelled by corpusHashLabels, with the hashes
// in golden, or writes them there under -update-corpus-goldens.
func checkHashes(t *testing.T, golden string, outputs []string) {
	t.Helper()
	if *updateCorpusGoldens {
		var b strings.Builder
		for i, label := range corpusHashLabels {
			fmt.Fprintf(&b, "%s %s\n", label, sha(outputs[i]))
		}
		if err := os.WriteFile(golden, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := readHashes(t, golden)
	if len(want) != len(corpusHashLabels) {
		t.Fatalf("%s has %d hashes, want %d", golden, len(want), len(corpusHashLabels))
	}
	for i, label := range corpusHashLabels {
		if got := sha(outputs[i]); got != want[label] {
			t.Errorf("%s: %s hashes to %s, want %s (run with -update-corpus-goldens if on purpose)", golden, label, got, want[label])
		}
	}
}
