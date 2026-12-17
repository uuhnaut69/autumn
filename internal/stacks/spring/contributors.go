package spring

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

// contributors is the one place that lists what Spring generates. Model
// contributors come first; emitters run last, once the model is complete.
func (s *Stack) contributors() []scaffold.Contributor[*config] {
	return []scaffold.Contributor[*config]{
		bootPlatform{},           // Boot plugin and starters
		helpLinks{s.renderer},    // Boot and build plugin docs → helpdoc facet
		kotlinSupport{},          // compiler plugins and libraries (Kotlin only)
		warPackaging{},           // war packaging, web starter, provided Tomcat (war only)
		buildFile{},              // jvm.BuildSystem strategy renders build files and wrapper
		sourceLayers{s.renderer}, // lang/<l>, config/<f>, packaging/war/<l>
	}
}

// buildFile delegates the build model to the chosen build system.
type buildFile struct{}

func (buildFile) Contribute(ctx context.Context, cfg *config, p *scaffold.Project) error {
	bs, err := jvm.BuildSystemFor(cfg.BuildSystem)
	if err != nil {
		return err
	}
	return bs.Emit(ctx, cfg.build, p)
}

// sourceLayers renders the source and resource layers the config selects.
type sourceLayers struct{ r *render.Renderer }

func (c sourceLayers) Contribute(_ context.Context, cfg *config, p *scaffold.Project) error {
	layers := []string{
		"templates/lang/" + string(cfg.Language.ID),
		"templates/config/" + cfg.ConfigFormat,
	}
	if cfg.Packaging == "war" {
		layers = append(layers, "templates/packaging/war/"+string(cfg.Language.ID))
	}
	return c.r.Layers(templates, layers, cfg, p.Tree)
}
