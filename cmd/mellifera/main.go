// Command mellifera turns a plan's tasks into a task DAG (docs/SPEC.md).
package main

import (
	"fmt"
	"io"
	"os"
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

// plan reads a plan, works it out and prints it. An error means it couldn't
// read or write; an invalid plan is a normal result, with its own exit code.
func plan(file string, text bool, stdin io.Reader, stdout io.Writer) (int, error) {
	in := stdin
	if file != "" && file != "-" {
		f, err := os.Open(file)
		if err != nil {
			return exitUsage, err
		}
		defer f.Close()
		in = f
	}
	g, err := graph.Load(in)
	var p *graph.Plan
	if err == nil {
		p, err = graph.Compute(g)
	}
	code := exitOK
	if problems := graph.Problems(err); len(problems) > 0 {
		code, err = exitInvalid, render.Problems(stdout, problems)
	} else if err == nil {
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
