package jvm_test

import (
	"slices"
	"testing"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

func coords(deps []jvm.Dependency) []string {
	out := make([]string, len(deps))
	for i, d := range deps {
		out[i] = d.Scope.String() + " " + d.Group + ":" + d.Artifact
	}
	return out
}

func TestDependenciesAreGroupedByScopeInInsertionOrder(t *testing.T) {
	t.Parallel()

	b := &jvm.Build{}
	b.AddDependency(jvm.Dependency{Group: "t", Artifact: "test-a", Scope: jvm.Test})
	b.AddDependency(jvm.Dependency{Group: "c", Artifact: "b", Scope: jvm.Compile})
	b.AddDependency(jvm.Dependency{Group: "r", Artifact: "driver", Scope: jvm.Runtime})
	b.AddDependency(jvm.Dependency{Group: "c", Artifact: "a", Scope: jvm.Compile})
	b.AddDependency(jvm.Dependency{Group: "p", Artifact: "proc", Scope: jvm.AnnotationProcessor})
	b.AddDependency(jvm.Dependency{Group: "d", Artifact: "dev", Scope: jvm.DevelopmentOnly})
	b.AddDependency(jvm.Dependency{Group: "o", Artifact: "only", Scope: jvm.CompileOnly})
	b.AddDependency(jvm.Dependency{Group: "w", Artifact: "tomcat", Scope: jvm.ProvidedRuntime})
	b.AddDependency(jvm.Dependency{Group: "t", Artifact: "launcher", Scope: jvm.TestRuntime})

	want := []string{
		"compile c:b",
		"compile c:a",
		"compile-only o:only",
		"development-only d:dev",
		"runtime r:driver",
		"annotation-processor p:proc",
		"provided-runtime w:tomcat",
		"test t:test-a",
		"test-runtime t:launcher",
	}
	if got := coords(b.Dependencies()); !slices.Equal(got, want) {
		t.Errorf("Dependencies() =\n%q\nwant\n%q", got, want)
	}
}

func TestDuplicateDependenciesMerge(t *testing.T) {
	t.Parallel()

	b := &jvm.Build{}
	b.AddDependency(jvm.Dependency{Group: "g", Artifact: "a", Scope: jvm.Test})
	b.AddDependency(jvm.Dependency{Group: "g", Artifact: "a", Scope: jvm.Test})
	b.AddDependency(jvm.Dependency{Group: "g", Artifact: "b", Scope: jvm.Runtime})
	b.AddDependency(jvm.Dependency{Group: "g", Artifact: "a", Scope: jvm.Compile}) // wider scope wins
	b.AddDependency(jvm.Dependency{Group: "g", Artifact: "b", Scope: jvm.Test})    // narrower scope ignored

	want := []string{"compile g:a", "runtime g:b"}
	if got := coords(b.Dependencies()); !slices.Equal(got, want) {
		t.Errorf("Dependencies() = %q, want %q", got, want)
	}
}

func TestPluginsMergeByID(t *testing.T) {
	t.Parallel()

	b := &jvm.Build{}
	b.AddPlugin(jvm.Plugin{ID: "java"})
	b.AddPlugin(jvm.Plugin{ID: "org.example.x", Version: "1.0"})
	b.AddPlugin(jvm.Plugin{ID: "java"})
	if len(b.Plugins()) != 2 {
		t.Errorf("Plugins() = %v", b.Plugins())
	}
}

func TestScopeStrings(t *testing.T) {
	t.Parallel()

	if got := jvm.Scope(99).String(); got != "Scope(99)" {
		t.Errorf("String() = %q", got)
	}
}

func TestWarPackaging(t *testing.T) {
	t.Parallel()

	b := sampleBuild()
	b.Packaging = "war"
	scaffoldtest.AssertContains(t, emit(t, jvm.GradleKotlin, b).Tree, "build.gradle.kts", "plugins {\n\tjava\n\twar\n")
	scaffoldtest.AssertContains(t, emit(t, jvm.GradleGroovy, b).Tree, "build.gradle", "plugins {\n\tid 'java'\n\tid 'war'\n")
	pom := scaffoldtest.Content(t, emit(t, jvm.Maven, b).Tree, "pom.xml")
	if got := scaffoldtest.XMLText(t, pom, "project/packaging"); got != "war" {
		t.Errorf("packaging = %q", got)
	}

	jar := sampleBuild()
	scaffoldtest.AssertNotContains(t, emit(t, jvm.GradleKotlin, jar).Tree, "build.gradle.kts", "\twar\n")
	scaffoldtest.AssertNotContains(t, emit(t, jvm.Maven, jar).Tree, "pom.xml", "<packaging>")
}

func TestParseScope(t *testing.T) {
	t.Parallel()

	for s := jvm.Compile; s <= jvm.TestRuntime; s++ {
		got, err := jvm.ParseScope(s.String())
		if err != nil || got != s {
			t.Errorf("ParseScope(%q) = %v, %v", s.String(), got, err)
		}
	}
	if got, err := jvm.ParseScope(""); err != nil || got != jvm.Compile {
		t.Errorf("ParseScope(\"\") = %v, %v; want compile", got, err)
	}
	if _, err := jvm.ParseScope("Scope(99)"); err == nil {
		t.Error("ParseScope accepted an unknown scope")
	}
}
