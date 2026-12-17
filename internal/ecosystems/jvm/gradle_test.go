package jvm_test

import (
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/facets/gitignore"
	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

func sampleBuild() *jvm.Build {
	b := &jvm.Build{
		Group:         "com.acme",
		Artifact:      "demo-app",
		Version:       "1.0.0",
		Description:   `Say "hi" for $5`,
		JavaVersion:   "21",
		Language:      jvm.Java,
		JUnitPlatform: true,
	}
	b.AddPlugin(jvm.Plugin{ID: "org.example.app", Version: "4.2.0"})
	b.AddPlugin(jvm.Plugin{ID: "org.example.deps", Version: "1.1.7"})
	b.AddDependency(jvm.Dependency{Group: "org.example", Artifact: "core", Scope: jvm.Compile})
	b.AddDependency(jvm.Dependency{Group: "org.example", Artifact: "pinned", Version: "2.0", Scope: jvm.Runtime})
	b.AddDependency(jvm.Dependency{Group: "org.example", Artifact: "core-test", Scope: jvm.Test})
	return b
}

func newProject() *scaffold.Project { return scaffold.NewProject("demo") }

func emit(t *testing.T, id jvm.BuildSystemID, b *jvm.Build) *scaffold.Project {
	t.Helper()
	bs, err := jvm.BuildSystemFor(id)
	if err != nil {
		t.Fatal(err)
	}
	p := scaffold.NewProject("demo")
	if err := bs.Emit(t.Context(), b, p); err != nil {
		t.Fatalf("Emit: %v", err)
	}
	return p
}

func TestGradleKotlinBuildFile(t *testing.T) {
	t.Parallel()

	p := emit(t, jvm.GradleKotlin, sampleBuild())
	scaffoldtest.AssertContains(t, p.Tree, "build.gradle.kts",
		"plugins {\n\tjava\n\tid(\"org.example.app\") version \"4.2.0\"\n\tid(\"org.example.deps\") version \"1.1.7\"\n}",
		"group = \"com.acme\"\nversion = \"1.0.0\"\ndescription = \"Say \\\"hi\\\" for \\$5\"",
		"languageVersion = JavaLanguageVersion.of(21)",
		"repositories {\n\tmavenCentral()\n}",
		"\timplementation(\"org.example:core\")\n",
		"\truntimeOnly(\"org.example:pinned:2.0\")\n",
		"\ttestImplementation(\"org.example:core-test\")\n",
		"\ttestRuntimeOnly(\"org.junit.platform:junit-platform-launcher\")\n",
		"tasks.withType<Test> {\n\tuseJUnitPlatform()\n}",
	)
	scaffoldtest.AssertContains(t, p.Tree, "settings.gradle.kts", "rootProject.name = \"demo-app\"\n")

	// Dependencies appear in scope order.
	content := scaffoldtest.Content(t, p.Tree, "build.gradle.kts")
	if strings.Index(content, "implementation(") > strings.Index(content, "runtimeOnly(") {
		t.Error("compile dependencies must precede runtime ones")
	}
}

func TestGradleKotlinWithoutJUnitOrDescription(t *testing.T) {
	t.Parallel()

	b := sampleBuild()
	b.JUnitPlatform = false
	b.Description = ""
	p := emit(t, jvm.GradleKotlin, b)
	scaffoldtest.AssertNotContains(t, p.Tree, "build.gradle.kts", "useJUnitPlatform", "junit-platform-launcher", "description =")
}

func TestGradleWrapperIsEmitted(t *testing.T) {
	t.Parallel()

	p := emit(t, jvm.GradleKotlin, sampleBuild())
	scaffoldtest.AssertPaths(t, p.Tree, []string{
		"gradlew", "gradlew.bat", "gradle/wrapper/gradle-wrapper.jar", "gradle/wrapper/gradle-wrapper.properties",
	}, nil)

	gradlew, _ := p.Tree.File("gradlew")
	if gradlew.Mode != 0o755 || !gradlew.Verbatim {
		t.Errorf("gradlew mode %v verbatim %v", gradlew.Mode, gradlew.Verbatim)
	}
	jar, _ := p.Tree.File("gradle/wrapper/gradle-wrapper.jar")
	if !jar.Verbatim || len(jar.Content) < 1000 || string(jar.Content[:2]) != "PK" {
		t.Errorf("gradle-wrapper.jar is not the byte-exact jar (%d bytes)", len(jar.Content))
	}
	scaffoldtest.AssertContains(t, p.Tree, "gradle/wrapper/gradle-wrapper.properties",
		"distributionUrl=https\\://services.gradle.org/distributions/gradle-"+jvm.GradleVersion+"-bin.zip\n")
}

func TestBuildSystemForUnknown(t *testing.T) {
	t.Parallel()

	if _, err := jvm.BuildSystemFor("ant"); err == nil {
		t.Error("unknown build system accepted")
	}
}

func TestGradleContributesIgnoreRulesAndAttributes(t *testing.T) {
	t.Parallel()

	p := emit(t, jvm.GradleKotlin, sampleBuild())
	if err := gitignore.New().Render(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	scaffoldtest.AssertContains(t, p.Tree, ".gitignore",
		"### Gradle ###\n.gradle\nbuild/\n!gradle/wrapper/gradle-wrapper.jar\n",
		"### IntelliJ IDEA ###",
	)
	if got := scaffoldtest.Content(t, p.Tree, ".gitattributes"); got != "/gradlew text eol=lf\n*.bat text eol=crlf\n*.jar binary\n" {
		t.Errorf(".gitattributes = %q", got)
	}
}

func TestGradleLinksItsUserGuide(t *testing.T) {
	t.Parallel()

	p := emit(t, jvm.GradleKotlin, sampleBuild())
	if err := helpdoc.New().Render(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	scaffoldtest.AssertContains(t, p.Tree, "HELP.md",
		"[Gradle user guide](https://docs.gradle.org/"+jvm.GradleVersion+"/userguide/userguide.html)")
}

func TestGradleGroovyBuildFile(t *testing.T) {
	t.Parallel()

	p := emit(t, jvm.GradleGroovy, sampleBuild())
	scaffoldtest.AssertContains(t, p.Tree, "build.gradle",
		"plugins {\n\tid 'java'\n\tid 'org.example.app' version '4.2.0'\n\tid 'org.example.deps' version '1.1.7'\n}",
		"group = 'com.acme'\nversion = '1.0.0'\ndescription = 'Say \"hi\" for $5'",
		"languageVersion = JavaLanguageVersion.of(21)",
		"repositories {\n\tmavenCentral()\n}",
		"\timplementation 'org.example:core'\n",
		"\truntimeOnly 'org.example:pinned:2.0'\n",
		"\ttestImplementation 'org.example:core-test'\n",
		"\ttestRuntimeOnly 'org.junit.platform:junit-platform-launcher'\n",
		"tasks.named('test') {\n\tuseJUnitPlatform()\n}",
	)
	scaffoldtest.AssertContains(t, p.Tree, "settings.gradle", "rootProject.name = 'demo-app'\n")
	scaffoldtest.AssertPaths(t, p.Tree, []string{"gradlew", "gradle/wrapper/gradle-wrapper.jar", ".gitattributes"},
		[]string{"build.gradle.kts", "settings.gradle.kts"})
}

func TestGroovyStringEscaping(t *testing.T) {
	t.Parallel()

	b := sampleBuild()
	b.Description = "it's a \\ test\nwith ${x}"
	p := emit(t, jvm.GradleGroovy, b)
	scaffoldtest.AssertContains(t, p.Tree, "build.gradle", `description = 'it\'s a \\ test\nwith ${x}'`)
}
