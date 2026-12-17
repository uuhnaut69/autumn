//go:build e2e

// Package e2e generates real projects with the autumn binary and builds
// them with their own wrappers. It runs locally through `make e2e` and needs
// JDK 25 on PATH plus network access to Maven Central and the Gradle
// distribution server. It is not part of `make test` or CI.
package e2e

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

const minJavaMajor = 25

// testCase is one generated project and the command that must pass in it.
type testCase struct {
	name    string
	args    []string // flags for `autumn new spring <dir>`
	command []string // run inside the generated project
}

var (
	gradleBuild = []string{"./gradlew", "build", "--no-daemon", "--console=plain", "-q"}
	mavenBuild  = []string{"./mvnw", "-q", "-B", "verify"}

	// Compile main and test sources without running tests: for sets whose
	// context cannot start without services, or that combine alternatives
	// (Flyway and Liquibase migrating one schema).
	gradleCompile = []string{"./gradlew", "testClasses", "--no-daemon", "--console=plain", "-q"}
	mavenCompile  = []string{"./mvnw", "-q", "-B", "test-compile"}

	// webDeps are the catalog entries that need no services and no files.
	webDeps = "web,webflux,validation,actuator,devtools,configuration-processor"
	// serviceDeps are the service-backed entries with Docker Compose.
	serviceDeps = "postgresql,mysql,mariadb,data-redis,data-mongodb,kafka,rabbitmq,docker-compose"
	// dataDeps are the other entries that need no services.
	dataDeps = "thymeleaf,security,oauth2-client,oauth2-resource-server,jdbc,data-jdbc,data-jpa,flyway,liquibase,h2,cache,prometheus"
	// allDeps is the whole catalog (TestCatalogHoldsTheV1Set pins it).
	allDeps = webDeps + "," + dataDeps + "," + serviceDeps + ",testcontainers"
	cases   = []testCase{
		{name: "default", command: gradleBuild},
		{name: "gradle-groovy-java", args: []string{"--build=gradle-groovy"}, command: gradleBuild},
		{name: "maven-java", args: []string{"--build=maven"}, command: mavenBuild},
		{name: "gradle-kotlin-kotlin", args: []string{"--language=kotlin"}, command: gradleBuild},
		{name: "gradle-groovy-kotlin", args: []string{"--build=gradle-groovy", "--language=kotlin"}, command: gradleBuild},
		{name: "maven-kotlin", args: []string{"--build=maven", "--language=kotlin"}, command: mavenBuild},
		{name: "war-gradle-kotlin-java", args: []string{"--packaging=war"}, command: gradleBuild},
		{name: "war-gradle-groovy-java", args: []string{"--packaging=war", "--build=gradle-groovy"}, command: gradleBuild},
		{name: "war-maven-java", args: []string{"--packaging=war", "--build=maven"}, command: mavenBuild},
		{name: "war-gradle-kotlin-kotlin", args: []string{"--packaging=war", "--language=kotlin"}, command: gradleBuild},
		{name: "war-gradle-groovy-kotlin", args: []string{"--packaging=war", "--build=gradle-groovy", "--language=kotlin"}, command: gradleBuild},
		{name: "deps-web-gradle-java", args: []string{"--dependencies=" + webDeps}, command: gradleBuild},
		{name: "deps-web-maven-java", args: []string{"--dependencies=" + webDeps, "--build=maven"}, command: mavenBuild},
		{name: "deps-web-gradle-kotlin", args: []string{"--dependencies=" + webDeps, "--language=kotlin"}, command: gradleBuild},
		{name: "deps-data-gradle-java", args: []string{"--dependencies=" + dataDeps}, command: gradleCompile},
		{name: "deps-data-gradle-groovy-kotlin", args: []string{"--dependencies=" + dataDeps, "--build=gradle-groovy", "--language=kotlin"}, command: gradleCompile},
		{name: "deps-data-maven-kotlin", args: []string{"--dependencies=" + dataDeps, "--build=maven", "--language=kotlin"}, command: mavenCompile},
		// A runnable SQL set: JPA with one migration tool on H2.
		{name: "deps-jpa-liquibase-h2", args: []string{"--dependencies=data-jpa,liquibase,h2", "--language=kotlin"}, command: gradleBuild},
		{name: "deps-services-gradle-java", args: []string{"--dependencies=" + serviceDeps}, command: gradleCompile},
		{name: "deps-services-maven-kotlin", args: []string{"--dependencies=" + serviceDeps, "--build=maven", "--language=kotlin"}, command: mavenCompile},
		// Every catalog dependency, per language (spec success criterion 3).
		{name: "deps-all-gradle-java", args: []string{"--dependencies=" + allDeps}, command: gradleCompile},
		{name: "deps-all-maven-kotlin", args: []string{"--dependencies=" + allDeps, "--build=maven", "--language=kotlin"}, command: mavenCompile},
		{name: "yaml-config", args: []string{"--config-format=yaml"}, command: gradleBuild},
		{name: "war-maven-kotlin", args: []string{"--packaging=war", "--build=maven", "--language=kotlin"}, command: mavenBuild},
	}
)

// autumn is the binary under test, built once by TestMain.
var autumn string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "autumn-e2e-bin-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)

	autumn = filepath.Join(dir, "autumn")
	build := exec.Command("go", "build", "-o", autumn, "./cmd/autumn")
	build.Dir = filepath.Join("..", "..")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "building autumn: %v\n%s", err, out)
		return 1
	}
	return m.Run()
}

// requireJava fails with a clear message unless a JDK >= minJavaMajor is
// on PATH.
func requireJava(t *testing.T) {
	t.Helper()
	java, err := exec.LookPath("java")
	if err != nil {
		t.Fatalf("make e2e needs JDK %d or newer on PATH: java not found", minJavaMajor)
	}
	out, err := exec.CommandContext(t.Context(), java, "-version").CombinedOutput()
	if err != nil {
		t.Fatalf("running java -version: %v\n%s", err, out)
	}
	m := regexp.MustCompile(`version "(\d+)`).FindSubmatch(out)
	if m == nil {
		t.Fatalf("cannot read the Java version from:\n%s", out)
	}
	if major, _ := strconv.Atoi(string(m[1])); major < minJavaMajor {
		t.Fatalf("make e2e needs JDK %d or newer on PATH, found %s", minJavaMajor, m[1])
	}
}

func TestGeneratedProjectsBuild(t *testing.T) {
	requireJava(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join(t.TempDir(), "demo")
			args := append([]string{"new", "spring", dir, "--no-input"}, tc.args...)
			runIn(t, "", 1*time.Minute, autumn, args...)
			runIn(t, dir, 20*time.Minute, tc.command[0], tc.command[1:]...)
		})
	}
}

func runIn(t *testing.T, dir string, timeout time.Duration, name string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, tail(out.String(), 80))
	}
}

// tail returns the last n lines of s.
func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
