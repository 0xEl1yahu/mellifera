package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/work"
)

// runIn runs a command with stdin and returns its code and both streams.
func runIn(stdin string, args ...string) (int, string, string) {
	var stdout, stderr strings.Builder
	code := run(args, strings.NewReader(stdin), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

type runNewOut struct {
	OK    bool     `json:"ok"`
	Run   string   `json:"run"`
	Agent string   `json:"agent"`
	Lines []string `json:"lines"`
}

type actionOut struct {
	Task     string   `json:"task"`
	Do       string   `json:"do"`
	Why      string   `json:"why"`
	Commands []string `json:"commands"`
}

type nextRunOut struct {
	Run     []string    `json:"run"`
	Done    bool        `json:"done"`
	Actions []actionOut `json:"actions"`
}

// mustJSON decodes out into v, failing the test if it isn't JSON.
func mustJSON(t *testing.T, out string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(out), v); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
}

// setLines sets the MELLIFERA_* variables run new printed, as a harness
// would.
func setLines(t *testing.T, lines []string) {
	t.Helper()
	for _, l := range lines {
		k, v, ok := strings.Cut(strings.TrimPrefix(l, "export "), "=")
		if !ok {
			t.Fatalf("bad line %q", l)
		}
		t.Setenv(k, v)
	}
}

// nextActions runs next --run and returns its actions.
func nextActions(t *testing.T, runName string) nextRunOut {
	t.Helper()
	code, out, stderr := runRaw("next", "--run", runName)
	if code != 0 {
		t.Fatalf("next: exit %d\n%s%s", code, out, stderr)
	}
	var n nextRunOut
	mustJSON(t, out, &n)
	return n
}

// The loop docs/SPEC.md describes, end to end: draft, approve, start,
// brief, a failing land, a retry, a land, and the report.
func TestRunLoop(t *testing.T) {
	file := newOnePlan(t)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("MELLIFERA_RUN", "")
	t.Setenv("MELLIFERA_AGENT", "")

	code, out, stderr := runIn(string(raw), "run", "new", "-", "--harness", "claude-code")
	if code != 0 {
		t.Fatalf("run new: exit %d\n%s%s", code, out, stderr)
	}
	var rn runNewOut
	mustJSON(t, out, &rn)
	const r = "make-a-file-1"
	wantLines := []string{"export MELLIFERA_RUN=" + r, "export MELLIFERA_AGENT=claude-code-" + r,
		"export MELLIFERA_HARNESS=claude-code", "export MELLIFERA_PROVIDER=anthropic", "export MELLIFERA_MODEL=claude-sonnet-5-5"}
	if !rn.OK || rn.Run != r || rn.Agent != "claude-code-"+r || !slices.Equal(rn.Lines, wantLines) {
		t.Fatalf("run new = %+v", rn)
	}
	if draft, err := os.ReadFile(filepath.Join(".mellifera", r, "plan.json")); err != nil || string(draft) != string(raw) {
		t.Fatalf("draft = %q, %v; want the plan as given", draft, err)
	}
	setLines(t, rn.Lines)

	if code, out, _ := runRaw("plan", "--run", r, "--text"); code != 0 || !strings.Contains(out, "Make it") {
		t.Fatalf("plan --run: exit %d\n%s", code, out)
	}
	if code, out, stderr := runRaw("approve", "--by", "Eli"); code != 0 {
		t.Fatalf("approve: exit %d\n%s%s", code, out, stderr)
	}

	n := nextActions(t, r)
	if len(n.Actions) != 1 || n.Actions[0].Do != "start" ||
		!slices.Equal(n.Actions[0].Commands, []string{"mellifera start T1 --run " + r, "mellifera brief T1 --run " + r}) {
		t.Fatalf("next before starting: %+v", n)
	}

	code, started, stderr := runWork(t, "start", "T1")
	if code != 0 {
		t.Fatalf("start: exit %d %s", code, stderr)
	}
	code, out, stderr = runRaw("brief", "T1")
	var b struct {
		Task, Worktree string
		Attempt        int
		DoneWhen       []string `json:"done_when"`
	}
	mustJSON(t, out, &b)
	if code != 0 || b.Task != "T1" || b.Attempt != 1 || b.Worktree != started.Worktree || !slices.Equal(b.DoneWhen, []string{"test -f src/new.txt"}) {
		t.Fatalf("brief: exit %d %+v %s", code, b, stderr)
	}

	// Not the file the check wants: the check fails, and next says to retry.
	addWork(t, started.Worktree)
	if code, out, _ := runWork(t, "land", "T1"); code != 3 || out.Errors[0].Field != "done_when" {
		t.Fatalf("first land: exit %d %+v", code, out)
	}
	n = nextActions(t, r)
	if len(n.Actions) != 1 || n.Actions[0].Do != "retry" || !strings.Contains(n.Actions[0].Why, "check-failed") {
		t.Fatalf("next after a failed check: %+v", n)
	}

	code, started, stderr = runWork(t, "start", "T1")
	if code != 0 {
		t.Fatalf("second start: exit %d %s", code, stderr)
	}
	if code, out, _ := runRaw("brief", "T1", "--text"); code != 0 || !strings.Contains(out, "check-failed") {
		t.Errorf("retry's brief lacks the previous error: exit %d\n%s", code, out)
	}
	if err := os.MkdirAll(filepath.Join(started.Worktree, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(started.Worktree, "src", "new.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, stderr := runWork(t, "land", "T1"); code != 0 {
		t.Fatalf("second land: exit %d %+v %s", code, out, stderr)
	}
	if n = nextActions(t, r); !n.Done || len(n.Actions) != 0 {
		t.Fatalf("next at the end: %+v", n)
	}

	code, out, stderr = runRaw("report")
	if code != 0 {
		t.Fatalf("report: exit %d %s", code, stderr)
	}
	var rep struct {
		Built        []struct{ Task string }
		ChecksPassed []struct {
			Task, Command string
		} `json:"checks_passed"`
	}
	mustJSON(t, out, &rep)
	if len(rep.Built) != 1 || rep.Built[0].Task != "T1" || len(rep.ChecksPassed) != 1 ||
		rep.ChecksPassed[0].Task != "T1" || rep.ChecksPassed[0].Command != "test -f src/new.txt" {
		t.Errorf("report = %s", out)
	}
	if code, out, _ := runRaw("report", "--text"); code != 0 || !strings.Contains(out, "test -f src/new.txt") {
		t.Errorf("report --text: exit %d\n%s", code, out)
	}

	// A clean run has no anomalies in the log or the report.
	for _, cmd := range []string{"log", "report"} {
		code, out, stderr := runRaw(cmd)
		var got struct{ Anomalies []json.RawMessage }
		mustJSON(t, out, &got)
		if code != 0 || len(got.Anomalies) != 0 {
			t.Errorf("%s: exit %d, anomalies %s, %s", cmd, code, got.Anomalies, stderr)
		}
	}

	// log lists the approved version.
	code, out, _ = runRaw("log", "--text")
	if code != 0 || !strings.Contains(out, "Plan versions") || !strings.Contains(out, "approved by Eli") {
		t.Errorf("log --text: exit %d\n%s", code, out)
	}
}

// The run reads only its frozen plan: the session's plan file can go, and
// an edit to the draft changes nothing until it's approved.
func TestFrozenPlan(t *testing.T) {
	file := newWorkRepo(t) // r1 is approved with workPlan
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	id := []string{"--run", "r1", "--agent", "a", "--harness", "h"}
	code, started, stderr := runWork(t, append([]string{"start", "T1"}, id...)...)
	if code != 0 {
		t.Fatalf("start with the plan file gone: exit %d %s", code, stderr)
	}
	addWork(t, started.Worktree)

	// The draft now says T1 needs nothing to pass.
	edited := strings.Replace(workPlan, `"done_when":["test -f src/hello.txt"]`, `"done_when":["true"]`, 1)
	if err := work.WriteDraft(".", "r1", []byte(edited)); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := runRaw("brief", "T1", "--run", "r1"); code != 0 || !strings.Contains(out, "test -f src/hello.txt") {
		t.Errorf("brief after an unapproved edit: exit %d\n%s", code, out)
	}
	if code, out, _ := runWork(t, append([]string{"land", "T1"}, id...)...); code != 3 || out.Errors[0].Field != "done_when" {
		t.Errorf("land after an unapproved edit: exit %d %+v; want the frozen check to fail", code, out)
	}

	// Approved, the edit counts: the retry is checked by the new version.
	if code, _, stderr := runRaw("approve", "--run", "r1", "--by", "Eli"); code != 0 {
		t.Fatalf("approve: exit %d %s", code, stderr)
	}
	code, retry, stderr := runWork(t, append([]string{"start", "T1"}, id...)...)
	if code != 0 {
		t.Fatalf("retry: exit %d %+v %s", code, retry, stderr)
	}
	addWork(t, retry.Worktree)
	if code, out, stderr := runWork(t, append([]string{"land", "T1"}, id...)...); code != 0 {
		t.Fatalf("land under the new version: exit %d %+v %s", code, out, stderr)
	}
}

// Before any approval, every command that reads the run refuses with
// not-approved: exit 3, field plan.
func TestNotApproved(t *testing.T) {
	newGitRepo(t)
	who := []string{"--run", "r9", "--agent", "a", "--harness", "h"}
	for _, args := range [][]string{
		append([]string{"start", "T1"}, who...),
		append([]string{"land", "T1"}, who...),
		append([]string{"release", "T1", "--reason", "released"}, who...),
		{"clean", "--run", "r9"},
		{"next", "--run", "r9"},
		{"brief", "T1", "--run", "r9"},
		{"report", "--run", "r9"},
		{"log", "--run", "r9"},
	} {
		t.Run(args[0], func(t *testing.T) {
			code, out, stderr := runWork(t, args...)
			if code != 3 || out.OK || len(out.Errors) != 1 || out.Errors[0].Field != "plan" ||
				!strings.Contains(out.Errors[0].Problem, "approved") {
				t.Errorf("exit %d %+v %s; want 3, field plan", code, out, stderr)
			}
		})
	}
}

// With a run, the run's frozen plan is the plan: a FILE given too is a
// usage error.
func TestFileWithRun(t *testing.T) {
	file := newWorkRepo(t)
	who := []string{"--run", "r1", "--agent", "a", "--harness", "h"}
	tests := [][]string{
		append([]string{"start", file, "T1"}, who...),
		append([]string{"land", file, "T1"}, who...),
		append([]string{"release", file, "T1", "--reason", "released"}, who...),
		{"clean", file, "--run", "r1"},
		{"log", file, "--run", "r1"},
		{"next", file, "--run", "r1"},
		{"next", "-", "--run", "r1"},
		{"brief", file, "T1", "--run", "r1"},
		{"report", file, "--run", "r1"},
		{"plan", file, "--run", "r1"},
		{"approve", file, "--run", "r1", "--by", "Eli"},
	}
	for _, args := range tests {
		t.Run(strings.Join(args[:2], " "), func(t *testing.T) {
			if code, out, stderr := runRaw(args...); code != 2 || out != "" || stderr == "" {
				t.Errorf("exit %d\n%s%s; want 2 with a message", code, out, stderr)
			}
		})
	}
	// The same goes for a run from the environment.
	t.Setenv("MELLIFERA_RUN", "r1")
	if code, _, _ := runRaw("log", file); code != 2 {
		t.Errorf("log FILE with MELLIFERA_RUN: exit %d, want 2", code)
	}
}

func TestRunNew(t *testing.T) {
	file := newOnePlan(t)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("MELLIFERA_HARNESS", "")
	invalid := strings.Replace(string(raw), `"S"`, `"XL"`, 1)
	tests := []struct {
		name   string
		args   []string
		stdin  string
		code   int
		stdout string
	}{
		{"from a file", []string{"run", "new", file, "--harness", "codex"}, "", 0, `"run": "make-a-file-1"`},
		{"the same plan again gets the next number", []string{"run", "new", "-", "--harness", "codex"}, string(raw), 0, `"run": "make-a-file-2"`},
		{"text", []string{"run", "new", file, "--harness", "codex", "--text"}, "", 0, "export MELLIFERA_RUN=make-a-file-3\nexport MELLIFERA_AGENT=codex-make-a-file-3\n"},
		{"no harness", []string{"run", "new", file}, "", 2, ""},
		{"invalid plan", []string{"run", "new", "-", "--harness", "codex"}, invalid, 1, `"ok": false`},
		{"no file", []string{"run", "new", "--harness", "codex"}, "", 2, ""},
		{"two files", []string{"run", "new", file, file, "--harness", "codex"}, "", 2, ""},
		{"no subcommand", []string{"run"}, "", 2, ""},
		{"unknown subcommand", []string{"run", "old", file}, "", 2, ""},
		{"--run", []string{"run", "new", file, "--harness", "codex", "--run", "x"}, "", 2, ""},
		{"bad harness", []string{"run", "new", file, "--harness", "a b"}, "", 2, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out, stderr := runIn(tt.stdin, tt.args...)
			if code != tt.code || !strings.Contains(out, tt.stdout) {
				t.Errorf("exit %d, want %d\n%s%s", code, tt.code, out, stderr)
			}
			if code == 2 && (out != "" || stderr == "") {
				t.Errorf("usage error: stdout %q, stderr %q", out, stderr)
			}
		})
	}
	// The invalid plan wrote nothing: the fourth run gets number 4.
	if _, err := os.Stat(filepath.Join(".mellifera", "make-a-file-4")); !os.IsNotExist(err) {
		t.Errorf("an invalid plan made a run folder: %v", err)
	}
	// A missing provider or model is a usage error too.
	t.Setenv("MELLIFERA_MODEL", "")
	if code, _, _ := runRaw("run", "new", file, "--harness", "codex"); code != 2 {
		t.Errorf("no model: exit %d, want 2", code)
	}
}

func TestPlanRun(t *testing.T) {
	newWorkRepo(t)
	tests := []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{"draft as JSON", []string{"plan", "--run", "r1"}, 0, `"ok": true`, ""},
		{"draft as text", []string{"plan", "--text", "--run", "r1"}, 0, "Say hello", ""},
		{"no draft", []string{"plan", "--run", "r2"}, 2, "", "no draft"},
		{"bad run", []string{"plan", "--run", "a/b"}, 2, "", "bad run name"},
		{"run with no name", []string{"plan", "--run"}, 2, "", "--run needs"},
		{"run twice", []string{"plan", "--run", "r1", "--run", "r1"}, 2, "", "--run given twice"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out, stderr := runRaw(tt.args...)
			if code != tt.code || !strings.Contains(out, tt.stdout) || !strings.Contains(stderr, tt.stderr) {
				t.Errorf("exit %d, want %d\n%s%s", code, tt.code, out, stderr)
			}
		})
	}
	// An invalid draft shows its problems, exit 1.
	if err := work.WriteDraft(".", "r1", []byte(`{"version": 9}`)); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := runRaw("plan", "--run", "r1"); code != 1 || !strings.Contains(out, `"ok": false`) {
		t.Errorf("invalid draft: exit %d\n%s", code, out)
	}
	// plan reads a run only from the flag, not MELLIFERA_RUN: it reads stdin.
	t.Setenv("MELLIFERA_RUN", "r1")
	if code, out, _ := runIn(good, "plan"); code != 0 || !strings.Contains(out, "Greet people") {
		t.Errorf("plan with MELLIFERA_RUN: exit %d\n%s", code, out)
	}
}

func TestApprove(t *testing.T) {
	newGitRepo(t)
	if err := work.WriteDraft(".", "r1", []byte(workPlan)); err != nil {
		t.Fatal(err)
	}
	approvals := func() int {
		code, out, stderr := runRaw("log", "--run", "r1")
		if code != 0 {
			t.Fatalf("log: exit %d %s", code, stderr)
		}
		return strings.Count(out, `"mellifera.approved_by"`)
	}

	if code, _, stderr := runRaw("approve", "--run", "r1"); code != 2 || !strings.Contains(stderr, "--by") {
		t.Errorf("no --by: exit %d %s", code, stderr)
	}
	t.Setenv("MELLIFERA_BY", "Eli")
	if code, _, _ := runRaw("approve", "--run", "r1"); code != 2 {
		t.Errorf("--by from the environment: exit %d, want 2", code)
	}
	if code, _, _ := runRaw("approve", "--run", "r1", "--by", " "); code != 2 {
		t.Errorf("blank --by: exit %d, want 2", code)
	}
	if code, _, stderr := runRaw("approve", "--run", "r2", "--by", "Eli"); code != 2 || !strings.Contains(stderr, "no draft") {
		t.Errorf("no draft: exit %d %s", code, stderr)
	}

	code, out, stderr := runRaw("approve", "--run", "r1", "--by", "Eli")
	var v struct {
		OK         bool   `json:"ok"`
		Run        string `json:"run"`
		PlanID     string `json:"plan_id"`
		Version    int    `json:"version"`
		ApprovedBy string `json:"approved_by"`
		Added      bool   `json:"added"`
	}
	mustJSON(t, out, &v)
	if code != 0 || !v.OK || v.Run != "r1" || !strings.HasPrefix(v.PlanID, "pl_") || v.Version != 1 || v.ApprovedBy != "Eli" || !v.Added {
		t.Fatalf("approve: exit %d %+v %s", code, v, stderr)
	}
	if n := approvals(); n != 1 {
		t.Errorf("%d approval records, want 1", n)
	}

	// The same draft again adds nothing, and logs nothing.
	t.Setenv("MELLIFERA_RUN", "r1")
	code, out, _ = runRaw("approve", "--by", "Bob")
	mustJSON(t, out, &v)
	if code != 0 || v.Version != 1 || v.Added || v.ApprovedBy != "Eli" {
		t.Errorf("approve again: exit %d %+v", code, v)
	}
	if n := approvals(); n != 1 {
		t.Errorf("%d approval records after approving the same draft, want 1", n)
	}

	// An invalid draft: exit 1 with the problems, nothing frozen or logged.
	if err := work.WriteDraft(".", "r1", []byte(strings.Replace(workPlan, `"S"`, `"XL"`, 1))); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := runRaw("approve", "--by", "Eli"); code != 1 || !strings.Contains(out, `"ok": false`) {
		t.Errorf("invalid draft: exit %d\n%s", code, out)
	}
	if vs, err := work.PlanVersions(".", "r1"); err != nil || len(vs) != 1 {
		t.Errorf("versions = %v, %v; want 1", vs, err)
	}
	if n := approvals(); n != 1 {
		t.Errorf("%d approval records after an invalid draft, want 1", n)
	}
}

// brief works only on a claimed task: anything else is a usage error.
func TestBriefArgs(t *testing.T) {
	newWorkRepo(t)
	for name, args := range map[string][]string{
		"not claimed":  {"brief", "T1", "--run", "r1"},
		"unknown task": {"brief", "T9", "--run", "r1"},
		"no ID":        {"brief", "--run", "r1"},
		"no run":       {"brief", "T1"},
		"unknown flag": {"brief", "T1", "--run", "r1", "--force"},
	} {
		if code, out, stderr := runRaw(args...); code != 2 || out != "" || stderr == "" {
			t.Errorf("%s: exit %d\n%s%s; want 2", name, code, out, stderr)
		}
	}
}

func TestLoopHelp(t *testing.T) {
	_, help, _ := runRaw("help")
	for _, want := range []string{
		"mellifera run new FILE --harness NAME --provider NAME --model NAME [--text]",
		"mellifera plan --run NAME [--text]",
		"mellifera approve --run NAME --by NAME",
		"mellifera next --run NAME",
		"mellifera start ID --run NAME",
		"mellifera brief ID --run NAME [--text]",
		"mellifera land ID --run NAME",
		"mellifera release ID --run NAME",
		"mellifera clean --run NAME [--force]",
		"mellifera log --run NAME [--text]",
		"mellifera report --run NAME [--text]",
		"not-approved",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("help lacks %q", want)
		}
	}
}
