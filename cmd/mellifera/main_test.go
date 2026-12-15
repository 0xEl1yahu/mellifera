package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		code   int
		stdout string // a piece of it; "" means it must be empty
		stderr string // likewise
	}{
		{"version", []string{"version"}, 0, "mellifera " + version, ""},
		{"help", []string{"help"}, 0, "mellifera version", ""},
		{"no command", nil, 2, "", "mellifera help"},
		{"unknown command", []string{"paln"}, 2, "", `unknown command "paln"`},
		{"extra argument", []string{"version", "x"}, 2, "", "takes no arguments"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code != tt.code {
				t.Errorf("exit code = %d, want %d", code, tt.code)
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
