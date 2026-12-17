package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// ErrInterrupted is what a Prompter returns when the user cancels a
// prompt (Ctrl-C). It wraps context.Canceled, so the run exits with
// ExitInterrupted.
var ErrInterrupted = fmt.Errorf("prompt interrupted: %w", context.Canceled)

// Question is what a prompt shows about an option.
type Question struct {
	Title, Description string
}

// Choice is one entry of a select prompt.
type Choice struct {
	Label, Value string
}

// Prompter asks one question at a time on a terminal. Each method
// returns the default when the user accepts it, and ErrInterrupted when
// the user cancels.
type Prompter interface {
	Input(ctx context.Context, q Question, def string, validate func(string) error) (string, error)
	Confirm(ctx context.Context, q Question, def bool) (bool, error)
	Select(ctx context.Context, q Question, choices []Choice, def string) (string, error)
	MultiSelect(ctx context.Context, q Question, choices []Choice, def []string) ([]string, error)
}

// asker adapts a Prompter to option.Asker: strings become text inputs
// that run the option's validator, bools confirmations, enums selects and
// multi-enums multi-selects whose labels carry the choice's category.
// checkName, when set, also runs on the project name answer.
type asker struct {
	p         Prompter
	checkName func(string) error
}

func (a asker) Ask(ctx context.Context, opt option.Option, def any) (any, error) {
	q := Question{Title: opt.Label(), Description: opt.Description}
	switch opt.Kind {
	case option.String:
		s, _ := def.(string)
		validate := textValidator(opt)
		if opt.ID == scaffold.OptionName && a.checkName != nil {
			validate = both(validate, a.checkName)
		}
		return a.p.Input(ctx, q, s, validate)
	case option.Bool:
		b, _ := def.(bool)
		return a.p.Confirm(ctx, q, b)
	case option.Enum:
		s, _ := def.(string)
		return a.p.Select(ctx, q, choices(opt, false), s)
	case option.MultiEnum:
		l, _ := def.([]string)
		if l == nil {
			l = []string{}
		}
		return a.p.MultiSelect(ctx, q, choices(opt, true), l)
	default:
		return def, nil
	}
}

// textValidator checks an answer as resolution will: required options
// reject an empty answer, and the option's own validator runs.
func textValidator(opt option.Option) func(string) error {
	return func(s string) error {
		if s == "" {
			if opt.Required {
				return errors.New("a value is required")
			}
			return nil
		}
		if opt.Validate != nil {
			return opt.Validate(s)
		}
		return nil
	}
}

// both returns a validator that runs first, then second.
func both(first, second func(string) error) func(string) error {
	return func(s string) error {
		if err := first(s); err != nil {
			return err
		}
		return second(s)
	}
}

func choices(opt option.Option, withCategory bool) []Choice {
	out := make([]Choice, len(opt.Choices))
	for i, c := range opt.Choices {
		label := c.Name
		if label == "" {
			label = c.ID
		}
		if withCategory && c.Category != "" {
			label = c.Category + ": " + label
		}
		out[i] = Choice{Label: label, Value: c.ID}
	}
	return out
}

// IsTerminal reports whether a stream is a terminal (a character device).
func IsTerminal(stream any) bool {
	f, ok := stream.(*os.File)
	if !ok || f == nil {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// interactive reports whether prompts can run: the input and the stream
// prompts render on (stderr) are both terminals.
func interactive(streams Streams) bool {
	return IsTerminal(streams.In) && IsTerminal(streams.Err)
}
