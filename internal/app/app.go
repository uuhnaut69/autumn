// Package app is the composition root: the only code that names concrete
// stacks and facets.
package app

import (
	"github.com/uuhnaut69/autumn/internal/facets/compose"
	"github.com/uuhnaut69/autumn/internal/facets/gitignore"
	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/stacks/spring"
)

// New returns the generator over every production stack and facet.
func New() (*scaffold.Generator, error) {
	springStack, err := spring.New()
	if err != nil {
		return nil, err
	}
	registry, err := scaffold.NewRegistry(springStack)
	if err != nil {
		return nil, err
	}
	return scaffold.NewGenerator(registry,
		compose.New(),
		gitignore.New(),
		helpdoc.New(),
	)
}
