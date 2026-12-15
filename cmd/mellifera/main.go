// Command mellifera turns a plan's tasks into a task DAG (docs/SPEC.md).
package main

import (
	"fmt"
	"io"
	"os"
)

const version = "0.1.0"

const usage = `Mellifera turns a plan's tasks into a task DAG.

  mellifera version   print the version
  mellifera help      print this
`

// Exit codes, from docs/SPEC.md.
const (
	exitOK    = 0
	exitUsage = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run carries out one command and returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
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
