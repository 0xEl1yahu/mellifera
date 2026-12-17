package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	parityCorpus  = "../../internal/graph/testdata/corpus"
	parityGolden  = "../../internal/render/testdata/corpus"
	parityContrad = "../../internal/render/testdata/input.json"
)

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
				continue // no rendered golden (chain-1200): its hashes are checked below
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

	// chain-1200's output is quadratic in chain length, so its goldens are
	// SHA-256 hashes of what plan, plan --text and next --passed T1 printed.
	chain := filepath.Join(parityCorpus, "chain-1200.json")
	if !slices.Contains(files, chain) {
		t.Fatal("chain-1200 is missing from the corpus")
	}
	hashes := strings.Split(readParity(t, filepath.Join(parityGolden, "chain-1200.sha256")), "\n")
	hashed := 0
	for _, tt := range []struct {
		label string
		args  []string
	}{
		{"plan", []string{"plan", chain}},
		{"plan --text", []string{"plan", chain, "--text"}},
		{"next --passed T1", []string{"next", chain, "--passed", "T1"}},
	} {
		t.Run("hashed/chain-1200/"+tt.label, func(t *testing.T) {
			code, out, errOut := runIn("", tt.args...)
			compared++
			if code != 0 {
				t.Fatalf("exit %d, want 0 (stderr %q)", code, errOut)
			}
			sum := sha256.Sum256([]byte(out))
			if want := tt.label + " " + hex.EncodeToString(sum[:]); !slices.Contains(hashes, want) {
				t.Errorf("output's hash is not in chain-1200.sha256: want a line %q", want)
			}
		})
		hashed++
	}
	t.Logf("%d corpus files with goldens, %d hashed outputs, %d comparisons", goldens, hashed, compared)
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
