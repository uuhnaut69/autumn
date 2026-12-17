package scaffold

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// Registry holds the available stacks. It is built once at the composition
// root and is read-only afterwards.
type Registry struct {
	stacks map[string]Stack
	ids    []string // sorted
}

// NewRegistry validates and registers stacks. It rejects nil stacks,
// duplicate or non-kebab-case IDs, unknown kinds and invalid schemas.
func NewRegistry(stacks ...Stack) (*Registry, error) {
	r := &Registry{stacks: map[string]Stack{}}
	var errs []error
	for _, s := range stacks {
		if s == nil {
			errs = append(errs, errors.New("nil stack"))
			continue
		}
		d := s.Descriptor()
		if err := validateDescriptor(&d); err != nil {
			errs = append(errs, fmt.Errorf("stack %q: %w", d.ID, err))
			continue
		}
		if _, dup := r.stacks[d.ID]; dup {
			errs = append(errs, fmt.Errorf("duplicate stack %q", d.ID))
			continue
		}
		r.stacks[d.ID] = s
		r.ids = append(r.ids, d.ID)
	}
	if err := errors.Join(errs...); err != nil {
		return nil, fmt.Errorf("scaffold: registry: %w", err)
	}
	slices.Sort(r.ids)
	return r, nil
}

func validateDescriptor(d *Descriptor) error {
	if !option.IsKebab(d.ID) {
		return errors.New("ID is not kebab-case")
	}
	if !d.Kind.valid() {
		return fmt.Errorf("unknown kind %q", d.Kind)
	}
	return d.Schema.Validate()
}

// All returns every stack sorted by ID.
func (r *Registry) All() []Stack {
	out := make([]Stack, len(r.ids))
	for i, id := range r.ids {
		out[i] = r.stacks[id]
	}
	return out
}

// List returns the stacks of one kind sorted by ID.
func (r *Registry) List(kind Kind) []Stack {
	var out []Stack
	for _, id := range r.ids {
		if s := r.stacks[id]; s.Descriptor().Kind == kind {
			out = append(out, s)
		}
	}
	return out
}

// Lookup returns the stack with the given ID, or an *UnknownStackError.
func (r *Registry) Lookup(id string) (Stack, error) {
	if s, ok := r.stacks[id]; ok {
		return s, nil
	}
	return nil, &UnknownStackError{ID: id, Available: slices.Clone(r.ids)}
}

// UnknownStackError reports a stack ID that is not registered.
type UnknownStackError struct {
	ID        string
	Available []string
}

func (e *UnknownStackError) Error() string {
	if len(e.Available) == 0 {
		return fmt.Sprintf("unknown stack %q (no stacks are available)", e.ID)
	}
	return fmt.Sprintf("unknown stack %q (available: %s)", e.ID, strings.Join(e.Available, ", "))
}
