# Contributing

## Setup

```sh
git clone https://github.com/uuhnaut69/autumn.git
cd autumn
make tools
```

`make tools` installs the pinned `golangci-lint` into `./bin` and installs the
git hooks with [lefthook](https://lefthook.dev). Other dev tools (`govulncheck`,
`lefthook`) are pinned in the `tool` block of `go.mod` and run with
`go tool <name>`, so you don't need global installs.

## Workflow

1. Create a branch from `main`.
2. Make your change, with tests.
3. Run `make fmt` and then `make check` (this is what CI runs).
4. Open a pull request.

### End-to-end builds (`make e2e`)

`make e2e` builds the binary, generates real projects and builds each one with
its own wrapper (`./gradlew build` or `./mvnw verify`). It needs **JDK 25 or
newer on `PATH`** and network access to Maven Central and
services.gradle.org. It runs locally only: neither `make test`, `make check`
nor CI runs it. Run it before merging any change under
`internal/ecosystems/jvm`, `internal/stacks/spring` or
`internal/scaffold/render`.

Cases are rows of the `cases` table in `test/e2e/e2e_test.go`: adding one is
a single row of flags plus the build command.

Hooks run `fmt-check` + `lint` on commit and `test` on push. To skip them in an
emergency, use `LEFTHOOK=0 git commit ...`. CI will still run.

## Layout

| Path | Purpose |
|---|---|
| `cmd/autumn/` | `main` only: signals, `os.Args`, `os.Exit`. No logic. |
| `internal/cli/` | Commands, flags built from option schemas, prompts (`prompt_huh.go` is the only code that knows huh), exit codes. |
| `internal/app/` | The composition root: registers every stack and facet. Its tests guard the dependency rule. |
| `internal/scaffold/` | The engine: `Stack`, `Registry`, `Project` with typed slots, `Facet`, `Contributor`, `Generator`. Never names a stack. |
| `internal/scaffold/option/` | Option schemas, values, selectors, resolution (flag > prompt > default) and validation. |
| `internal/scaffold/filetree/`, `render/`, `write/` | The in-memory tree, template layers, and the all-or-nothing writer. |
| `internal/scaffold/scaffoldtest/` | The conformance suite, a fake stack and assertion helpers (paths, XML, YAML). |
| `internal/facets/` | Cross-stack outputs: `gitignore`, `helpdoc` (`HELP.md`), `compose` (`compose.yaml`). |
| `internal/ecosystems/jvm/` | JVM options, the neutral build model, Gradle and Maven strategies, vendored wrappers. |
| `internal/stacks/spring/` | The Spring Boot stack: `catalog.yaml`, contributors and templates. |
| `internal/version/` | Build version (`-ldflags`, falling back to build info). |
| `internal/config/` | Configuration loading (reserved). |
| `test/e2e/` | End-to-end builds of generated projects (`make e2e`, build tag `e2e`). |
| `docs/adr/` | Architecture decision records. |
| `docs/adding-a-stack.md` | How to add a stack, a dependency, a JVM tool or a facet. |
| `scripts/update-wrappers.sh` | Refreshes the vendored Gradle and Maven wrappers and verifies their checksums. |

Unit tests live next to the code they test (`foo_test.go`). Directories that
are intentionally empty hold a `.gitkeep`. Delete it once real files land.

The dependency rule (engine ← facets ← ecosystems ← stacks ← app ← cli) is
enforced by `depguard` and `internal/app/arch_test.go`. See
[ADR-0001](docs/adr/0001-stack-architecture.md) for the reasoning and
[docs/adding-a-stack.md](docs/adding-a-stack.md) for extension recipes.

## Pinned versions

Generation is offline, so versions are pinned and refreshed per release:

- Spring Boot, the Gradle dependency-management plugin, Java and Kotlin
  versions, dependencies and services: `internal/stacks/spring/catalog.yaml`.
  Verify every coordinate on Maven Central (and every image on Docker Hub)
  for the pinned Boot version.
- Gradle and Maven wrappers:
  `scripts/update-wrappers.sh <gradle-version> <maven-wrapper-version> <maven-version>`.
  It downloads the official distributions, verifies their published
  checksums and rewrites `internal/ecosystems/jvm/templates/wrapper/` and
  its `SHA256SUMS`. Then update the version constants in
  `internal/ecosystems/jvm/wrapper.go` to match; a test fails until they
  do.

Tests assert behavior inline. Do not add golden or snapshot files of
generated output.

## Conventions

- Formatting is `gofumpt` + `goimports` (local imports last), enforced by
  `golangci-lint fmt`.
- **stdout is for program output and stderr is for diagnostics.** Code under
  `internal/` must not use `fmt.Print*`, `os.Stdout`/`os.Stderr` or
  `os.Exit`. It writes to the injected `cli.Streams` and returns errors. The
  `forbidigo` linter enforces this.
- `context.Context` is the first parameter on anything that blocks or does I/O.
- Wrap errors with context: `fmt.Errorf("reading config: %w", err)`. Handle
  each error once.
- No `init()`, no mutable globals, and no `utils`/`common`/`helpers` packages.
- `//nolint` must name the linter and give a reason:
  `//nolint:gosec // input is a constant`.
- Ask before adding a runtime dependency.

## Upgrading tools

- golangci-lint: bump `GOLANGCI_LINT_VERSION` in both the `Makefile` and
  `.github/workflows/ci.yml`.
- Tools in `go.mod`: `go get -tool <module>@<version> && go mod tidy`.
