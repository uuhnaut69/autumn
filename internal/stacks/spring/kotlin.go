package spring

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/scaffold"
)

// kotlinSupport configures Kotlin as the Spring Boot 4.2 reference
// recommends: kotlin-stdlib and kotlin-reflect on the classpath, the
// kotlin-spring (all-open) compiler plugin so Spring can proxy classes, and
// -Xannotation-default-target=param-property to avoid annotation-target
// warnings.
type kotlinSupport struct{}

func (kotlinSupport) Contribute(_ context.Context, cfg *config, _ *scaffold.Project) error {
	if cfg.Language.ID != jvm.Kotlin {
		return nil
	}
	b := cfg.build
	b.Kotlin.Version = cfg.KotlinVersion
	b.AddKotlinCompilerPlugin("spring")
	b.AddKotlinCompilerArg("-Xannotation-default-target=param-property")
	b.AddDependency(jvm.Dependency{Group: "org.jetbrains.kotlin", Artifact: "kotlin-reflect", Scope: jvm.Compile})
	b.AddDependency(jvm.Dependency{Group: "org.jetbrains.kotlin", Artifact: "kotlin-stdlib", Scope: jvm.Compile})
	return nil
}
