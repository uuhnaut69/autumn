package option

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
)

// Asker supplies values interactively. Resolve calls it, in schema order,
// only for options that were not provided. def is the default the option
// would otherwise take; returning it accepts the default.
type Asker interface {
	Ask(ctx context.Context, opt Option, def any) (any, error)
}

// Resolve merges values with the precedence provided > asked > default and
// validates the result. A nil asker means non-interactive.
//
// Invalid input is reported as one *ValidationError listing every problem.
// Errors from the asker (such as an interrupt) and context cancellation are
// returned as they are.
func Resolve(ctx context.Context, s Schema, provided map[string]any, asker Asker) (Values, error) {
	var (
		vals     = Values{m: map[string]any{}}
		problems []Problem
		invalid  = map[string]bool{}
	)
	report := func(id string, err error) {
		invalid[id] = true
		problems = append(problems, Problem{Option: id, Message: err.Error()})
	}

	for i := range s.Options {
		if err := ctx.Err(); err != nil {
			return Values{}, err
		}
		o := &s.Options[i]

		raw, ok := provided[o.ID]
		if !ok {
			def := o.defaultValue(vals)
			raw = def
			if asker != nil {
				answer, err := asker.Ask(ctx, *o, cloneValue(def))
				if err != nil {
					return Values{}, err
				}
				raw = answer
			}
		}

		v, err := o.normalize(raw)
		if err != nil {
			report(o.ID, err)
			continue
		}
		if err := o.check(v); err != nil {
			report(o.ID, err)
		}
		vals = vals.with(o.ID, v)
	}

	for _, id := range slices.Sorted(maps.Keys(provided)) {
		if _, ok := s.Lookup(id); !ok {
			report(id, errors.New("unknown option"))
		}
	}

	for _, c := range s.Constraints {
		if slices.ContainsFunc(c.Options, func(id string) bool { return invalid[id] }) {
			continue
		}
		if err := c.Check(vals); err != nil {
			problems = append(problems, Problem{Option: strings.Join(c.Options, ", "), Message: err.Error()})
		}
	}

	if len(problems) > 0 {
		return Values{}, &ValidationError{Problems: problems}
	}
	return vals, nil
}

// defaultValue returns the derived or static default, or the kind's zero
// value.
func (o *Option) defaultValue(resolved Values) any {
	switch {
	case o.Derive != nil:
		return o.Derive(resolved)
	case o.Default != nil:
		return cloneValue(o.Default)
	}
	switch o.Kind {
	case Bool:
		return false
	case MultiEnum:
		return []string{}
	case String, Enum:
		return ""
	default:
		return nil
	}
}

// check applies Required and the option's validator to a well-typed value.
func (o *Option) check(v any) error {
	if o.Required && v == "" {
		return errors.New("required")
	}
	if o.Validate != nil {
		return o.Validate(v)
	}
	return nil
}
