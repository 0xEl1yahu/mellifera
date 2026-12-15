// Command mellifera turns a plan's tasks into a task DAG (docs/SPEC.md).
package main

import (
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/0xEl1yahu/mellifera/internal/graph"
	"github.com/0xEl1yahu/mellifera/internal/render"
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
  mellifera version   print the version
  mellifera help      print this

Exit codes: 0 valid, 1 invalid (the problems are on stdout, as JSON),
2 can't run (the reason is on stderr).
`

// Exit codes, from docs/SPEC.md.
const (
	exitOK      = 0
	exitInvalid = 1
	exitUsage   = 2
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
