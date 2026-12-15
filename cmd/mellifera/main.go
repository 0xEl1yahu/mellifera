// Command mellifera turns a plan's tasks into a task DAG (docs/SPEC.md).
package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/0xEl1yahu/mellifera/internal/graph"
	"github.com/0xEl1yahu/mellifera/internal/render"
	"github.com/0xEl1yahu/mellifera/internal/work"
)

const version = "0.1.0"

const usage = `Mellifera turns a plan's tasks into a task DAG.

  mellifera plan [FILE | -] [--text]
                      check the tasks and print the DAG as JSON;
                      "-", or no file, reads stdin;
                      --text prints a table of the waves instead
  mellifera next [FILE | -] [--passed IDS] [--running IDS] [--failed IDS]
                      what to start now, given where the work stands;
                      IDS is a comma-separated list of task IDs
  mellifera next [FILE | -] --run NAME
                      the same, reading where the work stands from the
                      run's claims; also lists each claimed task
  mellifera start FILE ID --run NAME --agent ID --harness NAME
                      [--worker NAME] [--provider NAME] [--model NAME]
                      claim a task in the named run and make its worktree;
                      --agent is the session ID, --harness the harness
                      (claude-code, codex); prints the worktree and branch
                      as JSON
  mellifera land FILE ID --run NAME --agent ID --harness NAME
                      [--worker NAME] [--provider NAME] [--model NAME]
                      check the task, merge it into the run's branch and
                      remove its worktree
  mellifera release FILE ID --run NAME --agent ID --harness NAME --reason TYPE
                      [--error TEXT] [--worker NAME] [--provider NAME]
                      [--model NAME] [--force]
                      give a claim up; TYPE is agent-failed, out-of-credits,
                      blocked-by or released; --force releases another
                      session's claim
  mellifera clean FILE --run NAME [--force]
                      remove the worktrees, branches and locks that landed,
                      released or crashed work left behind; --force also
                      removes unlanded work
  mellifera log FILE --run NAME [--text]
                      every task's attempts, with agent, model, worktree and
                      result, as JSON (or --text as a table)
  mellifera version   print the version
  mellifera help      print this

start, land, release, clean and log take any of --run, --agent, --harness,
--worker, --provider and --model left out from MELLIFERA_RUN, MELLIFERA_AGENT,
MELLIFERA_HARNESS, MELLIFERA_WORKER, MELLIFERA_PROVIDER and MELLIFERA_MODEL.

Exit codes: 0 valid, 1 invalid (the problems are on stdout, as JSON),
2 can't run (the reason is on stderr), 3 refused by start, land or release
(the reason is on stdout, as JSON).
`

// Exit codes, from docs/SPEC.md.
const (
	exitOK      = 0
	exitInvalid = 1
	exitUsage   = 2
	exitRefused = 3
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run carries out one command and returns the exit code.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	work.Build = buildName()
	usageError := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "mellifera: "+format+" (try: mellifera help)\n", a...)
		return exitUsage
	}
	if len(args) == 0 {
		return usageError("no command given")
	}
	cmd, rest := args[0], args[1:]
	var out string
	switch cmd {
	case "plan":
		file, text, err := planArgs(rest)
		if err != nil {
			return usageError("%v", err)
		}
		code, err := plan(file, text, stdin, stdout)
		if err != nil {
			fmt.Fprintln(stderr, "mellifera:", err)
		}
		return code
	case "next":
		file, st, runName, err := nextArgs(rest)
		if err != nil {
			return usageError("%v", err)
		}
		code, err := next(file, st, runName, stdin, stdout)
		if err != nil {
			fmt.Fprintln(stderr, "mellifera:", err)
		}
		return code
	case "start", "land", "release", "clean", "log":
		a, err := workArgs(cmd, rest)
		if err != nil {
			return usageError("%v", err)
		}
		code, err := workCommand(cmd, a, stdin, stdout)
		if err != nil {
			fmt.Fprintln(stderr, "mellifera:", err)
		}
		return code
	case "version":
		out = "mellifera " + work.Build + "\n"
	case "help":
		out = usage
	default:
		return usageError("unknown command %q", cmd)
	}
	if len(rest) > 0 {
		return usageError("%s takes no arguments", cmd)
	}
	fmt.Fprint(stdout, out)
	return exitOK
}

// planArgs reads plan's arguments. The flag may come before or after the file,
// which package flag doesn't allow.
func planArgs(args []string) (file string, text bool, err error) {
	for _, a := range args {
		switch {
		case a == "--text":
			text = true
		case a != "-" && strings.HasPrefix(a, "-"):
			return "", false, fmt.Errorf("unknown flag %q", a)
		case file != "":
			return "", false, fmt.Errorf("plan takes one file")
		default:
			file = a
		}
	}
	return file, text, nil
}

// loadPlan reads a plan and works it out. An error means it couldn't read;
// problems are what's wrong with the plan itself.
func loadPlan(file string, stdin io.Reader) (g *graph.Graph, p *graph.Plan, problems []graph.Problem, err error) {
	in := stdin
	if file != "" && file != "-" {
		f, err := os.Open(file)
		if err != nil {
			return nil, nil, nil, err
		}
		defer f.Close()
		in = f
	}
	g, err = graph.Load(in)
	if err == nil {
		p, err = graph.Compute(g)
	}
	if problems = graph.Problems(err); len(problems) > 0 {
		err = nil
	}
	return g, p, problems, err
}

// plan reads a plan, works it out and prints it. An error means it couldn't
// read or write; an invalid plan is a normal result, with its own exit code.
func plan(file string, text bool, stdin io.Reader, stdout io.Writer) (int, error) {
	_, p, problems, err := loadPlan(file, stdin)
	code := exitOK
	if err != nil {
		return exitUsage, err
	}
	if len(problems) > 0 {
		code, err = exitInvalid, render.Problems(stdout, problems)
	} else {
		show := render.JSON
		if text {
			show = render.Text
		}
		err = show(stdout, p)
	}
	if err != nil {
		return exitUsage, err
	}
	return code, nil
}

// nextArgs reads next's arguments into the file and a status for each task
// named. As in plan, the flags may come before or after the file.
func nextArgs(args []string) (file string, st map[string]graph.TaskStatus, runName string, err error) {
	flags := map[string]graph.TaskStatus{
		"--passed":  graph.StatusPassed,
		"--running": graph.StatusRunning,
		"--failed":  graph.StatusFailed,
	}
	st = map[string]graph.TaskStatus{}
	seen := map[string]bool{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		status, isFlag := flags[a]
		switch {
		case a == "--run":
			if runName != "" {
				return "", nil, "", fmt.Errorf("--run given twice")
			}
			if i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "--") {
				return "", nil, "", fmt.Errorf("--run needs a name")
			}
			i++
			runName = args[i]
		case isFlag:
			if seen[a] {
				return "", nil, "", fmt.Errorf("%s given twice", a)
			}
			seen[a] = true
			if i+1 == len(args) || strings.HasPrefix(args[i+1], "--") {
				return "", nil, "", fmt.Errorf("%s needs a list of task IDs", a)
			}
			i++
			for _, id := range strings.Split(args[i], ",") {
				id = strings.TrimSpace(id)
				if id == "" {
					continue
				}
				if prev, ok := st[id]; ok && prev != status {
					return "", nil, "", fmt.Errorf("task %q is in both %s and another list", id, a)
				}
				st[id] = status
			}
		case a != "-" && strings.HasPrefix(a, "-"):
			return "", nil, "", fmt.Errorf("unknown flag %q", a)
		case file != "":
			return "", nil, "", fmt.Errorf("next takes one file")
		default:
			file = a
		}
	}
	if runName != "" && len(seen) > 0 {
		return "", nil, "", fmt.Errorf("--run reads the statuses from the run's claims, so it can't be used with --passed, --running or --failed")
	}
	return file, st, runName, nil
}

// next reads a plan and prints what to start now. With a run name, the
// statuses and claims come from the run's claims in the repo around the
// current directory. An error means it couldn't read or write, or a status
// names a task the plan doesn't have.
func next(file string, st map[string]graph.TaskStatus, runName string, stdin io.Reader, stdout io.Writer) (int, error) {
	g, p, problems, err := loadPlan(file, stdin)
	if err == nil && len(problems) > 0 {
		if err = render.Problems(stdout, problems); err != nil {
			return exitUsage, err
		}
		return exitInvalid, nil
	}
	if err != nil {
		return exitUsage, err
	}
	var claims []render.NextClaim
	if runName != "" {
		repo, err := os.Getwd()
		if err != nil {
			return exitUsage, err
		}
		var infos []work.ClaimInfo
		if st, infos, err = work.Statuses(repo, runName, p); err != nil {
			return exitUsage, err
		}
		for _, c := range infos {
			claims = append(claims, render.NextClaim{Task: c.Task, Agent: c.Agent, Attempt: c.Attempt, Worktree: c.Worktree})
		}
	}
	known := make(map[string]bool, len(g.Tasks))
	for _, t := range g.Tasks {
		known[t.ID] = true
	}
	for _, id := range slices.Sorted(maps.Keys(st)) {
		if !known[id] {
			return exitUsage, fmt.Errorf("unknown task %q", id)
		}
	}
	run, skip := graph.Ready(p, st), graph.NotRun(g, st)
	running := slices.ContainsFunc(g.Tasks, func(t graph.Task) bool { return st[t.ID] == graph.StatusRunning })
	if err := render.NextWithClaims(stdout, run, skip, len(run) == 0 && !running, claims); err != nil {
		return exitUsage, err
	}
	return exitOK, nil
}

// cmdSpec says what a command takes: positional arguments, flags with one
// value, flags with none, and which of the valued flags are required.
type cmdSpec struct {
	positional int
	values     []string
	bools      []string
	required   []string
}

var identity = []string{"--run", "--agent", "--harness"}

var specs = map[string]cmdSpec{
	"start": {2, []string{"--run", "--agent", "--harness", "--worker", "--provider", "--model"}, nil,
		[]string{"--run", "--agent", "--harness", "--provider", "--model"}},
	"land": {2, []string{"--run", "--agent", "--harness", "--worker", "--provider", "--model"}, nil, identity},
	"release": {2, []string{"--run", "--agent", "--harness", "--reason", "--error", "--worker", "--provider", "--model"}, []string{"--force"},
		[]string{"--run", "--agent", "--harness", "--reason"}},
	"clean": {1, []string{"--run"}, []string{"--force"}, []string{"--run"}},
	"log":   {1, []string{"--run"}, []string{"--text"}, []string{"--run"}},
}

// fromEnv names the environment variable each flag falls back to.
var fromEnv = map[string]string{
	"--run": "MELLIFERA_RUN", "--agent": "MELLIFERA_AGENT", "--harness": "MELLIFERA_HARNESS",
	"--worker": "MELLIFERA_WORKER", "--provider": "MELLIFERA_PROVIDER", "--model": "MELLIFERA_MODEL",
}

// cmdArgs are a work command's arguments: the file and task ID (ID is ""
// for the commands that take no task), the valued flags and the bool flags
// given.
type cmdArgs struct {
	file, id string
	flags    map[string]string
	set      map[string]bool
}

// workArgs reads the arguments of start, land, release, clean and log. As in
// plan, the flags may come before or after the positional arguments.
func workArgs(cmd string, args []string) (cmdArgs, error) {
	spec := specs[cmd]
	var positional []string
	a := cmdArgs{flags: map[string]string{}, set: map[string]bool{}}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case slices.Contains(spec.values, arg):
			if _, seen := a.flags[arg]; seen {
				return a, fmt.Errorf("%s given twice", arg)
			}
			if i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "--") {
				return a, fmt.Errorf("%s needs a name", arg)
			}
			i++
			a.flags[arg] = args[i]
		case slices.Contains(spec.bools, arg):
			if a.set[arg] {
				return a, fmt.Errorf("%s given twice", arg)
			}
			a.set[arg] = true
		case arg != "-" && strings.HasPrefix(arg, "-"):
			return a, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	takes, needs := "a file and one task ID", "a file and a task ID"
	if spec.positional == 1 {
		takes, needs = "a file", "a file"
	}
	switch {
	case len(positional) > spec.positional:
		return a, fmt.Errorf("%s takes %s", cmd, takes)
	case len(positional) < spec.positional || slices.Contains(positional, ""):
		return a, fmt.Errorf("%s needs %s", cmd, needs)
	}
	// A flag left out can come from the environment, set once per session.
	for _, f := range spec.values {
		if _, ok := a.flags[f]; !ok {
			if v := os.Getenv(fromEnv[f]); fromEnv[f] != "" && v != "" {
				a.flags[f] = v
			}
		}
	}
	for _, f := range spec.required {
		if _, ok := a.flags[f]; !ok {
			return a, fmt.Errorf("%s needs %s NAME", cmd, f)
		}
	}
	// A bad run name or harness is a usage error before the plan is even read.
	if r, ok := a.flags["--run"]; ok {
		if err := work.CheckRun(r); err != nil {
			return a, err
		}
	}
	if h, ok := a.flags["--harness"]; ok {
		if err := work.CheckHarness(h); err != nil {
			return a, err
		}
	}
	a.file = positional[0]
	if spec.positional == 2 {
		a.id = positional[1]
	}
	return a, nil
}

// refusals say which field of a task refused it, for each reason start,
// land or release can turn a task down.
var refusals = []struct {
	err   error
	field string
}{
	{work.ErrUnknownTask, "id"},
	{work.ErrNoCommits, "repo"},
	{work.ErrNotReady, "depends_on"},
	{work.ErrDirtyArea, "area"},
	{work.ErrOutsideArea, "area"},
	{work.ErrAreaInOtherRun, "area"},
	{work.ErrClaimed, "claim"},
	{work.ErrNotHolder, "claim"},
	{work.ErrNotClaimed, "claim"},
	{work.ErrNoAttemptsLeft, "claim"},
	{work.ErrUnreadableClaim, "claim"},
	{work.ErrPlanChanged, "fingerprint"},
	{work.ErrWrongBranch, "branch"},
	{work.ErrRunBranchCheckedOut, "branch"},
	{work.ErrAlreadyLanded, "claim"},
	{work.ErrLandRunning, "claim"},
	{work.ErrConflict, "merge"},
	{work.ErrCheckFailed, "done_when"},
}

// refusal prints a refusal as JSON and returns exit code 3. An error that
// isn't one is returned as it is, for exit code 2. Not being able to run
// git isn't a refusal, even where a refusal wraps it (no commits), and
// neither is a bad run name or a bad event.
func refusal(stdout io.Writer, id string, err error) (int, error) {
	if errors.Is(err, work.ErrNoGit) || errors.Is(err, work.ErrNotRepo) || errors.Is(err, work.ErrUnsafeRepo) ||
		errors.Is(err, work.ErrBadRun) || errors.Is(err, work.ErrBadEvent) {
		return exitUsage, err
	}
	for _, r := range refusals {
		if errors.Is(err, r.err) {
			if err := render.Refused(stdout, id, r.field, err.Error()); err != nil {
				return exitUsage, err
			}
			return exitRefused, nil
		}
	}
	return exitUsage, err
}

// workCommand reads a plan and carries out start, land, release, clean or
// log in the repo around the current directory. A refusal is a normal
// result, with its own exit code; an error means it couldn't run.
func workCommand(cmd string, a cmdArgs, stdin io.Reader, stdout io.Writer) (int, error) {
	_, p, problems, err := loadPlan(a.file, stdin)
	if err == nil && len(problems) > 0 {
		if err = render.Problems(stdout, problems); err != nil {
			return exitUsage, err
		}
		return exitInvalid, nil
	}
	if err != nil {
		return exitUsage, err
	}
	repo, err := os.Getwd()
	if err != nil {
		return exitUsage, err
	}
	run, id, f := a.flags["--run"], a.id, a.flags
	who := work.Who{
		Agent: f["--agent"], Harness: f["--harness"], Worker: f["--worker"],
		Provider: f["--provider"], Model: f["--model"],
	}

	switch cmd {
	case "start":
		var worktree, branch string
		worktree, err = work.Start(repo, run, p, id, who)
		if err == nil {
			branch, err = claimBranch(repo, run, id)
		}
		if err == nil {
			err = render.Started(stdout, id, worktree, branch)
		}
	case "land":
		if err = work.Land(repo, run, p, id, who.Agent); err == nil {
			err = render.Landed(stdout, id)
		}
	case "release":
		err = work.Release(repo, run, p, id, who, work.ErrorType(f["--reason"]), f["--error"], a.set["--force"])
		if err == nil {
			err = printJSON(stdout, releasedJSON{OK: true, Task: id, Released: true})
		}
	case "clean":
		var c *work.Cleaned
		if c, err = work.Clean(repo, run, a.set["--force"]); c != nil {
			// What was cleaned is shown even when a step failed.
			if perr := printJSON(stdout, cleanedOut(c)); perr != nil {
				return exitUsage, perr
			}
		}
	case "log":
		var l *work.Log
		if l, err = work.RunLog(repo, run, p); err == nil {
			if a.set["--text"] {
				err = render.LogText(stdout, l)
			} else {
				err = render.Log(stdout, l)
			}
		}
	}
	if err != nil {
		if cmd == "clean" {
			return exitUsage, err
		}
		return refusal(stdout, id, err)
	}
	return exitOK, nil
}

// claimBranch is the task's branch, as its claim records it.
func claimBranch(repo, run, id string) (string, error) {
	h, err := work.History(repo, run, id)
	if err != nil {
		return "", err
	}
	if len(h) == 0 {
		return "", fmt.Errorf("task %q has no claim after start", id)
	}
	return h[len(h)-1].Branch, nil
}

// buildName is the version and the commit this binary was built from, as Go
// recorded it ("-dirty" with uncommitted changes), or "unknown" when Go
// didn't record one (go run, go test, a build outside a git checkout).
func buildName() string {
	rev, dirty := "unknown", ""
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			switch {
			case s.Key == "vcs.revision" && len(s.Value) >= 12:
				rev = s.Value[:12]
			case s.Key == "vcs.modified" && s.Value == "true":
				dirty = "-dirty"
			}
		}
	}
	return version + "+" + rev + dirty
}
