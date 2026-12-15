package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// newOnePlan is newWorkRepo with a one-task plan whose check needs
// src/new.txt.
func newOnePlan(t *testing.T) string {
	t.Helper()
	file := newWorkRepo(t)
	const one = `{"version":1,"plan":"Make a file","milestones":[{"id":"M1","name":"File"}],"tasks":[
	{"id":"T1","title":"Make it","instructions":"Do it","milestone":"M1","effort":"S","intelligence":"low","area":["src/"],"done_when":["test -f src/new.txt"]}]}`
	if err := os.WriteFile(file, []byte(one), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

// runRaw runs a command and returns its code and both streams.
func runRaw(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(""), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

type logOut struct {
	OK    bool `json:"ok"`
	Tasks []struct {
		Task     string `json:"task"`
		Attempts []struct {
			Attempt  int    `json:"attempt"`
			Agent    string `json:"gen_ai.agent.id"`
			Model    string `json:"gen_ai.request.model"`
			Worktree string `json:"mellifera.worktree.path"`
			Result   string `json:"mellifera.task.run.result"`
		} `json:"attempts"`
	} `json:"tasks"`
}

func TestRetryAndLog(t *testing.T) {
	file := newOnePlan(t)
	id := []string{"--run", "r1", "--agent", "s1", "--harness", "codex", "--model", "m1"}
	with := func(args ...string) []string { return append(args, id...) }

	code, start1, stderr := runWork(t, with("start", file, "T1")...)
	if code != 0 {
		t.Fatalf("start: %d %s", code, stderr)
	}
	// No file yet: the check fails and the attempt is used.
	if code, out, _ := runWork(t, with("land", file, "T1")...); code != 3 || out.Errors[0].Field != "done_when" {
		t.Fatalf("first land: %d %+v", code, out)
	}
	code, start2, stderr := runWork(t, with("start", file, "T1")...)
	if code != 0 {
		t.Fatalf("second start: %d %s", code, stderr)
	}
	if err := os.MkdirAll(filepath.Join(start2.Worktree, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(start2.Worktree, "src", "new.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, stderr := runWork(t, with("land", file, "T1")...); code != 0 {
		t.Fatalf("second land: %d %+v %s", code, out, stderr)
	}

	code, stdout, stderr := runRaw("log", file, "--run", "r1")
	if code != 0 {
		t.Fatalf("log: %d %s", code, stderr)
	}
	var l logOut
	if err := json.Unmarshal([]byte(stdout), &l); err != nil {
		t.Fatalf("log isn't JSON: %v\n%s", err, stdout)
	}
	if len(l.Tasks) != 1 || len(l.Tasks[0].Attempts) != 2 {
		t.Fatalf("log tasks: %+v", l.Tasks)
	}
	for i, want := range []struct{ worktree, result string }{{start1.Worktree, "failure"}, {start2.Worktree, "success"}} {
		a := l.Tasks[0].Attempts[i]
		if a.Attempt != i+1 || a.Agent != "s1" || a.Model != "m1" || a.Worktree != want.worktree || a.Result != want.result {
			t.Errorf("attempt %d = %+v, want worktree %q result %q", i+1, a, want.worktree, want.result)
		}
	}

	code, text, _ := runRaw("log", file, "--run", "r1", "--text")
	if code != 0 || !strings.Contains(text, "failure") || !strings.Contains(text, "success") || !strings.Contains(text, "s1") {
		t.Errorf("log --text: %d\n%s", code, text)
	}
}

func TestReleaseCleanNext(t *testing.T) {
	file := newOnePlan(t)
	run := func(cmd string, a ...string) []string {
		return append([]string{cmd, file, "T1", "--run", "r1", "--harness", "h"}, a...)
	}

	code, start, stderr := runWork(t, run("start", "--agent", "a")...)
	if code != 0 {
		t.Fatalf("start: %d %s", code, stderr)
	}

	// next --run lists the claim, and the task isn't offered again.
	code, stdout, _ := runRaw("next", file, "--run", "r1")
	var n struct {
		Run    []string
		Claims []struct{ Task, Agent, Worktree string }
	}
	if err := json.Unmarshal([]byte(stdout), &n); err != nil || code != 0 {
		t.Fatalf("next: %d %v\n%s", code, err, stdout)
	}
	if len(n.Run) != 0 || len(n.Claims) != 1 || n.Claims[0].Task != "T1" || n.Claims[0].Agent != "a" || n.Claims[0].Worktree != start.Worktree {
		t.Errorf("next --run = %+v", n)
	}

	// Another session can't release it.
	code, out, _ := runWork(t, run("release", "--agent", "b", "--reason", "released")...)
	if code != 3 || len(out.Errors) != 1 || out.Errors[0].Field != "claim" {
		t.Errorf("release by another: %d %+v", code, out)
	}
	// A bad reason is a usage error.
	if code, _, _ := runRaw(run("release", "--agent", "a", "--reason", "bored")...); code != 2 {
		t.Errorf("bad reason: code %d, want 2", code)
	}

	// Clean keeps what's running.
	code, stdout, _ = runRaw("clean", file, "--run", "r1")
	var c struct {
		OK      bool
		Removed []struct{ Path, Why string }
		Kept    []struct{ Path, Why string }
	}
	if err := json.Unmarshal([]byte(stdout), &c); err != nil || code != 0 || !c.OK {
		t.Fatalf("clean: %d %v\n%s", code, err, stdout)
	}
	for _, r := range c.Removed {
		if strings.Contains(r.Path, start.Worktree) {
			t.Errorf("clean removed the running worktree: %+v", r)
		}
	}
	if _, err := os.Stat(start.Worktree); err != nil {
		t.Errorf("worktree gone: %v", err)
	}

	// Out of credits keeps the attempt number.
	code, stdout, stderr = runRaw(run("release", "--agent", "a", "--reason", "out-of-credits", "--error", "no credit")...)
	if code != 0 || !strings.Contains(stdout, `"released": true`) {
		t.Fatalf("release: %d %s %s", code, stdout, stderr)
	}
	if code, _, stderr := runWork(t, run("start", "--agent", "b")...); code != 0 {
		t.Fatalf("start after release: %d %s", code, stderr)
	}
	_, stdout, _ = runRaw("log", file, "--run", "r1")
	var l logOut
	if err := json.Unmarshal([]byte(stdout), &l); err != nil {
		t.Fatal(err)
	}
	for _, a := range l.Tasks[0].Attempts {
		if a.Attempt != 1 {
			t.Errorf("attempt number %d after out-of-credits, want 1", a.Attempt)
		}
	}
}

func TestRunCommandArgs(t *testing.T) {
	file := newOnePlan(t)
	tests := []struct {
		name string
		args []string
	}{
		{"next --run with --passed", []string{"next", file, "--run", "r1", "--passed", "T1"}},
		{"next --run with --failed", []string{"next", file, "--run", "r1", "--failed", "T1"}},
		{"next --run with --running", []string{"next", file, "--run", "r1", "--running", "T1"}},
		{"next --run with no name", []string{"next", file, "--run"}},
		{"release without reason", []string{"release", file, "T1", "--run", "r1", "--agent", "a", "--harness", "h"}},
		{"release without agent", []string{"release", file, "T1", "--run", "r1", "--harness", "h", "--reason", "released"}},
		{"release without id", []string{"release", file, "--run", "r1", "--agent", "a", "--harness", "h", "--reason", "released"}},
		{"clean without run", []string{"clean", file}},
		{"clean with an ID", []string{"clean", file, "T1", "--run", "r1"}},
		{"clean --text", []string{"clean", file, "--run", "r1", "--text"}},
		{"log without run", []string{"log", file}},
		{"log --force", []string{"log", file, "--run", "r1", "--force"}},
		{"log bad run name", []string{"log", file, "--run", "a b/.."}},
		{"start --force", []string{"start", file, "T1", "--run", "r1", "--agent", "a", "--harness", "h", "--force"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code, stdout, stderr := runRaw(tt.args...); code != 2 || stderr == "" {
				t.Errorf("code %d, want 2 with a message on stderr\n%s%s", code, stdout, stderr)
			}
		})
	}
}

func TestRunCommandsHelp(t *testing.T) {
	_, help, _ := runRaw("help")
	for _, want := range []string{
		"mellifera release FILE ID --run NAME --agent ID --harness NAME --reason TYPE",
		"[--error TEXT] [--worker NAME] [--provider NAME]", "mellifera clean FILE --run NAME [--force]",
		"mellifera log FILE --run NAME [--text]", "mellifera next [FILE | -] --run NAME",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("help lacks %q", want)
		}
	}
}

// Who's running can come from the environment, set once per session, so
// every command needn't repeat it. A flag still wins.
func TestWhoFromEnvironment(t *testing.T) {
	file := newWorkRepo(t)
	for k, v := range map[string]string{
		"MELLIFERA_RUN": "r1", "MELLIFERA_AGENT": "env-session", "MELLIFERA_HARNESS": "codex",
		"MELLIFERA_WORKER": "w1", "MELLIFERA_PROVIDER": "openai", "MELLIFERA_MODEL": "env-model",
	} {
		t.Setenv(k, v)
	}
	if code, _, stderr := runRaw("start", file, "T1", "--model", "flag-model"); code != 0 {
		t.Fatalf("start with only the environment: exit %d, %s", code, stderr)
	}
	code, out, stderr := runRaw("log", file)
	if code != 0 {
		t.Fatalf("log: exit %d, %s", code, stderr)
	}
	for _, want := range []string{`"gen_ai.agent.id": "env-session"`, `"gen_ai.agent.name": "codex"`, `"mellifera.worker": "w1"`,
		`"gen_ai.provider.name": "openai"`, `"gen_ai.request.model": "flag-model"`} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %s:\n%s", want, out)
		}
	}
}

// start needs a model and a provider: the record of who did the work is
// only useful if it says which model did it.
func TestStartNeedsModel(t *testing.T) {
	file := newWorkRepo(t)
	t.Setenv("MELLIFERA_MODEL", "")
	t.Setenv("MELLIFERA_PROVIDER", "")
	base := []string{"start", file, "T1", "--run", "r1", "--agent", "a", "--harness", "h"}
	for name, extra := range map[string][]string{
		"no model":    {"--provider", "p"},
		"no provider": {"--model", "m"},
	} {
		if code, _, _ := runRaw(append(slices.Clone(base), extra...)...); code != 2 {
			t.Errorf("%s: exit %d, want 2", name, code)
		}
	}
}

// A claim with an unreadable record is refused (exit 3, field claim), with
// a pointer to mellifera log, not failed with a parse error.
func TestUnreadableClaimRefused(t *testing.T) {
	file := newWorkRepo(t)
	id := []string{"--run", "r1", "--agent", "a", "--harness", "h"}
	if code, _, stderr := runRaw(append([]string{"start", file, "T1"}, id...)...); code != 0 {
		t.Fatalf("start: exit %d, %s", code, stderr)
	}
	ref := "refs/mellifera/r1/" + hex.EncodeToString([]byte("T1"))
	git := func(args ...string) string {
		out, err := exec.Command("git", args...).Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}
	tip := git("rev-parse", ref)
	bad := git("-c", "user.name=t", "-c", "user.email=t@t", "commit-tree", git("rev-parse", tip+"^{tree}"), "-p", tip, "-m", "{oops")
	git("update-ref", ref, bad)
	code, out, _ := runRaw(append([]string{"land", file, "T1"}, id...)...)
	if code != 3 || !strings.Contains(out, `"field": "claim"`) || !strings.Contains(out, "mellifera log") {
		t.Errorf("land: exit %d, %s; want exit 3, field claim, pointing at mellifera log", code, out)
	}
}

// A bad run name is a usage error before anything else, even when the plan
// is invalid too.
func TestBadRunBeforePlan(t *testing.T) {
	file := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(file, []byte(`{"version": 9}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"start", "land"} {
		code, _, stderr := runRaw(cmd, file, "T1", "--run", "../up", "--agent", "a", "--harness", "h")
		if code != 2 || !strings.Contains(stderr, "run") {
			t.Errorf("%s: exit %d, %q; want 2 naming the run", cmd, code, stderr)
		}
	}
	if code, _, _ := runRaw("log", file, "--run", "a..b"); code != 2 {
		t.Errorf("log: exit %d, want 2", code)
	}
}

// land checks --harness as start does, and release takes the worker,
// provider and model.
func TestFlagsEven(t *testing.T) {
	file := newWorkRepo(t)
	if code, _, _ := runRaw("land", file, "T1", "--run", "r1", "--agent", "a", "--harness", "a/b"); code != 2 {
		t.Errorf("land with a bad harness: exit %d, want 2", code)
	}
	if code, _, stderr := runRaw("start", file, "T1", "--run", "r1", "--agent", "a", "--harness", "h"); code != 0 {
		t.Fatalf("start: exit %d, %s", code, stderr)
	}
	code, _, stderr := runRaw("release", file, "T1", "--run", "r1", "--agent", "a", "--harness", "h",
		"--reason", "out-of-credits", "--worker", "w", "--provider", "openai", "--model", "gpt-6")
	if code != 0 {
		t.Errorf("release with worker, provider and model: exit %d, %s", code, stderr)
	}
}
