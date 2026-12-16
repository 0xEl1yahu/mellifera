package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
	"github.com/0xEl1yahu/mellifera/internal/render"
)

const (
	parityCorpus  = "../../internal/graph/testdata/corpus"
	parityGolden  = "../../internal/render/testdata/corpus"
	parityContrad = "../../internal/render/testdata/input.json"
)

// goReferenceJSON renders graph.Compute's plan the way `plan FILE` does. It is
// the Go reference, used only by tests.
func goReferenceJSON(t *testing.T, file string) string {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	g, err := graph.Load(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	p, err := graph.Compute(g)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := render.JSON(&b, p); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func readParity(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestCLIParity checks that the command line, which runs on the Python
// engine, prints exactly what the goldens (frozen from the Go engine) hold.
func TestCLIParity(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(parityCorpus, "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no corpus files: %v", err)
	}
	goldens, compared := 0, 0
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		goldenJSON := filepath.Join(parityGolden, name+".json")
		if _, err := os.Stat(goldenJSON); err != nil {
			if os.IsNotExist(err) {
				continue // no golden (chain-1200): compared with Go below
			}
			t.Fatal(err)
		}
		goldens++
		t.Run(name, func(t *testing.T) {
			wantJSON := readParity(t, goldenJSON)
			var head struct {
				OK    bool `json:"ok"`
				Tasks []struct {
					ID string `json:"id"`
				} `json:"tasks"`
			}
			mustJSON(t, wantJSON, &head)
			wantCode := 1
			if head.OK {
				wantCode = 0
			}
			tests := []struct {
				name string
				args []string
				want string
			}{
				{"plan", []string{"plan", file}, wantJSON},
				{"plan --text", []string{"plan", file, "--text"}, readParity(t, filepath.Join(parityGolden, name+".txt"))},
			}
			if head.OK {
				tests = append(tests, struct {
					name string
					args []string
					want string
				}{"next", []string{"next", file, "--passed", head.Tasks[0].ID}, readParity(t, filepath.Join(parityGolden, name+".next.json"))})
			}
			for _, tt := range tests {
				code, out, errOut := runIn("", tt.args...)
				compared++
				if code != wantCode {
					t.Errorf("%s: exit %d, want %d (stderr %q)", tt.name, code, wantCode, errOut)
				}
				if out != tt.want {
					t.Errorf("%s: output differs from the golden", tt.name)
				}
			}
		})
	}

	// No goldens for chain-1200 (output is quadratic in chain length), so
	// every large plan is compared with the Go reference.
	var big []string
	for _, file := range files {
		name := filepath.Base(file)
		if name == "chain-1200.json" || strings.HasPrefix(name, "generated-") {
			big = append(big, file)
		}
	}
	if !slices.ContainsFunc(big, func(f string) bool { return filepath.Base(f) == "chain-1200.json" }) {
		t.Fatal("chain-1200 is missing from the corpus")
	}
	for _, file := range big {
		t.Run("go-reference/"+strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
			code, out, errOut := runIn("", "plan", file)
			compared++
			if code != 0 {
				t.Fatalf("exit %d, want 0 (stderr %q)", code, errOut)
			}
			if want := goReferenceJSON(t, file); out != want {
				t.Error("plan output differs from graph.Compute")
			}
		})
	}
	t.Logf("%d corpus files with goldens, %d big plans against Go, %d comparisons", goldens, len(big), compared)
}

// TestCLIParityContradictory runs next with a task both failed and passed
// around it: a task behind the failure must not be offered to run.
func TestCLIParityContradictory(t *testing.T) {
	code, out, errOut := runIn("", "next", parityContrad, "--failed", "T1", "--passed", "T2,T3")
	if code != 0 {
		t.Fatalf("exit %d (stderr %q)", code, errOut)
	}
	var got struct {
		Run  []string `json:"run"`
		Skip []string `json:"skip"`
	}
	mustJSON(t, out, &got)
	if slices.Contains(got.Run, "T4") {
		t.Errorf("T4 is in run: %v", got.Run)
	}
	if !slices.Contains(got.Skip, "T4") {
		t.Errorf("T4 is not in skip: %v", got.Skip)
	}
}
