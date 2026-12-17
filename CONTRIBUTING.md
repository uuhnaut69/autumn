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
| `internal/cli/` | Argument parsing, command dispatch, exit codes. |
| `internal/version/` | Build version (`-ldflags`, falling back to build info). |
| `internal/config/` | Configuration loading (reserved). |
| `test/e2e/` | End-to-end builds of generated projects (`make e2e`, build tag `e2e`). |
| `docs/adr/` | Architecture decision records. |
| `scripts/` | Helper scripts used by the Makefile. |

Unit tests live next to the code they test (`foo_test.go`). Directories that
are intentionally empty hold a `.gitkeep`. Delete it once real files land.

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
