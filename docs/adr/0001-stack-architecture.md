# ADR-0001: Stack architecture

- **Status:** Accepted
- **Date:** 2026-12-17

## Context

autumn generates new projects. V1 ships one stack, Spring Boot, but the
roadmap adds more: another JVM framework, a Node framework, frontends, and
later fullstack projects that combine a backend and a frontend. Each new
stack must be a contained change. It must not turn the engine, the CLI or
existing stacks into a pile of special cases.

Generation also has to be trustworthy. The same flags must give the same
bytes on every machine and offline. A generated project must build on the
first try. A failed run must leave nothing behind.

## Decision

### Stacks are compiled Go packages with embedded templates

A stack is a package under `internal/stacks/` that implements
`scaffold.Stack`: a `Descriptor` (ID, name, kind, option schema) and
`Generate(ctx, Values, *Project)`. Its templates and data (Spring's
`catalog.yaml`) are embedded with `go:embed`. Stacks are registered
explicitly in `internal/app`, the composition root. There is no `init()`
self-registration and no mutable global state.

Inside a stack, generation is an ordered list of small `Contributor[C]`
steps over the stack's typed config (`contributors.go`). Model contributors
come first and emitters last, so one list says everything a stack
generates.

### Templates are overlay layers

A layer is a directory of templates. Each file maps to the same relative
path in the output. The `.tmpl` suffix means render with `text/template`;
other files are copied byte-exact. Path segments may hold field references
(`{{.PackagePath}}`), and `dot_` and `executable_` prefixes handle dotfiles
and file modes. A stack chooses layers in code (`lang/kotlin`,
`packaging/war/java`) or through catalog data. Two layers writing the same
path is an error, so variants come from choosing layers, not from
overriding files or branching inside one large template.

### Cross-stack outputs are facets with typed slots

Files that many stacks contribute to, such as `.gitignore`, `HELP.md` and
`compose.yaml`, belong to facets under `internal/facets/`. A facet keeps its
data in a typed slot on the project (`scaffold.Slot[T]`) and exposes helpers
(`gitignore.Add`, `helpdoc.AddLink`, `compose.AddService`). Stacks and
ecosystems call the helpers; the engine renders every registered facet
after the stack, and a facet writes nothing when it holds no data. Adding a
facet never changes `Project`.

Shared toolchain logic lives in ecosystems (`internal/ecosystems/jvm`): the
JVM options, the neutral build model and one strategy per build system
(Gradle Kotlin DSL, Gradle Groovy DSL, Maven).

### The dependency rule is enforced

```
cmd/autumn ──▶ cli ──▶ app ──▶ stacks/* ──▶ ecosystems/* ──▶ facets/* ──▶ scaffold
```

The engine (`internal/scaffold`) imports nothing above it and never names a
stack. Facets import only the engine. Ecosystems import the engine and
facets. Stacks never import each other. The CLI reaches stacks only through
the engine. `depguard` enforces the import rules, and
`internal/app/arch_test.go` checks them again from `go list`, including that
the engine, CLI and facets never mention a stack by name.

### Generation is offline and deterministic

Generation makes no network calls and runs no external commands. Versions
are pinned in each stack's catalog and refreshed per release. The Gradle and
Maven wrappers are vendored byte-exact by `scripts/update-wrappers.sh`,
which verifies the official checksums; a test checks the embedded bytes
against the recorded sums. Every collection is rendered in a defined order.
The writer is all-or-nothing: it builds into a temporary sibling and
renames, or rolls back what it created in an existing empty directory.

### Tests assert behavior; there are no golden files

- `scaffoldtest.Run`, a conformance suite every stack passes: valid schema,
  generation for every choice of every option, clean paths,
  byte-identical repeated runs, LF-only text.
- Scenario tests that assert inline: required and forbidden paths, parsed
  XML and YAML values, and targeted substrings.
- `make e2e`, run locally, which generates real projects and builds them
  with a real JDK.

## Consequences

- A new stack is a new package plus one line in `internal/app`. A new Spring
  dependency is a catalog entry (and a layer when it needs files). A new
  facet is a new package plus helper calls from the stacks that opt in. See
  [adding-a-stack.md](../adding-a-stack.md).
- Stacks ship with the binary. Changing a template or a pinned version
  needs a release; users cannot add stacks without rebuilding.
- Templates stay small and declarative, but variants multiply layer
  directories, and the shared FuncMap is the only logic templates get.
- Without golden files, a template regression that no assertion covers can
  slip through. Conformance runs every option value, scenario rows cover
  every catalog entry, and `make e2e` must pass before merging JVM or Spring
  changes.
- Pinned versions age. Refreshing them (catalog, wrappers) is deliberate
  release work, not something generation does on the fly.

## Alternatives considered

- **Fetching templates or calling a remote generator at run time.** It gives
  always-current versions, but it needs the network, makes output depend on
  when you run it, and puts a service between users and their project.
  Rejected for offline determinism.
- **Runtime plugins (Go plugins, external processes or template packs on
  disk).** They let users add stacks without a rebuild, but bring version
  skew, platform limits, a larger trust surface and a public contract we are
  not ready to freeze. They can come later on top of the same `Stack`
  interface.
- **One template tree per stack with conditionals.** It is simple at first,
  but every new option multiplies branches inside files. Overlay layers keep
  each variant in its own files.
- **Golden-file snapshots.** They catch everything, including noise. Large
  snapshots get rubber-stamped on update, and every template edit churns
  them. Inline assertions say what matters, and e2e builds prove the output
  works.
