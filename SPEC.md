# Spec: autumn — template-driven project scaffolding CLI — V1 (Backend: Spring Boot)

Status: draft, revised after first review

## Key decisions

1. **Stacks are compiled in.** A stack is a Go package with embedded templates
   and an embedded data catalog. Loading user-supplied template packs from a
   directory or git repo is a V2 seam, not V1.
2. **Offline and deterministic.** Generation makes no network calls. Spring
   metadata (Boot version, Java versions, dependency catalog) is bundled data
   that is refreshed per autumn release. start.spring.io is a behavioral
   reference (what a correct Boot project contains), never a code source:
   nothing is copied or ported from `spring-io/initializr`.
3. **One Spring Boot version per autumn release.** Today that is 4.2.0, the
   current start.spring.io default. Choosing a Boot version is deferred.
4. **V1 Spring matrix:** build tool Gradle (Kotlin DSL), Gradle (Groovy DSL),
   Maven × language Java, Kotlin × packaging jar, war × config `.properties`,
   `.yaml`, plus a curated catalog of 27 dependencies.
5. **Defaults:** Gradle (Kotlin DSL), Java, Java 25 (the latest LTS), jar,
   `.properties`, group `com.example`. Every default lives in one place.
6. **Interactive and scriptable.** On a TTY, autumn prompts for any option not
   given as a flag. Every option is also a flag, so scripts need no TTY.
7. **Approved runtime dependencies:** `spf13/cobra` (commands, help and
   completion), `charmbracelet/huh` (prompts) and `go.yaml.in/yaml/v3`
   (catalog data). Versions are verified at implementation time.
8. **Generated projects include build wrappers** (`mvnw`, `gradlew`), stored
   in this repo as vendored, byte-exact assets, as start.spring.io does.
9. **No stored output snapshots.** Tests generate in memory and assert on
   structure and key content. The repository holds no golden files.
10. **End-to-end builds run locally only** (`make e2e`). There is no CI job for
    them.

## Objective

autumn is a CLI that scaffolds new, ready-to-build application projects from
templates. V1 ships one backend stack, Spring Boot. The real deliverable is
the architecture: a stack-agnostic engine where adding a framework, a
language or a shared concern means adding a package, not editing existing
ones. Frontend and fullstack stacks come later and must fit without
redesign.

**Users**

- *Application developers* run `autumn new spring my-service` and get a
  project that builds on the first try, with the dependencies, Docker Compose
  services and test containers they picked.
- *Stack authors* (contributors to autumn) add a framework or language by
  following `docs/adding-a-stack.md`. They write one new package, add one line
  to the composition root and get a conformance test suite for free.

**User stories**

- As a developer, I can list the available stacks and see each stack's
  options and dependency catalog without leaving the terminal.
- As a developer, I can generate a Spring Boot project interactively or
  fully from flags, and it builds and passes its own tests unmodified.
- As a developer, when I pick a database or broker plus Docker Compose, I get
  a working `compose.yaml`. When I pick Testcontainers, I get matching
  container beans for tests.
- As a developer, I can preview exactly what would be written (`--dry-run`),
  and a failed or interrupted run never leaves a half-written project behind.
- As a stack author, I can add a new framework (say Quarkus, on the existing
  JVM ecosystem) or a new ecosystem (say Node with NestJS) without touching the
  engine, the CLI, the facets or any other stack.

## Domain vocabulary

| Term | Meaning |
|---|---|
| **Kind** | What a stack produces: `backend`, `frontend` or `fullstack`. V1 has backend only. |
| **Stack** | A selectable generator, such as `spring`. It owns its option schema, catalog, templates and generation logic. |
| **Ecosystem** | A language family's toolchain, shared by many stacks. `jvm` covers the Java and Kotlin languages, the Maven and Gradle build systems, wrappers and source layout. |
| **Facet** | A cross-stack concern that owns one project-level output: its data type, the helpers stacks call to add data, and its template. Examples: `compose` (`compose.yaml`), `helpdoc` (`HELP.md`), `gitignore` (`.gitignore`). The engine renders every facet. |
| **Option schema** | A stack's declarative list of inputs: id, type, choices, default, validation. The CLI derives flags, help, prompts and completion from it. |
| **Catalog** | A stack's bundled data, such as Spring's Boot version, Java versions, dependencies and services. |
| **Selector** | A declarative condition on option values, such as `{language: kotlin}` or `{dependencies: testcontainers}`, used in catalogs and template layers. |
| **Layer** | A directory of templates rendered as a unit, such as `base/`, `lang/kotlin/` or `packaging/war/`. Variants are built by stacking layers, not by branching inside templates. |
| **Contributor** | One small, ordered step of a stack's generation, over a typed config. |
| **File tree** | The in-memory result of generation. Nothing touches disk until the writer materializes it. |
| **Composition root** | `internal/app`, the only code that names concrete stacks and facets. |

The word "feature" is deliberately unused inside the codebase. It stays free
for user-selectable add-ons (as in "pick features: router, linting"), which
frontend stacks will need.

## Architecture

### Dependency rule

Arrows point one way only. Lint (`depguard`) and an architecture test enforce
this.

```
cmd/autumn ──▶ cli ──▶ app (composition root) ──▶ stacks/* ──▶ ecosystems/* ──┐
                │                               │            └──▶ facets/* ────┤
                └───────────────────────────────┴───────────────────────────────▶ scaffold (engine)
```

- `scaffold/...` (the engine) imports nothing under `stacks/`, `ecosystems/`,
  `facets/`, `app/` or `cli/`, and never mentions a stack by name.
- `facets/*` import only `scaffold/...`. A facet never imports another facet.
- `ecosystems/*` import only `scaffold/...` and `facets/*`.
- `stacks/*` import `scaffold/...`, `ecosystems/*` and `facets/*`. They
  never import another stack.
- `cli` imports `scaffold/...` and `app`. It never imports a concrete stack.
- Nothing under `internal/` except `cli` (TTY detection) touches process I/O.
  Nothing imports `net` or `net/http`.

### Generation pipeline

```
 flags ─┐
prompts ┼─▶ 1 Resolve ─▶ 2 Generate ─▶ 3 Facets ──▶ 4 Write
defaults┘    option       stack         compose,       atomic, or
             schema →     contributors  HELP.md,       --dry-run
             Values       → Project     .gitignore     listing
             (validated)  (tree+data)   → tree
```

1. **Resolve.** Merge values with the precedence flag > prompt > default.
   Derived defaults are allowed, for example `package` from `group` and
   `artifact`. Then validate types, choices, per-option rules and cross-option
   constraints. All problems are reported together as a usage error (exit 2).
2. **Generate.** `Stack.Generate` converts `Values` into the stack's typed
   config and runs its ordered contributor list. Contributors add files to the
   tree (by rendering layers) and add data to facets through each facet's
   helpers. Stacks never touch the filesystem.
3. **Facets.** The engine renders every registered facet. A facet writes its
   file only when it holds data, so stacks opt in by contributing data.
4. **Write.** The writer materializes the tree into the target directory
   all-or-nothing: on error or interrupt nothing is left behind. With
   `--dry-run` it lists the tree on stdout and writes nothing.

### Core abstractions (engine, `internal/scaffold`)

| Abstraction | Responsibility |
|---|---|
| `Stack` | `Descriptor()` returns static metadata and the option schema. `Generate(ctx, Values, *Project)` fills the project. |
| `Descriptor` | ID (kebab-case, unique), display name, `Kind`, description, `option.Schema`. |
| `Registry` | Holds stacks. Built explicitly at the composition root (no `init()`, no globals). Rejects duplicate IDs and lists stacks by kind. |
| `Facet` | `Name()` and `Render(ctx, *Project)`. Registered at the composition root like stacks. |
| `Project` | Name, `*filetree.Tree` and a typed data store, `scaffold.Slot[T](p) *T`. Each facet package keeps its own data in a slot, so `Project` never changes when a facet is added. Stacks call facet helpers (`compose.AddService(p, s)`) and never touch slots directly. |
| `Contributor[C]` | One generation step over a stack's typed config `C`. `scaffold.Contribute(ctx, cfg, p, steps...)` runs them in order and stops at the first error. |
| `Generator` | A facade the CLI calls: resolve, generate, render facets, then return the tree. |
| `option` | `Schema`, `Option` (string, bool, enum, multi-enum with categories), `Values`, `Selector`, resolution and validation. |
| `filetree` | Slash-separated relative paths. Rejects absolute paths, `..` and duplicate paths. Supports files with a mode and empty directories. Walks in sorted order. |
| `render` | Wraps `text/template` with a curated FuncMap and renders overlay layers from an `fs.FS`. |
| `write` | Atomic materialization and the dry-run listing. Converts paths with `filepath.FromSlash`. |
| `scaffoldtest` | The conformance suite every stack must pass, a fake stack and assertion helpers (path sets, XML and YAML queries). |

### Template conventions

One set of rules applies to every stack, ecosystem and facet:

- **Layers.** A stack chooses which layer directories apply, either in code
  (`lang/` + language) or through catalog selectors. Each file in a chosen
  layer maps to the same relative path in the output. Two layers writing the
  same path is an error: split variants into separate layers instead of
  overriding.
- **`.tmpl` suffix.** The file is rendered with `text/template` against the
  owner's typed data struct, and the suffix is dropped. Files without the
  suffix are copied byte-exact, which is how binary wrappers are handled.
- **Path placeholders.** A path segment may contain plain field references,
  such as `src/main/java/{{.PackagePath}}/{{.AppClass}}.java.tmpl`. Go's
  embed and module-zip rules accept these names. The rendered path is cleaned
  and validated.
- **Name prefixes.** `dot_` becomes `.` (`dot_gitattributes` becomes
  `.gitattributes`). This keeps dotfiles from affecting autumn's own repo.
  `executable_` sets mode `0755` (`executable_mvnw`).
- **FuncMap** (shared and small): case conversion (`camel`, `pascal`,
  `kebab`, `snake`), `pkgPath`, `join`, `indent`, and escapers for each output
  format (`xml`, `javaString`, `kotlinString`, `yamlString`). Ecosystems may
  add their own functions; they never go into the shared FuncMap.
- **Escaping.** Identifiers (package, artifact, class names) are strictly
  validated, so templates use them as they are. Free text such as
  `description` is always escaped for the target format.
- **Determinism.** No timestamps and no map-order dependence. Line endings are
  LF, except vendored assets, which keep their bytes; autumn's own
  `.gitattributes` marks them `-text`.

### Extension recipes (the open/closed contract)

| To add… | You create | You edit | You never touch |
|---|---|---|---|
| A framework on an existing ecosystem (Quarkus on JVM) | `internal/stacks/quarkus/` (descriptor, config, contributors, catalog, templates, scenario tests) | one line in `internal/app` | engine, CLI, facets, `jvm`, other stacks |
| A new ecosystem and framework (Node + NestJS) | `internal/ecosystems/node/` (languages, package-manager strategies, ignore sections) and `internal/stacks/nestjs/` | one line in `internal/app` | engine, CLI, facets, `jvm`, `spring` |
| A JVM language or build tool (Groovy, Maven `-build`) | a strategy file and templates in `jvm` | the enum in `jvm`, plus each stack that opts in (its schema and a `lang/<x>/` layer) | engine, CLI, facets |
| A Spring dependency | — | `catalog.yaml` (a layer too if it needs files), plus a scenario-test row | everything else |
| A facet (Dockerfile, CI workflow, README) | `internal/facets/<name>/` (data type, helpers, template) | one line in `internal/app`, plus each stack that opts in by calling the facet's helpers | engine, CLI, other facets |
| Fullstack (later) | a composite stack that mounts child stacks under sub-paths sharing facet data | engine adds `Project.Mount(prefix)` (planned seam) | existing stacks |

### Design patterns, and where they apply

| Pattern | Where | Why |
|---|---|---|
| Explicit registry | `scaffold.Registry`, filled in `app` | The engine finds stacks without knowing them. No `init()` or globals. |
| Strategy | `jvm.Language`, `jvm.BuildSystem` (Maven, Gradle Groovy, Gradle Kotlin) | Swap toolchain behavior without branching. |
| Pipeline of contributors | `scaffold.Contribute`, plus each stack's `contributors.go` | One ordered list says everything a stack generates. |
| Builder | `jvm.Build`, `filetree.Tree` | Many contributors accumulate state, then one renderer emits it. |
| Extension object (typed slots) | `scaffold.Slot[T]` | New facets do not change `Project`. |
| Adapter | `cli` turns `option.Schema` into flags, help, prompts and completion | The CLI has zero stack knowledge. |
| Specification | `option.Selector` (`when:`) | Conditions are declarative data, not scattered `if`s. |
| Overlay | `render` layers | Variants come from composition, not template branching. |
| Facade | `scaffold.Generator` | One entry point for the CLI. |
| Composite (V2) | fullstack stack | Combines backend and frontend stacks. |

### Spring stack (V1 scope)

**Options.** The `jvm` options are reused and the Spring-specific ones are
added. Flags carry the option IDs:

| Option | Values (default first) | Source |
|---|---|---|
| `name` | positional `[directory]` basename | scaffold |
| `description` | `Demo project for Spring Boot` | scaffold |
| `group` | `com.example` | jvm |
| `artifact` | `name`, sanitized | jvm |
| `package` | `<group>.<artifact>`, sanitized | jvm |
| `project-version` | `0.0.1-SNAPSHOT` | jvm |
| `build` | `gradle-kotlin`, `gradle-groovy`, `maven` | jvm |
| `language` | `java`, `kotlin` | jvm |
| `java-version` | `25`, plus every other version in the catalog (today 17, 21, 27) | jvm, with values from the Spring catalog |
| `packaging` | `jar`, `war` | spring |
| `config-format` | `properties`, `yaml` | spring |
| `dependencies` | comma-separated catalog IDs | spring |

**Catalog** (`catalog.yaml`, strict decoding). It holds the Boot version,
supported Java versions, dependencies grouped by category and service
definitions. Each dependency has an ID, name, description, artifacts (each
with scope and an optional `when:` selector), an optional service, optional
template layers and help links. Dependency IDs match start.spring.io's for
familiarity. The V1 set (Lombok is intentionally excluded):

- Developer tools: `devtools`, `configuration-processor`, `docker-compose`
- Web: `web`, `webflux`, `validation`, `thymeleaf`
- Security: `security`, `oauth2-client`, `oauth2-resource-server`
- SQL: `jdbc`, `data-jdbc`, `data-jpa`, `flyway`, `liquibase`, `postgresql`, `mysql`, `mariadb`, `h2`
- NoSQL: `data-redis`, `data-mongodb`
- Messaging: `kafka`, `rabbitmq`
- Ops and observability: `actuator`, `prometheus`
- I/O: `cache`
- Testing: `testcontainers`

The services are `postgres`, `mysql`, `mariadb`, `redis`, `mongodb`, `kafka`
and `rabbitmq`. Each has a compose definition and a Testcontainers mapping.
Artifact coordinates, images and plugin versions are verified against
official Spring and Testcontainers docs for the pinned Boot version when they
are written.

**What a generated project contains.**

| Output | When |
|---|---|
| Build file and settings file for the chosen build tool, plus its wrapper | always |
| Main application class and a `contextLoads` test | always |
| `application.properties` or `application.yaml` with `spring.application.name` | always |
| `ServletInitializer` | packaging is `war` |
| `static/` and `templates/` resource directories | `web` or `thymeleaf` |
| Kotlin compiler plugins and settings (`spring`; `jpa` with `data-jpa`) and Kotlin support libraries | language is `kotlin` |
| `compose.yaml` with the selected services | `docker-compose` and at least one service-backed dependency |
| `TestcontainersConfiguration` (`@ServiceConnection` beans) and `Test<App>Application` | `testcontainers` and at least one service-backed dependency |
| `HELP.md`: reference docs, guides, and Docker Compose, Testcontainers and Maven-parent notes as applicable | always |
| `.gitignore` (build tool and IDE sections) and `.gitattributes` (wrapper line endings) | always |

## Tech Stack

- Go 1.27.4 (from `go.mod`). Stdlib `text/template`, `embed`, `io/fs`,
  `encoding/xml` (test assertions), `log/slog`.
- Runtime dependencies (approved): `github.com/spf13/cobra`,
  `github.com/charmbracelet/huh` (or its current module path),
  `go.yaml.in/yaml/v3`. Use the latest stable versions, checked on
  pkg.go.dev at implementation time.
- Lint: the existing golangci-lint v2 config plus `depguard` rules for the
  dependency rule above.
- Generated output targets Spring Boot 4.2.0 and the Maven and Gradle wrapper
  versions that start.spring.io currently emits, verified when vendored.

## Commands

**User-facing CLI**

```sh
autumn list                                   # stacks grouped by kind
autumn describe spring                        # options, defaults, dependency catalog by category
autumn new spring demo                        # prompts on a TTY; defaults otherwise
autumn new spring demo --no-input \
  --build=maven --language=kotlin --java-version=21 \
  --group=com.acme --package=com.acme.demo \
  --packaging=jar --config-format=yaml \
  --dependencies=web,data-jpa,postgresql,docker-compose,testcontainers
autumn new spring demo --dry-run              # list files on stdout, write nothing
autumn new spring --help                      # stack options, generated from the schema
autumn completion zsh                         # shell completion, including choice values
autumn --version
```

Exit codes stay as they are: `0` success, `1` runtime error (for example a
non-empty target directory), `2` invalid usage (all validation errors
listed), `130` interrupted.

Streams: generated-file listings and `list`/`describe` output go to stdout.
Prompts, progress, the summary and next steps go to stderr.

**Development**

```sh
make tools                                    # pinned linters and git hooks (existing)
make check                                    # fmt-check, lint, test (race), vuln: what CI runs
make test                                     # unit, scenario and conformance tests (offline)
make e2e                                      # new, local only: build generated projects with a real JDK
make build && ./bin/autumn new spring /tmp/x --no-input
make run ARGS="new spring demo --dry-run"     # inspect generated output without writing it
```

`make e2e` needs JDK 25 on `PATH` and network access to Maven Central and the
Gradle distribution server.

## Project Structure

```
cmd/autumn/main.go                   Entrypoint only (unchanged)
internal/
├── cli/                             CLI adapter (cobra); knows the engine, never a concrete stack
│   ├── cli.go                       Run(ctx, args, streams) int; exit-code mapping (kept)
│   ├── new.go                       `new`, plus one generated subcommand per registered stack
│   ├── list.go, describe.go
│   ├── flags.go                     option.Schema → flags, help and completion
│   └── prompt.go                    option.Schema → interactive form (TTY only)
├── app/app.go                       Composition root: the only list of stacks and facets
├── scaffold/                        Engine (stack-agnostic)
│   ├── stack.go                     Stack, Descriptor, Kind
│   ├── registry.go
│   ├── facet.go                     Facet
│   ├── project.go                   Project, Slot[T]
│   ├── contributor.go               Contributor[C], Contribute
│   ├── generator.go                 Generator facade
│   ├── option/                      Schema, Option, Values, Selector, resolve and validate
│   ├── filetree/                    in-memory tree, path safety, conflicts
│   ├── render/                      templates, FuncMap, layers, naming conventions
│   ├── write/                       atomic write, dry-run listing
│   └── scaffoldtest/                conformance suite, fake stack, assertion helpers
├── facets/                          Cross-stack concerns; each owns its data type, helpers and template
│   ├── compose/                     compose.yaml
│   ├── helpdoc/                     HELP.md
│   └── gitignore/                   .gitignore
├── ecosystems/
│   └── jvm/                         languages, build systems, Build model, shared options,
│       └── templates/               validators; build files, vendored wrappers, dot_gitattributes
└── stacks/
    └── spring/
        ├── stack.go                 Descriptor and Generate
        ├── config.go                Values → typed config
        ├── contributors.go          the ordered list of everything Spring generates
        ├── catalog.go, catalog.yaml
        ├── scenarios_test.go        table-driven generation scenarios (assertion-based)
        └── templates/               base/, lang/{java,kotlin}/, packaging/war/, config/{properties,yaml}/,
                                     web/, testcontainers/{java,kotlin}/, help/
test/e2e/                            build tag `e2e`: generate and build real projects (local only)
docs/adr/0001-stack-architecture.md  why: compiled stacks, layers, facets, dependency rule
docs/adding-a-stack.md               onboarding guide with a worked example
scripts/update-wrappers.sh           refresh vendored wrappers (pinned versions and checksums)
```

`internal/config/` stays reserved. User configuration files are deferred.

## Code Style

The existing CONTRIBUTING conventions apply: gofumpt and goimports, injected
streams, `ctx` first, wrapped errors, no `init()` or globals, and no
`utils`/`common`/`helpers` packages. The examples below show the intended
shape.

```go
// internal/scaffold/stack.go
// Stack is a self-contained project generator. Implementations must be pure:
// all output goes to p; no filesystem, network or process access.
type Stack interface {
	Descriptor() Descriptor
	Generate(ctx context.Context, in option.Values, p *Project) error
}

// internal/stacks/spring/stack.go
func (s *Stack) Generate(ctx context.Context, in option.Values, p *scaffold.Project) error {
	cfg, err := newConfig(in, s.catalog)
	if err != nil {
		return fmt.Errorf("spring: resolving config: %w", err)
	}
	return scaffold.Contribute(ctx, cfg, p, s.contributors()...)
}

// internal/stacks/spring/contributors.go: the one place that lists what Spring generates.
// Model contributors come first; emitters run last, once the model is complete.
func (s *Stack) contributors() []scaffold.Contributor[*config] {
	return []scaffold.Contributor[*config]{
		bootPlatform{},     // Boot plugin, BOM or parent
		catalogArtifacts{}, // selected dependencies → build deps, services, help links
		kotlinSupport{},    // compiler plugins and libraries (Kotlin only)
		warPackaging{},     // ServletInitializer, provided Tomcat (war only)
		dockerCompose{},    // services → compose facet
		testcontainers{},   // services → container beans
		buildFile{},        // jvm.BuildSystem strategy renders build files and wrapper
		sourceLayers{},     // base, lang/<l>, packaging/<p>, config/<f>, dependency layers
	}
}
```

```yaml
# internal/stacks/spring/catalog.yaml (shape only; coordinates verified at implementation)
- id: web
  name: Spring Web
  category: Web
  artifacts:
    - { group: org.springframework.boot, artifact: spring-boot-starter-webmvc }
    - { group: org.springframework.boot, artifact: spring-boot-starter-webmvc-test, scope: test }
    - { group: tools.jackson.module, artifact: jackson-module-kotlin, when: { language: kotlin } }
  layers: [web]
- id: postgresql
  name: PostgreSQL Driver
  category: SQL
  artifacts:
    - { group: org.postgresql, artifact: postgresql, scope: runtime }
  service: postgres
  links:
    - { rel: reference, title: PostgreSQL JDBC, href: https://jdbc.postgresql.org/documentation/ }
```

```
{{/* internal/stacks/spring/templates/lang/java/src/main/java/{{.PackagePath}}/{{.AppClass}}.java.tmpl */}}
package {{ .Package }};

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

@SpringBootApplication
public class {{ .AppClass }} {

	public static void main(String[] args) {
		SpringApplication.run({{ .AppClass }}.class, args);
	}

}
```

**Naming.** Stack, option, dependency and layer IDs are kebab-case and stable
once released. Go packages are short and singular (`spring`, `jvm`,
`compose`). Exported identifiers do not repeat the package name
(`spring.Stack`, not `spring.SpringStack`).

## Testing Strategy

Tests never store generated output. Each test generates in memory and states
its expectations inline, so a template change touches only the assertions
that care about it.

| Level | What | Where | Runs in |
|---|---|---|---|
| Unit (table-driven) | option resolution, precedence, derived defaults, validation, selectors; filetree path safety and conflicts; FuncMap and escapers; writer atomicity and cleanup; registry; jvm validators | next to the code (`*_test.go`) | `make test` |
| Scenario (assertion-based) | Table rows give inputs plus expectations: required and forbidden paths, file modes, and content checks. Structured files are parsed and queried: `pom.xml` with `encoding/xml`, `compose.yaml` and `application.yaml` with YAML. Gradle scripts and sources use targeted contains-checks (package line, class name, dependency coordinates). Spring rows: each build tool × language with defaults; `war`; `yaml`; Docker Compose plus each service; Testcontainers plus each service; every dependency for each language | `internal/stacks/spring`, `internal/facets/*`, `internal/ecosystems/jvm` | `make test` |
| Conformance | `scaffoldtest.Run(t, stack)`, required for every stack: descriptor valid (kebab-case IDs, defaults among choices, unique options), generates with defaults, every catalog entry generates with every compatible language, all paths clean and relative, no conflicts, output byte-identical across two runs | each stack's package | `make test` |
| Engine with fake stack | generator, facets and CLI exercised against `scaffoldtest`'s fake stack. This proves the engine and CLI work for a stack they have never heard of | `internal/scaffold`, `internal/cli` | `make test` |
| CLI in-process | `cli.Run` with buffer streams: help and stack help, `list`, `describe`, flag parsing, exit codes, `--dry-run`, non-empty target directory, interrupt cleanup; prompts through a fake prompter | `internal/cli` | `make test` |
| Architecture | `depguard` rules, plus a test that walks `go list -deps` and asserts the dependency rule | `.golangci.yml`, `internal/app` | `make lint`, `make test` |
| End-to-end | build the binary, generate the matrix, run `./mvnw -q verify` or `./gradlew build` on JDK 25. Sets with service-backed dependencies are compile-only (`test-compile` or `testClasses`), so no Docker is needed | `test/e2e` (build tag `e2e`) | `make e2e`, locally; not in CI |

Since templates are only proven to build by `make e2e`, it is the gate before
merging any change under `internal/ecosystems/jvm`, `internal/stacks/spring`
or `internal/scaffold/render`.

Coverage target: at least 85% of statements in `internal/scaffold/...`,
`internal/facets/...` and `internal/ecosystems/...`. Scenario and
conformance tests cover the stack packages.

## Boundaries

**Always**

- Keep stack-specific knowledge inside its stack package, toolchain knowledge
  inside its ecosystem package, and cross-stack concerns inside a facet.
- Register stacks and facets only in `internal/app`.
- Express conditions as selectors or layers. Do not scatter `if` branches in
  templates.
- Make every new stack pass the conformance suite and ship scenario tests.
- Verify versions, coordinates and images against official docs before
  adding them to a catalog.
- Run `make check` before every commit, and `make e2e` before merging changes
  to `jvm`, `spring` or `scaffold/render`.

**Ask first**

- Adding any runtime dependency beyond the three approved here.
- Changing the engine contracts: `Stack`, `Facet`, `Contributor`,
  `option.Schema`, the slot API or the template conventions.
- Bumping the pinned Spring Boot version, or adding or removing catalog
  entries outside a planned task.
- Changing CI workflows.
- Anything that executes external commands during generation (git, build
  tools).

**Never**

- Copy or port code, templates or data files from `spring-io/initializr`.
- Commit generated-output snapshots (golden files) to the repository.
- Make network calls during generation.
- Write outside the target directory, overwrite existing files, or leave a
  partial project after a failure or interrupt.
- Add stack-specific branches (`if id == "spring"`) to the engine, CLI or
  facets.
- Use `init()` self-registration or mutable globals.
- Import one stack from another.

## Success Criteria

1. `autumn new spring demo --no-input` creates `./demo` (Gradle Kotlin DSL,
   Java 25), and `./gradlew build` passes inside it (e2e).
2. For each of the 6 build × language combinations, with jar and with war,
   the generated project builds and its `contextLoads` test passes (e2e).
3. For each language, a project with every catalog dependency compiles,
   including its tests (e2e).
4. `--dependencies=postgresql,docker-compose` produces a `compose.yaml` with a
   `postgres` service and a Docker Compose section in `HELP.md`. Without
   `docker-compose`, no `compose.yaml` is generated (scenario test).
5. `--dependencies=postgresql,testcontainers` produces a
   `TestcontainersConfiguration` with a PostgreSQL `@ServiceConnection` bean
   and the matching test dependency, for both Java and Kotlin (scenario test).
6. Invalid input exits with code 2 and lists every problem at once: an unknown
   dependency ID, an invalid package name, an invalid artifact ID, an invalid
   enum value (CLI test).
7. A non-empty target directory exits with code 1 and writes nothing. An
   interrupt mid-write exits with code 130 and leaves no files (CLI and writer
   tests).
8. `--dry-run` prints the sorted file list on stdout and creates nothing.
9. Output is deterministic and OS-independent: two runs are byte-identical,
   paths are slash-separated, and rendered files use LF (conformance test).
10. Engine, facet, ecosystem and stack packages import no `net` packages,
    and the dependency rule holds (lint and architecture test).
11. The engine and CLI test suites pass using only the fake stack. A grep
    for `spring` under `internal/scaffold`, `internal/cli` and
    `internal/facets` finds nothing.
12. `autumn list` shows `spring` under Backend. `autumn describe spring` and
    `autumn new spring --help` show every option with its default and choices,
    and the catalog grouped by category, all derived from the schema.
13. On a TTY, `autumn new spring` prompts only for options not given as flags.
    Without a TTY, or with `--no-input`, it never prompts.
14. `docs/adding-a-stack.md` walks through adding a framework, and
    `docs/adr/0001-stack-architecture.md` records the decisions in this spec.
15. `make check` passes, coverage targets are met, and the repository holds
    no generated-output snapshots.

## Out of Scope (Deferred)

- Frontend and fullstack stacks. `Kind` and the planned
  `Project.Mount(prefix)` keep the door open.
- Groovy language, choosing a Boot version (multi-version metadata and
  compatibility ranges) and build-file-only project types: they add matrix
  size, not architecture.
- The full start.spring.io catalog (213 entries), Spring Cloud and
  third-party BOMs, and GraalVM native: V1 proves the catalog shape with a
  curated set.
- Declarative or external template packs (a stack loaded from a directory or
  git repo): this is the V2 path, enabled by keeping the catalog and templates
  as data.
- Fetching live metadata from start.spring.io: it conflicts with offline,
  deterministic output.
- User config and presets (`~/.config/autumn`), saved answers,
  `autumn add <dependency>` on an existing project, regeneration and
  upgrades.
- Post-generation actions: `git init`, running the build, opening an IDE.
- More facets: README, Dockerfile, CI workflow, `.editorconfig`.
- A CI job for `make e2e`.
- `--force` and merging into non-empty directories, JSON output for
  `list`/`describe`, and "did you mean" suggestions.
- Release distribution (GoReleaser, Homebrew).

## Open Questions

None.
