package option

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
)

// Selector is a declarative condition on option values, keyed by option
// ID. It matches when every key matches (AND); a key matches when the
// option's value is one of the key's values (OR). For a multi-enum option a
// key matches when the selected list contains one of the values, and a bool
// option matches "true" or "false". An empty Selector always matches.
type Selector map[string][]string

// Matches reports whether v satisfies the selector.
func (s Selector) Matches(v Values) bool {
	for id, want := range s {
		if !matchesKey(v, id, want) {
			return false
		}
	}
	return true
}

func matchesKey(v Values, id string, want []string) bool {
	got, ok := v.Get(id)
	if !ok {
		return false
	}
	switch x := got.(type) {
	case string:
		return slices.Contains(want, x)
	case bool:
		return slices.Contains(want, strconv.FormatBool(x))
	case []string:
		return slices.ContainsFunc(want, func(w string) bool { return slices.Contains(x, w) })
	default:
		return false
	}
}

// Validate checks the selector against a schema: every key names an
// option, every key has values, enum values are choices and bool values
// are "true" or "false". Problems are reported in option ID order.
func (s Selector) Validate(schema Schema) error {
	var errs []error
	for _, id := range slices.Sorted(maps.Keys(s)) {
		opt, ok := schema.Lookup(id)
		if !ok {
			errs = append(errs, fmt.Errorf("unknown option %q", id))
			continue
		}
		if len(s[id]) == 0 {
			errs = append(errs, fmt.Errorf("%s: no values", id))
		}
		for _, want := range s[id] {
			if err := opt.selectable(want); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", id, err))
			}
		}
	}
	return errors.Join(errs...)
}

// selectable checks that a selector value can match this option.
func (o *Option) selectable(value string) error {
	switch o.Kind {
	case Bool:
		if value != "true" && value != "false" {
			return fmt.Errorf("%q is not true or false", value)
		}
	case Enum, MultiEnum:
		if !o.hasChoice(value) {
			return o.unknownValue(value)
		}
	case String:
	}
	return nil
}
