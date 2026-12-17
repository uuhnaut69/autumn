package spring_test

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/facets/compose"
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
	return []scaffold.Facet{compose.New(), gitignore.New(), helpdoc.New()}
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

// artifactWant is one build dependency a scenario expects.
type artifactWant struct {
	group, artifact string
	scope           jvm.Scope
}

// dependencyArtifacts are the build dependencies each catalog entry adds,
// per language.
var dependencyArtifacts = map[string]map[string][]artifactWant{
	"web": {
		"java": {
			{"org.springframework.boot", "spring-boot-starter-webmvc", jvm.Compile},
			{"org.springframework.boot", "spring-boot-starter-webmvc-test", jvm.Test},
		},
		"kotlin": {
			{"org.springframework.boot", "spring-boot-starter-webmvc", jvm.Compile},
			{"tools.jackson.module", "jackson-module-kotlin", jvm.Compile},
			{"org.springframework.boot", "spring-boot-starter-webmvc-test", jvm.Test},
		},
	},
	"webflux": {
		"java": {
			{"org.springframework.boot", "spring-boot-starter-webflux", jvm.Compile},
			{"org.springframework.boot", "spring-boot-starter-webflux-test", jvm.Test},
		},
		"kotlin": {
			{"org.springframework.boot", "spring-boot-starter-webflux", jvm.Compile},
			{"tools.jackson.module", "jackson-module-kotlin", jvm.Compile},
			{"io.projectreactor.kotlin", "reactor-kotlin-extensions", jvm.Compile},
			{"org.jetbrains.kotlinx", "kotlinx-coroutines-reactor", jvm.Compile},
			{"org.springframework.boot", "spring-boot-starter-webflux-test", jvm.Test},
			{"org.jetbrains.kotlinx", "kotlinx-coroutines-test", jvm.Test},
		},
	},
	"validation": {
		"java": {
			{"org.springframework.boot", "spring-boot-starter-validation", jvm.Compile},
			{"org.springframework.boot", "spring-boot-starter-validation-test", jvm.Test},
		},
	},
	"actuator": {
		"java": {
			{"org.springframework.boot", "spring-boot-starter-actuator", jvm.Compile},
			{"org.springframework.boot", "spring-boot-starter-actuator-test", jvm.Test},
		},
	},
	"devtools": {
		"java": {{"org.springframework.boot", "spring-boot-devtools", jvm.DevelopmentOnly}},
	},
	"thymeleaf": {"java": {
		{"org.springframework.boot", "spring-boot-starter-thymeleaf", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-thymeleaf-test", jvm.Test},
	}},
	"security": {"java": {
		{"org.springframework.boot", "spring-boot-starter-security", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-security-test", jvm.Test},
	}},
	"oauth2-client": {"java": {
		{"org.springframework.boot", "spring-boot-starter-security-oauth2-client", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-security-oauth2-client-test", jvm.Test},
	}},
	"oauth2-resource-server": {"java": {
		{"org.springframework.boot", "spring-boot-starter-security-oauth2-resource-server", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-security-oauth2-resource-server-test", jvm.Test},
	}},
	"jdbc": {"java": {
		{"org.springframework.boot", "spring-boot-starter-jdbc", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-jdbc-test", jvm.Test},
	}},
	"data-jdbc": {"java": {
		{"org.springframework.boot", "spring-boot-starter-data-jdbc", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-data-jdbc-test", jvm.Test},
	}},
	"data-jpa": {"java": {
		{"org.springframework.boot", "spring-boot-starter-data-jpa", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-data-jpa-test", jvm.Test},
	}},
	"flyway": {"java": {
		{"org.springframework.boot", "spring-boot-starter-flyway", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-flyway-test", jvm.Test},
	}},
	"liquibase": {"java": {
		{"org.springframework.boot", "spring-boot-starter-liquibase", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-liquibase-test", jvm.Test},
	}},
	"h2": {"java": {
		{"org.springframework.boot", "spring-boot-h2console", jvm.Compile},
		{"com.h2database", "h2", jvm.Runtime},
	}},
	"cache": {"java": {
		{"org.springframework.boot", "spring-boot-starter-cache", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-cache-test", jvm.Test},
	}},
	"prometheus": {"java": {
		{"org.springframework.boot", "spring-boot-starter-actuator", jvm.Compile},
		{"io.micrometer", "micrometer-registry-prometheus", jvm.Runtime},
	}},
	"postgresql": {"java": {{"org.postgresql", "postgresql", jvm.Runtime}}},
	"mysql":      {"java": {{"com.mysql", "mysql-connector-j", jvm.Runtime}}},
	"mariadb":    {"java": {{"org.mariadb.jdbc", "mariadb-java-client", jvm.Runtime}}},
	"data-redis": {"java": {
		{"org.springframework.boot", "spring-boot-starter-data-redis", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-data-redis-test", jvm.Test},
	}},
	"data-mongodb": {"java": {
		{"org.springframework.boot", "spring-boot-starter-data-mongodb", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-data-mongodb-test", jvm.Test},
	}},
	"kafka": {"java": {
		{"org.springframework.boot", "spring-boot-starter-kafka", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-kafka-test", jvm.Test},
	}},
	"rabbitmq": {"java": {
		{"org.springframework.boot", "spring-boot-starter-rabbitmq", jvm.Compile},
		{"org.springframework.boot", "spring-boot-starter-rabbitmq-test", jvm.Test},
	}},
	"docker-compose": {"java": {{"org.springframework.boot", "spring-boot-docker-compose", jvm.DevelopmentOnly}}},
	"testcontainers": {"java": {
		{"org.springframework.boot", "spring-boot-testcontainers", jvm.Test},
		{"org.testcontainers", "testcontainers-junit-jupiter", jvm.Test},
	}},
	"configuration-processor": {
		// Without kapt a Java annotation processor does nothing for Kotlin
		// sources, so Kotlin projects leave it out.
		"java":   {{"org.springframework.boot", "spring-boot-configuration-processor", jvm.AnnotationProcessor}},
		"kotlin": {},
	},
}

// wantedArtifacts returns what a dependency adds for a language; entries
// without a Kotlin row add the same as for Java.
func wantedArtifacts(id, lang string) []artifactWant {
	if w, ok := dependencyArtifacts[id][lang]; ok {
		return w
	}
	return dependencyArtifacts[id]["java"]
}

func TestDependencyArtifacts(t *testing.T) {
	t.Parallel()

	for id := range dependencyArtifacts {
		for _, lang := range []string{"java", "kotlin"} {
			for _, build := range []string{"gradle-kotlin", "gradle-groovy", "maven"} {
				t.Run(id+"/"+lang+"/"+build, func(t *testing.T) {
					t.Parallel()
					tree := generate(t, map[string]any{"dependencies": []string{id}, "language": lang, "build": build})
					for _, w := range wantedArtifacts(id, lang) {
						assertBuildDependency(t, tree, build, w)
					}
				})
			}
		}
	}
}

func TestConfigurationProcessorIsJavaOnly(t *testing.T) {
	t.Parallel()

	for _, build := range []string{"gradle-kotlin", "maven"} {
		file := map[string]string{"gradle-kotlin": "build.gradle.kts", "maven": "pom.xml"}[build]
		tree := generate(t, map[string]any{"dependencies": []string{"configuration-processor"}, "language": "kotlin", "build": build})
		scaffoldtest.AssertNotContains(t, tree, file, "spring-boot-configuration-processor", "annotationProcessor")
	}
}

func TestJacksonKotlinOnlyForKotlin(t *testing.T) {
	t.Parallel()

	java := generate(t, map[string]any{"dependencies": []string{"web", "webflux"}})
	scaffoldtest.AssertNotContains(t, java, "build.gradle.kts", "jackson-module-kotlin", "kotlinx-coroutines", "reactor-kotlin")
	kotlin := generate(t, map[string]any{"dependencies": []string{"web", "webflux"}, "language": "kotlin"})
	// Added once even though both entries ask for it.
	if n := strings.Count(scaffoldtest.Content(t, kotlin, "build.gradle.kts"), "jackson-module-kotlin"); n != 1 {
		t.Errorf("jackson-module-kotlin appears %d times", n)
	}
}

func TestResourceDirectories(t *testing.T) {
	t.Parallel()

	web := []string{"src/main/resources/static/", "src/main/resources/templates/"}
	tests := []struct {
		deps                []string
		required, forbidden []string
	}{
		{[]string{"web"}, web, nil},
		{[]string{"thymeleaf"}, web, nil},
		{[]string{"web", "thymeleaf"}, web, nil}, // added once
		{[]string{"webflux"}, nil, web},
		{[]string{"flyway"}, []string{"src/main/resources/db/migration/"}, []string{"src/main/resources/db/changelog/"}},
		{[]string{"liquibase"}, []string{"src/main/resources/db/changelog/"}, []string{"src/main/resources/db/migration/"}},
	}
	for _, tt := range tests {
		scaffoldtest.AssertPaths(t, generate(t, map[string]any{"dependencies": tt.deps}), tt.required, tt.forbidden)
	}
}

// TestLiquibaseChangelog: Liquibase fails at startup without its master
// changelog, so the entry ships an empty one. Flyway runs without
// migrations.
func TestLiquibaseChangelog(t *testing.T) {
	t.Parallel()

	const changelog = "src/main/resources/db/changelog/db.changelog-master.yaml"
	for _, lang := range []string{"java", "kotlin"} {
		tree := generate(t, map[string]any{"dependencies": []string{"liquibase"}, "language": lang})
		scaffoldtest.AssertContains(t, tree, changelog, "\ndatabaseChangeLog: []\n")
	}
	scaffoldtest.AssertPaths(t, generate(t, map[string]any{"dependencies": []string{"flyway"}}), nil, []string{changelog})
}

func TestThymeleafSecurityExtras(t *testing.T) {
	t.Parallel()

	const extras = `implementation("org.thymeleaf.extras:thymeleaf-extras-springsecurity6")`
	scaffoldtest.AssertContains(t, generate(t, map[string]any{"dependencies": []string{"thymeleaf", "security"}}), "build.gradle.kts", extras)
	scaffoldtest.AssertNotContains(t, generate(t, map[string]any{"dependencies": []string{"thymeleaf"}}), "build.gradle.kts", extras)
	scaffoldtest.AssertNotContains(t, generate(t, map[string]any{"dependencies": []string{"security"}}), "build.gradle.kts", extras)
}

func TestKotlinJPA(t *testing.T) {
	t.Parallel()

	tests := []struct {
		build, file string
		want        []string
	}{
		{"gradle-kotlin", "build.gradle.kts", []string{
			`id("org.jetbrains.kotlin.plugin.jpa") version "2.4.21"`,
			"allOpen {\n\tannotation(\"jakarta.persistence.Entity\")\n\tannotation(\"jakarta.persistence.MappedSuperclass\")\n\tannotation(\"jakarta.persistence.Embeddable\")\n}",
		}},
		{"gradle-groovy", "build.gradle", []string{
			"id 'org.jetbrains.kotlin.plugin.jpa' version '2.4.21'",
			"allOpen {\n\tannotation 'jakarta.persistence.Entity'\n\tannotation 'jakarta.persistence.MappedSuperclass'\n\tannotation 'jakarta.persistence.Embeddable'\n}",
		}},
		{"maven", "pom.xml", []string{
			"<plugin>spring</plugin>\n\t\t\t\t\t\t<plugin>jpa</plugin>",
			"<pluginOptions>\n\t\t\t\t\t\t<option>all-open:annotation=jakarta.persistence.Entity</option>\n" +
				"\t\t\t\t\t\t<option>all-open:annotation=jakarta.persistence.MappedSuperclass</option>\n" +
				"\t\t\t\t\t\t<option>all-open:annotation=jakarta.persistence.Embeddable</option>\n\t\t\t\t\t</pluginOptions>",
			"<artifactId>kotlin-maven-noarg</artifactId>",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.build, func(t *testing.T) {
			t.Parallel()
			kotlin := generate(t, map[string]any{"dependencies": []string{"data-jpa"}, "language": "kotlin", "build": tt.build})
			scaffoldtest.AssertContains(t, kotlin, tt.file, tt.want...)

			for _, values := range []map[string]any{
				{"dependencies": []string{"data-jpa"}, "build": tt.build},                   // Java
				{"dependencies": []string{"jdbc"}, "language": "kotlin", "build": tt.build}, // no JPA
			} {
				scaffoldtest.AssertNotContains(t, generate(t, values), tt.file, "plugin.jpa", "allOpen", "all-open", "<plugin>jpa</plugin>", "noarg")
			}
		})
	}
}

func TestDependencyHelpLinks(t *testing.T) {
	t.Parallel()

	tree := generate(t, map[string]any{"dependencies": []string{"web", "webflux", "validation", "actuator", "devtools", "configuration-processor"}})
	scaffoldtest.AssertContains(t, tree, "HELP.md",
		"[Spring Web](https://docs.spring.io/spring-boot/4.2.0/reference/web/servlet.html)",
		"[Spring WebFlux](https://docs.spring.io/spring-boot/4.2.0/reference/web/reactive.html)",
		"[Validation](https://docs.spring.io/spring-boot/4.2.0/reference/io/validation.html)",
		"[Spring Boot Actuator](https://docs.spring.io/spring-boot/4.2.0/reference/actuator/index.html)",
		"[Spring Boot DevTools](https://docs.spring.io/spring-boot/4.2.0/reference/using/devtools.html)",
		"[Configuration metadata annotation processor](https://docs.spring.io/spring-boot/4.2.0/specification/configuration-metadata/annotation-processor.html)",
		"## Guides\n",
		"[Building a RESTful web service](https://spring.io/guides/gs/rest-service/)",
		"[Building a reactive RESTful web service](https://spring.io/guides/gs/reactive-rest-service/)",
		"[Validating form input](https://spring.io/guides/gs/validating-form-input/)",
		"[Building a RESTful web service with Spring Boot Actuator](https://spring.io/guides/gs/actuator-service/)",
	)
	scaffoldtest.AssertNotContains(t, generate(t, nil), "HELP.md", "## Guides")

	docs := "https://docs.spring.io/spring-boot/4.2.0/"
	links := map[string][]string{
		"thymeleaf": {
			"[Template engines](" + docs + "reference/web/servlet.html#web.servlet.spring-mvc.template-engines)",
			"[Handling form submission](https://spring.io/guides/gs/handling-form-submission/)",
		},
		"security": {
			"[Spring Security](" + docs + "reference/web/spring-security.html)",
			"[Securing a web application](https://spring.io/guides/gs/securing-web/)",
		},
		"oauth2-client":          {"[OAuth2 client](" + docs + "reference/web/spring-security.html#web.security.oauth2.client)"},
		"oauth2-resource-server": {"[OAuth2 resource server](" + docs + "reference/web/spring-security.html#web.security.oauth2.server)"},
		"jdbc": {
			"[JdbcTemplate](" + docs + "reference/data/sql.html#data.sql.jdbc-template)",
			"[Accessing relational data using JDBC with Spring](https://spring.io/guides/gs/relational-data-access/)",
		},
		"data-jdbc": {"[Spring Data JDBC](" + docs + "reference/data/sql.html#data.sql.jdbc)"},
		"data-jpa": {
			"[Spring Data JPA](" + docs + "reference/data/sql.html#data.sql.jpa-and-spring-data)",
			"[Accessing data with JPA](https://spring.io/guides/gs/accessing-data-jpa/)",
		},
		"flyway":     {"[Flyway migrations](" + docs + "how-to/data-initialization.html#howto.data-initialization.migration-tool.flyway)"},
		"liquibase":  {"[Liquibase migrations](" + docs + "how-to/data-initialization.html#howto.data-initialization.migration-tool.liquibase)"},
		"h2":         {"[H2 web console](" + docs + "reference/data/sql.html#data.sql.h2-web-console)"},
		"cache":      {"[Caching](" + docs + "reference/io/caching.html)", "[Caching data with Spring](https://spring.io/guides/gs/caching/)"},
		"postgresql": {"[PostgreSQL JDBC driver](https://jdbc.postgresql.org/documentation/)", "[Configure a DataSource](" + docs + "reference/data/sql.html#data.sql.datasource)"},
		"mysql":      {"[MySQL Connector/J](https://dev.mysql.com/doc/connector-j/en/)", "[Accessing data with MySQL](https://spring.io/guides/gs/accessing-data-mysql/)"},
		"mariadb":    {"[Configure a DataSource](" + docs + "reference/data/sql.html#data.sql.datasource)"},
		"data-redis": {"[Spring Data Redis](" + docs + "reference/data/nosql.html#data.nosql.redis)", "[Messaging with Redis](https://spring.io/guides/gs/messaging-redis/)"},
		"data-mongodb": {
			"[Spring Data MongoDB](" + docs + "reference/data/nosql.html#data.nosql.mongodb)",
			"[Accessing data with MongoDB](https://spring.io/guides/gs/accessing-data-mongodb/)",
		},
		"kafka":          {"[Apache Kafka support](" + docs + "reference/messaging/kafka.html)"},
		"rabbitmq":       {"[RabbitMQ support](" + docs + "reference/messaging/amqp.html#messaging.amqp.rabbitmq)", "[Messaging with RabbitMQ](https://spring.io/guides/gs/messaging-rabbitmq/)"},
		"docker-compose": {"[Docker Compose support](" + docs + "reference/features/dev-services.html#features.dev-services.docker-compose)"},
		"testcontainers": {
			"[Testcontainers support](" + docs + "reference/testing/testcontainers.html)",
			"[Testcontainers at development time](" + docs + "reference/features/dev-services.html#features.dev-services.testcontainers)",
		},
		"prometheus": {"[Prometheus](" + docs + "reference/actuator/metrics.html#actuator.metrics.export.prometheus)"},
	}
	for id, want := range links {
		scaffoldtest.AssertContains(t, generate(t, map[string]any{"dependencies": []string{id}}), "HELP.md", want...)
	}
}

// assertBuildDependency checks that the build file declares a dependency
// with the configuration or scope its neutral scope maps to.
func assertBuildDependency(t *testing.T, tree *filetree.Tree, build string, w artifactWant) {
	t.Helper()
	coords := w.group + ":" + w.artifact
	gradle := map[jvm.Scope]string{
		jvm.Compile: "implementation", jvm.DevelopmentOnly: "developmentOnly", jvm.Runtime: "runtimeOnly",
		jvm.AnnotationProcessor: "annotationProcessor", jvm.Test: "testImplementation",
	}[w.scope]
	switch build {
	case "gradle-kotlin":
		scaffoldtest.AssertContains(t, tree, "build.gradle.kts", "\t"+gradle+"(\""+coords+"\")\n")
	case "gradle-groovy":
		scaffoldtest.AssertContains(t, tree, "build.gradle", "\t"+gradle+" '"+coords+"'\n")
	case "maven":
		pom := scaffoldtest.Content(t, tree, "pom.xml")
		if w.scope == jvm.AnnotationProcessor {
			paths := scaffoldtest.XMLTexts(t, pom, "project/build/plugins/plugin/executions/execution/configuration/annotationProcessorPaths/path/artifactId")
			if !slices.Contains(paths, w.artifact) {
				t.Errorf("%s is not on the annotation processor path %q", coords, paths)
			}
			return
		}
		want := map[jvm.Scope]string{
			jvm.Compile:         "<artifactId>" + w.artifact + "</artifactId>\n\t\t</dependency>",
			jvm.DevelopmentOnly: "<artifactId>" + w.artifact + "</artifactId>\n\t\t\t<scope>runtime</scope>\n\t\t\t<optional>true</optional>\n\t\t</dependency>",
			jvm.Runtime:         "<artifactId>" + w.artifact + "</artifactId>\n\t\t\t<scope>runtime</scope>\n\t\t</dependency>",
			jvm.Test:            "<artifactId>" + w.artifact + "</artifactId>\n\t\t\t<scope>test</scope>\n\t\t</dependency>",
		}[w.scope]
		scaffoldtest.AssertContains(t, tree, "pom.xml", "<groupId>"+w.group+"</groupId>\n\t\t\t"+want)
	}
}

// composeServices are the Compose services each service-backed entry adds
// with docker-compose: service name, image and container port.
var composeServices = map[string]struct{ name, image, port string }{
	"postgresql":   {"postgres", "postgres:latest", "5432"},
	"mysql":        {"mysql", "mysql:latest", "3306"},
	"mariadb":      {"mariadb", "mariadb:latest", "3306"},
	"data-redis":   {"redis", "redis:latest", "6379"},
	"data-mongodb": {"mongodb", "mongo:latest", "27017"},
	"rabbitmq":     {"rabbitmq", "rabbitmq:latest", "5672"},
}

func TestDockerComposeServices(t *testing.T) {
	t.Parallel()

	for id, want := range composeServices {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			tree := generate(t, map[string]any{"dependencies": []string{id, "docker-compose"}})
			doc := scaffoldtest.Content(t, tree, "compose.yaml")
			if got := scaffoldtest.YAMLValue(t, doc, "services."+want.name+".image"); got != want.image {
				t.Errorf("image = %q, want %q", got, want.image)
			}
			if !strings.Contains(doc, "    ports:\n      - \""+want.port+"\"\n") {
				t.Errorf("port %s not published:\n%s", want.port, doc)
			}
			scaffoldtest.AssertContains(t, tree, "HELP.md",
				"## Docker Compose\n",
				"- "+want.name+": [`"+want.image+"`](https://hub.docker.com/_/"+strings.TrimSuffix(want.image, ":latest")+")\n",
			)

			// Without docker-compose the dependency adds no Compose file.
			without := generate(t, map[string]any{"dependencies": []string{id}})
			scaffoldtest.AssertPaths(t, without, nil, []string{"compose.yaml"})
			scaffoldtest.AssertNotContains(t, without, "HELP.md", "Docker Compose")
		})
	}
}

func TestPostgresComposeService(t *testing.T) {
	t.Parallel()

	doc := scaffoldtest.Content(t, generate(t, map[string]any{"dependencies": []string{"postgresql", "docker-compose"}}), "compose.yaml")
	for key, want := range map[string]string{
		"services.postgres.environment.POSTGRES_DB":       "appdb",
		"services.postgres.environment.POSTGRES_USER":     "app",
		"services.postgres.environment.POSTGRES_PASSWORD": "secret",
	} {
		if got := scaffoldtest.YAMLValue(t, doc, key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestEveryComposeServiceTogether(t *testing.T) {
	t.Parallel()

	deps := []string{"docker-compose"}
	for id := range composeServices {
		deps = append(deps, id)
	}
	doc := scaffoldtest.Content(t, generate(t, map[string]any{"dependencies": deps}), "compose.yaml")
	for _, want := range composeServices {
		if got := scaffoldtest.YAMLValue(t, doc, "services."+want.name+".image"); got != want.image {
			t.Errorf("%s image = %q", want.name, got)
		}
	}
}

func TestDockerComposeWithoutServices(t *testing.T) {
	t.Parallel()

	// Kafka has no Docker Compose service connection in Spring Boot, so it
	// adds no service.
	for _, deps := range [][]string{{"docker-compose"}, {"docker-compose", "kafka", "web"}} {
		tree := generate(t, map[string]any{"dependencies": deps})
		scaffoldtest.AssertPaths(t, tree, nil, []string{"compose.yaml"})
		scaffoldtest.AssertContains(t, tree, "HELP.md", "## Docker Compose\n", "no `compose.yaml`")
	}
}

func TestFlywayDatabaseModules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		deps   []string
		module string
	}{
		{[]string{"flyway", "postgresql"}, "org.flywaydb:flyway-database-postgresql"},
		{[]string{"flyway", "mysql"}, "org.flywaydb:flyway-mysql"},
		{[]string{"flyway", "mariadb"}, "org.flywaydb:flyway-mysql"},
	}
	for _, tt := range tests {
		scaffoldtest.AssertContains(t, generate(t, map[string]any{"dependencies": tt.deps}), "build.gradle.kts", `implementation("`+tt.module+`")`)
		scaffoldtest.AssertNotContains(t, generate(t, map[string]any{"dependencies": tt.deps[1:]}), "build.gradle.kts", "org.flywaydb")
	}
	// Added once for MySQL and MariaDB together.
	both := scaffoldtest.Content(t, generate(t, map[string]any{"dependencies": []string{"flyway", "mysql", "mariadb"}}), "build.gradle.kts")
	if n := strings.Count(both, "flyway-mysql"); n != 1 {
		t.Errorf("flyway-mysql appears %d times", n)
	}
}

// testcontainersBeans are the container beans each service-backed entry
// adds with testcontainers, as Java and Kotlin declare them.
var testcontainersBeans = map[string]struct {
	module, java, kotlin string
}{
	"postgresql": {
		"testcontainers-postgresql",
		"\t@Bean\n\t@ServiceConnection\n\tPostgreSQLContainer postgresContainer() {\n\t\treturn new PostgreSQLContainer(DockerImageName.parse(\"postgres:latest\"));\n\t}\n",
		"\t@Bean\n\t@ServiceConnection\n\tfun postgresContainer(): PostgreSQLContainer {\n\t\treturn PostgreSQLContainer(DockerImageName.parse(\"postgres:latest\"))\n\t}\n",
	},
	"mysql": {
		"testcontainers-mysql",
		"\tMySQLContainer mysqlContainer() {\n\t\treturn new MySQLContainer(DockerImageName.parse(\"mysql:latest\"));",
		"\tfun mysqlContainer(): MySQLContainer {\n\t\treturn MySQLContainer(DockerImageName.parse(\"mysql:latest\"))",
	},
	"mariadb": {
		"testcontainers-mariadb",
		"\tMariaDBContainer mariadbContainer() {\n\t\treturn new MariaDBContainer(DockerImageName.parse(\"mariadb:latest\"));",
		"\tfun mariadbContainer(): MariaDBContainer {\n\t\treturn MariaDBContainer(DockerImageName.parse(\"mariadb:latest\"))",
	},
	"data-mongodb": {
		"testcontainers-mongodb",
		"\tMongoDBContainer mongodbContainer() {\n\t\treturn new MongoDBContainer(DockerImageName.parse(\"mongo:latest\"));",
		"\tfun mongodbContainer(): MongoDBContainer {\n\t\treturn MongoDBContainer(DockerImageName.parse(\"mongo:latest\"))",
	},
	"kafka": {
		"testcontainers-kafka",
		"\tKafkaContainer kafkaContainer() {\n\t\treturn new KafkaContainer(DockerImageName.parse(\"apache/kafka-native:latest\"));",
		"\tfun kafkaContainer(): KafkaContainer {\n\t\treturn KafkaContainer(DockerImageName.parse(\"apache/kafka-native:latest\"))",
	},
	"rabbitmq": {
		"testcontainers-rabbitmq",
		"\tRabbitMQContainer rabbitmqContainer() {\n\t\treturn new RabbitMQContainer(DockerImageName.parse(\"rabbitmq:latest\"));",
		"\tfun rabbitmqContainer(): RabbitMQContainer {\n\t\treturn RabbitMQContainer(DockerImageName.parse(\"rabbitmq:latest\"))",
	},
	// Testcontainers has no Redis module in Boot's dependency management,
	// so Redis is a generic container that Boot matches by name.
	"data-redis": {
		"",
		"\t@Bean\n\t@ServiceConnection(name = \"redis\")\n\tGenericContainer<?> redisContainer() {\n\t\treturn new GenericContainer<>(DockerImageName.parse(\"redis:latest\")).withExposedPorts(6379);\n\t}\n",
		"\t@Bean\n\t@ServiceConnection(name = \"redis\")\n\tfun redisContainer(): GenericContainer<*> {\n\t\treturn GenericContainer(DockerImageName.parse(\"redis:latest\")).withExposedPorts(6379)\n\t}\n",
	},
}

func TestTestcontainersBeans(t *testing.T) {
	t.Parallel()

	for id, want := range testcontainersBeans {
		for _, lang := range []string{"java", "kotlin"} {
			t.Run(id+"/"+lang, func(t *testing.T) {
				t.Parallel()
				dir, ext, bean := "src/test/java/com/example/demo/", ".java", want.java
				if lang == "kotlin" {
					dir, ext, bean = "src/test/kotlin/com/example/demo/", ".kt", want.kotlin
				}
				tree := generate(t, map[string]any{"dependencies": []string{id, "testcontainers"}, "language": lang})
				scaffoldtest.AssertContains(t, tree, dir+"TestcontainersConfiguration"+ext,
					"@TestConfiguration(proxyBeanMethods = false)\nclass TestcontainersConfiguration {", bean)
				if want.module != "" {
					assertBuildDependency(t, tree, "gradle-kotlin", artifactWant{"org.testcontainers", want.module, jvm.Test})
				}
				// Without testcontainers the service adds no container.
				without := generate(t, map[string]any{"dependencies": []string{id}, "language": lang})
				scaffoldtest.AssertPaths(t, without, nil, []string{dir + "TestcontainersConfiguration" + ext, dir + "TestDemoApplication" + ext})
				scaffoldtest.AssertNotContains(t, without, "build.gradle.kts", "org.testcontainers")
			})
		}
	}
}

func TestTestcontainersJava(t *testing.T) {
	t.Parallel()

	tree := generate(t, map[string]any{"dependencies": []string{"postgresql", "data-redis", "testcontainers"}})
	const dir = "src/test/java/com/example/demo/"
	scaffoldtest.AssertContains(t, tree, dir+"TestcontainersConfiguration.java",
		"package com.example.demo;\n",
		"import org.springframework.boot.test.context.TestConfiguration;\n"+
			"import org.springframework.boot.testcontainers.service.connection.ServiceConnection;\n"+
			"import org.springframework.context.annotation.Bean;\n"+
			"import org.testcontainers.containers.GenericContainer;\n"+
			"import org.testcontainers.postgresql.PostgreSQLContainer;\n"+
			"import org.testcontainers.utility.DockerImageName;\n",
	)
	scaffoldtest.AssertContains(t, tree, dir+"TestDemoApplication.java",
		"public class TestDemoApplication {",
		"SpringApplication.from(DemoApplication::main).with(TestcontainersConfiguration.class).run(args);",
	)
	scaffoldtest.AssertContains(t, tree, dir+"DemoApplicationTests.java",
		"import org.springframework.context.annotation.Import;\n",
		"@Import(TestcontainersConfiguration.class)\n@SpringBootTest\nclass DemoApplicationTests {",
	)
}

func TestTestcontainersKotlin(t *testing.T) {
	t.Parallel()

	tree := generate(t, map[string]any{"dependencies": []string{"postgresql", "testcontainers"}, "language": "kotlin"})
	const dir = "src/test/kotlin/com/example/demo/"
	scaffoldtest.AssertContains(t, tree, dir+"TestcontainersConfiguration.kt",
		"package com.example.demo\n",
		"import org.testcontainers.postgresql.PostgreSQLContainer\nimport org.testcontainers.utility.DockerImageName\n",
	)
	scaffoldtest.AssertNotContains(t, tree, dir+"TestcontainersConfiguration.kt", "GenericContainer")
	scaffoldtest.AssertContains(t, tree, dir+"TestDemoApplication.kt",
		"import org.springframework.boot.fromApplication\nimport org.springframework.boot.with\n",
		"fun main(args: Array<String>) {\n\tfromApplication<DemoApplication>().with(TestcontainersConfiguration::class).run(*args)\n}",
	)
	scaffoldtest.AssertContains(t, tree, dir+"DemoApplicationTests.kt",
		"@Import(TestcontainersConfiguration::class)\n@SpringBootTest\nclass DemoApplicationTests {")
}

func TestTestcontainersWithoutServices(t *testing.T) {
	t.Parallel()

	for _, lang := range []string{"java", "kotlin"} {
		tree := generate(t, map[string]any{"dependencies": []string{"testcontainers", "web"}, "language": lang})
		for _, p := range tree.Paths() {
			if strings.Contains(p, "Testcontainers") || strings.Contains(p, "TestDemoApplication") {
				t.Errorf("%s: unexpected %s", lang, p)
			}
		}
		dir, ext := "src/test/java/com/example/demo/", ".java"
		if lang == "kotlin" {
			dir, ext = "src/test/kotlin/com/example/demo/", ".kt"
		}
		scaffoldtest.AssertNotContains(t, tree, dir+"DemoApplicationTests"+ext, "@Import", "TestcontainersConfiguration")
		scaffoldtest.AssertNotContains(t, tree, "HELP.md", "## Testcontainers")
	}
}

func TestTestcontainersHelp(t *testing.T) {
	t.Parallel()

	tree := generate(t, map[string]any{"dependencies": []string{"postgresql", "kafka", "data-redis", "testcontainers"}})
	scaffoldtest.AssertContains(t, tree, "HELP.md",
		"## Testcontainers\n",
		"- kafka: [`apache/kafka-native:latest`](https://hub.docker.com/r/apache/kafka-native), [module guide](https://java.testcontainers.org/modules/kafka/)\n",
		"- postgres: [`postgres:latest`](https://hub.docker.com/_/postgres), [module guide](https://java.testcontainers.org/modules/databases/postgres/)\n",
		"- redis: [`redis:latest`](https://hub.docker.com/_/redis), [generic container](https://java.testcontainers.org/features/creating_container/)\n",
		"`TestDemoApplication`",
	)
}
