package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/work"
)

const good = `{"version":1,"plan":"Greet people","milestones":[{"id":"M1","name":"Greeter"}],"tasks":[
	{"id":"T1","title":"Say hello","instructions":"Do it","milestone":"M1","effort":"S","intelligence":"low","area":["x/"],"done_when":["true"]}]}`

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

const workPlan = `{"version":1,"plan":"Greet people","milestones":[{"id":"M1","name":"Greeter"}],"tasks":[
	{"id":"T1","title":"Say hello","instructions":"Do it","milestone":"M1","effort":"S","intelligence":"low","area":["src/"],"done_when":["test -f src/hello.txt"]},
	{"id":"T2","title":"Say bye","instructions":"Do it","milestone":"M1","effort":"S","intelligence":"low","depends_on":["T1"],"area":["bye/"],"done_when":["true"]}]}`

// newWorkRepo is newGitRepo with a plan file in a separate folder, which
// is also run r1's draft, approved.
func newWorkRepo(t *testing.T) (planFile string) {
	t.Helper()
	newGitRepo(t)
	planFile = filepath.Join(t.TempDir(), "plan.json")
	if err := os.WriteFile(planFile, []byte(workPlan), 0o600); err != nil {
		t.Fatal(err)
	}
	approvePlan(t, "r1", workPlan)
	return planFile
}

// approvePlan makes plan run's draft and approves it.
func approvePlan(t *testing.T, run, plan string) {
	t.Helper()
	if err := work.WriteDraft(".", run, []byte(plan)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := work.Approve(".", run, "Eli"); err != nil {
		t.Fatal(err)
	}
}

// newGitRepo makes a git repo with one commit and makes it the current
// directory.
func newGitRepo(t *testing.T) {
	t.Helper()
	for k, v := range map[string]string{
		"GIT_AUTHOR_NAME": "T", "GIT_AUTHOR_EMAIL": "t@example.com",
		"GIT_COMMITTER_NAME": "T", "GIT_COMMITTER_EMAIL": "t@example.com",
	} {
		t.Setenv(k, v)
	}
	repo := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"commit", "-q", "--allow-empty", "-m", "first"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	t.Chdir(repo)
}

type workOut struct {
	OK       bool   `json:"ok"`
	Task     string `json:"task"`
	Worktree string `json:"worktree"`
	Branch   string `json:"branch"`
	Landed   bool   `json:"landed"`
	Errors   []struct {
		Task, Field, Problem string
	} `json:"errors"`
}

// addWork writes a file no check looks for into a task's worktree, so land
// has work to merge (it refuses a task with none).
func addWork(t *testing.T, worktree string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(worktree, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktree, "src", "other.txt"), []byte("not it\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func runWork(t *testing.T, args ...string) (int, workOut, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(""), &stdout, &stderr)
	var out workOut
	if stdout.Len() > 0 {
		if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
			t.Fatalf("stdout isn't JSON: %v\n%s", err, stdout.String())
		}
	}
	return code, out, stderr.String()
}

func TestStartAndLand(t *testing.T) {
	newWorkRepo(t)

	code, out, stderr := runWork(t, "start", "--run", "r1", "T1", "--agent", "a", "--harness", "h")
	if code != 0 || !out.OK || out.Task != "T1" || out.Worktree == "" || out.Branch == "" {
		t.Fatalf("start: code %d, %+v, stderr %q", code, out, stderr)
	}

	// Another agent can't take the task; neither can anyone start T2 yet.
	code, out2, _ := runWork(t, "start", "--run", "r1", "--agent", "b", "--harness", "h", "T1")
	if code != 3 || out2.OK || len(out2.Errors) != 1 || out2.Errors[0].Field != "claim" || out2.Errors[0].Task != "T1" {
		t.Errorf("second start: code %d, %+v", code, out2)
	}
	code, out2, _ = runWork(t, "start", "--run", "r1", "T2", "--agent", "a", "--harness", "h")
	if code != 3 || len(out2.Errors) != 1 || out2.Errors[0].Field != "depends_on" {
		t.Errorf("start T2: code %d, %+v", code, out2)
	}

	// Someone else can't land it.
	code, out2, _ = runWork(t, "land", "--run", "r1", "T1", "--agent", "b", "--harness", "h")
	if code != 3 || len(out2.Errors) != 1 || out2.Errors[0].Field != "claim" {
		t.Errorf("land by another agent: code %d, %+v", code, out2)
	}

	if err := os.MkdirAll(filepath.Join(out.Worktree, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out.Worktree, "src", "hello.txt"), []byte("hi\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, landed, stderr := runWork(t, "land", "--run", "r1", "T1", "--agent", "a", "--harness", "h")
	if code != 0 || !landed.OK || !landed.Landed || landed.Task != "T1" {
		t.Fatalf("land: code %d, %+v, stderr %q", code, landed, stderr)
	}

	// The run branch has the and the run's name is in the branch name.
	if !strings.HasPrefix(out.Branch, "mellifera-work/r1/") {
		t.Errorf("branch = %q, want it under mellifera-work/r1/", out.Branch)
	}
	run := strings.TrimSuffix(out.Branch, out.Branch[strings.LastIndex(out.Branch, "/")+1:]) + "run"
	show, err := exec.Command("git", "show", run+":src/hello.txt").CombinedOutput()
	if err != nil || string(show) != "hi\n" {
		t.Errorf("git show %s: %v, %q", run, err, show)
	}

	// T1 landed, so T2 can start; T1 is no longer open to another agent.
	if code, o, _ := runWork(t, "start", "--run", "r1", "T2", "--agent", "b", "--harness", "h"); code != 0 || !o.OK {
		t.Errorf("start T2 after T1 landed: code %d, %+v", code, o)
	}
	code, out2, _ = runWork(t, "start", "--run", "r1", "T1", "--agent", "b", "--harness", "h")
	if code != 3 || len(out2.Errors) != 1 || out2.Errors[0].Field != "claim" {
		t.Errorf("start of a landed task: code %d, %+v", code, out2)
	}
}

func TestLandCheckFails(t *testing.T) {
	newWorkRepo(t)
	code, started, stderr := runWork(t, "start", "--run", "r1", "T1", "--agent", "a", "--harness", "h")
	if code != 0 {
		t.Fatalf("start: code %d, %s", code, stderr)
	}
	addWork(t, started.Worktree)
	code, out, _ := runWork(t, "land", "--run", "r1", "T1", "--agent", "a", "--harness", "h")
	if code != 3 || len(out.Errors) != 1 || out.Errors[0].Field != "done_when" {
		t.Errorf("land with the wrong work: code %d, %+v", code, out)
	}
	// The failure is recorded: the claim is over until it's released.
	code, out, _ = runWork(t, "land", "--run", "r1", "T1", "--agent", "a", "--harness", "h")
	if code != 3 || len(out.Errors) != 1 || out.Errors[0].Field != "claim" {
		t.Errorf("land again: code %d, %+v", code, out)
	}
}

func TestWorkRefusalsAndErrors(t *testing.T) {
	newWorkRepo(t)
	tests := []struct {
		name   string
		args   []string
		stdin  string
		code   int
		field  string // for exit 3
		stdout string
		stderr string
	}{
		{"unknown task", []string{"start", "T9", "--agent", "a", "--harness", "h", "--run", "r1"}, "", 2, "", "", `unknown task: "T9"`},
		{"unknown task on land", []string{"land", "T9", "--agent", "a", "--harness", "h", "--run", "r1"}, "", 2, "", "", `unknown task: "T9"`},
		{"unknown task on release", []string{"release", "T9", "--agent", "a", "--harness", "h", "--run", "r1", "--reason", "released"}, "", 2, "", "", `unknown task: "T9"`},
		{"land before start", []string{"land", "T1", "--agent", "a", "--harness", "h", "--run", "r1"}, "", 3, "claim", "", ""},
		{"not ready", []string{"start", "T2", "--agent", "a", "--harness", "h", "--run", "r1"}, "", 3, "depends_on", "", ""},
		{"no agent", []string{"start", "--run", "r1", "T1"}, "", 2, "", "", "--agent"},
		{"agent with no name", []string{"start", "--run", "r1", "T1", "--agent"}, "", 2, "", "", "--agent needs"},
		{"agent followed by a flag", []string{"start", "--run", "r1", "T1", "--agent", "--x"}, "", 2, "", "", "--agent needs"},
		{"empty agent", []string{"start", "--run", "r1", "T1", "--agent", ""}, "", 2, "", "", "--agent needs"},
		{"agent twice", []string{"start", "--run", "r1", "T1", "--agent", "a", "--harness", "h", "--agent", "b", "--harness", "h"}, "", 2, "", "", "--agent given twice"},
		{"no harness", []string{"start", "--run", "r1", "T1", "--agent", "a"}, "", 2, "", "", "start needs --harness NAME (or set MELLIFERA_HARNESS)"},
		{"no agent or harness on release", []string{"release", "T1", "--run", "r1", "--reason", "released"}, "", 2, "", "", "release needs --agent NAME and --harness NAME (or set MELLIFERA_AGENT and MELLIFERA_HARNESS)"},
		{"three missing on land", []string{"land", "T1"}, "", 2, "", "", "land needs --run NAME, --agent NAME and --harness NAME (or set MELLIFERA_RUN, MELLIFERA_AGENT and MELLIFERA_HARNESS)"},
		{"no harness on land", []string{"land", "--run", "r1", "T1", "--agent", "a"}, "", 2, "", "", "needs --harness NAME"},
		{"harness with no name", []string{"start", "--run", "r1", "T1", "--agent", "a", "--harness"}, "", 2, "", "", "--harness needs"},
		{"harness twice", []string{"start", "--run", "r1", "T1", "--agent", "a", "--harness", "h", "--harness", "i"}, "", 2, "", "", "--harness given twice"},
		{"worker with no name", []string{"start", "--run", "r1", "T1", "--agent", "a", "--harness", "h", "--worker"}, "", 2, "", "", "--worker needs"},
		{"worker twice", []string{"start", "--run", "r1", "T1", "--agent", "a", "--harness", "h", "--worker", "w", "--worker", "x"}, "", 2, "", "", "--worker given twice"},
		{"land takes no worker", []string{"land", "--run", "r1", "T1", "--agent", "a", "--harness", "h", "--worker", "w"}, "", 2, "", "", `unknown flag "--worker"`},
		{"provider with no name", []string{"start", "--run", "r1", "T1", "--agent", "a", "--harness", "h", "--provider", "--model", "m"}, "", 2, "", "", "--provider needs"},
		{"model twice", []string{"start", "--run", "r1", "T1", "--agent", "a", "--harness", "h", "--model", "m", "--model", "n"}, "", 2, "", "", "--model given twice"},
		{"bad harness name", []string{"start", "--run", "r1", "T1", "--agent", "a", "--harness", "a b"}, "", 2, "", "", "bad claim event"},
		{"no ID", []string{"land", "--run", "r1", "--agent", "a", "--harness", "h"}, "", 2, "", "", "needs a task ID"},
		{"extra argument", []string{"land", "--run", "r1", "T1", "T2", "--agent", "a", "--harness", "h"}, "", 2, "", "", "takes one task ID"},
		{"unknown flag", []string{"start", "--run", "r1", "T1", "--agent", "a", "--harness", "h", "--force"}, "", 2, "", "", `unknown flag "--force"`},
		{"no run", []string{"start", "T1", "--agent", "a", "--harness", "h"}, "", 2, "", "", "needs --run NAME"},
		{"run with no name", []string{"land", "T1", "--agent", "a", "--harness", "h", "--run"}, "", 2, "", "", "--run needs"},
		{"run twice", []string{"start", "--run", "r1", "T1", "--agent", "a", "--harness", "h", "--run", "r2"}, "", 2, "", "", "--run given twice"},
		{"bad run name", []string{"start", "--run", "a/b", "T1", "--agent", "a", "--harness", "h"}, "", 2, "", "", "bad run name"},
		{"bad run name on land", []string{"land", "--run", "x.lock", "T1", "--agent", "a", "--harness", "h"}, "", 2, "", "", "bad run name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, strings.NewReader(tt.stdin), &stdout, &stderr)
			if code != tt.code {
				t.Fatalf("exit code = %d, want %d\n%s%s", code, tt.code, stdout.String(), stderr.String())
			}
			if tt.code == 3 {
				var out workOut
				if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
					t.Fatalf("stdout isn't JSON: %v", err)
				}
				if out.OK || len(out.Errors) != 1 || out.Errors[0].Field != tt.field || out.Errors[0].Problem == "" || out.Errors[0].Task != tt.args[1] {
					t.Errorf("got %+v, want one error in field %q", out, tt.field)
				}
			}
			if tt.stdout != "" && !strings.Contains(stdout.String(), tt.stdout) {
				t.Errorf("stdout = %q, want %q in it", stdout.String(), tt.stdout)
			}
			if tt.stderr != "" && !strings.Contains(stderr.String(), tt.stderr) {
				t.Errorf("stderr = %q, want %q in it", stderr.String(), tt.stderr)
			}
			if tt.code == 2 && stdout.Len() != 0 {
				t.Errorf("stdout = %q, want nothing", stdout.String())
			}
		})
	}
}

func TestWorkOutsideARepo(t *testing.T) {
	newWorkRepo(t)
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(os.TempDir()))
	var stdout, stderr bytes.Buffer
	if code := run([]string{"start", "--run", "r1", "T1", "--agent", "a", "--harness", "h"}, strings.NewReader(""), &stdout, &stderr); code != 2 || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Errorf("exit code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

// All five names are recorded on the claim, and a land by the same session
// works whatever worker it names.
func TestStartRecordsNames(t *testing.T) {
	newWorkRepo(t)
	code, started, stderr := runWork(t, "start", "--run", "r1", "T1", "--agent", "s1", "--harness", "codex",
		"--worker", "T1-w", "--provider", "openai", "--model", "m1")
	if code != 0 {
		t.Fatalf("start: code %d, %s", code, stderr)
	}
	if err := os.MkdirAll(filepath.Join(started.Worktree, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(started.Worktree, "src", "hello.txt"), []byte("hi\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h, err := work.History(".", "r1", "T1")
	if err != nil || len(h) != 1 {
		t.Fatalf("history = %v, %v", h, err)
	}
	want := work.Event{Agent: "s1", Harness: "codex", Worker: "T1-w", Provider: "openai", Model: "m1"}
	got := work.Event{Agent: h[0].Agent, Harness: h[0].Harness, Worker: h[0].Worker, Provider: h[0].Provider, Model: h[0].Model}
	if got != want {
		t.Errorf("claim has %+v, want %+v", got, want)
	}
	// The holder is the session, whichever worker started the task.
	if code, out, _ := runWork(t, "land", "--run", "r1", "T1", "--agent", "s2", "--harness", "codex"); code != 3 || out.OK {
		t.Errorf("land by another session: code %d, %+v", code, out)
	}
	if code, _, stderr := runWork(t, "land", "--run", "r1", "T1", "--agent", "s1", "--harness", "codex"); code != 0 {
		t.Errorf("land by the same session: code %d, %s", code, stderr)
	}
}

func TestWorkHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	run([]string{"help"}, strings.NewReader(""), &stdout, &stderr)
	for _, want := range []string{"mellifera start ID --run NAME --agent ID --harness NAME", "mellifera land ID --run NAME --agent ID --harness NAME", "--worker NAME", "3 refused"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("help lacks %q", want)
		}
	}
}

// TestMain gives every test a model and provider through the environment,
// as a harness would set them once per session, so starts needn't repeat
// them. Tests about missing values clear them.
func TestMain(m *testing.M) {
	// The tests set what they need: a MELLIFERA_* variable left in the
	// shell, or by a run whose land checks these tests, mustn't leak in.
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "MELLIFERA_") {
			// Tagged tests run in temporary directories, away from the staged sibling.
			if k == work.EngineWorkerEnv && k != work.EnginePythonEnv {
				continue
			}
			os.Unsetenv(k)
		}
	}
	os.Setenv("MELLIFERA_PROVIDER", "anthropic")
	os.Setenv("MELLIFERA_MODEL", "claude-sonnet-5-5")
	os.Exit(m.Run())
}

// The build names its version and, when Go recorded it, the commit it was
// built from, so records can tell builds apart; work.Build carries it.
func TestBuildName(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"version"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := strings.TrimSpace(stdout.String())
	if !strings.HasPrefix(got, "mellifera "+version+"+") || work.Build != strings.TrimPrefix(got, "mellifera ") {
		t.Errorf("version = %q, work.Build = %q; want mellifera %s+<commit or unknown>, the same in both", got, work.Build, version)
	}
}

// An engine that can't run is exit 2 with one stderr line, never a quiet
// fall back to scoring in Go. next and report ask the engine too.
func TestEngineErrorExits2(t *testing.T) {
	t.Setenv(work.EngineWorkerEnv, filepath.Join(t.TempDir(), "no-such-worker"))
	tests := []struct {
		name  string
		args  []string
		stdin string
	}{
		{"plan", []string{"plan", "-"}, good},
		{"plan as text", []string{"plan", "-", "--text"}, good},
		{"next", []string{"next", "-"}, good},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, strings.NewReader(tt.stdin), &stdout, &stderr); code != 2 {
				t.Errorf("exit code = %d, want 2", code)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want nothing", stdout.String())
			}
			errText := strings.TrimSuffix(stderr.String(), "\n")
			if strings.Contains(errText, "\n") || !strings.Contains(errText, "no-such-worker") ||
				!strings.Contains(errText, work.ErrEngineMissing.Error()) {
				t.Errorf("stderr = %q, want one line naming the executable and the reason", stderr.String())
			}
		})
	}
}

// Go's graph scoring is gone: the engine does it. Nothing, tests included,
// may define or use Compute, Ready, NotRun, Done or FailedAbove from the
// graph package again. It reads the code, not the comments.
func TestNoRuntimeGoScoring(t *testing.T) {
	scoring := map[string]bool{"Compute": true, "Ready": true, "NotRun": true, "Done": true, "FailedAbove": true}
	graphDir := filepath.Join("..", "..", "internal", "graph")
	fset := token.NewFileSet()
	var checked int
	for _, root := range []string{"..", filepath.Join("..", "..", "internal")} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			checked++
			inGraph := filepath.Dir(path) == graphDir
			ast.Inspect(f, func(n ast.Node) bool {
				var name string
				switch n := n.(type) {
				case *ast.SelectorExpr: // graph.Compute, from another package
					if x, ok := n.X.(*ast.Ident); ok && x.Name == "graph" && scoring[n.Sel.Name] {
						name = "graph." + n.Sel.Name
					}
				case *ast.FuncDecl: // defined in package graph
					if inGraph && n.Recv == nil && scoring[n.Name.Name] {
						name = "func " + n.Name.Name
					}
				case *ast.CallExpr: // called inside package graph
					if fn, ok := n.Fun.(*ast.Ident); ok && inGraph && scoring[fn.Name] {
						name = fn.Name + "()"
					}
				}
				if name != "" {
					t.Errorf("%s uses Go graph scoring: %s", fset.Position(n.Pos()), name)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if checked < 50 {
		t.Errorf("only %d files checked: is the walk looking in the right place?", checked)
	}
}

// Every command that needs the graph worker starts one worker, no
// matter how many answers it uses: the budget is one start per command.
func TestEngineStartsOneWorker(t *testing.T) {
	planFile := newWorkRepo(t)
	program, err := work.EngineExecutable()
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "starts")
	wrapper := filepath.Join(t.TempDir(), "worker-counting")
	script := "#!/bin/sh\necho start >> '" + log + "'\nexec '" + program + "' \"$@\"\n"
	if err := os.WriteFile(wrapper, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv(work.EngineWorkerEnv, wrapper)
	who := []string{"--agent", "a", "--harness", "h"}
	var worktree string
	tests := []struct {
		name string
		args []string
		code int
		pre  func() // runs before the command, uncounted
	}{
		{"plan FILE", []string{"plan", planFile}, 0, nil},
		{"plan FILE --text", []string{"plan", planFile, "--text"}, 0, nil},
		{"next FILE", []string{"next", planFile}, 0, nil},
		{"next FILE with statuses", []string{"next", planFile, "--passed", "T1"}, 0, nil},
		{"next --run", []string{"next", "--run", "r1"}, 0, nil},
		{"start", append([]string{"start", "--run", "r1", "T1", "--provider", "p", "--model", "m"}, who...), 0, nil},
		{"next --run with a claim", []string{"next", "--run", "r1"}, 0, nil},
		{"brief", []string{"brief", "--run", "r1", "T1"}, 0, nil},
		{"brief --text", []string{"brief", "--run", "r1", "T1", "--text"}, 0, nil},
		{"log", []string{"log", "--run", "r1"}, 0, nil},
		{"report", []string{"report", "--run", "r1"}, 0, nil},
		{"report --text", []string{"report", "--run", "r1", "--text"}, 0, nil},
		{"land", append([]string{"land", "--run", "r1", "T1"}, who...), 0, func() {
			if err := os.MkdirAll(filepath.Join(worktree, "src"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(worktree, "src", "hello.txt"), []byte("hi\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"start T2", append([]string{"start", "--run", "r1", "T2", "--provider", "p", "--model", "m"}, who...), 0, nil},
		{"release", append([]string{"release", "--run", "r1", "T2", "--reason", "released"}, who...), 0, nil},
		{"approve", []string{"approve", "--run", "r1", "--by", "Eli"}, 0, nil},
		{"run new", []string{"run", "new", planFile, "--harness", "h", "--provider", "p", "--model", "m"}, 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.pre != nil {
				tt.pre()
			}
			os.Remove(log)
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, strings.NewReader(""), &stdout, &stderr); code != tt.code {
				t.Fatalf("exit code = %d, want %d\nstdout: %s\nstderr: %s", code, tt.code, stdout.String(), stderr.String())
			}
			if tt.args[0] == "start" && tt.args[3] == "T1" {
				var out workOut
				if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
					t.Fatal(err)
				}
				worktree = out.Worktree
			}
			data, _ := os.ReadFile(log)
			if n := strings.Count(string(data), "start"); n != 1 {
				t.Errorf("%d worker starts, want 1", n)
			}
		})
	}
}
