package cli

import (
	"context"
	"errors"
	"io"
	"os"

	"charm.land/huh/v2"
)

// huhPrompter is the Prompter on a real terminal. It is the only code
// that knows huh. Setting ACCESSIBLE in the environment switches to huh's
// line-based mode for screen readers.
type huhPrompter struct {
	in         io.Reader
	out        io.Writer
	accessible bool
}

func newHuhPrompter(streams Streams) *huhPrompter {
	return &huhPrompter{in: streams.In, out: streams.Err, accessible: os.Getenv("ACCESSIBLE") != ""}
}

// longList is the number of choices above which selects scroll and can be
// filtered.
const longList = 12

func (h *huhPrompter) run(ctx context.Context, field huh.Field) error {
	err := huh.NewForm(huh.NewGroup(field)).
		WithInput(h.in).
		WithOutput(h.out).
		WithAccessible(h.accessible).
		WithShowHelp(true).
		RunWithContext(ctx)
	if errors.Is(err, huh.ErrUserAborted) {
		return ErrInterrupted
	}
	return err
}

func (h *huhPrompter) Input(ctx context.Context, q Question, def string, validate func(string) error) (string, error) {
	v := def
	field := huh.NewInput().Title(q.Title).Description(q.Description).Value(&v)
	if validate != nil { // huh calls its validator unconditionally
		field.Validate(validate)
	}
	err := h.run(ctx, field)
	return v, err
}

func (h *huhPrompter) Confirm(ctx context.Context, q Question, def bool) (bool, error) {
	v := def
	err := h.run(ctx, huh.NewConfirm().Title(q.Title).Description(q.Description).Value(&v))
	return v, err
}

func (h *huhPrompter) Select(ctx context.Context, q Question, choices []Choice, def string) (string, error) {
	v := def
	field := huh.NewSelect[string]().Title(q.Title).Description(q.Description).Options(options(choices)...).Value(&v)
	if len(choices) > longList {
		field.Height(longList + 2)
	}
	err := h.run(ctx, field)
	return v, err
}

func (h *huhPrompter) MultiSelect(ctx context.Context, q Question, choices []Choice, def []string) ([]string, error) {
	v := append([]string{}, def...)
	field := huh.NewMultiSelect[string]().Title(q.Title).Description(q.Description).Options(options(choices)...).Value(&v)
	if len(choices) > longList {
		field.Height(longList + 2).Filterable(true)
	}
	err := h.run(ctx, field)
	return v, err
}

func options(choices []Choice) []huh.Option[string] {
	out := make([]huh.Option[string], len(choices))
	for i, c := range choices {
		out[i] = huh.NewOption(c.Label, c.Value)
	}
	return out
}
