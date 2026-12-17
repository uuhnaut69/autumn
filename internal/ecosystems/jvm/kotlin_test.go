package jvm_test

import (
	"testing"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

func kotlinBuild() *jvm.Build {
	b := sampleBuild()
	b.Language = jvm.Kotlin
	b.Kotlin.Version = "2.4.21"
	b.AddKotlinCompilerArg("-Xannotation-default-target=param-property")
	b.AddKotlinCompilerArg("-Xannotation-default-target=param-property")
	b.AddKotlinCompilerPlugin("spring")
	b.Parent = &jvm.Coordinates{Group: "org.example", Artifact: "example-parent", Version: "4.2.0"}
	return b
}

func TestKotlinGradleKotlinDSL(t *testing.T) {
	t.Parallel()

	p := emit(t, jvm.GradleKotlin, kotlinBuild())
	scaffoldtest.AssertContains(t, p.Tree, "build.gradle.kts",
		"plugins {\n\tid(\"org.jetbrains.kotlin.jvm\") version \"2.4.21\"\n\tid(\"org.jetbrains.kotlin.plugin.spring\") version \"2.4.21\"\n\tid(\"org.example.app\")",
		"kotlin {\n\tcompilerOptions {\n\t\tfreeCompilerArgs.addAll(\"-Xannotation-default-target=param-property\")\n\t}\n}",
	)
	scaffoldtest.AssertNotContains(t, p.Tree, "build.gradle.kts", "\tjava\n")
}

func TestKotlinGradleGroovyDSL(t *testing.T) {
	t.Parallel()

	p := emit(t, jvm.GradleGroovy, kotlinBuild())
	scaffoldtest.AssertContains(t, p.Tree, "build.gradle",
		"plugins {\n\tid 'org.jetbrains.kotlin.jvm' version '2.4.21'\n\tid 'org.jetbrains.kotlin.plugin.spring' version '2.4.21'\n",
		"kotlin {\n\tcompilerOptions {\n\t\tfreeCompilerArgs.addAll '-Xannotation-default-target=param-property'\n\t}\n}",
	)
	scaffoldtest.AssertNotContains(t, p.Tree, "build.gradle", "id 'java'")
}

func TestKotlinMaven(t *testing.T) {
	t.Parallel()

	p := emit(t, jvm.Maven, kotlinBuild())
	pom := scaffoldtest.Content(t, p.Tree, "pom.xml")
	for path, want := range map[string]string{
		"project/properties/kotlin.version": "2.4.21",
		"project/build/sourceDirectory":     "${project.basedir}/src/main/kotlin",
		"project/build/testSourceDirectory": "${project.basedir}/src/test/kotlin",
	} {
		if got := scaffoldtest.XMLText(t, pom, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	plugin := "project/build/plugins/plugin"
	if got := scaffoldtest.XMLTexts(t, pom, plugin+"/artifactId"); len(got) != 1 || got[0] != "kotlin-maven-plugin" {
		t.Fatalf("plugins = %q", got)
	}
	for path, want := range map[string]string{
		plugin + "/version":                              "${kotlin.version}",
		plugin + "/configuration/args/arg":               "-Xannotation-default-target=param-property",
		plugin + "/configuration/compilerPlugins/plugin": "spring",
		plugin + "/dependencies/dependency/artifactId":   "kotlin-maven-allopen",
		plugin + "/dependencies/dependency/version":      "${kotlin.version}",
	} {
		if got := scaffoldtest.XMLText(t, pom, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
}

func TestUnknownKotlinCompilerPlugin(t *testing.T) {
	t.Parallel()

	b := kotlinBuild()
	b.AddKotlinCompilerPlugin("nope")
	for _, id := range []jvm.BuildSystemID{jvm.GradleKotlin, jvm.Maven} {
		bs, _ := jvm.BuildSystemFor(id)
		if err := bs.Emit(t.Context(), b, newProject()); err == nil {
			t.Errorf("%s: unknown compiler plugin accepted", id)
		}
	}
}
