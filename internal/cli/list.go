package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/uuhnaut69/autumn/internal/scaffold"
)

func newListCmd(env Env, streams Streams) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the available stacks, grouped by kind",
		Args:  noArgs,
		RunE: func(*cobra.Command, []string) error {
			return list(env.Generator.Registry(), streams)
		},
	}
}

func list(r *scaffold.Registry, streams Streams) error {
	if len(r.All()) == 0 {
		_, err := fmt.Fprintln(streams.Err, "No stacks are available.")
		return err
	}
	first := true
	for _, kind := range scaffold.Kinds() {
		stacks := r.List(kind)
		if len(stacks) == 0 {
			continue
		}
		if !first {
			_, _ = fmt.Fprintln(streams.Out)
		}
		first = false
		_, _ = fmt.Fprintln(streams.Out, kind.Title())
		tw := tabwriter.NewWriter(streams.Out, 0, 0, 2, ' ', 0)
		for _, s := range stacks {
			d := s.Descriptor()
			_, _ = fmt.Fprintf(tw, "  %s\t%s\n", d.ID, d.Description)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	return nil
}
