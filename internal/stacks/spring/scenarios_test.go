package spring_test

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/facets/gitignore"
	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
	"github.com/uuhnaut69/autumn/internal/stacks/spring"
)

// facets are the facets Spring contributes to, as the app registers them.
func facets() []scaffold.Facet {
	return []scaffold.Facet{gitignore.New(), helpdoc.New()}
}

// generate runs the Spring stack through the engine with the given flags
// on top of name=demo.
func generate(t *testing.T, values map[string]any) *filetree.Tree {
	t.Helper()
	tree, err := generateErr(t, values)
	if err != nil {
		t.Fatalf("Generate(%v): %v", values, err)
	}
	return tree
}

func generateErr(t *testing.T, values map[string]any) (*filetree.Tree, error) {
	t.Helper()
	s, err := spring.New()
	if err != nil {
		t.Fatal(err)
	}
	r, err := scaffold.NewRegistry(s)
	if err != nil {
		t.Fatal(err)
	}
	g, err := scaffold.NewGenerator(r, facets()...)
	if err != nil {
		t.Fatal(err)
	}
	in := map[string]any{"name": "demo"}
	maps.Copy(in, values)
	res, err := g.Generate(t.Context(), scaffold.Request{Stack: "spring", Values: in})
	if err != nil {
		return nil, err
	}
	return res.Project.Tree, nil
}

func TestDefaultProjectSources(t *testing.T) {
	t.Parallel()

	tree := generate(t, nil)
	scaffoldtest.AssertPaths(t, tree, []string{
		"src/main/java/com/example/demo/DemoApplication.java",
		"src/test/java/com/example/demo/DemoApplicationTests.java",
		"src/main/resources/application.properties",
	}, []string{"src/main/resources/application.yaml"})

	scaffoldtest.AssertContains(t, tree, "src/main/java/com/example/demo/DemoApplication.java",
		"package com.example.demo;\n",
		"@SpringBootApplication\npublic class DemoApplication {",
		"SpringApplication.run(DemoApplication.class, args);",
	)
	scaffoldtest.AssertContains(t, tree, "src/test/java/com/example/demo/DemoApplicationTests.java",
		"package com.example.demo;\n",
		"@SpringBootTest\nclass DemoApplicationTests {",
		"void contextLoads() {",
	)
	if got := scaffoldtest.Content(t, tree, "src/main/resources/application.properties"); got != "spring.application.name=demo\n" {
		t.Errorf("application.properties = %q", got)
	}
}

func TestCustomCoordinatesShapeTheSources(t *testing.T) {
	t.Parallel()

	tree := generate(t, map[string]any{"name": "my-service", "group": "org.acme", "package": "org.acme.svc"})
	scaffoldtest.AssertPaths(t, tree, []string{
		"src/main/java/org/acme/svc/MyServiceApplication.java",
		"src/test/java/org/acme/svc/MyServiceApplicationTests.java",
	}, nil)
	scaffoldtest.AssertContains(t, tree, "src/main/java/org/acme/svc/MyServiceApplication.java", "package org.acme.svc;")
	scaffoldtest.AssertContains(t, tree, "src/main/resources/application.properties", "spring.application.name=my-service\n")
}

func TestApplicationNameIsEscapedForProperties(t *testing.T) {
	t.Parallel()

	tree := generate(t, map[string]any{"name": "Demo App: v2", "artifact": "demo"})
	scaffoldtest.AssertContains(t, tree, "src/main/resources/application.properties", "spring.application.name=Demo App: v2\n")
	scaffoldtest.AssertPaths(t, tree, []string{"src/main/java/com/example/demo/DemoAppV2Application.java"}, nil)
}

func TestDefaultProjectBuild(t *testing.T) {
	t.Parallel()

	tree := generate(t, nil)
	scaffoldtest.AssertPaths(t, tree, []string{
		"build.gradle.kts",
		"settings.gradle.kts",
		"gradlew",
		"gradlew.bat",
		"gradle/wrapper/gradle-wrapper.jar",
		"gradle/wrapper/gradle-wrapper.properties",
	}, []string{"pom.xml", "build.gradle"})
	scaffoldtest.AssertContains(t, tree, "build.gradle.kts",
		`id("org.springframework.boot") version "4.2.0"`,
		`id("io.spring.dependency-management") version "1.1.7"`,
		`group = "com.example"`,
		`version = "0.0.1-SNAPSHOT"`,
		`description = "Demo project for Spring Boot"`,
		"JavaLanguageVersion.of(25)",
		`implementation("org.springframework.boot:spring-boot-starter")`,
		`testImplementation("org.springframework.boot:spring-boot-starter-test")`,
		`testRuntimeOnly("org.junit.platform:junit-platform-launcher")`,
		"useJUnitPlatform()",
	)
	scaffoldtest.AssertContains(t, tree, "settings.gradle.kts", `rootProject.name = "demo"`)
}

func TestJavaVersionSetsTheToolchain(t *testing.T) {
	t.Parallel()

	tree := generate(t, map[string]any{"java-version": "21"})
	scaffoldtest.AssertContains(t, tree, "build.gradle.kts", "JavaLanguageVersion.of(21)")
}

func TestDefaultProjectIgnoreFiles(t *testing.T) {
	t.Parallel()

	tree := generate(t, nil)
	scaffoldtest.AssertContains(t, tree, ".gitignore",
		"### Gradle ###\n", "!gradle/wrapper/gradle-wrapper.jar\n",
		"### IntelliJ IDEA ###\n", "### VS Code ###\n",
	)
	scaffoldtest.AssertContains(t, tree, ".gitattributes",
		"/gradlew text eol=lf\n", "*.bat text eol=crlf\n", "*.jar binary\n",
	)
}

func TestDefaultProjectHelp(t *testing.T) {
	t.Parallel()

	tree := generate(t, nil)
	scaffoldtest.AssertContains(t, tree, "HELP.md",
		"# demo\n",
		"## Reference documentation\n",
		"- [Spring Boot 4.2.0 reference](https://docs.spring.io/spring-boot/4.2.0/index.html)\n",
		"- [Spring Boot Gradle plugin](https://docs.spring.io/spring-boot/4.2.0/gradle-plugin/index.html)\n",
		"- [Create an OCI image](https://docs.spring.io/spring-boot/4.2.0/gradle-plugin/packaging-oci-image.html)\n",
		"- [Gradle user guide](https://docs.gradle.org/",
	)
}

func TestGradleGroovyProject(t *testing.T) {
	t.Parallel()

	tree := generate(t, map[string]any{"build": "gradle-groovy"})
	scaffoldtest.AssertPaths(t, tree,
		[]string{"build.gradle", "settings.gradle", "gradlew", "gradle/wrapper/gradle-wrapper.jar", ".gitattributes"},
		[]string{"build.gradle.kts", "settings.gradle.kts", "pom.xml"})
	scaffoldtest.AssertContains(t, tree, "build.gradle",
		"id 'org.springframework.boot' version '4.2.0'",
		"id 'io.spring.dependency-management' version '1.1.7'",
		"JavaLanguageVersion.of(25)",
		"implementation 'org.springframework.boot:spring-boot-starter'",
		"testImplementation 'org.springframework.boot:spring-boot-starter-test'",
	)
	scaffoldtest.AssertContains(t, tree, "settings.gradle", "rootProject.name = 'demo'")
	scaffoldtest.AssertContains(t, tree, "HELP.md", "gradle-plugin/index.html")
}

func TestMavenProject(t *testing.T) {
	t.Parallel()

	tree := generate(t, map[string]any{"build": "maven", "java-version": "21"})
	scaffoldtest.AssertPaths(t, tree,
		[]string{"pom.xml", "mvnw", "mvnw.cmd", ".mvn/wrapper/maven-wrapper.properties"},
		[]string{"build.gradle.kts", "build.gradle", "gradlew", "settings.gradle.kts"})

	pom := scaffoldtest.Content(t, tree, "pom.xml")
	for path, want := range map[string]string{
		"project/parent/groupId":                  "org.springframework.boot",
		"project/parent/artifactId":               "spring-boot-starter-parent",
		"project/parent/version":                  "4.2.0",
		"project/artifactId":                      "demo",
		"project/description":                     "Demo project for Spring Boot",
		"project/properties/java.version":         "21",
		"project/build/plugins/plugin/groupId":    "org.springframework.boot",
		"project/build/plugins/plugin/artifactId": "spring-boot-maven-plugin",
	} {
		if got := scaffoldtest.XMLText(t, pom, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	deps := scaffoldtest.XMLTexts(t, pom, "project/dependencies/dependency/artifactId")
	if !slices.Equal(deps, []string{"spring-boot-starter", "spring-boot-starter-test"}) {
		t.Errorf("dependencies = %q", deps)
	}
	if scopes := scaffoldtest.XMLTexts(t, pom, "project/dependencies/dependency/scope"); !slices.Equal(scopes, []string{"test"}) {
		t.Errorf("scopes = %q", scopes)
	}

	scaffoldtest.AssertContains(t, tree, ".gitignore", "### Maven ###\n")
	scaffoldtest.AssertContains(t, tree, "HELP.md",
		"maven-plugin/index.html",
		"## Maven parent overrides\n",
		"spring-boot-starter-parent",
	)
	scaffoldtest.AssertNotContains(t, tree, "HELP.md", "gradle-plugin")
}

func TestGradleProjectsHaveNoMavenParentNote(t *testing.T) {
	t.Parallel()

	scaffoldtest.AssertNotContains(t, generate(t, nil), "HELP.md", "Maven parent")
}

func TestKotlinSources(t *testing.T) {
	t.Parallel()

	tree := generate(t, map[string]any{"language": "kotlin"})
	scaffoldtest.AssertPaths(t, tree, []string{
		"src/main/kotlin/com/example/demo/DemoApplication.kt",
		"src/test/kotlin/com/example/demo/DemoApplicationTests.kt",
		"src/main/resources/application.properties",
	}, []string{"src/main/java/", "src/test/java/"})
	scaffoldtest.AssertContains(t, tree, "src/main/kotlin/com/example/demo/DemoApplication.kt",
		"package com.example.demo\n",
		"@SpringBootApplication\nclass DemoApplication\n",
		"runApplication<DemoApplication>(*args)",
	)
	scaffoldtest.AssertContains(t, tree, "src/test/kotlin/com/example/demo/DemoApplicationTests.kt",
		"@SpringBootTest\nclass DemoApplicationTests {", "fun contextLoads() {")
}

func TestKotlinBuildConfiguration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		build, file string
		want        []string
	}{
		{"gradle-kotlin", "build.gradle.kts", []string{
			`id("org.jetbrains.kotlin.jvm") version "2.4.21"`,
			`id("org.jetbrains.kotlin.plugin.spring") version "2.4.21"`,
			`implementation("org.jetbrains.kotlin:kotlin-reflect")`,
			`freeCompilerArgs.addAll("-Xannotation-default-target=param-property")`,
		}},
		{"gradle-groovy", "build.gradle", []string{
			"id 'org.jetbrains.kotlin.jvm' version '2.4.21'",
			"id 'org.jetbrains.kotlin.plugin.spring' version '2.4.21'",
			"implementation 'org.jetbrains.kotlin:kotlin-reflect'",
			"freeCompilerArgs.addAll '-Xannotation-default-target=param-property'",
		}},
		{"maven", "pom.xml", []string{
			"<kotlin.version>2.4.21</kotlin.version>",
			"<artifactId>kotlin-reflect</artifactId>",
			"<artifactId>kotlin-stdlib</artifactId>",
			"<artifactId>kotlin-maven-plugin</artifactId>",
			"<plugin>spring</plugin>",
			"<arg>-Xannotation-default-target=param-property</arg>",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.build, func(t *testing.T) {
			t.Parallel()
			tree := generate(t, map[string]any{"language": "kotlin", "build": tt.build})
			scaffoldtest.AssertContains(t, tree, tt.file, tt.want...)
			scaffoldtest.AssertPaths(t, tree, []string{"src/main/kotlin/com/example/demo/DemoApplication.kt"}, nil)
		})
	}
}

func TestJavaProjectsHaveNoKotlin(t *testing.T) {
	t.Parallel()

	for _, build := range []string{"gradle-kotlin", "maven"} {
		file := map[string]string{"gradle-kotlin": "build.gradle.kts", "maven": "pom.xml"}[build]
		scaffoldtest.AssertNotContains(t, generate(t, map[string]any{"build": build}), file, "kotlin-reflect", "org.jetbrains.kotlin")
	}
}

func TestKotlinCannotTargetUnsupportedJavaVersions(t *testing.T) {
	t.Parallel()

	_, err := generateErr(t, map[string]any{"language": "kotlin", "java-version": "27"})
	verr, ok := errors.AsType[*option.ValidationError](err)
	if !ok || len(verr.Problems) != 1 || verr.Problems[0].Option != "language, java-version" ||
		!strings.Contains(verr.Problems[0].Message, "Kotlin 2.4.21 cannot target Java 27") {
		t.Fatalf("error = %v", err)
	}
	// Java 27 stays available for Java projects.
	generate(t, map[string]any{"java-version": "27"})
}

func TestWarPackaging(t *testing.T) {
	t.Parallel()

	for _, lang := range []string{"java", "kotlin"} {
		for _, build := range []string{"gradle-kotlin", "gradle-groovy", "maven"} {
			t.Run(build+"-"+lang, func(t *testing.T) {
				t.Parallel()
				src, ext := lang, map[string]string{"java": ".java", "kotlin": ".kt"}[lang]
				initializer := "src/main/" + src + "/com/example/demo/ServletInitializer" + ext

				war := generate(t, map[string]any{"packaging": "war", "build": build, "language": lang})
				scaffoldtest.AssertPaths(t, war, []string{initializer}, nil)
				scaffoldtest.AssertContains(t, war, initializer,
					"package com.example.demo",
					"SpringBootServletInitializer",
					"application.sources(DemoApplication",
				)
				file, want := buildFileExpectations(build)
				scaffoldtest.AssertContains(t, war, file, want...)

				jar := generate(t, map[string]any{"build": build, "language": lang})
				scaffoldtest.AssertPaths(t, jar, nil, []string{initializer})
				scaffoldtest.AssertNotContains(t, jar, file, "tomcat-runtime", "spring-boot-starter-webmvc")
			})
		}
	}
}

// buildFileExpectations returns the build file of a build system and what a
// war build must contain in it.
func buildFileExpectations(build string) (file string, want []string) {
	switch build {
	case "gradle-kotlin":
		return "build.gradle.kts", []string{
			"\twar\n",
			`implementation("org.springframework.boot:spring-boot-starter-webmvc")`,
			`providedRuntime("org.springframework.boot:spring-boot-starter-tomcat-runtime")`,
		}
	case "gradle-groovy":
		return "build.gradle", []string{
			"\tid 'war'\n",
			"implementation 'org.springframework.boot:spring-boot-starter-webmvc'",
			"providedRuntime 'org.springframework.boot:spring-boot-starter-tomcat-runtime'",
		}
	default:
		return "pom.xml", []string{
			"<packaging>war</packaging>",
			"<artifactId>spring-boot-starter-webmvc</artifactId>",
			"<artifactId>spring-boot-starter-tomcat-runtime</artifactId>\n\t\t\t<scope>provided</scope>",
		}
	}
}

func TestYAMLConfig(t *testing.T) {
	t.Parallel()

	tree := generate(t, map[string]any{"config-format": "yaml", "name": "my: app", "artifact": "app"})
	scaffoldtest.AssertPaths(t, tree,
		[]string{"src/main/resources/application.yaml"},
		[]string{"src/main/resources/application.properties"})
	doc := scaffoldtest.Content(t, tree, "src/main/resources/application.yaml")
	if got := scaffoldtest.YAMLValue(t, doc, "spring.application.name"); got != "my: app" {
		t.Errorf("spring.application.name = %q", got)
	}
}
