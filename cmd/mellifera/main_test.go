package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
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
