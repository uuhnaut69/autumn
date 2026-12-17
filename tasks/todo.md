# Tasks: autumn V1 — Spring Boot backend

Source: SPEC.md, tasks/plan.md. Delivery: one commit per task on
`feat/scaffold-engine-spring`, shipped as a single PR.

Each task meets its acceptance criteria and the standing bar: `make check`
passes, new behavior has tests that fail without it, scope stays within the
task, and no golden files are added. Focused test command:
`go test -race -count=1 ./<package>/...`.

---

## Phase 1: Engine foundation

### Task 1: `filetree`: in-memory tree with path safety

**Description:** Add `internal/scaffold/filetree`, the in-memory result of
generation. It holds files (bytes, mode, and a `Verbatim` flag for byte-exact
assets) and explicit empty directories, keyed by slash-separated relative
path.

**Acceptance criteria:**
- [ ] `AddFile` and `AddDir` reject absolute paths, `..` and empty segments,
      backslashes, and any path already present, including a file under a
      path that is already a file. Each error names the path.
- [ ] `Walk` and `Paths` visit entries in sorted order. Directories implied by
      files are not listed twice, and explicit empty directories are kept.
- [ ] Callers cannot change stored content through returned slices.

**Verification:**
- [ ] `go test -race -count=1 ./internal/scaffold/filetree/...`
- [ ] `make lint`

**Dependencies:** None

**Files:** `internal/scaffold/filetree/filetree.go`, `filetree_test.go`

**Scope:** S

### Task 2: `option`: schema, values, resolution, aggregated validation

**Description:** Add `internal/scaffold/option`. Option kinds are string,
bool, enum and multi-enum (choices carry a category). `Schema` is ordered and
`Values` has typed getters. `Resolve(schema, provided, asker)` applies the
precedence provided > asked > default. Derived defaults see values resolved
earlier in schema order. `asker` may be nil, which means non-interactive.

**Acceptance criteria:**
- [ ] Precedence is honored. The asker is called only for options not
      provided, in schema order. A derived default (`package` from `group` and
      `artifact`) uses the resolved inputs.
- [ ] Validation returns one `*ValidationError` listing every problem, each
      naming its option: an unknown choice, an unknown multi-enum ID, a failed
      per-option validator, a failed cross-option constraint, a missing
      required value.
- [ ] `Schema.Validate()` rejects duplicate IDs, IDs that are not kebab-case,
      and defaults that are not among the choices.

**Verification:**
- [ ] `go test -race -count=1 ./internal/scaffold/option/...`

**Dependencies:** None

**Files:** `internal/scaffold/option/option.go`, `values.go`, `resolve.go`,
`option_test.go`, `resolve_test.go`

**Scope:** M

### Task 3: `render`: templates, FuncMap, layers, naming conventions

**Description:** Add `internal/scaffold/render`. It renders a list of layer
directories from an `fs.FS` into a `filetree.Tree` using the spec's template
conventions, and renders a single template to a string (for help sections).

**Acceptance criteria:**
- [ ] `.tmpl` files render with `text/template` (`missingkey=error`) and lose
      the suffix. Other files copy byte-exact and are marked `Verbatim`.
      `dot_` becomes `.` and `executable_` sets mode `0755`. `{{.Field}}`
      path placeholders render, and the result is validated by `filetree`.
- [ ] Two layers producing the same path fail with an error naming both
      source files.
- [ ] Each FuncMap entry (`camel`, `pascal`, `kebab`, `snake`, `pkgPath`,
      `join`, `indent`, `xml`, `javaString`, `kotlinString`, `yamlString`)
      is table-tested, including quotes, newlines, `<&>`, `$`, `${` and
      non-ASCII input. Extra FuncMaps can be supplied. A name that collides
      with a shared function is rejected.

**Verification:**
- [ ] `go test -race -count=1 ./internal/scaffold/render/...` (fixtures via
      `testing/fstest.MapFS`, not files on disk)

**Dependencies:** Task 1

**Files:** `internal/scaffold/render/render.go`, `funcs.go`, `render_test.go`,
`funcs_test.go`

**Scope:** M

### Task 4: scaffold core types: Stack, Registry, Project and Slot

**Description:** Add `internal/scaffold`: `Kind`, `Descriptor`, `Stack`,
`Registry` and `Project` with `Slot[T]`, the typed data store that facets use.

**Acceptance criteria:**
- [ ] `NewRegistry(stacks...)` rejects duplicate IDs, IDs that are not
      kebab-case, and descriptors whose schema fails `Schema.Validate`.
      `List(kind)` returns stacks sorted by ID. `Lookup` of an unknown ID
      returns a typed error listing the available IDs.
- [ ] `Slot[T](p)` returns the same pointer for the same type on the same
      project, and separate data for separate projects or types.

**Verification:**
- [ ] `go test -race -count=1 ./internal/scaffold`

**Dependencies:** Tasks 1, 2

**Files:** `internal/scaffold/stack.go`, `registry.go`, `project.go`,
`registry_test.go`, `project_test.go`

**Scope:** S

### Task 5: generation flow: Facet, Contributor, Generator, fake stack

**Description:** Add the `Facet` interface, `Contributor[C]` with
`Contribute`, and the `Generator` facade (resolve, stack, every facet, tree).
Add `scaffoldtest.FakeStack`, a configurable stack used by engine and CLI
tests.

**Acceptance criteria:**
- [ ] `Contribute` runs steps in order, stops at the first error (wrapped
      with the step's type name), and returns `ctx.Err()` once cancelled.
- [ ] `Generator.Generate(ctx, req)` resolves options, runs the stack, then
      runs facets in registration order. Validation failures come back as the
      `option` usage-class error. Stack and facet errors are wrapped with the
      stack ID or facet name.
- [ ] All tests use only `FakeStack` and a test facet; nothing references a
      real stack.

**Verification:**
- [ ] `go test -race -count=1 ./internal/scaffold/...`

**Dependencies:** Task 4

**Files:** `internal/scaffold/facet.go`, `contributor.go`, `generator.go`,
`generator_test.go`, `internal/scaffold/scaffoldtest/fake.go`

**Scope:** M

### Task 6: `write`: atomic materialization and dry-run listing

**Description:** Add `internal/scaffold/write`. It materializes a tree
all-or-nothing and lists a tree for `--dry-run`.

**Acceptance criteria:**
- [ ] A new target is written into a temporary sibling directory and
      renamed. An existing empty target is written in place with tracked
      rollback. A non-empty target returns `ErrTargetNotEmpty` and writes
      nothing.
- [ ] A write error or context cancellation partway through (forced in tests
      after N files) removes everything created. File modes are kept (`0755`
      where the OS supports it).
- [ ] `List(w, tree)` prints sorted paths, one per line, with directories
      ending in `/`.

**Verification:**
- [ ] `go test -race -count=1 ./internal/scaffold/write/...` (uses `t.TempDir()`)

**Dependencies:** Task 1

**Files:** `internal/scaffold/write/write.go`, `list.go`, `write_test.go`

**Scope:** M

## Checkpoint A: Engine works end to end with a fake stack

- [ ] `make check` passes
- [ ] A test generates with `FakeStack` and writes the tree to a temporary
      directory
- [ ] `go test -cover ./internal/scaffold/...` reports at least 85%
- [ ] Engine contracts (`Stack`, `Facet`, `Contributor`, `Slot`,
      `option.Schema`) frozen. Changing them after this is "ask first".

---

## Phase 2: CLI on the engine

### Task 7: Move the CLI to cobra, add the `app` composition root and `autumn list`

**Description:** Replace stdlib `flag` with cobra (latest stable, verified on
pkg.go.dev), keeping `cli.Run(ctx, args, streams) int`, the exit codes, and
help and usage on stderr. Add `internal/app`, which returns the registry and
facets (both empty for now). `cli.Run` uses `app`; an internal runner accepts
an injected registry for tests. Add `autumn list`.

**Acceptance criteria:**
- [ ] `--version`, `--help`, running with no arguments (usage, exit 0), and
      an unknown flag or command (exit 2 on stderr) behave as today. Existing
      tests change only where cobra's message wording differs.
- [ ] `autumn list` prints stacks grouped by kind on stdout, and a clear
      message when none are registered.
- [ ] `go mod tidy -diff` is clean, and cobra is the only new requirement.

**Verification:**
- [ ] `go test -race -count=1 ./internal/cli/... ./internal/app/...`
- [ ] `make build && ./bin/autumn --help && ./bin/autumn list`

**Dependencies:** Task 5

**Files:** `internal/cli/cli.go`, `list.go`, `cli_test.go`,
`internal/app/app.go`, `go.mod` and `go.sum`

**Scope:** M

### Task 8: `autumn new <stack>`: commands and flags generated from the schema

**Description:** Build one `new` subcommand per registered stack, with flags
derived from its `option.Schema`: string and enum options become string
flags, bool options become bool flags, and multi-enum options become
comma-separated lists. Choice values get shell completion. The positional
`[directory]` sets the default for `name`. Add `--dry-run` and `--no-input`.
Run the generator, then write or list. Print the summary and next steps on
stderr.

**Acceptance criteria:**
- [ ] With the fake registry, `autumn new fake demo` writes the fake tree to
      `demo/`. `--dry-run` prints the sorted paths on stdout and writes
      nothing.
- [ ] Several invalid values exit with code 2 and stderr lists every problem.
      A non-empty target exits with code 1 and writes nothing. A cancelled
      context exits with code 130 and leaves nothing behind.
- [ ] Adding an option to the fake stack's schema in a test yields a working
      flag, its help text and its completion values, with no CLI change.

**Verification:**
- [ ] `go test -race -count=1 ./internal/cli/...`

**Dependencies:** Tasks 6, 7

**Files:** `internal/cli/new.go`, `flags.go`, `new_test.go`, `flags_test.go`

**Scope:** M

### Task 9: Architecture guard: depguard rules and a dependency-rule test

**Description:** Encode the spec's dependency rule twice: in `depguard`
rules, and in a test that also covers what depguard cannot express.

**Acceptance criteria:**
- [ ] `.golangci.yml` depguard rules: the engine imports nothing under
      `stacks`, `ecosystems`, `facets`, `app` or `cli`; facets import only the
      engine; ecosystems import only the engine and facets; nothing under
      `internal/` imports `net` or `net/http`. A deliberate violation, tried
      locally, fails `make lint`.
- [ ] `internal/app/arch_test.go` runs `go list -deps -json ./internal/...`
      and asserts the same rules, plus that no stack imports another stack,
      no facet imports another facet, and no file under `internal/scaffold`,
      `internal/cli` or `internal/facets` mentions `spring` (case-insensitive).

**Verification:**
- [ ] `make lint && go test -race -count=1 ./internal/app/...`

**Dependencies:** Task 7

**Files:** `.golangci.yml`, `internal/app/arch_test.go`

**Scope:** S

### Task 10: `autumn describe <stack>` and per-stack help

**Description:** Print a stack's descriptor, from the schema alone:
`describe` on stdout and `new <stack> --help` on stderr.

**Acceptance criteria:**
- [ ] `autumn describe fake` prints name, kind, description, and every
      option with its default and choices. Multi-enum choices are grouped by
      category. An unknown stack exits with code 2 and lists the available
      IDs.
- [ ] `autumn new fake --help` shows the same options, defaults and choices.

**Verification:**
- [ ] `go test -race -count=1 ./internal/cli/...`

**Dependencies:** Task 8

**Files:** `internal/cli/describe.go`, `schema_text.go`, `describe_test.go`

**Scope:** S

### Task 11: `scaffoldtest`: conformance suite and assertion helpers

**Description:** Add the suite every stack must pass, and the inline
assertion helpers that replace golden files.

**Acceptance criteria:**
- [ ] `scaffoldtest.Run(t, stack)` checks: a valid descriptor and schema;
      generation with defaults; generation for every multi-enum choice under
      every value of each enum option (one axis at a time); clean, relative,
      conflict-free paths; byte-identical output across two runs; LF-only
      text in every file not marked `Verbatim`.
- [ ] Helpers: `AssertPaths(t, tree, required, forbidden)`,
      `AssertContains(t, tree, path, substrings...)`,
      `XMLText(t, content, "project/parent/artifactId")` (stdlib
      `encoding/xml`).
- [ ] `FakeStack` passes. A deliberately broken fake (non-deterministic
      output, a default outside its choices, CRLF text) fails, checked through
      a recording `testing.TB`.

**Verification:**
- [ ] `go test -race -count=1 ./internal/scaffold/scaffoldtest/...`

**Dependencies:** Task 5

**Files:** `internal/scaffold/scaffoldtest/conformance.go`, `assert.go`,
`conformance_test.go`, `assert_test.go`

**Scope:** M

## Checkpoint B: CLI drives the fake stack; the architecture is enforced

- [ ] `make check` passes
- [ ] `make build && ./bin/autumn list` works with the empty production
      registry
- [ ] CLI tests cover `new`, `describe`, `--dry-run`, exit codes 0, 1, 2 and
      130, all against the fake stack

---

## Phase 3: First real slice, the default Spring project

### Task 12: `jvm`: languages, shared options, validators

**Description:** Add `internal/ecosystems/jvm` with the `Language` strategy
(Java and Kotlin: source directory, file extension), the build-system IDs, and
reusable option constructors: `group`, `artifact`, `package` (derived),
`project-version`, `build`, `language`, and `java-version` (choices supplied
by the stack). Add validators for Java package names and Maven coordinates.

**Acceptance criteria:**
- [ ] Validators are table-tested. Java keywords (`class`, `int`), leading
      digits, hyphens, non-ASCII input and empty segments are rejected;
      valid names are accepted.
- [ ] The derived package sanitizes its inputs: `com.example` with
      `demo-app` gives `com.example.demoapp`, and a keyword segment is
      suffixed (rule documented in the code).
- [ ] The option constructors pass `Schema.Validate`. Enum switches satisfy
      the `exhaustive` linter.

**Verification:**
- [ ] `go test -race -count=1 ./internal/ecosystems/jvm/...`

**Dependencies:** Task 2

**Files:** `internal/ecosystems/jvm/language.go`, `options.go`,
`validate.go`, `validate_test.go`, `options_test.go`

**Scope:** M

### Task 13: Vendored Maven and Gradle wrappers and the update script (parallel-safe with Task 12)

**Description:** `scripts/update-wrappers.sh <gradle-version>
<maven-wrapper-version>` fetches the Gradle wrapper (`gradlew`,
`gradlew.bat`, `gradle-wrapper.jar`) and the Maven Wrapper only-script
distribution (`mvnw`, `mvnw.cmd`) from their official sources. It verifies
the published checksums, stores the files under
`internal/ecosystems/jvm/templates/wrapper/` using the naming conventions,
and records their SHA-256 sums. Versions are pinned in one Go file. Use the
latest stable versions, matching what start.spring.io emits today.

**Acceptance criteria:**
- [ ] Re-running the script with the pinned versions reproduces the
      committed files byte for byte. A checksum mismatch fails it loudly.
- [ ] `.gitattributes` marks the assets `-text`. A Go test checks each
      embedded asset's SHA-256 against the recorded sums.
- [ ] The Gradle and Maven versions exist only in `jvm/wrapper.go`. The
      wrapper `.properties` files are templates that read them.

**Verification:**
- [ ] `./scripts/update-wrappers.sh <pinned versions> && git diff --exit-code internal/ecosystems/jvm/templates/wrapper`
- [ ] `go test -race -count=1 ./internal/ecosystems/jvm/...`

**Dependencies:** None (assets only). Task 12 for the Go file's package.

**Files:** `scripts/update-wrappers.sh`, `.gitattributes`,
`internal/ecosystems/jvm/wrapper.go`, `wrapper_test.go`,
`internal/ecosystems/jvm/templates/wrapper/**` (generated by the script)

**Scope:** M

### Task 14: `jvm`: Build model and the Gradle Kotlin DSL build system

**Description:** Add `jvm.Build`: coordinates, description, Java version,
language, plugins, platforms or BOMs, dependencies with a neutral scope
(compile, runtime, compile-only, development-only, annotation-processor,
test, test-runtime, provided-runtime), repositories, properties and compiler
arguments. Add the `BuildSystem` strategy,
`Emit(ctx, *Build, *scaffold.Project) error`, and its Gradle Kotlin DSL
implementation: `build.gradle.kts`, `settings.gradle.kts` and the Gradle
wrapper.

**Acceptance criteria:**
- [ ] Dependencies are grouped by scope in a fixed order, keep insertion
      order within a scope, and merge duplicates. Output is deterministic.
- [ ] For a representative `Build`, Gradle Kotlin DSL output has the plugins
      block, group and version, the Java toolchain, repositories,
      dependencies by configuration, and JUnit Platform (asserted inline).
- [ ] The wrapper is emitted with `gradlew` at mode `0755` and a byte-exact
      jar.

**Verification:**
- [ ] `go test -race -count=1 ./internal/ecosystems/jvm/...`

**Dependencies:** Tasks 3, 5, 12, 13

**Files:** `internal/ecosystems/jvm/build.go`, `buildsystem.go`,
`gradle.go`, `templates/gradle-kotlin/*.tmpl`, `build_test.go`,
`gradle_test.go`

**Scope:** M (the two templates are small)

### Task 15: `spring` stack skeleton: descriptor, catalog, source layers

**Description:** Add `internal/stacks/spring` and register it in `app`. Add
`catalog.yaml` with the Boot version and Java versions, decoded strictly with
`go.yaml.in/yaml/v3` (latest stable; this task adds the dependency). Add the
descriptor (scaffold and jvm options; `packaging` = `jar` and `config-format`
= `properties` for now), `config.go`, `contributors.go`, and the layers
`base/`, `lang/java/` and `config/properties/` (application class, a
`contextLoads` test, `application.properties`).

**Acceptance criteria:**
- [ ] `autumn new spring demo --dry-run --no-input` lists
      `src/main/java/com/example/demo/DemoApplication.java`,
      `src/test/java/com/example/demo/DemoApplicationTests.java` and
      `src/main/resources/application.properties` (containing
      `spring.application.name=demo`). This is a scenario test.
- [ ] An unknown field in `catalog.yaml` fails a test. The Boot version and
      Java versions come only from the catalog.
- [ ] `autumn list` shows `spring` under Backend, and `autumn describe spring`
      shows its options.

**Verification:**
- [ ] `go test -race -count=1 ./internal/stacks/spring/... ./internal/cli/...`
- [ ] `make build && ./bin/autumn new spring demo --dry-run --no-input`

**Dependencies:** Tasks 8, 11, 12

**Files:** `internal/stacks/spring/stack.go`, `config.go`,
`contributors.go`, `catalog.go`, `catalog.yaml`, `templates/**` (3 small),
`scenarios_test.go`, `internal/app/app.go`, `go.mod`

**Scope:** M (the templates are tiny)

### Task 16: `spring` build file: the default project is complete

**Description:** Add the `bootPlatform` contributor (Spring Boot Gradle
plugin, dependency management, `spring-boot-starter` and its test starter,
verified for 4.2.0) and the `buildFile` contributor, which delegates to the
chosen `jvm.BuildSystem`. Spring now passes conformance.

**Acceptance criteria:**
- [ ] The default project also contains `build.gradle.kts`,
      `settings.gradle.kts`, `gradlew`, `gradlew.bat`,
      `gradle/wrapper/gradle-wrapper.jar` and
      `gradle/wrapper/gradle-wrapper.properties`. The build applies the Boot
      plugin at 4.2.0 with a Java 25 toolchain.
- [ ] `--java-version=21` is reflected in the toolchain.
- [ ] `scaffoldtest.Run(t, spring.New())` passes.

**Verification:**
- [ ] `go test -race -count=1 ./internal/stacks/spring/...`

**Dependencies:** Tasks 14, 15

**Files:** `internal/stacks/spring/boot.go`, `contributors.go`,
`scenarios_test.go`, `conformance_test.go`

**Scope:** S

### Task 17: `make e2e` harness, with the default project building on JDK 25

**Description:** Add `test/e2e` (build tag `e2e`). It builds the autumn binary
into a temporary directory, generates each case, and runs the case's build
command with a timeout. Cases are rows of a table (flags and command). Add a
`make e2e` target and document its prerequisites (JDK 25 on `PATH`, network).

**Acceptance criteria:**
- [ ] `make e2e` generates the default project and `./gradlew build` passes
      (spec success criterion 1).
- [ ] Adding a case is one table row. A missing `java` fails with a clear
      message.
- [ ] `make test` does not run e2e, and lint still analyzes the e2e files
      (golangci `build-tags: [e2e]`).

**Verification:**
- [ ] `make e2e`
- [ ] `make check`

**Dependencies:** Task 16

**Files:** `test/e2e/e2e_test.go`, `Makefile`, `.golangci.yml`,
`CONTRIBUTING.md`, remove `test/.gitkeep`

**Scope:** S

### Task 18: `gitignore` facet, with jvm and Spring opting in

**Description:** Add `internal/facets/gitignore`: ordered sections (a title
and patterns), the `Add(p, Section)` helper, and a facet that renders
`.gitignore` with built-in IDE sections. Register it in `app`. Each jvm build
system contributes its section. jvm emits `.gitattributes` for wrapper line
endings.

**Acceptance criteria:**
- [ ] With no sections there is no file. Section order is deterministic and
      duplicate patterns are dropped. These are tested with the fake stack.
- [ ] The default Spring project has a `.gitignore` with Gradle and IDE
      sections (keeping `gradle-wrapper.jar`) and a `.gitattributes` with
      `/gradlew text eol=lf`, `*.bat text eol=crlf` and `*.jar binary`.

**Verification:**
- [ ] `go test -race -count=1 ./internal/facets/... ./internal/ecosystems/jvm/... ./internal/stacks/spring/...`

**Dependencies:** Task 16

**Files:** `internal/facets/gitignore/gitignore.go`, `template`,
`gitignore_test.go`, `internal/ecosystems/jvm/gradle.go`,
`templates/dot_gitattributes`, `internal/app/app.go`

**Scope:** M

### Task 19: `helpdoc` facet, with Spring's base HELP.md

**Description:** Add `internal/facets/helpdoc`: sections (a title and a
markdown body) and grouped links (reference documentation, guides,
additional links), the helpers, and a facet that renders `HELP.md`. Register
it in `app`. Spring contributes the Boot reference link and the build plugin
link for 4.2.0; the section bodies come from Spring's `help/` templates.

**Acceptance criteria:**
- [ ] With no data there is no file. Links are deduplicated and keep their
      insertion order. These are tested with the fake stack.
- [ ] The default Spring project's `HELP.md` links the Boot 4.2.0 reference
      and the Gradle plugin docs (URLs verified).

**Verification:**
- [ ] `go test -race -count=1 ./internal/facets/... ./internal/stacks/spring/...`

**Dependencies:** Task 16

**Files:** `internal/facets/helpdoc/helpdoc.go`, `template`,
`helpdoc_test.go`, `internal/stacks/spring/help.go`, `internal/app/app.go`

**Scope:** M

## Checkpoint C: `autumn new spring demo` builds (spec success criterion 1)

- [x] `make check` and `make e2e` pass
- [ ] Manual: `./bin/autumn new spring /tmp/demo --no-input && cd /tmp/demo && ./gradlew build`
- [ ] `autumn describe spring` and `autumn new spring --help` read well

---

## Phase 4: Widen the Spring matrix

### Task 20: Gradle Groovy DSL build system

**Description:** Add the Groovy DSL strategy to `jvm`
(`build.gradle`, `settings.gradle`) and offer `gradle-groovy` in Spring's
`build` option.

**Acceptance criteria:**
- [ ] `--build=gradle-groovy` emits Groovy DSL files with the same model
      semantics as the Kotlin DSL, asserted in scenario rows.
- [ ] An e2e row for `gradle-groovy` with Java passes.

**Verification:**
- [ ] `go test -race -count=1 ./internal/ecosystems/jvm/... ./internal/stacks/spring/...`
- [ ] `make e2e`

**Dependencies:** Task 17

**Files:** `internal/ecosystems/jvm/gradle.go`, `templates/gradle-groovy/*.tmpl`,
`gradle_test.go`, `internal/stacks/spring/stack.go`, `test/e2e/e2e_test.go`

**Scope:** M

### Task 21: Maven build system

**Description:** Add the Maven strategy to `jvm`: `pom.xml`, `mvnw`,
`mvnw.cmd` and `.mvn/wrapper/maven-wrapper.properties`, the Maven
`.gitignore` section, and parent POM support in `Build`. Spring uses
`spring-boot-starter-parent` 4.2.0 and the `spring-boot-maven-plugin`, and
adds the Maven-parent note to `HELP.md`.

**Acceptance criteria:**
- [ ] `pom.xml` is checked with `XMLText`: parent coordinates,
      `java.version`, and each dependency's scope (including how neutral
      scopes map to Maven, such as optional and provided).
- [ ] `mvnw` has mode `0755`. `.gitignore` has the Maven section and
      `HELP.md` the parent note.
- [ ] An e2e row for `maven` with Java (`./mvnw -q verify`) passes.

**Verification:**
- [ ] `go test -race -count=1 ./internal/ecosystems/jvm/... ./internal/stacks/spring/...`
- [ ] `make e2e`

**Dependencies:** Task 17

**Files:** `internal/ecosystems/jvm/maven.go`, `templates/maven/*.tmpl`,
`maven_test.go`, `internal/stacks/spring/boot.go`,
`internal/stacks/spring/help.go`, `test/e2e/e2e_test.go`

**Scope:** M

### Task 22: Kotlin language support in Spring

**Description:** Add the `lang/kotlin/` layers (application, test) and the
`kotlinSupport` contributor: Kotlin JVM and `plugin.spring` plugins,
`kotlin-reflect`, and the compiler flags Boot 4.2 recommends, for all three
build systems. Maven gets `kotlin-maven-plugin` with the `spring` all-open
preset and Kotlin source directories. Check Kotlin's supported JVM targets
against the catalog's Java versions.

**Acceptance criteria:**
- [ ] `--language=kotlin` emits `src/main/kotlin/.../DemoApplication.kt` and
      its test, with Kotlin build configuration for each build system
      (scenario rows).
- [ ] If the pinned Kotlin version cannot target a catalog Java version,
      choosing that pair exits with code 2, through a cross-option
      constraint with a CLI test. Otherwise this is documented as checked.
- [ ] e2e rows for Kotlin with each of the 3 build systems pass.

**Verification:**
- [ ] `go test -race -count=1 ./internal/stacks/spring/... ./internal/ecosystems/jvm/...`
- [ ] `make e2e`

**Dependencies:** Tasks 20, 21

**Files:** `internal/stacks/spring/kotlin.go`,
`templates/lang/kotlin/**` (2), `scenarios_test.go`,
`internal/ecosystems/jvm/language.go`, `test/e2e/e2e_test.go`

**Scope:** M

### Task 23: war packaging

**Description:** Add `war` to `packaging`: `packaging/war/{java,kotlin}`
layers (`ServletInitializer`), war packaging in `Build` (Maven `<packaging>`,
the Gradle `war` plugin), and provided Tomcat (coordinates verified for
Boot 4.2).

**Acceptance criteria:**
- [ ] For each build tool and language, `war` adds `ServletInitializer`,
      war packaging and provided Tomcat. A jar project has none of these
      (scenario rows).
- [ ] e2e rows for `war` with all 6 build × language combinations pass, so
      12 rows exist in total.

**Verification:**
- [ ] `go test -race -count=1 ./internal/stacks/spring/... ./internal/ecosystems/jvm/...`
- [ ] `make e2e`

**Dependencies:** Task 22

**Files:** `internal/stacks/spring/war.go`, `templates/packaging/war/**`,
`internal/ecosystems/jvm/build.go`, `scenarios_test.go`,
`test/e2e/e2e_test.go`

**Scope:** M

### Task 24: YAML config format

**Description:** Add `yaml` to `config-format`, with a `config/yaml/` layer.
Add the `YAMLValue(t, content, "spring.application.name")` assertion helper.

**Acceptance criteria:**
- [ ] `--config-format=yaml` emits `application.yaml` (parsed, with
      `spring.application.name: demo`) and no `application.properties`.
- [ ] An e2e row with YAML config passes.

**Verification:**
- [ ] `go test -race -count=1 ./internal/stacks/spring/... ./internal/scaffold/scaffoldtest/...`
- [ ] `make e2e`

**Dependencies:** Task 16

**Files:** `internal/stacks/spring/templates/config/yaml/**`, `stack.go`,
`scenarios_test.go`, `internal/scaffold/scaffoldtest/assert.go`,
`test/e2e/e2e_test.go`

**Scope:** S

## Checkpoint D: Every build × language × packaging combination builds (spec success criterion 2)

- [x] `make check` and `make e2e` pass (12 build rows plus the YAML row)

---

## Phase 5: Dependency catalog

### Task 25: Catalog dependencies, `option.Selector` and the `dependencies` option (first entries)

**Description:** Add `option.Selector`: AND across keys, OR within a key's
values, and "contains" for multi-enum options. Extend the catalog with
dependencies (ID, name, description, category, artifacts with scope and a
`when:` selector, layers, links) and validate it strictly. Build the
`dependencies` multi-enum option from the catalog. Add the `catalogArtifacts`
contributor (build dependencies and `HELP.md` links) and dependency layers.
First entries: `web`, `webflux`, `validation`, `actuator`, `devtools` and
`configuration-processor`.

**Acceptance criteria:**
- [ ] Selector semantics are table-tested. Catalog validation rejects (with
      inline bad catalogs): unknown fields, duplicate IDs, an unknown scope,
      an unknown layer, and a selector naming an unknown option or value.
- [ ] Scenario rows for each entry, build tool and language assert
      coordinates and scopes. `web` adds the `static/` and `templates/`
      directories. `jackson-module-kotlin` appears only for Kotlin.
- [ ] An unknown dependency ID exits with code 2 (CLI test). An e2e row with
      these 6 dependencies passes.

**Verification:**
- [ ] `go test -race -count=1 ./internal/scaffold/option/... ./internal/stacks/spring/...`
- [ ] `make e2e`

**Dependencies:** Tasks 19, 22

**Files:** `internal/scaffold/option/selector.go`, `selector_test.go`,
`internal/stacks/spring/catalog.go`, `catalog.yaml`, `dependencies.go`

**Scope:** M

### Task 26: The remaining dependencies that need no services

**Description:** Add `thymeleaf`, `security`, `oauth2-client`,
`oauth2-resource-server`, `jdbc`, `data-jdbc`, `data-jpa`, `flyway`,
`liquibase`, `h2`, `cache` and `prometheus` to the catalog, each verified for
Boot 4.2. Kotlin with `data-jpa` adds `plugin.jpa` and the all-open settings.

**Acceptance criteria:**
- [ ] Each entry has verified coordinates and help links, and conformance
      exercises it for every build tool and language.
- [ ] Kotlin with `data-jpa` has the JPA plugin and all-open settings for
      each build system (scenario rows).
- [ ] An e2e row per language with all 12 entries compiles, including its
      tests.

**Verification:**
- [ ] `go test -race -count=1 ./internal/stacks/spring/...`
- [ ] `make e2e`

**Dependencies:** Task 25

**Files:** `internal/stacks/spring/catalog.yaml`, `kotlin.go`,
`scenarios_test.go`, `test/e2e/e2e_test.go`

**Scope:** M

### Task 27: `compose` facet (parallel-safe with Phase 4)

**Description:** Add `internal/facets/compose`: the `Service` type (name,
image, ports, environment, labels), `AddService(p, s)`, and a facet that
renders `compose.yaml`. Register it in `app`.

**Acceptance criteria:**
- [ ] With no services there is no file. Service order is deterministic.
- [ ] The rendered YAML parses, and image, ports and environment match
      exactly. These are tested with the fake stack.

**Verification:**
- [ ] `go test -race -count=1 ./internal/facets/compose/...`

**Dependencies:** Task 5 (Task 24 for `YAMLValue`)

**Files:** `internal/facets/compose/compose.go`, `template`,
`compose_test.go`, `internal/app/app.go`

**Scope:** S

### Task 28: Service-backed dependencies and Docker Compose in Spring

**Description:** Add `postgresql`, `mysql`, `mariadb`, `data-redis`,
`data-mongodb`, `kafka`, `rabbitmq` and `docker-compose`, plus the catalog's
`services` section (images verified). The `dockerCompose` contributor adds
services to the compose facet only when `docker-compose` is selected.
`HELP.md` gets a Docker Compose section listing the services.

**Acceptance criteria:**
- [ ] `postgresql` with `docker-compose` gives a `compose.yaml` with a
      `postgres` service and a Docker Compose section in `HELP.md`. Without
      `docker-compose` there is no `compose.yaml` (spec success criterion 4).
      Every service has a row.
- [ ] Catalog validation rejects a dependency that references an unknown
      service.
- [ ] An e2e row with all service dependencies and `docker-compose`
      compiles, including its tests.

**Verification:**
- [ ] `go test -race -count=1 ./internal/stacks/spring/...`
- [ ] `make e2e`

**Dependencies:** Tasks 26, 27

**Files:** `internal/stacks/spring/catalog.yaml`, `catalog.go`,
`compose.go`, `templates/help/docker-compose.md.tmpl`, `scenarios_test.go`

**Scope:** M

### Task 29: Testcontainers support, plus the every-dependency e2e case

**Description:** Add the `testcontainers` dependency, a per-service
Testcontainers mapping in the catalog (test artifacts with
`when: {dependencies: testcontainers}`, container class, image), the
`testcontainers` contributor, and `testcontainers/{java,kotlin}` layers
(`TestcontainersConfiguration` with `@ServiceConnection` beans, and
`Test<App>Application`). Add a `HELP.md` Testcontainers section.

**Acceptance criteria:**
- [ ] `postgresql` with `testcontainers` gives the configuration class with a
      PostgreSQL `@ServiceConnection` bean and the matching test dependency,
      for Java and Kotlin (spec success criterion 5). With no service-backed
      dependency, no configuration class is generated.
- [ ] e2e: for each language, a project with every catalog dependency
      compiles, including its tests (spec success criterion 3).

**Verification:**
- [ ] `go test -race -count=1 ./internal/stacks/spring/...`
- [ ] `make e2e`

**Dependencies:** Task 28

**Files:** `internal/stacks/spring/testcontainers.go`,
`templates/testcontainers/**`, `catalog.yaml`, `scenarios_test.go`,
`test/e2e/e2e_test.go`

**Scope:** M

## Checkpoint E: Catalog complete (spec success criteria 3, 4 and 5)

- [x] `make check` and `make e2e` pass
- [ ] `go test -cover ./internal/scaffold/... ./internal/facets/... ./internal/ecosystems/...` reports at least 85% each

---

## Phase 6: Interaction and documentation

### Task 30: Interactive prompts

**Description:** Add a `Prompter` that implements `option`'s asker, plus a
huh adapter (latest stable; verify the module path on pkg.go.dev) kept in
one file. Prompts render on stderr. Enum options become selects, multi-enum
options become a multi-select grouped by category, and strings become text
inputs that run the option's validator.

**Acceptance criteria:**
- [ ] When the input and stderr are terminals and `--no-input` is absent,
      `autumn new spring` prompts only for options not given as flags, in
      schema order. Ctrl-C exits with code 130.
- [ ] Without a TTY, or with `--no-input`, it never prompts (CLI tests with a
      fake prompter that fails if called).
- [ ] Precedence (flag > prompt > default) is tested through the fake
      prompter. Manual run on a real terminal.

**Verification:**
- [ ] `go test -race -count=1 ./internal/cli/...`
- [ ] Manual: `./bin/autumn new spring /tmp/p` in a terminal

**Dependencies:** Tasks 10, 15

**Files:** `internal/cli/prompt.go`, `prompt_huh.go`, `new.go`,
`prompt_test.go`, `go.mod`

**Scope:** M

### Task 31: ADR-0001, the adding-a-stack guide, README and CONTRIBUTING

**Description:** Record the architecture and make onboarding self-serve.

**Acceptance criteria:**
- [ ] `docs/adr/0001-stack-architecture.md` records: compiled stacks, layers,
      facets and slots, the dependency rule, offline determinism, and no
      golden files.
- [ ] `docs/adding-a-stack.md` walks through a worked example matching the
      spec's extension recipes. It is validated by following it to build a
      throwaway stack locally, which is not committed.
- [ ] README usage (`list`, `describe`, `new`) and the CONTRIBUTING layout
      table (new packages, `make e2e`, the wrapper script) are current.
      Leftover `.gitkeep` files are removed.

**Verification:**
- [ ] Docs reviewed by the human
- [ ] `make check`

**Dependencies:** Task 29

**Files:** `docs/adr/0001-stack-architecture.md`, `docs/adding-a-stack.md`,
`README.md`, `CONTRIBUTING.md`

**Scope:** S

## Checkpoint F: V1 complete

- [x] All 15 spec success criteria checked one by one
- [x] `make check` and `make e2e` pass
- [x] The repository holds no generated-output snapshots
- [ ] Single PR opened from `feat/scaffold-engine-spring` for human review
