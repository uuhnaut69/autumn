package jvm

import (
	"fmt"
	"slices"
)

// Scope is a build-system-neutral dependency scope. Each build system maps
// it to its own configuration or scope. Declaration order is output order.
type Scope int

// Dependency scopes, in output order. When the same coordinates are added
// with two scopes, the earlier (wider) scope wins.
const (
	Compile             Scope = iota // implementation / compile
	CompileOnly                      // compileOnly / optional
	DevelopmentOnly                  // developmentOnly / runtime, optional
	Runtime                          // runtimeOnly / runtime
	AnnotationProcessor              // annotationProcessor / optional
	ProvidedRuntime                  // providedRuntime / provided
	Test                             // testImplementation / test
	TestRuntime                      // testRuntimeOnly / test
)

func (s Scope) String() string {
	switch s {
	case Compile:
		return "compile"
	case CompileOnly:
		return "compile-only"
	case DevelopmentOnly:
		return "development-only"
	case Runtime:
		return "runtime"
	case AnnotationProcessor:
		return "annotation-processor"
	case ProvidedRuntime:
		return "provided-runtime"
	case Test:
		return "test"
	case TestRuntime:
		return "test-runtime"
	default:
		return fmt.Sprintf("Scope(%d)", int(s))
	}
}

// ParseScope returns the scope a String form names; "" means Compile.
func ParseScope(name string) (Scope, error) {
	if name == "" {
		return Compile, nil
	}
	for s := Compile; s <= TestRuntime; s++ {
		if s.String() == name {
			return s, nil
		}
	}
	return 0, fmt.Errorf("unknown dependency scope %q", name)
}

// Dependency is one library dependency. An empty Version means the version
// is managed (by a BOM or parent).
type Dependency struct {
	Group, Artifact, Version string
	Scope                    Scope
}

// Plugin is a Gradle plugin. Core plugins (such as "java" or "war") have
// no version.
type Plugin struct {
	ID, Version string
}

// Coordinates identify a Maven artifact.
type Coordinates struct {
	Group, Artifact, Version string
}

// MavenPlugin is a Maven build plugin. An empty Version means the version
// is managed (by a parent).
type MavenPlugin struct {
	Group, Artifact, Version string
}

// Property is a Maven build property.
type Property struct {
	Name, Value string
}

// Build is the build-system-neutral model of a JVM project's build. Many
// contributors accumulate into it; one BuildSystem then renders it.
type Build struct {
	Group, Artifact, Version string
	Name, Description        string
	JavaVersion              string
	Language                 LanguageID
	// Packaging is "jar" (or empty) or "war".
	Packaging string
	// JUnitPlatform runs tests on the JUnit Platform. Gradle builds then
	// also get the platform launcher, whose version must be managed.
	JUnitPlatform bool
	// Parent is the Maven parent POM, if any. Gradle builds ignore it.
	Parent *Coordinates
	// Kotlin applies when Language is Kotlin.
	Kotlin KotlinSettings

	plugins      []Plugin
	mavenPlugins []MavenPlugin
	properties   []Property
	deps         []Dependency
}

// AddMavenPlugin adds a Maven plugin once, by coordinates.
func (b *Build) AddMavenPlugin(p MavenPlugin) {
	if !slices.ContainsFunc(b.mavenPlugins, func(q MavenPlugin) bool {
		return q.Group == p.Group && q.Artifact == p.Artifact
	}) {
		b.mavenPlugins = append(b.mavenPlugins, p)
	}
}

// MavenPlugins returns the Maven plugins in insertion order.
func (b *Build) MavenPlugins() []MavenPlugin { return slices.Clone(b.mavenPlugins) }

// AddProperty sets a Maven build property; a later value replaces an
// earlier one in place.
func (b *Build) AddProperty(name, value string) {
	for i := range b.properties {
		if b.properties[i].Name == name {
			b.properties[i].Value = value
			return
		}
	}
	b.properties = append(b.properties, Property{Name: name, Value: value})
}

// Properties returns the Maven properties in insertion order.
func (b *Build) Properties() []Property { return slices.Clone(b.properties) }

// AddPlugin adds a Gradle plugin once, by ID.
func (b *Build) AddPlugin(p Plugin) {
	if !slices.ContainsFunc(b.plugins, func(q Plugin) bool { return q.ID == p.ID }) {
		b.plugins = append(b.plugins, p)
	}
}

// Plugins returns the plugins in insertion order.
func (b *Build) Plugins() []Plugin { return slices.Clone(b.plugins) }

// AddDependency adds d, merging duplicates: the same coordinates keep their
// first position and the wider of the two scopes.
func (b *Build) AddDependency(d Dependency) {
	for i, have := range b.deps {
		if have.Group == d.Group && have.Artifact == d.Artifact {
			if d.Scope < have.Scope {
				b.deps[i].Scope = d.Scope
			}
			return
		}
	}
	b.deps = append(b.deps, d)
}

// Dependencies returns the dependencies grouped by scope in scope order,
// keeping insertion order within a scope.
func (b *Build) Dependencies() []Dependency {
	out := slices.Clone(b.deps)
	slices.SortStableFunc(out, func(x, y Dependency) int { return int(x.Scope) - int(y.Scope) })
	return out
}
