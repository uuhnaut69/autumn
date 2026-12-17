package jvm

import (
	"context"
	"fmt"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

// BuildSystem renders a Build into build files and the build tool's wrapper.
type BuildSystem interface {
	ID() BuildSystemID
	Emit(ctx context.Context, b *Build, p *scaffold.Project) error
}

// BuildSystemFor returns the build system with the given ID.
func BuildSystemFor(id BuildSystemID) (BuildSystem, error) {
	switch id {
	case GradleKotlin:
		return gradle{id: GradleKotlin, layer: "templates/gradle-kotlin"}, nil
	case GradleGroovy:
		return gradle{id: GradleGroovy, layer: "templates/gradle-groovy"}, nil
	case Maven:
		return nil, fmt.Errorf("jvm: build system %q is not implemented yet", id)
	default:
		return nil, fmt.Errorf("jvm: unknown build system %q", id)
	}
}

// renderLayers renders the given layers of the ecosystem's templates.
func renderLayers(layers []string, data any, p *scaffold.Project) error {
	r, err := render.New(funcs)
	if err != nil {
		return err
	}
	return r.Layers(templates, layers, data, p.Tree)
}
