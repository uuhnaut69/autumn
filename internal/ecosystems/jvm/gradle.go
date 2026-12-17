package jvm

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/facets/gitignore"
	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold"
)

// gradle is the Gradle build system; layer holds the DSL-specific build and
// settings templates.
type gradle struct {
	id    BuildSystemID
	layer string
}

func (g gradle) ID() BuildSystemID { return g.id }

// gradleData is what the Gradle templates render against.
type gradleData struct {
	wrapperData
	*Build
	Plugins      []Plugin
	Dependencies []gradleDependency
	IsKotlin     bool
}

type gradleDependency struct {
	Configuration string
	Notation      string // group:artifact[:version]
}

func (g gradle) Emit(_ context.Context, b *Build, p *scaffold.Project) error {
	data := gradleData{wrapperData: newWrapperData(), Build: b, IsKotlin: b.Language == Kotlin}
	switch b.Language {
	case Java:
		data.Plugins = append(data.Plugins, Plugin{ID: "java"})
	case Kotlin:
		kotlinPlugins, err := kotlinGradlePlugins(&b.Kotlin)
		if err != nil {
			return err
		}
		data.Plugins = append(data.Plugins, kotlinPlugins...)
	}
	if b.Packaging == "war" {
		data.Plugins = append(data.Plugins, Plugin{ID: "war"})
	}
	data.Plugins = append(data.Plugins, b.Plugins()...)

	deps := b.Dependencies()
	if b.JUnitPlatform {
		deps = append(deps, Dependency{Group: "org.junit.platform", Artifact: "junit-platform-launcher", Scope: TestRuntime})
	}
	for _, d := range deps {
		notation := d.Group + ":" + d.Artifact
		if d.Version != "" {
			notation += ":" + d.Version
		}
		data.Dependencies = append(data.Dependencies, gradleDependency{
			Configuration: gradleConfiguration(d.Scope),
			Notation:      notation,
		})
	}
	gitignore.Add(p, gitignore.Section{Title: "Gradle", Patterns: []string{
		".gradle",
		"build/",
		"!gradle/wrapper/gradle-wrapper.jar",
		"!**/src/main/**/build/",
		"!**/src/test/**/build/",
	}})
	helpdoc.AddLink(p, helpdoc.Additional, "Gradle user guide",
		"https://docs.gradle.org/"+GradleVersion+"/userguide/userguide.html")
	return renderLayers([]string{g.layer, "templates/gradle-common", "templates/wrapper/gradle"}, data, p)
}

func gradleConfiguration(s Scope) string {
	switch s {
	case Compile:
		return "implementation"
	case CompileOnly:
		return "compileOnly"
	case DevelopmentOnly:
		return "developmentOnly"
	case Runtime:
		return "runtimeOnly"
	case AnnotationProcessor:
		return "annotationProcessor"
	case ProvidedRuntime:
		return "providedRuntime"
	case Test:
		return "testImplementation"
	case TestRuntime:
		return "testRuntimeOnly"
	default:
		return "implementation"
	}
}
