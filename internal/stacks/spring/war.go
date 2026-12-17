package spring

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/scaffold"
)

// warPackaging builds a war for an external servlet container: war
// packaging, the Spring MVC starter (the servlet initializer needs the
// servlet stack) and the embedded Tomcat runtime as provided, so the war
// still runs standalone but defers to the container when deployed. The
// ServletInitializer itself comes from the packaging/war layer.
type warPackaging struct{}

func (warPackaging) Contribute(_ context.Context, cfg *config, _ *scaffold.Project) error {
	if cfg.Packaging != "war" {
		return nil
	}
	b := cfg.build
	b.AddDependency(jvm.Dependency{Group: bootGroup, Artifact: "spring-boot-starter-webmvc", Scope: jvm.Compile})
	b.AddDependency(jvm.Dependency{Group: bootGroup, Artifact: "spring-boot-starter-tomcat-runtime", Scope: jvm.ProvidedRuntime})
	return nil
}
