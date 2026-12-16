# autumn

A command-line application written in Go.

## Install

```sh
go install github.com/uuhnaut69/autumn/cmd/autumn@latest
```

## Usage

```sh
autumn --help      # show usage
autumn --version   # print version
```

Exit codes: `0` success, `1` runtime error, `2` invalid usage, `130` interrupted.

## Development

Requirements: Go 1.27+, `make`, `git`.

```sh
make tools   # install pinned golangci-lint into ./bin and the git hooks
make check   # format check, lint, tests (race), govulncheck: same as CI
make build   # build ./bin/autumn
make help    # list all targets
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the project layout and conventions.

## License

[MIT](LICENSE)
