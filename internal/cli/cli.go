// Package cli implements the autumn command-line interface.
//
// Run is the real entrypoint: it receives its arguments and I/O streams
// explicitly and returns an exit code, so it can be tested in-process.
// Only cmd/autumn touches os.Args, os.Stdout or os.Exit.
//
// The CLI is an adapter over the scaffold engine: it derives commands,
// flags, help and prompts from each stack's option schema and never names a
// concrete stack.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/uuhnaut69/autumn/internal/app"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/version"
)

const name = "autumn"

// Exit codes returned by Run.
const (
	ExitOK          = 0   // success
	ExitError       = 1   // runtime failure
	ExitUsage       = 2   // invalid flags or arguments
	ExitInterrupted = 130 // interrupted (SIGINT, SIGTERM or a canceled prompt); 128 + SIGINT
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

// Env holds what a run depends on besides its arguments and streams.
type Env struct {
	Generator *scaffold.Generator
	// Prompter asks for options not given as flags; nil never prompts.
	Prompter Prompter
	// Interactive reports whether the streams allow prompting; nil means
	// they do not.
	Interactive func(Streams) bool
}

// Run parses args (without the program name), executes autumn with the
// production stacks and facets, and returns the process exit code.
func Run(ctx context.Context, args []string, streams Streams) int {
	g, err := app.New()
	if err != nil {
		_, _ = fmt.Fprintf(streams.Err, "%s: %v\n", name, err)
		return ExitError
	}
	return runWith(ctx, Env{Generator: g, Prompter: newHuhPrompter(streams), Interactive: interactive}, args, streams)
}

func runWith(ctx context.Context, env Env, args []string, streams Streams) int {
	// Interrupted before anything ran. Once a command runs, its own result
	// decides the exit code: a late interrupt does not undo finished work.
	if ctx.Err() != nil {
		return ExitInterrupted
	}
	// cobra carries ctx: ExecuteContextC sets it and every RunE reads cmd.Context().
	root := newRootCmd(env, streams) //nolint:contextcheck // see above
	root.SetArgs(args)
	cmd, err := root.ExecuteContextC(ctx)
	return report(cmd, err, streams)
}

// report prints err and maps it to an exit code.
func report(cmd *cobra.Command, err error, streams Streams) int {
	switch {
	case err == nil:
		return ExitOK
	case errors.Is(err, context.Canceled):
		return ExitInterrupted
	case isInputError(err):
		_, _ = fmt.Fprintf(streams.Err, "%s: %s\n", name, describeInputError(err))
		if cmd != nil {
			_, _ = fmt.Fprintf(streams.Err, "\nRun '%s --help' for usage.\n", cmd.CommandPath())
		}
		return ExitUsage
	case isUsage(err):
		_, _ = fmt.Fprintf(streams.Err, "%s: %v\n\n", name, err)
		if cmd != nil {
			_, _ = io.WriteString(streams.Err, cmd.UsageString())
		}
		return ExitUsage
	default:
		_, _ = fmt.Fprintf(streams.Err, "%s: %v\n", name, err)
		return ExitError
	}
}

func isUsage(err error) bool {
	_, ok := errors.AsType[*usageError](err)
	return ok
}

// isInputError reports errors about values rather than command syntax:
// invalid option values or an unknown stack.
func isInputError(err error) bool {
	if _, ok := errors.AsType[*option.ValidationError](err); ok {
		return true
	}
	_, ok := errors.AsType[*scaffold.UnknownStackError](err)
	return ok
}

// describeInputError renders validation problems against flag names.
func describeInputError(err error) string {
	verr, ok := errors.AsType[*option.ValidationError](err)
	if !ok {
		return err.Error()
	}
	var b strings.Builder
	b.WriteString("invalid input:")
	for _, p := range verr.Problems {
		flags := strings.Split(p.Option, ", ")
		for i, f := range flags {
			flags[i] = "--" + f
		}
		fmt.Fprintf(&b, "\n  %s: %s", strings.Join(flags, ", "), p.Message)
	}
	return b.String()
}

func newRootCmd(env Env, streams Streams) *cobra.Command {
	var showVersion bool
	root := &cobra.Command{
		Use:           name,
		Short:         "Scaffold ready-to-build application projects from templates",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return newUsageError("unknown command %q", args[0])
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			if showVersion {
				_, err := fmt.Fprintf(streams.Out, "%s %s\n", name, version.String())
				return err
			}
			return cmd.Help()
		},
	}
	root.Flags().BoolVar(&showVersion, "version", false, "print version and exit")

	// Program output (listings, completion scripts) goes to Out; help and
	// usage go to Err.
	root.SetIn(streams.In)
	root.SetOut(streams.Out)
	root.SetErr(streams.Err)
	defaultHelp := root.HelpFunc()
	root.SetHelpFunc(func(c *cobra.Command, args []string) {
		c.SetOut(streams.Err)
		defer c.SetOut(nil)
		defaultHelp(c, args)
	})
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &usageError{msg: err.Error()}
	})

	root.AddCommand(newListCmd(env, streams), newDescribeCmd(env, streams), newNewCmd(env, streams))
	return root
}

// noArgs rejects positional arguments as a usage error.
func noArgs(_ *cobra.Command, args []string) error {
	if len(args) > 0 {
		return newUsageError("unexpected argument %q", args[0])
	}
	return nil
}
