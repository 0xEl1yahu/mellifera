package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const good = `{"version":1,"plan":"Greet people","milestones":[{"id":"M1","name":"Greeter"}],"tasks":[
	{"id":"T1","title":"Say hello","instructions":"Do it","milestone":"M1","effort":"S","intelligence":"low","done_when":["true"]}]}`

func TestRun(t *testing.T) {
	file := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(file, []byte(good), 0o600); err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(good, `"S"`, `"XL"`, 1)
	tests := []struct {
		name   string
		args   []string
		stdin  string
		code   int
		stdout string // a piece of it; "" means it must be empty
		stderr string // likewise
	}{
		{"version", []string{"version"}, "", 0, "mellifera " + version, ""},
		{"help", []string{"help"}, "", 0, "mellifera plan [FILE | -] [--text]", ""},
		{"no command", nil, "", 2, "", "mellifera help"},
		{"unknown command", []string{"paln"}, "", 2, "", `unknown command "paln"`},
		{"extra argument", []string{"version", "x"}, "", 2, "", "takes no arguments"},

		{"plan from stdin", []string{"plan", "-"}, good, 0, `"ok": true`, ""},
		{"plan with no file reads stdin", []string{"plan"}, good, 0, `"ok": true`, ""},
		{"plan from a file", []string{"plan", file}, "", 0, `"ok": true`, ""},
		{"plan as text", []string{"plan", "-", "--text"}, good, 0, "1     T1    Say hello", ""},
		{"the flag can come first", []string{"plan", "--text", file}, "", 0, "1     T1    Say hello", ""},
		{"invalid plan", []string{"plan", "-"}, bad, 1, `"ok": false`, ""},
		{"invalid plan, asked for as text", []string{"plan", "-", "--text"}, bad, 1, `"ok": false`, ""},
		{"not JSON", []string{"plan", "-"}, "hello", 1, `"ok": false`, ""},
		{"empty input", []string{"plan", "-"}, "", 1, `"ok": false`, ""},
		{"no such file", []string{"plan", file + ".nope"}, "", 2, "", "tasks.json.nope"},
		{"a folder", []string{"plan", filepath.Dir(file)}, "", 2, "", "directory"},
		{"unknown flag", []string{"plan", "-", "--json"}, good, 2, "", `unknown flag "--json"`},
		{"two files", []string{"plan", file, file}, "", 2, "", "one file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, strings.NewReader(tt.stdin), &stdout, &stderr); code != tt.code {
				t.Errorf("exit code = %d, want %d", code, tt.code)
			}
			check := func(stream, got, want string) {
				if (want == "") != (got == "") || !strings.Contains(got, want) {
					t.Errorf("%s = %q, want %q in it", stream, got, want)
				}
			}
			check("stdout", stdout.String(), tt.stdout)
			check("stderr", stderr.String(), tt.stderr)
			if tt.code == 1 && !json.Valid(stdout.Bytes()) {
				t.Errorf("stdout isn't JSON: %s", stdout.String())
			}
		})
	}
}

type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestRunCannotWrite(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"plan", "-"}, strings.NewReader(good), fullDisk{}, &stderr); code != 2 || !strings.Contains(stderr.String(), "disk full") {
		t.Errorf("exit code %d, stderr %q", code, stderr.String())
	}
}

// The example in the instructions must be a plan mellifera accepts as it is.
func TestInstructionsExample(t *testing.T) {
	skill, err := os.ReadFile("../../skills/mellifera/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(skill), "```json\n")
	example, _, ok := strings.Cut(rest, "```")
	if !ok {
		t.Fatal("SKILL.md has no JSON example")
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"plan", "-"}, strings.NewReader(example), &stdout, &stderr); code != 0 {
		t.Errorf("exit code %d\n%s%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), `"warnings": []`) {
		t.Errorf("the example gets warnings:\n%s", stdout.String())
	}
}

const fixture = "../../internal/render/testdata/input.json"

type nextOut struct {
	OK   bool     `json:"ok"`
	Run  []string `json:"run"`
	Skip []string `json:"skip"`
	Done bool     `json:"done"`
}

// A run of the rate-limiting plan in which T2 fails but T3 and T5 still finish.
func TestNext(t *testing.T) {
	steps := []struct {
		name                    string
		passed, running, failed string
		wantRun, wantSkip       []string
		wantDone                bool
	}{
		{"start", "", "", "", []string{"T1"}, []string{}, false},
		{"T1 running", "", "T1", "", []string{}, []string{}, false},
		{"T1 passed", "T1", "", "", []string{"T2", "T3"}, []string{}, false},
		{"T2, T3 running", "T1", "T2,T3", "", []string{}, []string{}, false},
		{"T2 failed", "T1", "T3", "T2", []string{"T5"}, []string{"T4"}, false},
		{"T5 running too", "T1", "T3,T5", "T2", []string{}, []string{"T4"}, false},
		{"T3 passed", "T1,T3", "T5", "T2", []string{}, []string{"T4"}, false},
		{"all finished", "T1,T3,T5", "", "T2", []string{}, []string{"T4"}, true},
	}
	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := []string{"next", fixture, "--passed", s.passed, "--running", s.running, "--failed", s.failed}
			if code := run(args, strings.NewReader(""), &stdout, &stderr); code != 0 {
				t.Fatalf("exit code %d\n%s%s", code, stdout.String(), stderr.String())
			}
			var got nextOut
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
				t.Fatalf("stdout isn't JSON: %v\n%s", err, stdout.String())
			}
			want := nextOut{true, s.wantRun, s.wantSkip, s.wantDone}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestNextArgs(t *testing.T) {
	plan, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(string(plan), `"M1", "name"`, `"M9", "name"`, 1)
	bad = strings.Replace(bad, `"effort": "S"`, `"effort": "XL"`, 1)
	tests := []struct {
		name   string
		args   []string
		stdin  string
		code   int
		stdout string
		stderr string
	}{
		{"stdin", []string{"next", "-", "--passed", "T1"}, string(plan), 0, `"T2"`, ""},
		{"no file reads stdin", []string{"next"}, string(plan), 0, `"T1"`, ""},
		{"flags before the file", []string{"next", "--passed", "T1", fixture}, "", 0, `"T2"`, ""},
		{"spaces around IDs", []string{"next", fixture, "--passed", " T1 , T3 "}, "", 0, `"T2"`, ""},
		{"same ID twice in a list", []string{"next", fixture, "--passed", "T1,T1"}, "", 0, `"T2"`, ""},
		{"unknown ID", []string{"next", fixture, "--passed", "T9"}, "", 2, "", `unknown task "T9"`},
		{"IDs are case-sensitive", []string{"next", fixture, "--passed", "t1"}, "", 2, "", `unknown task "t1"`},
		{"ID in two lists", []string{"next", fixture, "--passed", "T1", "--failed", "T1"}, "", 2, "", `"T1" is in both`},
		{"flag twice", []string{"next", fixture, "--passed", "T1", "--passed", "T2"}, "", 2, "", "--passed given twice"},
		{"flag with no value", []string{"next", fixture, "--passed"}, "", 2, "", "--passed needs"},
		{"flag followed by a flag", []string{"next", fixture, "--passed", "--failed", "T1"}, "", 2, "", "--passed needs"},
		{"unknown flag", []string{"next", fixture, "--text"}, "", 2, "", `unknown flag "--text"`},
		{"two files", []string{"next", fixture, fixture}, "", 2, "", "one file"},
		{"no such file", []string{"next", fixture + ".nope"}, "", 2, "", "input.json.nope"},
		{"invalid plan", []string{"next", "-"}, bad, 1, `"ok": false`, ""},
		{"invalid plan beats unknown ID", []string{"next", "-", "--passed", "T9"}, bad, 1, `"ok": false`, ""},
		{"not JSON", []string{"next", "-"}, "hello", 1, `"ok": false`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, strings.NewReader(tt.stdin), &stdout, &stderr); code != tt.code {
				t.Errorf("exit code = %d, want %d\n%s%s", code, tt.code, stdout.String(), stderr.String())
			}
			check := func(stream, got, want string) {
				if (want == "") != (got == "") || !strings.Contains(got, want) {
					t.Errorf("%s = %q, want %q in it", stream, got, want)
				}
			}
			check("stdout", stdout.String(), tt.stdout)
			check("stderr", stderr.String(), tt.stderr)
		})
	}
}

func TestNextCannotWrite(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"next", fixture}, strings.NewReader(""), fullDisk{}, &stderr); code != 2 || !strings.Contains(stderr.String(), "disk full") {
		t.Errorf("exit code %d, stderr %q", code, stderr.String())
	}
}
