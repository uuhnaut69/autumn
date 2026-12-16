package cli_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/cli"
	"github.com/uuhnaut69/autumn/internal/version"
)

func TestRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string // substring; empty means stdout must be empty
		wantStderr string // substring; empty means stderr must be empty
	}{
		{
			name:       "version flag prints version to stdout",
			args:       []string{"--version"},
			wantCode:   cli.ExitOK,
			wantStdout: "autumn " + version.String(),
		},
		{
			name:       "help flag prints usage to stderr",
			args:       []string{"--help"},
			wantCode:   cli.ExitOK,
			wantStderr: "Usage: autumn",
		},
		{
			name:       "no args prints usage",
			args:       nil,
			wantCode:   cli.ExitOK,
			wantStderr: "Usage: autumn",
		},
		{
			name:       "unknown flag is a usage error",
			args:       []string{"--bogus"},
			wantCode:   cli.ExitUsage,
			wantStderr: "flag provided but not defined: -bogus",
		},
		{
			name:       "unexpected argument is a usage error",
			args:       []string{"frobnicate"},
			wantCode:   cli.ExitUsage,
			wantStderr: `unknown command "frobnicate"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer
			code := cli.Run(t.Context(), tt.args, cli.Streams{
				In:  strings.NewReader(""),
				Out: &stdout,
				Err: &stderr,
			})

			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %q)", code, tt.wantCode, stderr.String())
			}
			assertOutput(t, "stdout", stdout.String(), tt.wantStdout)
			assertOutput(t, "stderr", stderr.String(), tt.wantStderr)
		})
	}
}

func TestRunCanceledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	var stdout, stderr bytes.Buffer
	code := cli.Run(ctx, nil, cli.Streams{Out: &stdout, Err: &stderr})

	if code != cli.ExitInterrupted {
		t.Errorf("exit code = %d, want %d", code, cli.ExitInterrupted)
	}
}

func assertOutput(t *testing.T, stream, got, want string) {
	t.Helper()

	if want == "" {
		if got != "" {
			t.Errorf("%s = %q, want empty", stream, got)
		}
		return
	}
	if !strings.Contains(got, want) {
		t.Errorf("%s = %q, want it to contain %q", stream, got, want)
	}
}
