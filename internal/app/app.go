// Package app is the composition root: the only code that names concrete
// stacks and facets.
package app

import "github.com/uuhnaut69/autumn/internal/scaffold"

// New returns the generator over every production stack and facet.
func New() (*scaffold.Generator, error) {
	registry, err := scaffold.NewRegistry()
	if err != nil {
		return nil, err
	}
	return scaffold.NewGenerator(registry)
}
