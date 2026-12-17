package spring

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/scaffold"
)

const bootGroup = "org.springframework.boot"

// bootPlatform adds what every Boot project has: the Boot plugin and
// dependency management for each build system (the Gradle plugins, or the
// Maven parent and plugin), the core starter, its test starter and the
// JUnit Platform. Each build system reads only its own parts of the model.
type bootPlatform struct{}

func (bootPlatform) Contribute(_ context.Context, cfg *config, _ *scaffold.Project) error {
	b := cfg.build
	b.AddPlugin(jvm.Plugin{ID: "org.springframework.boot", Version: cfg.BootVersion})
	b.AddPlugin(jvm.Plugin{ID: "io.spring.dependency-management", Version: cfg.DependencyManagementVersion})
	b.Parent = &jvm.Coordinates{Group: bootGroup, Artifact: "spring-boot-starter-parent", Version: cfg.BootVersion}
	b.AddProperty("java.version", cfg.JavaVersion)
	b.AddMavenPlugin(jvm.MavenPlugin{Group: bootGroup, Artifact: "spring-boot-maven-plugin"})
	b.AddDependency(jvm.Dependency{Group: bootGroup, Artifact: "spring-boot-starter", Scope: jvm.Compile})
	b.AddDependency(jvm.Dependency{Group: bootGroup, Artifact: "spring-boot-starter-test", Scope: jvm.Test})
	b.JUnitPlatform = true
	return nil
}
