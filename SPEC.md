# Spec: Autumn Go Codebase Foundation — V1

Status: implemented

## Objective

Set up the Go foundation for `autumn`, a **command-line application**, so
feature work can start on a clean, consistent base. Nothing in V1 is product
logic. V1 covers the layout, tooling, formatting, linting, test harness, git
hooks and CI that every later change builds on, plus a minimal CLI skeleton
that supports `--help`, `--version` and correct exit codes.

**User:** the project's contributors, humans and agents. They should be able to
clone the repo, run one setup command, and build, test, lint and format with
the same commands CI uses.

### Decisions

1. **Module path:** `github.com/uuhnaut69/autumn`.
2. **Go version:** `go 1.27.4` in `go.mod`. The pinned lefthook v2 tool
   requires it, and `go get -tool` raised the directive automatically.
3. **Project shape:** a CLI with one binary, `cmd/autumn`. All code lives in
   `internal/`, and there is no `pkg/` because nothing is meant to be imported
   by other projects. This follows go.dev/doc/modules/layout.
4. **CLI parsing in V1:** stdlib `flag`. Adding a framework (cobra or
   urfave/cli) is a runtime dependency, so it is an "ask first" decision for
   when real subcommands exist.
5. **Task runner:** `Makefile`.
6. **Dev tools are pinned** with `go.mod`'s `tool` directive (Go 1.24+) and run
   with `go tool <name>`. The exception is golangci-lint: its docs advise
   against `go tool`, so it is installed as a pinned binary into `./bin` by
   `make tools`.
7. **CI:** GitHub Actions, plus Dependabot for Go modules and Actions.

## Tech Stack

| Concern | Choice | Notes |
|---|---|---|
| Language | Go 1.27.4 | `go.mod` `go` directive |
| CLI | stdlib `flag` | framework deferred (ask first) |
| Logging | `log/slog` text handler to stderr | stdout is reserved for program output |
| Formatting | `gofumpt` + `goimports` (local prefix = module path) | run through `golangci-lint fmt` (v2 `formatters:` section) |
| Linting | golangci-lint **v2** (`version: "2"` config) | curated linter set, see below |
| Vulnerabilities | `govulncheck` | `go tool govulncheck` |
| Tests | stdlib `testing` + `-race` + `-shuffle=on` | no assertion lib in V1 |
| Git hooks | lefthook (pinned via `go tool`) | pre-commit: fmt check + lint; pre-push: test |
| Editor | `.editorconfig`, `.vscode/settings.json` + `extensions.json` (gopls with gofumpt) | |
| CI | GitHub Actions: lint, test (race + coverage), govulncheck, build | `actions/setup-go` reads the version from `go.mod` |

Linters enabled beyond the defaults (`errcheck`, `govet`, `ineffassign`,
`staticcheck`, `unused`): `bodyclose`, `errorlint`, `gosec`, `misspell`,
`revive`, `unconvert`, `unparam`, `usestdlibvars`, `nolintlint`, `copyloopvar`,
`modernize`, `gocritic`, `exhaustive`, `contextcheck`, `sloglint`,
`forbidigo` (bans `fmt.Print*` and `os.Exit` outside `cmd/`). The final set
will be checked against the current golangci-lint docs at implementation
time.

## Commands

```
make help          # list targets (default target)
make tools         # install pinned golangci-lint into ./bin, install lefthook hooks
make fmt           # golangci-lint fmt  (gofumpt + goimports)
make fmt-check     # golangci-lint fmt --diff, fails when anything is unformatted
make lint          # golangci-lint run ./...
make lint-fix      # golangci-lint run --fix ./...
make test          # go test -race -shuffle=on -count=1 ./...
make cover         # go test -race -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
make vuln          # go tool govulncheck ./...
make build         # go build -trimpath -ldflags "-s -w -X …/internal/version.version=$(VERSION)" -o bin/autumn ./cmd/autumn
make run ARGS=...  # go run ./cmd/autumn $(ARGS)
make tidy          # go mod tidy && go mod verify
make check         # fmt-check + lint + test + vuln: what CI runs
make clean         # rm -rf bin/ coverage.out
```

`VERSION` defaults to `git describe --tags --always --dirty`.

## Project Structure

```
.
├── cmd/
│   └── autumn/
│       └── main.go          # signal ctx → cli.Run(...) → os.Exit(code); nothing else
├── internal/                # private application code (compiler-enforced)
│   ├── cli/                 # arg parsing, command dispatch, exit codes
│   │   ├── cli.go           # Run(ctx, args, Streams) int
│   │   └── cli_test.go
│   ├── config/              # configuration loading       (.gitkeep)
│   └── version/             # -ldflags version, falls back to debug.ReadBuildInfo
│       ├── version.go
│       └── version_test.go
├── docs/
│   └── adr/                 # architecture decision records (.gitkeep)
├── scripts/                 # helper scripts called by Makefile (.gitkeep)
├── test/                    # e2e tests against the built binary (.gitkeep)
├── .github/
│   ├── workflows/ci.yml
│   └── dependabot.yml
├── .vscode/{settings.json,extensions.json}
├── .editorconfig
├── .gitignore
├── .golangci.yml
├── lefthook.yml
├── Makefile
├── go.mod / go.sum
├── CONTRIBUTING.md          # setup + workflow (short)
├── README.md                # updated: what it is, install, usage, dev commands
├── LICENSE                  # existing, untouched
└── SPEC.md
```

Rules:
- Unit tests sit next to the code (`foo_test.go`). `test/` holds only e2e
  tests that run the compiled binary.
- `.gitkeep` goes only in directories that are otherwise empty. Remove it as
  soon as a directory gets real files.
- No `pkg/`, `utils/`, `common/` or `helpers/` packages. Name packages by what
  they provide.

## Code Style

`gofumpt` and `goimports` enforce formatting. Import groups are stdlib, then
third-party, then `github.com/uuhnaut69/autumn/...`. Conventions follow
*Effective Go*, *Go Code Review Comments* and the Google Go Style Guide.

`main` stays tiny. The real entrypoint takes its I/O as parameters, so it can
be tested without a subprocess:

```go
// cmd/autumn/main.go
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Run(ctx, os.Args[1:], cli.Streams{In: os.Stdin, Out: os.Stdout, Err: os.Stderr})
	stop()
	os.Exit(code)
}
```

```go
// Package cli implements the autumn command-line interface.
package cli

// Exit codes returned by Run.
const (
	ExitOK          = 0
	ExitError       = 1
	ExitUsage       = 2
	ExitInterrupted = 130
)

// Run parses args and executes autumn, returning a process exit code.
func Run(ctx context.Context, args []string, streams Streams) int {
	fs := flag.NewFlagSet("autumn", flag.ContinueOnError)
	fs.SetOutput(streams.Err)
	showVersion := fs.Bool("version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return ExitOK
		}
		return ExitUsage
	}
	if *showVersion {
		fmt.Fprintf(streams.Out, "autumn %s\n", version.String())
		return ExitOK
	}
	// ...
}
```

Conventions:
- **stdout is for program output and stderr is for logs and diagnostics.**
  Nothing in `internal/` writes to `os.Stdout`, `os.Stderr` or calls
  `os.Exit`. Writers are injected, and `forbidigo` enforces this.
- `context.Context` is the first parameter on anything that does I/O or blocks.
- Wrap errors with `%w` and add context ("doing X: %w"). Handle each error
  once: either log it or return it, never both.
- Do not use `init()` or mutable package-level state. Pass dependencies
  explicitly.
- Exported identifiers have doc comments that start with the identifier's
  name.

## Testing Strategy

- **Framework:** stdlib `testing`. Prefer table-driven tests and use
  `t.Parallel()` where safe.
- **Always run with** `-race -shuffle=on`. CI uploads `coverage.out` as an
  artifact.
- **Unit:** `internal/cli` is tested by calling `Run` with `bytes.Buffer`
  writers and asserting on the exit code, stdout and stderr (`--help`,
  `--version`, unknown flag → 2). `internal/version` has its own tests.
- **E2E:** the `test/` directory is reserved. Tests there will build the
  binary and live behind the `//go:build e2e` tag. Not implemented in V1.
- **V1 coverage:** there is no enforced gate.

## Boundaries

- **Always:** run `make check` before committing (lefthook enforces part of
  it). Keep `go.mod` tidy. Pin tool versions. Follow the layout and
  stdout/stderr rules above.
- **Ask first:** adding a runtime dependency (including a CLI framework),
  adding a linter that produces many findings, changing CI triggers or
  permissions, introducing `pkg/` or a second binary, adding GoReleaser or a
  release workflow.
- **Never:** commit secrets or `.env` files, commit `bin/` or coverage output,
  disable a linter with a bare `//nolint` (it must name the linter and give a
  reason, which `nolintlint` enforces), touch `LICENSE`.

## Success Criteria

1. On a fresh clone, `make tools && make check` passes with zero lint
   findings, zero vulnerabilities and all tests green.
2. `make build` produces `bin/autumn`:
   - `./bin/autumn --version` prints the version that was injected and exits 0.
   - `./bin/autumn --help` prints usage to stderr and exits 0.
   - `./bin/autumn --bogus` prints an error and usage to stderr and exits 2.
3. Running `make fmt` on a deliberately mis-formatted file reformats it
   (gofumpt + import grouping), and `make fmt-check` fails before the fix.
4. `git commit` triggers the lefthook pre-commit hook, and the commit is
   blocked when lint fails.
5. The CI workflow is valid YAML that runs lint, test, vuln and build jobs.
   It uses `permissions: contents: read` and actions pinned to their major
   versions.
6. Every intentionally empty directory contains exactly one `.gitkeep`.
7. `go.mod` lists the dev tools in its `tool` block, and `go tool
   govulncheck` / `go tool lefthook` resolve.

## Out of Scope (Deferred)

- **CLI framework (cobra / urfave/cli), subcommands, shell completion:**
  needs real commands first, and it is an "ask first" decision.
- **GoReleaser + release workflow + install instructions:** the natural next
  step for a CLI, but there is nothing to release yet.
- **Config file / env loading:** `internal/config` is reserved.
- **E2E harness (testscript or similar):** `test/` is reserved.
- **testify, goleak, coverage threshold gate:** added when tests need them.
- **devcontainer / Nix / mise:** the Makefile plus pinned tools is enough for
  V1.

## Open Questions

None.
