# Implementation Plan: autumn V1 — template-driven scaffolding, Spring Boot backend

Source spec: SPEC.md

## Overview

Build the stack-agnostic scaffolding engine and the first stack, Spring Boot,
in thin, verifiable steps. First lay the engine foundation and prove it end
to end with a fake stack. Then the CLI goes onto that engine, and the
smallest real slice (the default Spring project) goes all the way to a green
`./gradlew build`. After that the slice widens: build tools, Kotlin,
packaging, the dependency catalog with Docker Compose and Testcontainers,
then prompts and docs. Every task leaves `make check` green.

## Architecture Decisions

These come from the approved spec. Their consequences for the build order:

- **The engine comes first, and is tested only through a fake stack.** That
  proves the open/closed contract before Spring exists. The dependency rule
  is enforced (Task 9) before any stack code lands.
- **The engine contracts freeze at Checkpoint A.** After that, changing
  `Stack`, `Facet`, `Contributor`, `Slot` or `option.Schema` is an "ask
  first" change under the spec.
- **The first real slice is the default project** (Gradle Kotlin DSL, Java 25,
  jar, `.properties`), because it is what `autumn new spring demo` produces.
  `make e2e` lands right after it (Task 17), so template correctness is
  proven early rather than at the end.
- **Supporting pieces land with their first consumer, so there is no
  speculative code.**
  - `option.Selector` arrives with the dependency catalog (Task 25).
  - The YAML assertion helper arrives with the YAML config format (Task 24).
  - The compose facet arrives just before the service-backed dependencies (Task 27).
- **Each runtime dependency arrives in the task that needs it:** cobra in
  Task 7, `go.yaml.in/yaml/v3` in Task 15, huh in Task 30. Each is the latest
  stable version, checked on pkg.go.dev at that time.
- **CLI streams.** Help and usage stay on stderr, as they are today. Program
  output (`list`, `describe`, the `--dry-run` listing) goes to stdout. Prompts,
  progress and the summary go to stderr. The `Run(ctx, args, streams) int`
  contract and the exit codes are unchanged.
- **Coordinates are verified when written.** Every artifact, plugin, image and
  wrapper version is checked against official docs for Spring Boot 4.2.0, and
  the PR notes the source.
- **No golden files.** Scenario tests assert inline: required and forbidden
  paths, parsed XML or YAML, and targeted contains-checks.
- **Local toolchain is ready for `make e2e`:** JDK 25 (GraalVM CE 25.0.5),
  Gradle and Docker are installed. Maven is not, and the Maven wrapper means
  it is not needed.

## Dependency Graph

```
 1 filetree ─┐
 2 option ───┼─▶ 4 core types ─▶ 5 generation flow ─┬─▶ 6 write ─▶ 7 cobra + list ─▶ 8 new ─┬─▶ 10 describe ─▶ 30 prompts
 3 render ───┘                                      │                    │                  │
                                                    │                    └─▶ 9 arch guard   │
                                                    ├─▶ 11 conformance + assertions ────────┤
                                                    └─▶ 27 compose facet                    │
 2 ─▶ 12 jvm options ─┬─▶ 14 Build + Gradle Kotlin DSL ──┐                                  │
      13 wrappers ────┘                                  ├─▶ 16 spring build ─▶ 17 e2e      │
      12 ─▶ 15 spring skeleton ◀─────────────────────────┼──────────────────────────────────┘
                                                         │
 16 ─▶ 18 gitignore facet, 19 helpdoc facet, 24 yaml config
 17 ─▶ 20 Gradle Groovy ─┐
 17 ─▶ 21 Maven ─────────┴─▶ 22 Kotlin ─▶ 23 war
 19 + 22 ─▶ 25 catalog + selector ─▶ 26 more deps ─┐
                          24 ─▶ 27 compose facet ──┴─▶ 28 services + compose ─▶ 29 Testcontainers ─▶ 31 docs
```

## Task List

Full detail (acceptance criteria, verification, files) is in `tasks/todo.md`.
This is the ordered index.

### Phase 1: Engine foundation

- [x] Task 1: `filetree`: in-memory tree with path safety (S)
- [x] Task 2: `option`: schema, values, resolution, aggregated validation (M)
- [x] Task 3: `render`: templates, FuncMap, layers, naming conventions (M)
- [x] Task 4: scaffold core types: Stack, Registry, Project and Slot (S)
- [x] Task 5: generation flow: Facet, Contributor, Generator, fake stack (M)
- [x] Task 6: `write`: atomic materialization and dry-run listing (M)

### Checkpoint A: Engine works end to end with a fake stack; contracts frozen

### Phase 2: CLI on the engine

- [x] Task 7: Move the CLI to cobra, add the `app` composition root and `autumn list` (M)
- [x] Task 8: `autumn new <stack>`: commands and flags generated from the schema (M)
- [x] Task 9: Architecture guard: depguard rules and a dependency-rule test (S)
- [x] Task 10: `autumn describe <stack>` and per-stack help (S)
- [x] Task 11: `scaffoldtest`: conformance suite and assertion helpers (M)

### Checkpoint B: CLI drives the fake stack; the architecture is enforced

### Phase 3: First real slice, the default Spring project

- [x] Task 12: `jvm`: languages, shared options, validators (M)
- [x] Task 13: Vendored Maven and Gradle wrappers and the update script (M)
- [x] Task 14: `jvm`: Build model and the Gradle Kotlin DSL build system (M)
- [x] Task 15: `spring` stack skeleton: descriptor, catalog, source layers (M)
- [x] Task 16: `spring` build file: the default project is complete (S)
- [x] Task 17: `make e2e` harness, with the default project building on JDK 25 (S)
- [x] Task 18: `gitignore` facet, with jvm and Spring opting in (M)
- [x] Task 19: `helpdoc` facet, with Spring's base HELP.md (M)

### Checkpoint C: `autumn new spring demo` builds (spec success criterion 1)

### Phase 4: Widen the Spring matrix

- [x] Task 20: Gradle Groovy DSL build system (M)
- [x] Task 21: Maven build system (M)
- [x] Task 22: Kotlin language support in Spring (M)
- [x] Task 23: war packaging (M)
- [x] Task 24: YAML config format (S)

### Checkpoint D: Every build × language × packaging combination builds (spec success criterion 2)

### Phase 5: Dependency catalog

- [ ] Task 25: Catalog dependencies, `option.Selector` and the `dependencies` option (first entries) (M)
- [ ] Task 26: The remaining dependencies that need no services (M)
- [ ] Task 27: `compose` facet (S)
- [ ] Task 28: Service-backed dependencies and Docker Compose in Spring (M)
- [ ] Task 29: Testcontainers support, plus the every-dependency e2e case (M)

### Checkpoint E: Catalog complete (spec success criteria 3, 4 and 5)

### Phase 6: Interaction and documentation

- [ ] Task 30: Interactive prompts (M)
- [ ] Task 31: ADR-0001, the adding-a-stack guide, README and CONTRIBUTING (S)

### Checkpoint F: V1 complete (all 15 spec success criteria)

## Parallelization

- **Safe in parallel:**
  - Tasks 1 and 2.
  - Task 13 (wrappers) alongside Task 12.
  - Tasks 18, 19 and 24 once Task 16 is done.
  - Tasks 20 and 21.
  - Task 27 alongside Phase 4 (only its YAML assertions wait for Task 24).
- **Must be sequential:**
  - Tasks 4 and 5 before anything that uses the engine.
  - 12, then 14, then 16.
  - 22 after both 20 and 21.
  - 25 before 26, 28 and 29, which share the catalog format.

## Risks and Mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| Spring Boot 4.2 coordinates differ from what we assume (modular starters such as `spring-boot-starter-webmvc`, per-technology test starters, Jackson 3, Testcontainers 2 artifact names) | High | Verify every coordinate against the Boot 4.2.0 reference docs when it is written. `make e2e` builds real projects from Task 17 onward. start.spring.io output may be used as a behavioral oracle only. |
| The pinned Kotlin version may not support the newest catalog Java versions (25, 27) | Med | Task 22 checks Kotlin's supported JVM targets. If needed, add a cross-option constraint through the option schema, with a CLI test. |
| `liquibase` (and possibly `flyway`) fail `contextLoads` without a changelog or migrations | Med | Full-dependency e2e rows are compile-only by design. Task 26 checks whether Boot 4.2 needs a starter changelog, and the catalog adds a layer if so. |
| Cobra dynamic subcommands and the flag-to-schema mapping (positional `[directory]` to `name`, comma lists, completion) get awkward | Med | Task 8 handles it in isolation with the fake stack before Spring exists. The adapter is one file, so a rework stays local. |
| Atomic writes behave differently on Windows (rename into an existing empty directory) | Med | Use two strategies (temporary sibling plus rename for a new target; tracked rollback for an existing empty one), with writer tests for both. CI builds on Windows; unit tests run on Linux. |
| Vendored wrapper files get line-ending-normalized by git (`*.cmd`, `*.bat`) | Med | Task 13 adds `-text` rules to `.gitattributes`. The update script verifies the official checksums, and a test compares embedded bytes with the recorded sums. |
| Assertion-based tests miss template regressions that goldens would catch | Med | Conformance checks determinism and path hygiene for every stack. Scenario rows cover every option value and every dependency. `make e2e` is the required gate before merging JVM or Spring changes. |
| The scope (31 tasks) is large for one PR | Med | One commit per task keeps the PR reviewable commit by commit. Checkpoint gates keep the branch green throughout. |
| huh's API or module path has changed (v2 under `charm.land`) | Low | Verify on pkg.go.dev in Task 30. The prompter interface isolates it to one file. |

## Delivery

All work goes on one feature branch, `feat/scaffold-engine-spring`, and ships
as a single PR to `main`.

- **One commit per task**, so the PR history reads in plan order.
- **Checkpoints are verification gates, not PR boundaries.** At each one,
  run `make check` (and `make e2e` from Checkpoint C on) before moving on.
- **The human reviews once, on the final PR.** Work pauses for input earlier
  only for an "ask first" item from the spec, such as an engine contract that
  has to change after Checkpoint A or a new dependency.

## Open Questions

None.
