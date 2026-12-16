# Plan: Autumn Go Codebase Foundation — V1

Source: [SPEC.md](../SPEC.md)

## Components and dependencies

```
go.mod (module + tool block)
  └─ internal/version ─┐
                       ├─ internal/cli ── cmd/autumn
  .golangci.yml ───────┴─ Makefile ── lefthook.yml
                                   └─ .github/workflows/ci.yml
editor/docs files (independent)
```

## Order

1. **Module + skeleton.** `go.mod`, directories with `.gitkeep`, `.gitignore`,
   `.editorconfig`. Everything else builds on these.
2. **Code (TDD).** Write `internal/version` first, then `internal/cli`, then
   `cmd/autumn`. Each test is written before its implementation.
3. **Lint/format config.** `.golangci.yml` (v2). Verify that the code from
   step 2 passes it, which proves the config is not vacuous.
4. **Makefile.** Wires steps 1–3 together and installs the pinned
   golangci-lint and the tools in the `tool` block.
5. **Hooks.** `lefthook.yml`. Depends on the Makefile targets.
6. **CI + Dependabot.** Mirrors `make check`.
7. **DX docs.** `.vscode/`, README, CONTRIBUTING.

## Risks

| Risk | Mitigation |
|---|---|
| Linter names or config keys changed in the latest golangci-lint v2 | Check them against the current docs and run `golangci-lint config verify` |
| golangci-lint built with an older Go than 1.27 refuses to lint | Pin the latest release, and in CI use golangci-lint-action with `install-mode: goinstall` if needed |
| A lefthook install changes the user's `.git/hooks` | Only `make tools` installs hooks, and it is documented |
| `tool` deps bloat go.sum | Accepted. This is the official mechanism |

## Checkpoints

- After step 2: `go test -race ./...` is green, and `go run ./cmd/autumn --version` works.
- After step 4: `make check` is green.
- After step 6: the CI YAML passes `actionlint`, run once via `go run`.
- Final: walk through every success criterion in SPEC.md.
