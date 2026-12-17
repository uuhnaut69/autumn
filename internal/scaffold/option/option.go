// Package option describes a stack's inputs declaratively and resolves them.
//
// A Schema lists options in order. The CLI derives flags, help, prompts and
// completion from it; Resolve merges provided values, asked values and
// defaults, then validates everything and reports all problems together.
package option

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Kind is the type of an option's value.
type Kind int

// Option kinds and the Go type of their values.
const (
	String    Kind = iota // string
	Bool                  // bool
	Enum                  // string, one of Choices
	MultiEnum             // []string, each one of Choices
)

func (k Kind) String() string {
	switch k {
	case String:
		return "string"
	case Bool:
		return "bool"
	case Enum:
		return "enum"
	case MultiEnum:
		return "multi-enum"
	default:
		return fmt.Sprintf("Kind(%d)", int(k))
	}
}

// Choice is one allowed value of an enum or multi-enum option.
type Choice struct {
	ID          string
	Name        string // display name; ID when empty
	Description string
	Category    string // groups multi-enum choices in help and prompts
}

// Option is one input of a stack.
type Option struct {
	ID          string // kebab-case; also the flag name
	Title       string // short prompt label; ID when empty
	Description string // one-line help text
	Kind        Kind
	Choices     []Choice // enum and multi-enum only

	// Default is the static default: a string, bool or []string matching
	// Kind. Derive, when set, computes the default from the values resolved
	// earlier in schema order and takes precedence over Default.
	Default any
	Derive  func(Values) any

	// Required rejects an empty string after resolution.
	Required bool
	// Validate checks a well-typed value. Its error message becomes the
	// problem text.
	Validate func(any) error
}

// Label returns the option's display label.
func (o *Option) Label() string {
	if o.Title != "" {
		return o.Title
	}
	return o.ID
}

// Constraint checks a rule across several options after each option is
// valid on its own.
type Constraint struct {
	// Options names the options the rule relates to; the problem is
	// reported against them, and the rule is skipped when any is invalid.
	Options []string
	Check   func(Values) error
}

// Schema is a stack's ordered list of inputs and cross-option rules.
type Schema struct {
	Options     []Option
	Constraints []Constraint
}

// Lookup returns the option with the given ID.
func (s Schema) Lookup(id string) (Option, bool) {
	for _, o := range s.Options {
		if o.ID == id {
			return o, true
		}
	}
	return Option{}, false
}

var kebab = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// IsKebab reports whether s is a kebab-case identifier.
func IsKebab(s string) bool { return kebab.MatchString(s) }

// Validate checks that the schema itself is well formed: unique kebab-case
// IDs, known kinds, well-formed choices and defaults among them.
func (s Schema) Validate() error {
	var errs []error
	seen := map[string]bool{}
	for i := range s.Options {
		o := &s.Options[i]
		if seen[o.ID] {
			errs = append(errs, fmt.Errorf("duplicate option %q", o.ID))
		}
		seen[o.ID] = true
		if err := o.validate(); err != nil {
			errs = append(errs, fmt.Errorf("option %q: %w", o.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (o *Option) validate() error {
	if !IsKebab(o.ID) {
		return errors.New("not kebab-case")
	}
	switch o.Kind {
	case String, Bool:
		if len(o.Choices) > 0 {
			return errors.New("only enum options have choices")
		}
	case Enum:
		if len(o.Choices) == 0 {
			return errors.New("has no choices")
		}
	case MultiEnum:
	default:
		return fmt.Errorf("unknown kind %v", o.Kind)
	}

	ids := map[string]bool{}
	for _, c := range o.Choices {
		if c.ID == "" || strings.ContainsAny(c.ID, ", \t\n") {
			return fmt.Errorf("invalid choice %q", c.ID)
		}
		if ids[c.ID] {
			return fmt.Errorf("duplicate choice %q", c.ID)
		}
		ids[c.ID] = true
	}

	if o.Default == nil {
		return nil
	}
	if _, err := o.normalize(o.Default); err != nil {
		if uv, ok := errors.AsType[*unknownValueError](err); ok {
			return fmt.Errorf("default %q is not a choice", uv.value)
		}
		return fmt.Errorf("default %w", err)
	}
	return nil
}

// normalize checks that v has the right type and, for enums, known values.
// Multi-enum values come back deduplicated in choice order.
func (o *Option) normalize(v any) (any, error) {
	switch o.Kind {
	case String, Enum:
		s, ok := v.(string)
		if !ok {
			return nil, typeError(v, "string")
		}
		if o.Kind == Enum && !o.hasChoice(s) {
			return nil, o.unknownValue(s)
		}
		return s, nil
	case Bool:
		b, ok := v.(bool)
		if !ok {
			return nil, typeError(v, "bool")
		}
		return b, nil
	case MultiEnum:
		list, ok := v.([]string)
		if !ok {
			return nil, typeError(v, "[]string")
		}
		want := map[string]bool{}
		for _, id := range list {
			if !o.hasChoice(id) {
				return nil, o.unknownValue(id)
			}
			want[id] = true
		}
		out := make([]string, 0, len(want))
		for _, c := range o.Choices {
			if want[c.ID] {
				out = append(out, c.ID)
			}
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unknown kind %v", o.Kind)
	}
}

func (o *Option) hasChoice(id string) bool {
	for _, c := range o.Choices {
		if c.ID == id {
			return true
		}
	}
	return false
}

func (o *Option) unknownValue(s string) error {
	ids := make([]string, len(o.Choices))
	for i, c := range o.Choices {
		ids[i] = c.ID
	}
	return &unknownValueError{value: s, choices: ids}
}

type unknownValueError struct {
	value   string
	choices []string
}

func (e *unknownValueError) Error() string {
	return fmt.Sprintf("unknown value %q (choose from %s)", e.value, strings.Join(e.choices, ", "))
}

func typeError(v any, want string) error {
	return fmt.Errorf("has type %T, want %s", v, want)
}

// Problem is one invalid input.
type Problem struct {
	Option  string // option ID, or several joined by ", " for a constraint
	Message string
}

// ValidationError lists every problem found while resolving input. It is a
// usage error: the caller supplied bad values.
type ValidationError struct {
	Problems []Problem
}

func (e *ValidationError) Error() string {
	var b strings.Builder
	b.WriteString("invalid input:")
	for _, p := range e.Problems {
		fmt.Fprintf(&b, "\n  %s: %s", p.Option, p.Message)
	}
	return b.String()
}
