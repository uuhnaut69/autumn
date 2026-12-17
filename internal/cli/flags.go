package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// Flags every `new <stack>` command has; stack options may not reuse them.
const (
	flagDryRun  = "dry-run"
	flagNoInput = "no-input"
	flagHelp    = "help"
)

// boundOptions maps a schema onto a command's flags.
type boundOptions struct {
	cmd     *cobra.Command
	schema  option.Schema
	strings map[string]*string
	bools   map[string]*bool
	lists   map[string]*[]string
}

// bindOptions adds one flag per option: string and enum options become
// string flags, bool options bool flags, and multi-enum options
// comma-separated lists. Choice values get shell completion.
func bindOptions(cmd *cobra.Command, schema option.Schema) (*boundOptions, error) {
	b := &boundOptions{
		cmd:     cmd,
		schema:  schema,
		strings: map[string]*string{},
		bools:   map[string]*bool{},
		lists:   map[string]*[]string{},
	}
	fs := cmd.Flags()
	for i := range schema.Options {
		o := &schema.Options[i]
		if slices.Contains([]string{flagDryRun, flagNoInput, flagHelp}, o.ID) {
			return nil, fmt.Errorf("option %q collides with a built-in flag", o.ID)
		}
		usage := flagUsage(o)
		switch o.Kind {
		case option.String, option.Enum:
			def, _ := o.Default.(string)
			b.strings[o.ID] = fs.String(o.ID, def, usage)
		case option.Bool:
			def, _ := o.Default.(bool)
			b.bools[o.ID] = fs.Bool(o.ID, def, usage)
		case option.MultiEnum:
			def, _ := o.Default.([]string)
			b.lists[o.ID] = fs.StringSlice(o.ID, def, usage)
		}
		if len(o.Choices) > 0 {
			if err := cmd.RegisterFlagCompletionFunc(o.ID, completeChoices(o)); err != nil {
				return nil, err
			}
		}
	}
	return b, nil
}

// provided returns the values of the flags set on the command line.
func (b *boundOptions) provided() map[string]any {
	out := map[string]any{}
	for _, o := range b.schema.Options {
		if !b.cmd.Flags().Changed(o.ID) {
			continue
		}
		switch {
		case b.strings[o.ID] != nil:
			out[o.ID] = *b.strings[o.ID]
		case b.bools[o.ID] != nil:
			out[o.ID] = *b.bools[o.ID]
		case b.lists[o.ID] != nil:
			list := make([]string, 0, len(*b.lists[o.ID]))
			for _, v := range *b.lists[o.ID] {
				if v = strings.TrimSpace(v); v != "" {
					list = append(list, v)
				}
			}
			out[o.ID] = list
		}
	}
	return out
}

func flagUsage(o *option.Option) string {
	usage := o.Description
	if usage == "" {
		usage = o.Label()
	}
	if len(o.Choices) == 0 {
		return usage
	}
	ids := make([]string, len(o.Choices))
	for i, c := range o.Choices {
		ids[i] = c.ID
	}
	if o.Kind == option.MultiEnum {
		return fmt.Sprintf("%s, comma-separated (any of: %s)", usage, strings.Join(ids, ", "))
	}
	return fmt.Sprintf("%s (one of: %s)", usage, strings.Join(ids, ", "))
}

type completionFunc = func(*cobra.Command, []string, string) ([]cobra.Completion, cobra.ShellCompDirective)

// completeChoices completes an option's choice IDs. For multi-enum options
// it completes the last element of a comma-separated list.
func completeChoices(o *option.Option) completionFunc {
	return func(_ *cobra.Command, _ []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		prefix := ""
		var chosen []string
		if o.Kind == option.MultiEnum {
			if i := strings.LastIndex(toComplete, ","); i >= 0 {
				prefix = toComplete[:i+1]
				chosen = strings.Split(toComplete[:i], ",")
			}
		}
		var out []cobra.Completion
		for _, c := range o.Choices {
			if slices.Contains(chosen, c.ID) {
				continue
			}
			if c.Name == "" {
				out = append(out, prefix+c.ID)
			} else {
				out = append(out, cobra.CompletionWithDesc(prefix+c.ID, c.Name))
			}
		}
		directive := cobra.ShellCompDirectiveNoFileComp
		if o.Kind == option.MultiEnum {
			directive |= cobra.ShellCompDirectiveNoSpace
		}
		return out, directive
	}
}
