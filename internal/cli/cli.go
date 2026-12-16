// Package cli implements the autumn command-line interface.
//
// Run is the real entrypoint: it receives its arguments and I/O streams
// explicitly and returns an exit code, so it can be tested in-process.
// Only cmd/autumn touches os.Args, os.Stdout or os.Exit.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/uuhnaut69/autumn/internal/version"
)

const name = "autumn"

// Exit codes returned by Run.
const (
	ExitOK          = 0   // success
	ExitError       = 1   // runtime failure
	ExitUsage       = 2   // invalid flags or arguments
	ExitInterrupted = 130 // terminated by SIGINT/SIGTERM (128 + SIGINT)
)

// usageError marks errors caused by invalid invocation; Run reports them
// together with the usage text and exits with ExitUsage.
type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

func newUsageError(format string, args ...any) error {
	return &usageError{msg: fmt.Sprintf(format, args...)}
}

// Streams holds the standard I/O streams of the process.
type Streams struct {
	In  io.Reader
	Out io.Writer // program output
	Err io.Writer // diagnostics, logs and usage
}

// Run parses args (without the program name), executes autumn and returns
// the process exit code.
func Run(ctx context.Context, args []string, streams Streams) int {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(streams.Err)
	fs.Usage = func() { usage(fs) }

	showVersion := fs.Bool("version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return ExitOK
		}
		// flag has already printed the error and usage.
		return ExitUsage
	}

	if *showVersion {
		_, _ = fmt.Fprintf(streams.Out, "%s %s\n", name, version.String())
		return ExitOK
	}

	err := execute(ctx, fs, streams)
	var uerr *usageError
	switch {
	case err == nil:
		return ExitOK
	case errors.Is(err, context.Canceled):
		return ExitInterrupted
	case errors.As(err, &uerr):
		_, _ = fmt.Fprintf(streams.Err, "%s: %v\n\n", name, err)
		fs.Usage()
		return ExitUsage
	default:
		_, _ = fmt.Fprintf(streams.Err, "%s: %v\n", name, err)
		return ExitError
	}
}

// execute dispatches to the requested command. Commands will be added here.
func execute(ctx context.Context, fs *flag.FlagSet, _ Streams) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if fs.NArg() == 0 {
		fs.Usage()
		return nil
	}
	return newUsageError("unknown command %q", fs.Arg(0))
}

func usage(fs *flag.FlagSet) {
	out := fs.Output()
	_, _ = fmt.Fprintf(out, "Usage: %s [flags] <command>\n\nFlags:\n", name)
	fs.PrintDefaults()
}
