package scaffold

import (
	"context"
	"errors"
	"fmt"

	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// Generator is the one entry point the CLI uses: resolve options, run the
// stack, render every facet, return the project.
type Generator struct {
	registry *Registry
	facets   []Facet
}

// NewGenerator returns a Generator over the registry and facets, which run
// in the given order. Facet names must be unique.
func NewGenerator(r *Registry, facets ...Facet) (*Generator, error) {
	if r == nil {
		return nil, errors.New("scaffold: nil registry")
	}
	seen := map[string]bool{}
	for _, f := range facets {
		if seen[f.Name()] {
			return nil, fmt.Errorf("scaffold: duplicate facet %q", f.Name())
		}
		seen[f.Name()] = true
	}
	return &Generator{registry: r, facets: facets}, nil
}

// Registry returns the generator's stacks.
func (g *Generator) Registry() *Registry { return g.registry }

// Request is one generation run.
type Request struct {
	Stack  string
	Values map[string]any // provided values, keyed by option ID
	Asker  option.Asker   // nil means non-interactive
}

// Result is a generated project and the values it was generated from.
type Result struct {
	Project *Project
	Values  option.Values
}

// Generate resolves options, runs the stack and then every facet. Invalid
// input comes back as *option.ValidationError and an unknown stack as
// *UnknownStackError; both are usage errors.
func (g *Generator) Generate(ctx context.Context, req Request) (*Result, error) {
	stack, err := g.registry.Lookup(req.Stack)
	if err != nil {
		return nil, err
	}
	d := stack.Descriptor()

	vals, err := option.Resolve(ctx, d.Schema, req.Values, req.Asker)
	if err != nil {
		return nil, err
	}

	p := NewProject(vals.String(OptionName))
	if err := stack.Generate(ctx, vals, p); err != nil {
		return nil, fmt.Errorf("stack %q: %w", d.ID, err)
	}
	for _, f := range g.facets {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := f.Render(ctx, p); err != nil {
			return nil, fmt.Errorf("facet %q: %w", f.Name(), err)
		}
	}
	return &Result{Project: p, Values: vals}, nil
}
