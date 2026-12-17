package spring

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/scaffold"
)

const bootGroup = "org.springframework.boot"

// bootPlatform adds what every Boot project has: the Boot Gradle plugin with
// dependency management, the core starter, its test starter and the JUnit
// Platform.
type bootPlatform struct{}

func (bootPlatform) Contribute(_ context.Context, cfg *config, _ *scaffold.Project) error {
	b := cfg.build
	b.AddPlugin(jvm.Plugin{ID: "org.springframework.boot", Version: cfg.BootVersion})
	b.AddPlugin(jvm.Plugin{ID: "io.spring.dependency-management", Version: cfg.DependencyManagementVersion})
	b.AddDependency(jvm.Dependency{Group: bootGroup, Artifact: "spring-boot-starter", Scope: jvm.Compile})
	b.AddDependency(jvm.Dependency{Group: bootGroup, Artifact: "spring-boot-starter-test", Scope: jvm.Test})
	b.JUnitPlatform = true
	return nil
}
