//go:build !change

package main

import (
	"bytes"
	"strings"
	"testing"
)

var wantHelpCommands = []string{"serve", "demo", "series", "remote", "tournament", "help"}

func TestRunHelp(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "no arguments"},
		{name: "--help", args: []string{"--help"}},
		{name: "-h", args: []string{"-h"}},
		{name: "help", args: []string{"help"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run(t.Context(), tt.args, &stdout, &stderr)
			if code != 0 || stderr.Len() != 0 {
				t.Fatalf("exit code %d, stderr %q", code, stderr.String())
			}

			output := stdout.String()
			if got := strings.Count(output, "\n  "); got != len(wantHelpCommands) {
				t.Errorf("help lists %d commands, want %d: %q", got, len(wantHelpCommands), output)
			}

			for _, command := range wantHelpCommands {
				if !strings.Contains(output, "  "+command+" ") {
					t.Errorf("missing %q in help output: %q", command, output)
				}
			}
		})
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(t.Context(), []string{"unknown"}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("exit code %d, stdout %q", code, stdout.String())
	}

	var help bytes.Buffer

	printUsage(&help)

	got := stderr.String()
	if !strings.Contains(got, `unknown command "unknown"`) ||
		!strings.Contains(got, help.String()) {
		t.Fatalf("stderr %q, want error and help", got)
	}
}

func TestSubcommandHelp(t *testing.T) {
	for _, command := range commands {
		t.Run(command.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			if code := run(
				t.Context(),
				[]string{command.name, "--help"},
				&stdout,
				&stderr,
			); code != 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr.String())
			}
		})
	}
}
