package jvm_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/facets/gitignore"
	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

func mavenBuild() *jvm.Build {
	b := &jvm.Build{
		Group:         "com.acme",
		Artifact:      "demo-app",
		Version:       "1.0.0",
		Name:          "Demo & Co",
		Description:   `Say "hi" <now>`,
		JavaVersion:   "21",
		Language:      jvm.Java,
		JUnitPlatform: true,
		Parent:        &jvm.Coordinates{Group: "org.example", Artifact: "example-parent", Version: "4.2.0"},
	}
	b.AddProperty("java.version", "21")
	b.AddMavenPlugin(jvm.MavenPlugin{Group: "org.example", Artifact: "example-maven-plugin"})
	for _, d := range []jvm.Dependency{
		{Group: "g", Artifact: "compile", Scope: jvm.Compile},
		{Group: "g", Artifact: "compile-only", Scope: jvm.CompileOnly},
		{Group: "g", Artifact: "dev-only", Scope: jvm.DevelopmentOnly},
		{Group: "g", Artifact: "runtime", Scope: jvm.Runtime, Version: "2.0"},
		{Group: "g", Artifact: "processor", Scope: jvm.AnnotationProcessor},
		{Group: "g", Artifact: "provided", Scope: jvm.ProvidedRuntime},
		{Group: "g", Artifact: "test", Scope: jvm.Test},
		{Group: "g", Artifact: "test-runtime", Scope: jvm.TestRuntime},
	} {
		b.AddDependency(d)
	}
	return b
}

func TestMavenPOM(t *testing.T) {
	t.Parallel()

	p := emit(t, jvm.Maven, mavenBuild())
	pom := scaffoldtest.Content(t, p.Tree, "pom.xml")

	for path, want := range map[string]string{
		"project/modelVersion":            "4.0.0",
		"project/parent/groupId":          "org.example",
		"project/parent/artifactId":       "example-parent",
		"project/parent/version":          "4.2.0",
		"project/groupId":                 "com.acme",
		"project/artifactId":              "demo-app",
		"project/version":                 "1.0.0",
		"project/name":                    "Demo & Co",
		"project/description":             `Say "hi" <now>`,
		"project/properties/java.version": "21",
	} {
		if got := scaffoldtest.XMLText(t, pom, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}

	artifacts := scaffoldtest.XMLTexts(t, pom, "project/dependencies/dependency/artifactId")
	// Annotation processors are not dependencies in Maven: see
	// TestMavenAnnotationProcessors.
	wantOrder := []string{"compile", "compile-only", "dev-only", "runtime", "provided", "test", "test-runtime"}
	if !slices.Equal(artifacts, wantOrder) {
		t.Fatalf("dependencies = %q, want %q", artifacts, wantOrder)
	}

	// Each dependency's scope, optional flag and version, in order.
	type mapping struct{ scope, optional, version string }
	want := []mapping{
		{"", "", ""},
		{"", "true", ""},
		{"runtime", "true", ""},
		{"runtime", "", "2.0"},
		{"provided", "", ""},
		{"test", "", ""},
		{"test", "", ""},
	}
	deps := dependencyBlocks(t, pom)
	for i, w := range want {
		got := mapping{deps[i]["scope"], deps[i]["optional"], deps[i]["version"]}
		if got != w {
			t.Errorf("%s: got %+v, want %+v", wantOrder[i], got, w)
		}
	}

	// A parent's metadata must not leak into the project.
	scaffoldtest.AssertContains(t, p.Tree, "pom.xml", "<relativePath/>", "<licenses>\n\t\t<license/>\n\t</licenses>", "<developers>\n\t\t<developer/>\n\t</developers>")
}

// dependencyBlocks returns each dependency's scope, optional and version
// elements, in order. Absent elements map to "".
func dependencyBlocks(t *testing.T, pom string) []map[string]string {
	t.Helper()
	var out []map[string]string
	for rest := pom; ; {
		start := strings.Index(rest, "<dependency>")
		if start < 0 {
			return out
		}
		end := start + strings.Index(rest[start:], "</dependency>") + len("</dependency>")
		m := map[string]string{}
		for _, f := range []string{"scope", "optional", "version"} {
			if v := scaffoldtest.XMLTexts(t, rest[start:end], "dependency/"+f); len(v) == 1 {
				m[f] = v[0]
			}
		}
		out = append(out, m)
		rest = rest[end:]
	}
}

func TestMavenAnnotationProcessors(t *testing.T) {
	t.Parallel()

	b := mavenBuild()
	b.AddDependency(jvm.Dependency{Group: "g", Artifact: "versioned-processor", Version: "1.2", Scope: jvm.AnnotationProcessor})
	pom := scaffoldtest.Content(t, emit(t, jvm.Maven, b).Tree, "pom.xml")

	plugins := scaffoldtest.XMLTexts(t, pom, "project/build/plugins/plugin/artifactId")
	if !slices.Equal(plugins, []string{"example-maven-plugin", "maven-compiler-plugin"}) {
		t.Fatalf("plugins = %q", plugins)
	}
	// Since JDK 23 javac no longer discovers processors on the class path,
	// so they are declared explicitly, for main compilation only.
	exec := "project/build/plugins/plugin/executions/execution"
	for path, want := range map[string]string{
		exec + "/id":         "default-compile",
		exec + "/goals/goal": "compile",
	} {
		if got := scaffoldtest.XMLText(t, pom, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	paths := exec + "/configuration/annotationProcessorPaths/path"
	if got := scaffoldtest.XMLTexts(t, pom, paths+"/artifactId"); !slices.Equal(got, []string{"processor", "versioned-processor"}) {
		t.Errorf("processor paths = %q", got)
	}
	if got := scaffoldtest.XMLTexts(t, pom, paths+"/version"); !slices.Equal(got, []string{"1.2"}) {
		t.Errorf("processor versions = %q", got)
	}
}

func TestMavenWithoutAnnotationProcessors(t *testing.T) {
	t.Parallel()

	b := sampleBuild()
	scaffoldtest.AssertNotContains(t, emit(t, jvm.Maven, b).Tree, "pom.xml", "maven-compiler-plugin", "annotationProcessorPaths")
}

func TestMavenWithoutParentOrDescription(t *testing.T) {
	t.Parallel()

	b := mavenBuild()
	b.Parent = nil
	b.Description = ""
	p := emit(t, jvm.Maven, b)
	scaffoldtest.AssertNotContains(t, p.Tree, "pom.xml", "<parent>", "<description>", "<licenses>")
}

func TestMavenWrapperAndIgnoreRules(t *testing.T) {
	t.Parallel()

	p := emit(t, jvm.Maven, mavenBuild())
	scaffoldtest.AssertPaths(t, p.Tree,
		[]string{"pom.xml", "mvnw", "mvnw.cmd", ".mvn/wrapper/maven-wrapper.properties", ".gitattributes"},
		[]string{"gradlew", "build.gradle.kts", "build.gradle"})
	mvnw, _ := p.Tree.File("mvnw")
	if mvnw.Mode != 0o755 || !mvnw.Verbatim {
		t.Errorf("mvnw mode %v verbatim %v", mvnw.Mode, mvnw.Verbatim)
	}
	scaffoldtest.AssertContains(t, p.Tree, ".mvn/wrapper/maven-wrapper.properties",
		"wrapperVersion="+jvm.MavenWrapperVersion+"\n",
		"distributionType=only-script\n",
		"apache-maven-"+jvm.MavenVersion+"-bin.zip\n",
	)
	if got := scaffoldtest.Content(t, p.Tree, ".gitattributes"); got != "/mvnw text eol=lf\n*.cmd text eol=crlf\n" {
		t.Errorf(".gitattributes = %q", got)
	}

	if err := gitignore.New().Render(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	if err := helpdoc.New().Render(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	scaffoldtest.AssertContains(t, p.Tree, ".gitignore", "### Maven ###\ntarget/\n!.mvn/wrapper/maven-wrapper.jar\n")
	scaffoldtest.AssertContains(t, p.Tree, "HELP.md", "[Maven guides](https://maven.apache.org/guides/index.html)")
}
