package scaffold

import "context"

// Facet is a cross-stack concern that owns one project-level output, such as
// compose.yaml or HELP.md. Stacks add data through the facet package's
// helpers (which keep it in a Slot); the engine then renders every
// registered facet. A facet writes its file only when it holds data.
type Facet interface {
	Name() string
	Render(ctx context.Context, p *Project) error
}
