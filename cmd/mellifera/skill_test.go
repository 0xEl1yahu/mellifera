package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// skillCommands lists the commands the help text names: the first word after
// "mellifera" on each command line, or the specs key when that word starts a
// two-word command such as "run new".
func skillCommands() []string {
	var cmds []string
	for _, line := range strings.Split(usage, "\n") {
		rest, ok := strings.CutPrefix(line, "  mellifera ")
		if !ok {
			continue
		}
		cmd := strings.Fields(rest)[0]
		for k := range specs {
			if strings.HasPrefix(k, cmd+" ") {
				cmd = k
			}
		}
		if !slices.Contains(cmds, cmd) {
			cmds = append(cmds, cmd)
		}
	}
	return cmds
}

// skillVariables lists the MELLIFERA_* variables fromEnv reads.
func skillVariables() []string {
	var vars []string
	for _, v := range fromEnv {
		vars = append(vars, v)
	}
	slices.Sort(vars)
	return vars
}

// skillMissing returns what the instructions text leaves out: each command
// as "mellifera <command>" and each variable by name.
func skillMissing(text string, cmds, vars []string) []string {
	var missing []string
	for _, c := range cmds {
		if !strings.Contains(text, "mellifera "+c) {
			missing = append(missing, "mellifera "+c)
		}
	}
	for _, v := range vars {
		if !strings.Contains(text, v) {
			missing = append(missing, v)
		}
	}
	return missing
}

// The instructions must name every command and variable the code has.
func TestInstructionsCoverCommands(t *testing.T) {
	b, err := os.ReadFile("../../skills/mellifera/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	real := string(b)
	cmds, vars := skillCommands(), skillVariables()
	if len(cmds) < 10 || len(vars) < 6 {
		t.Fatalf("read too little from the code: commands %v, variables %v", cmds, vars)
	}

	tests := []struct {
		name string
		text string
		want []string
	}{
		{"real file", real, nil},
		{"command dropped", strings.ReplaceAll(real, "mellifera release", "mellifera"),
			[]string{"mellifera release"}},
		{"run new dropped", strings.ReplaceAll(real, "mellifera run new", "mellifera"),
			[]string{"mellifera run new"}},
		{"variable dropped", strings.ReplaceAll(real, "MELLIFERA_WORKER", "X"),
			[]string{"MELLIFERA_WORKER"}},
		{"empty", "", append(skillCommandsNamed(cmds), vars...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := skillMissing(tt.text, cmds, vars)
			if !slices.Equal(got, tt.want) {
				t.Errorf("missing %v, want %v", got, tt.want)
			}
		})
	}
}

// skillCommandsNamed gives each command as the instructions must name it.
func skillCommandsNamed(cmds []string) []string {
	var out []string
	for _, c := range cmds {
		out = append(out, "mellifera "+c)
	}
	return out
}
