package cli

import (
	"github.com/spf13/cobra"
)

func newDescribeCmd(env Env, streams Streams) *cobra.Command {
	registry := env.Generator.Registry()
	return &cobra.Command{
		Use:   "describe <stack>",
		Short: "Show a stack's options, defaults and choices",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 {
				return newUsageError("expected one stack, got %d arguments", len(args))
			}
			return nil
		},
		ValidArgsFunction: completeStacks(env),
		RunE: func(_ *cobra.Command, args []string) error {
			s, err := registry.Lookup(args[0])
			if err != nil {
				return err
			}
			d := s.Descriptor()
			return writeStack(streams.Out, &d)
		},
	}
}

// completeStacks completes registered stack IDs as the first argument.
func completeStacks(env Env) cobra.CompletionFunc {
	return func(_ *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		var out []cobra.Completion
		for _, s := range env.Generator.Registry().All() {
			d := s.Descriptor()
			out = append(out, cobra.CompletionWithDesc(d.ID, d.Description))
		}
		return out, cobra.ShellCompDirectiveNoFileComp
	}
}
