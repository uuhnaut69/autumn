// Package scaffold is the stack-agnostic generation engine.
//
// A Stack turns resolved option values into a Project: an in-memory file
// tree plus typed data that facets render into project-level files. The
// engine never names a concrete stack or facet; they are registered at the
// composition root.
package scaffold

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// Kind is what a stack produces.
type Kind string

// Stack kinds, in display order.
const (
	Backend   Kind = "backend"
	Frontend  Kind = "frontend"
	Fullstack Kind = "fullstack"
)

// Kinds returns every kind in display order.
func Kinds() []Kind { return []Kind{Backend, Frontend, Fullstack} }

// Title returns the kind's display name.
func (k Kind) Title() string {
	switch k {
	case Backend:
		return "Backend"
	case Frontend:
		return "Frontend"
	case Fullstack:
		return "Fullstack"
	default:
		return string(k)
	}
}

func (k Kind) valid() bool {
	switch k {
	case Backend, Frontend, Fullstack:
		return true
	default:
		return false
	}
}

// Descriptor is a stack's static metadata and option schema.
type Descriptor struct {
	ID          string // kebab-case, unique
	Name        string // display name
	Kind        Kind
	Description string
	Schema      option.Schema
}

// Stack is a self-contained project generator. Implementations must be pure:
// all output goes to p; no filesystem, network or process access.
type Stack interface {
	Descriptor() Descriptor
	Generate(ctx context.Context, in option.Values, p *Project) error
}
