package scaffold

import (
	"context"
	"fmt"
)

// Contributor is one small, ordered step of a stack's generation over the
// stack's typed config C.
type Contributor[C any] interface {
	Contribute(ctx context.Context, cfg C, p *Project) error
}

// Contribute runs steps in order. It stops at the first error, wrapped with
// the step's type name, and returns ctx.Err() once the context is done.
func Contribute[C any](ctx context.Context, cfg C, p *Project, steps ...Contributor[C]) error {
	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := step.Contribute(ctx, cfg, p); err != nil {
			return fmt.Errorf("%T: %w", step, err)
		}
	}
	return ctx.Err()
}
