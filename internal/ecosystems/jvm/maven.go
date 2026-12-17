package jvm

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/facets/gitignore"
	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold"
)

// maven is the Maven build system.
type maven struct{}

func (maven) ID() BuildSystemID { return Maven }

// mavenData is what the Maven templates render against.
type mavenData struct {
	wrapperData
	*Build
	Properties   []Property
	MavenPlugins []MavenPlugin
	Dependencies []mavenDependency
	IsKotlin     bool
	// KotlinArtifacts are kotlin-maven-plugin dependencies for compiler plugins.
	KotlinArtifacts []string
	// AnnotationProcessors go on the compiler's processor path.
	AnnotationProcessors []Dependency
}

type mavenDependency struct {
	Dependency
	MavenScope string // empty for compile
	Optional   bool
}

func (maven) Emit(_ context.Context, b *Build, p *scaffold.Project) error {
	data := mavenData{
		wrapperData:  newWrapperData(),
		Build:        b,
		Properties:   b.Properties(),
		MavenPlugins: b.MavenPlugins(),
	}
	if b.Language == Kotlin {
		artifacts, err := kotlinMavenArtifacts(&b.Kotlin)
		if err != nil {
			return err
		}
		data.IsKotlin = true
		data.KotlinArtifacts = artifacts
		data.Properties = append(data.Properties, Property{Name: "kotlin.version", Value: b.Kotlin.Version})
	}
	for _, d := range b.Dependencies() {
		if d.Scope == AnnotationProcessor {
			data.AnnotationProcessors = append(data.AnnotationProcessors, d)
			continue
		}
		scope, optional := mavenScope(d.Scope)
		data.Dependencies = append(data.Dependencies, mavenDependency{Dependency: d, MavenScope: scope, Optional: optional})
	}

	gitignore.Add(p, gitignore.Section{Title: "Maven", Patterns: []string{
		"target/",
		"!.mvn/wrapper/maven-wrapper.jar",
		"!**/src/main/**/target/",
		"!**/src/test/**/target/",
	}})
	helpdoc.AddLink(p, helpdoc.Additional, "Maven guides", "https://maven.apache.org/guides/index.html")
	return renderLayers([]string{"templates/maven", "templates/maven-common", "templates/wrapper/maven"}, data, p)
}

// mavenScope maps a neutral scope to a Maven scope and optional flag.
// Optional dependencies are not passed on to consumers of the artifact,
// which is how Maven expresses compile-only and development-only
// dependencies. Annotation processors are not dependencies at all: since
// JDK 23 javac no longer discovers them on the class path, so Emit lists
// them on the compiler plugin's annotationProcessorPaths instead.
func mavenScope(s Scope) (scope string, optional bool) {
	switch s {
	case Compile:
		return "", false
	case CompileOnly:
		return "", true
	case DevelopmentOnly:
		return "runtime", true
	case Runtime:
		return "runtime", false
	case ProvidedRuntime:
		return "provided", false
	case Test, TestRuntime:
		return "test", false
	default:
		return "", false
	}
}
