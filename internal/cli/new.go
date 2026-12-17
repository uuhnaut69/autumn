package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/write"
)

// newNewCmd builds `new` with one subcommand per registered stack.
func newNewCmd(env Env, streams Streams) *cobra.Command {
	registry := env.Generator.Registry()
	cmd := &cobra.Command{
		Use:   "new <stack> [directory]",
		Short: "Generate a new project from a stack",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return nil
			}
			_, err := registry.Lookup(args[0])
			return err
		},
		RunE:              func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
		ValidArgsFunction: completeStacks(env),
	}
	for _, s := range registry.All() {
		cmd.AddCommand(newStackCmd(env, streams, s))
	}
	return cmd
}

// newRequest is one `new <stack>` invocation.
type newRequest struct {
	stack    scaffold.Descriptor
	dir      string // positional directory; may be empty
	provided map[string]any
	dryRun   bool
	noInput  bool
}

func newStackCmd(env Env, streams Streams, s scaffold.Stack) *cobra.Command {
	d := s.Descriptor()
	req := newRequest{stack: d}
	cmd := &cobra.Command{
		Use:   d.ID + " [directory]",
		Short: d.Description,
		Long:  fmt.Sprintf("%s\n\n%s", d.Name, d.Description),
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 1 {
				return newUsageError("expected at most one directory, got %d arguments", len(args))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&req.dryRun, flagDryRun, false, "list the files that would be generated and write nothing")
	cmd.Flags().BoolVar(&req.noInput, flagNoInput, false, "never prompt; use flags and defaults only")
	bound, bindErr := bindOptions(cmd, d.Schema)
	cmd.SetHelpFunc(func(c *cobra.Command, _ []string) { writeStackHelp(streams.Err, c, &d) })

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if bindErr != nil {
			return fmt.Errorf("stack %q: %w", d.ID, bindErr)
		}
		if len(args) == 1 {
			req.dir = args[0]
		}
		req.provided = bound.provided()
		return runNew(cmd.Context(), env, streams, req)
	}
	return cmd
}

func runNew(ctx context.Context, env Env, streams Streams, req newRequest) error {
	_, hasName := req.stack.Schema.Lookup(scaffold.OptionName)
	if _, given := req.provided[scaffold.OptionName]; hasName && !given && req.dir != "" {
		abs, err := filepath.Abs(req.dir)
		if err != nil {
			return err
		}
		req.provided[scaffold.OptionName] = filepath.Base(abs)
	}
	// Refuse an unusable target before generating or prompting. When the
	// target comes from the project name, a prompted name is checked as it
	// is typed.
	var checkName func(string) error
	switch {
	case req.dryRun:
	case req.dir != "":
		if err := write.Check(req.dir); err != nil {
			return err
		}
	default:
		checkName = refuseNonEmpty
		if name, ok := req.provided[scaffold.OptionName].(string); ok {
			if err := checkName(name); err != nil {
				return err
			}
		}
	}

	res, err := env.Generator.Generate(ctx, scaffold.Request{
		Stack:  req.stack.ID,
		Values: req.provided,
		Asker:  askerFor(env, streams, req.noInput, checkName),
	})
	if err != nil {
		return err
	}
	tree := res.Project.Tree

	if req.dryRun {
		return write.List(streams.Out, tree)
	}
	dir := req.dir
	if dir == "" {
		dir = res.Project.Name
	}
	if dir == "" {
		return newUsageError("a target directory is required")
	}
	if err := write.Write(ctx, dir, tree); err != nil {
		return err
	}
	return printSummary(streams, res.Project, dir)
}

// refuseNonEmpty reports a project name that names an existing non-empty
// directory. Other problems with the name are left to its validator, and
// the final write checks the target again.
func refuseNonEmpty(name string) error {
	if err := write.Check(name); errors.Is(err, write.ErrTargetNotEmpty) {
		return err
	}
	return nil
}

// askerFor returns the asker for options not given as flags, or nil when
// the run must not prompt: --no-input, no prompter, or no terminal.
// checkName, when set, also runs on a prompted project name.
func askerFor(env Env, streams Streams, noInput bool, checkName func(string) error) option.Asker {
	if noInput || env.Prompter == nil || env.Interactive == nil || !env.Interactive(streams) {
		return nil
	}
	return asker{p: env.Prompter, checkName: checkName}
}

// printSummary tells the user what was created and what to do next.
func printSummary(streams Streams, p *scaffold.Project, dir string) error {
	steps := "  cd " + dir + "\n"
	if _, ok := p.Tree.File("HELP.md"); ok {
		steps += "  read HELP.md\n"
	}
	where := ""
	if dir != p.Name {
		where = " in " + dir
	}
	_, err := fmt.Fprintf(streams.Err, "Created %s%s (%d files).\n\nNext steps:\n%s",
		p.Name, where, p.Tree.Len(), steps)
	return err
}

// writeStackHelp prints the stack's schema, then the flags every stack has.
func writeStackHelp(w io.Writer, cmd *cobra.Command, d *scaffold.Descriptor) {
	if err := writeStack(w, d); err != nil {
		return
	}
	_, _ = fmt.Fprintln(w, "\nGeneral flags:")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	var help *pflag.Flag
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		switch _, isOption := d.Schema.Lookup(f.Name); {
		case isOption:
		case f.Name == flagHelp:
			help = f
		default:
			_, _ = fmt.Fprintf(tw, "  --%s\t%s\n", f.Name, f.Usage)
		}
	})
	if help != nil {
		_, _ = fmt.Fprintf(tw, "  -h, --help\tshow this help\n")
	}
	_ = tw.Flush()
}
