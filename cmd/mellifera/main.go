// Command mellifera turns a plan's tasks into a task DAG (docs/SPEC.md).
package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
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
  mellifera version   print the version
  mellifera help      print this

Exit codes: 0 valid, 1 invalid (the problems are on stdout, as JSON),
2 can't run (the reason is on stderr), 3 refused by start or land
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
		file, st, err := nextArgs(rest)
		if err != nil {
			return usageError("%v", err)
		}
		code, err := next(file, st, stdin, stdout)
		if err != nil {
			fmt.Fprintln(stderr, "mellifera:", err)
		}
		return code
	case "start", "land":
		file, id, flags, err := workArgs(cmd, rest)
		if err != nil {
			return usageError("%v", err)
		}
		code, err := startOrLand(cmd, file, id, flags["--run"], work.Who{
			Agent: flags["--agent"], Harness: flags["--harness"], Worker: flags["--worker"],
			Provider: flags["--provider"], Model: flags["--model"],
		}, stdin, stdout)
		if err != nil {
			fmt.Fprintln(stderr, "mellifera:", err)
		}
		return code
	case "version":
		out = "mellifera " + version + "\n"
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
func nextArgs(args []string) (file string, st map[string]graph.TaskStatus, err error) {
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
		case isFlag:
			if seen[a] {
				return "", nil, fmt.Errorf("%s given twice", a)
			}
			seen[a] = true
			if i+1 == len(args) || strings.HasPrefix(args[i+1], "--") {
				return "", nil, fmt.Errorf("%s needs a list of task IDs", a)
			}
			i++
			for _, id := range strings.Split(args[i], ",") {
				id = strings.TrimSpace(id)
				if id == "" {
					continue
				}
				if prev, ok := st[id]; ok && prev != status {
					return "", nil, fmt.Errorf("task %q is in both %s and another list", id, a)
				}
				st[id] = status
			}
		case a != "-" && strings.HasPrefix(a, "-"):
			return "", nil, fmt.Errorf("unknown flag %q", a)
		case file != "":
			return "", nil, fmt.Errorf("next takes one file")
		default:
			file = a
		}
	}
	return file, st, nil
}

// next reads a plan and prints what to start now. An error means it couldn't
// read or write, or a status names a task the plan doesn't have.
func next(file string, st map[string]graph.TaskStatus, stdin io.Reader, stdout io.Writer) (int, error) {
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
	if err := render.Next(stdout, run, skip, len(run) == 0 && !running); err != nil {
		return exitUsage, err
	}
	return exitOK, nil
}

// workFlags are the flags start and land take, each with one value.
var workFlags = map[string]bool{
	"--run": true, "--agent": true, "--harness": true,
	"--worker": true, "--provider": true, "--model": true,
}

// workArgs reads start's and land's arguments: a file, a task ID, --run and
// --agent and --harness, all required, and the optional --worker, --provider
// and --model. As in plan, the flags may come before or after them.
func workArgs(cmd string, args []string) (file, id string, flags map[string]string, err error) {
	var positional []string
	flags = map[string]string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case workFlags[a]:
			if _, seen := flags[a]; seen {
				return "", "", nil, fmt.Errorf("%s given twice", a)
			}
			if i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "--") {
				return "", "", nil, fmt.Errorf("%s needs a name", a)
			}
			i++
			flags[a] = args[i]
		case a != "-" && strings.HasPrefix(a, "-"):
			return "", "", nil, fmt.Errorf("unknown flag %q", a)
		default:
			positional = append(positional, a)
		}
	}
	switch {
	case len(positional) > 2:
		return "", "", nil, fmt.Errorf("%s takes a file and one task ID", cmd)
	case len(positional) < 2 || positional[0] == "" || positional[1] == "":
		return "", "", nil, fmt.Errorf("%s needs a file and a task ID", cmd)
	}
	for _, f := range []string{"--run", "--agent", "--harness"} {
		if _, ok := flags[f]; !ok {
			return "", "", nil, fmt.Errorf("%s needs %s NAME", cmd, f)
		}
	}
	return positional[0], positional[1], flags, nil
}

// refusals say which field of a task refused it, for each reason start or
// land can turn a task down.
var refusals = []struct {
	err   error
	field string
}{
	{work.ErrUnknownTask, "id"},
	{work.ErrNoCommits, "repo"},
	{work.ErrNotReady, "depends_on"},
	{work.ErrDirtyArea, "area"},
	{work.ErrOutsideArea, "area"},
	{work.ErrClaimed, "claim"},
	{work.ErrNotHolder, "claim"},
	{work.ErrNotClaimed, "claim"},
	{work.ErrPlanChanged, "fingerprint"},
	{work.ErrWrongBranch, "branch"},
	{work.ErrAlreadyLanded, "claim"},
	{work.ErrLandRunning, "claim"},
	{work.ErrConflict, "merge"},
	{work.ErrCheckFailed, "done_when"},
}

// startOrLand reads a plan and starts or lands one task in the repo around the
// current directory. A refusal is a normal result, with its own exit code; an
// error means it couldn't run.
func startOrLand(cmd, file, id, run string, who work.Who, stdin io.Reader, stdout io.Writer) (int, error) {
	_, p, problems, err := loadPlan(file, stdin)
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

	var worktree, branch string
	if cmd == "start" {
		worktree, err = work.StartAs(repo, run, p, id, who)
		if err == nil {
			branch, err = claimBranch(repo, run, id)
		}
	} else {
		err = work.Land(repo, run, p, id, who.Agent)
	}
	if err != nil {
		// Not being able to run git isn't a refusal, even where a refusal
		// wraps it (no commits), and neither is a bad run name.
		if errors.Is(err, work.ErrNoGit) || errors.Is(err, work.ErrNotRepo) || errors.Is(err, work.ErrBadRun) {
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
	if cmd == "start" {
		err = render.Started(stdout, id, worktree, branch)
	} else {
		err = render.Landed(stdout, id)
	}
	if err != nil {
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
