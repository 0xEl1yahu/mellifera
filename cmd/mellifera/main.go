// Command mellifera turns a plan's tasks into a task DAG (docs/SPEC.md).
package main

import (
	"bytes"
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

The run loop. With --run, the run's approved plan is the plan: no FILE is
given, and before the first approval every command that reads the run is
refused with not-approved.

  mellifera run new FILE --harness NAME --provider NAME --model NAME [--text]
                      name a run and its session, save FILE ("-" reads
                      stdin) as the run's draft, and print the MELLIFERA_*
                      lines to set (--text prints only the export lines)
  mellifera plan --run NAME [--text]
                      check the run's draft and show it, as plan does
  mellifera approve --run NAME --by NAME
                      freeze the draft as the run's plan, recording who
                      approved it
  mellifera next --run NAME
                      what to start now, reading where the work stands from
                      the run's claims; also lists each claimed task, and
                      each task's next action with the exact commands
  mellifera start ID --run NAME --agent ID --harness NAME
                      [--worker NAME] [--provider NAME] [--model NAME]
                      claim a task in the named run and make its worktree;
                      --agent is the session ID, --harness the harness
                      (claude-code, codex); prints the worktree and branch
                      as JSON
  mellifera brief ID --run NAME [--text]
                      the brief to hand a claimed task's subagent, as JSON
                      (or --text as a plain prompt)
  mellifera land ID --run NAME --agent ID --harness NAME
                      check the task, merge it into the run's branch and
                      remove its worktree
  mellifera release ID --run NAME --agent ID --harness NAME --reason TYPE
                      [--error TEXT] [--worker NAME] [--provider NAME]
                      [--model NAME] [--force]
                      give a claim up; TYPE is agent-failed, out-of-credits,
                      blocked-by or released; --force releases another
                      session's claim
  mellifera clean --run NAME [--force]
                      remove the worktrees, branches and locks that landed,
                      released or crashed work left behind, and the worktrees
                      of tasks with no attempts left; --force also removes
                      unlanded work
  mellifera log --run NAME [--text]
                      the plan's approved versions, and every task's
                      attempts, with agent, model, worktree and result, as
                      JSON (or --text as a table)
  mellifera report --run NAME [--text]
                      what was built, which checks passed, and what failed
                      or was skipped, from the run's records, as JSON (or
                      --text as short lists)
  mellifera version   print the version
  mellifera help      print this

approve, start, brief, land, release, clean, log and report take any of
--run, --agent, --harness, --worker, --provider and --model left out from
MELLIFERA_RUN, MELLIFERA_AGENT, MELLIFERA_HARNESS, MELLIFERA_WORKER,
MELLIFERA_PROVIDER and MELLIFERA_MODEL; run new takes --harness, --provider
and --model from them. plan and next read a run only from --run, and --by
is always given.

Exit codes: 0 valid, 1 invalid (the problems are on stdout, as JSON),
2 can't run (the reason is on stderr), 3 refused by start, land or release,
or not-approved before the run's first approval (the reason is on stdout,
as JSON).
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

// oneLine is err as one line for stderr. A graph worker failure carries what
// the interpreter wrote, which can run to many lines; those are joined.
func oneLine(err error) string {
	var ee *work.EngineError
	if !errors.As(err, &ee) {
		return err.Error()
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(err.Error(), "\n", " | ")), " ")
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
	if cmd == "run" {
		if len(rest) == 0 || rest[0] != "new" {
			return usageError("run takes one subcommand: new")
		}
		cmd, rest = "run new", rest[1:]
	}
	var out string
	switch cmd {
	case "plan":
		file, runName, text, err := planArgs(rest)
		if err != nil {
			return usageError("%v", err)
		}
		code, err := plan(file, runName, text, stdin, stdout)
		if err != nil {
			fmt.Fprintln(stderr, "mellifera:", oneLine(err))
		}
		return code
	case "next":
		file, st, runName, err := nextArgs(rest)
		if err != nil {
			return usageError("%v", err)
		}
		code, err := next(file, st, runName, stdin, stdout)
		if err != nil {
			fmt.Fprintln(stderr, "mellifera:", oneLine(err))
		}
		return code
	case "run new", "approve", "start", "brief", "land", "release", "clean", "log", "report":
		a, err := workArgs(cmd, rest)
		if err != nil {
			return usageError("%v", err)
		}
		code, err := workCommand(cmd, a, stdin, stdout)
		if err != nil {
			fmt.Fprintln(stderr, "mellifera:", oneLine(err))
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

// errFileWithRun is the usage error for a FILE given with --run.
var errFileWithRun = errors.New("with --run, the run's approved plan is the plan, so no FILE is given")

// runFlag reads the name after --run at args[i], for plan and next, which
// read a run only from the flag.
func runFlag(args []string, i int, runName string) (string, error) {
	if runName != "" {
		return "", fmt.Errorf("--run given twice")
	}
	if i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "--") {
		return "", fmt.Errorf("--run needs a name")
	}
	return args[i+1], nil
}

// planArgs reads plan's arguments. The flag may come before or after the file,
// which package flag doesn't allow.
func planArgs(args []string) (file, runName string, text bool, err error) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--text":
			text = true
		case a == "--run":
			if runName, err = runFlag(args, i, runName); err != nil {
				return "", "", false, err
			}
			i++
		case a != "-" && strings.HasPrefix(a, "-"):
			return "", "", false, fmt.Errorf("unknown flag %q", a)
		case file != "":
			return "", "", false, fmt.Errorf("plan takes one file")
		default:
			file = a
		}
	}
	if runName != "" && file != "" {
		return "", "", false, fmt.Errorf("plan: %w", errFileWithRun)
	}
	return file, runName, text, nil
}

// readInput reads a plan file, or stdin for "" or "-".
func readInput(file string, stdin io.Reader) ([]byte, error) {
	if file != "" && file != "-" {
		return os.ReadFile(file)
	}
	return io.ReadAll(stdin)
}

// loadPlan reads a plan and works it out. An error means it couldn't read;
// problems are what's wrong with the plan itself.
func loadPlan(file string, stdin io.Reader) (g *graph.Graph, p *graph.Plan, problems []graph.Problem, err error) {
	raw, err := readInput(file, stdin)
	if err != nil {
		return nil, nil, nil, err
	}
	return loadRaw(raw)
}

// loadRaw is loadPlan for a plan already read.
func loadRaw(raw []byte) (g *graph.Graph, p *graph.Plan, problems []graph.Problem, err error) {
	g, err = graph.Load(bytes.NewReader(raw))
	if err == nil {
		p, err = work.Analyze(g)
	}
	if problems = graph.Problems(err); len(problems) > 0 {
		err = nil
	}
	return g, p, problems, err
}

// plan reads a plan, or the run's draft, works it out and prints it. An
// error means it couldn't read or write; an invalid plan is a normal result,
// with its own exit code.
func plan(file, runName string, text bool, stdin io.Reader, stdout io.Writer) (int, error) {
	var (
		p        *graph.Plan
		problems []graph.Problem
		err      error
	)
	if runName != "" {
		var raw []byte
		if raw, err = work.ReadDraft(".", runName); err == nil {
			_, p, problems, err = loadRaw(raw)
		}
	} else {
		_, p, problems, err = loadPlan(file, stdin)
	}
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
	fileGiven := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		status, isFlag := flags[a]
		switch {
		case a == "--run":
			if runName, err = runFlag(args, i, runName); err != nil {
				return "", nil, "", err
			}
			i++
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
		case fileGiven:
			return "", nil, "", fmt.Errorf("next takes one file")
		default:
			file, fileGiven = a, true
		}
	}
	if runName != "" && len(seen) > 0 {
		return "", nil, "", fmt.Errorf("--run reads the statuses from the run's claims, so it can't be used with --passed, --running or --failed")
	}
	if runName != "" && fileGiven {
		return "", nil, "", fmt.Errorf("next: %w", errFileWithRun)
	}
	return file, st, runName, nil
}

// next reads a plan and prints what to start now. With a run name, the plan
// is the run's frozen plan, and the statuses, claims and actions come from
// the run's claims in the repo around the current directory. An error means
// it couldn't read or write, or a status names a task the plan doesn't have.
func next(file string, st map[string]graph.TaskStatus, runName string, stdin io.Reader, stdout io.Writer) (int, error) {
	var (
		g       *graph.Graph
		run     []string
		skip    []string
		done    bool
		claims  []render.NextClaim
		actions []work.Action
	)
	if runName != "" {
		repo, err := os.Getwd()
		if err != nil {
			return exitUsage, err
		}
		p, err := work.FrozenIdentified(repo, runName)
		if err != nil {
			return refusal(stdout, "", err)
		}
		n, err := work.NextActions(repo, runName, p)
		if err != nil {
			return exitUsage, err
		}
		g, st, actions, run, skip, done = p.Graph, n.Statuses, n.Actions, n.Run, n.Skip, n.Done
		for _, c := range n.Claims {
			claims = append(claims, render.NextClaim{Task: c.Task, Agent: c.Agent, Attempt: c.Attempt, Worktree: c.Worktree})
		}
	} else {
		raw, err := readInput(file, stdin)
		if err != nil {
			return exitUsage, err
		}
		if g, err = graph.Load(bytes.NewReader(raw)); err == nil {
			var p *graph.Plan
			if p, err = graph.Identify(g); err == nil {
				run, skip, done, _, err = work.Evaluate(p, st)
			}
		}
		if problems := graph.Problems(err); len(problems) > 0 {
			if err = render.Problems(stdout, problems); err != nil {
				return exitUsage, err
			}
			return exitInvalid, nil
		}
		if err != nil {
			return exitUsage, err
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
	if err := render.NextWithClaims(stdout, run, skip, done, claims, actions); err != nil {
		return exitUsage, err
	}
	return exitOK, nil
}

// cmdSpec says what a command takes: positional arguments (a task ID, or
// run new's file), flags with one value, flags with none, and which of the
// valued flags are required.
type cmdSpec struct {
	positional int
	values     []string
	bools      []string
	required   []string
}

var identity = []string{"--run", "--agent", "--harness"}

var specs = map[string]cmdSpec{
	"run new": {1, []string{"--harness", "--provider", "--model"}, []string{"--text"},
		[]string{"--harness", "--provider", "--model"}},
	"approve": {0, []string{"--run", "--by"}, nil, []string{"--run", "--by"}},
	"start": {1, []string{"--run", "--agent", "--harness", "--worker", "--provider", "--model"}, nil,
		[]string{"--run", "--agent", "--harness", "--provider", "--model"}},
	"brief": {1, []string{"--run"}, []string{"--text"}, []string{"--run"}},
	"land":  {1, []string{"--run", "--agent", "--harness"}, nil, identity},
	"release": {1, []string{"--run", "--agent", "--harness", "--reason", "--error", "--worker", "--provider", "--model"}, []string{"--force"},
		[]string{"--run", "--agent", "--harness", "--reason"}},
	"clean":  {0, []string{"--run"}, []string{"--force"}, []string{"--run"}},
	"log":    {0, []string{"--run"}, []string{"--text"}, []string{"--run"}},
	"report": {0, []string{"--run"}, []string{"--text"}, []string{"--run"}},
}

// fromEnv names the environment variable each flag falls back to. --by has
// none: who approved is given every time.
var fromEnv = map[string]string{
	"--run": "MELLIFERA_RUN", "--agent": "MELLIFERA_AGENT", "--harness": "MELLIFERA_HARNESS",
	"--worker": "MELLIFERA_WORKER", "--provider": "MELLIFERA_PROVIDER", "--model": "MELLIFERA_MODEL",
}

// cmdArgs are a command's arguments: run new's file, or the task ID (""
// for the commands that take none), the valued flags and the bool flags
// given.
type cmdArgs struct {
	file, id string
	flags    map[string]string
	set      map[string]bool
}

// andList joins items as "a", "a and b" or "a, b and c".
func andList(items []string) string {
	if len(items) == 1 {
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// workArgs reads the arguments of run new, approve and the commands that
// act on a run. As in plan, the flags may come before or after the
// positional arguments.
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
	switch {
	case cmd == "run new" && len(positional) != 1:
		return a, fmt.Errorf("run new takes one file")
	case len(positional) > spec.positional && spec.positional == 0:
		return a, fmt.Errorf("%s takes no arguments: %w", cmd, errFileWithRun)
	case len(positional) > spec.positional:
		return a, fmt.Errorf("%s takes one task ID: %w", cmd, errFileWithRun)
	case len(positional) < spec.positional || slices.Contains(positional, ""):
		return a, fmt.Errorf("%s needs a task ID", cmd)
	}
	// A flag left out can come from the environment, set once per session.
	for _, f := range spec.values {
		if _, ok := a.flags[f]; !ok {
			if v := os.Getenv(fromEnv[f]); fromEnv[f] != "" && v != "" {
				a.flags[f] = v
			}
		}
	}
	// Name every missing flag at once, with the variables that can stand in.
	var missing, vars []string
	for _, f := range spec.required {
		if _, ok := a.flags[f]; !ok {
			missing = append(missing, f+" NAME")
			if v := fromEnv[f]; v != "" {
				vars = append(vars, v)
			}
		}
	}
	if len(missing) != 0 {
		msg := cmd + " needs " + andList(missing)
		if len(vars) != 0 {
			msg += " (or set " + andList(vars) + ")"
		}
		return a, errors.New(msg)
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
	if cmd == "run new" {
		a.file = positional[0]
	} else if spec.positional == 1 {
		a.id = positional[0]
	}
	return a, nil
}

// refusals say which field of a task refused it, for each reason start,
// land or release can turn a task down, and for a run with no approved
// plan.
var refusals = []struct {
	err   error
	field string
}{
	{work.ErrNotApproved, "plan"},
	{work.ErrNoCommits, "repo"},
	{work.ErrNotReady, "depends_on"},
	{work.ErrDirtyArea, "area"},
	{work.ErrOutsideArea, "area"},
	{work.ErrAreaInOtherRun, "area"},
	{work.ErrAreaInUse, "area"},
	{work.ErrClaimed, "claim"},
	{work.ErrNotHolder, "claim"},
	{work.ErrNotClaimed, "claim"},
	{work.ErrNoAttemptsLeft, "claim"},
	{work.ErrUnreadableClaim, "claim"},
	{work.ErrPlanChanged, "fingerprint"},
	{work.ErrWrongBranch, "branch"},
	{work.ErrNothingToLand, "branch"},
	{work.ErrRunBranchCheckedOut, "branch"},
	{work.ErrAlreadyLanded, "claim"},
	{work.ErrLandRunning, "claim"},
	{work.ErrConflict, "merge"},
	{work.ErrCheckFailed, "done_when"},
}

// refusal prints a refusal as JSON and returns exit code 3. An error that
// isn't one is returned as it is, for exit code 2. Not being able to run
// git isn't a refusal, even where a refusal wraps it (no commits), and
// neither is a bad run name, a bad event or a task the plan doesn't have.
func refusal(stdout io.Writer, id string, err error) (int, error) {
	if errors.Is(err, work.ErrNoGit) || errors.Is(err, work.ErrNotRepo) || errors.Is(err, work.ErrUnsafeRepo) ||
		errors.Is(err, work.ErrBadRun) || errors.Is(err, work.ErrBadEvent) || errors.Is(err, work.ErrUnknownTask) {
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

// workCommand carries out run new, approve, or a command that acts on a run
// in the repo around the current directory, reading the run's frozen plan.
// A refusal is a normal result, with its own exit code; an error means it
// couldn't run.
func workCommand(cmd string, a cmdArgs, stdin io.Reader, stdout io.Writer) (int, error) {
	repo, err := os.Getwd()
	if err != nil {
		return exitUsage, err
	}
	switch cmd {
	case "run new":
		return runNew(repo, a, stdin, stdout)
	case "approve":
		return approve(repo, a.flags["--run"], a.flags["--by"], stdout)
	}
	run, id, f := a.flags["--run"], a.id, a.flags
	// report needs the worker's answer once, below, so it starts from the
	// plan without it; every other command asks the worker for the plan.
	freeze := work.Frozen
	if cmd == "report" {
		freeze = work.FrozenIdentified
	}
	p, err := freeze(repo, run)
	if err != nil {
		return refusal(stdout, id, err)
	}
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
	case "brief":
		var b *work.TaskBrief
		if b, err = work.Brief(repo, run, p, id); errors.Is(err, work.ErrNotClaimed) {
			return exitUsage, fmt.Errorf("%w: start it first", err)
		} else if errors.Is(err, work.ErrUnknownTask) {
			return exitUsage, err
		}
		if err == nil {
			if a.set["--text"] {
				err = render.BriefText(stdout, b)
			} else {
				err = render.Brief(stdout, b)
			}
		}
	case "land":
		if err = work.Land(repo, run, p, id, who); err == nil {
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
	case "log", "report":
		var l *work.Log
		if l, err = work.RunLog(repo, run, p); err == nil {
			var skip []string
			var because map[string]string
			if cmd == "report" {
				st := map[string]graph.TaskStatus{} // where each task stands, as work decides it
				for _, t := range l.Tasks {
					st[t.Task] = t.Status
				}
				if _, skip, _, because, err = work.Evaluate(p, st); err != nil {
					return exitUsage, err
				}
			}
			switch {
			case cmd == "log" && a.set["--text"]:
				err = render.LogText(stdout, l)
			case cmd == "log":
				err = render.Log(stdout, l)
			case a.set["--text"]:
				err = render.ReportText(stdout, l, p, skip, because)
			default:
				err = render.Report(stdout, l, p, skip, because)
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

// runNew names a run and its session for the plan in a.file, saves the plan
// as the run's draft, and prints the MELLIFERA_* lines to set. An invalid
// plan writes nothing.
func runNew(repo string, a cmdArgs, stdin io.Reader, stdout io.Writer) (int, error) {
	raw, err := readInput(a.file, stdin)
	if err != nil {
		return exitUsage, err
	}
	_, p, problems, err := loadRaw(raw)
	if err == nil && len(problems) > 0 {
		if err = render.Problems(stdout, problems); err != nil {
			return exitUsage, err
		}
		return exitInvalid, nil
	}
	if err != nil {
		return exitUsage, err
	}
	f := a.flags
	run, session, err := work.NewRun(repo, p, f["--harness"])
	if err != nil {
		return exitUsage, err
	}
	if err := work.WriteDraft(repo, run, raw); err != nil {
		return exitUsage, err
	}
	lines := []string{
		"export MELLIFERA_RUN=" + run, "export MELLIFERA_AGENT=" + session,
		"export MELLIFERA_HARNESS=" + f["--harness"], "export MELLIFERA_PROVIDER=" + f["--provider"],
		"export MELLIFERA_MODEL=" + f["--model"],
	}
	if a.set["--text"] {
		_, err = io.WriteString(stdout, strings.Join(lines, "\n")+"\n")
	} else {
		err = printJSON(stdout, runNewJSON{OK: true, Run: run, Agent: session, Lines: lines})
	}
	if err != nil {
		return exitUsage, err
	}
	return exitOK, nil
}

// approve freezes the run's draft, approved by by, and logs the approval
// when it added a version. An invalid draft freezes nothing: exit 1 with
// its problems.
func approve(repo, run, by string, stdout io.Writer) (int, error) {
	v, added, err := work.Approve(repo, run, by)
	if problems := graph.Problems(err); len(problems) > 0 {
		if err := render.Problems(stdout, problems); err != nil {
			return exitUsage, err
		}
		return exitInvalid, nil
	}
	if err != nil {
		return exitUsage, err
	}
	if added {
		if err := work.AppendLog(repo, run, work.ApprovalRecord(run, v)); err != nil {
			return exitUsage, err
		}
	}
	out := approvedJSON{OK: true, Run: run, PlanID: v.PlanID, Version: v.Version, ApprovedBy: v.ApprovedBy, Added: added}
	if err := printJSON(stdout, out); err != nil {
		return exitUsage, err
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
