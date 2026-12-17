# autumn

Generate new projects from the command line. autumn ships with a
[Spring Boot](https://spring.io/projects/spring-boot) stack: Gradle (Kotlin
or Groovy DSL) or Maven, Java or Kotlin, jar or war, `.properties` or
`.yaml` configuration, and a curated catalog of dependencies with Docker
Compose and Testcontainers support. Generation is offline and
deterministic, and a generated project builds on the first try.

## Install

```sh
go install github.com/uuhnaut69/autumn/cmd/autumn@latest
```

## Usage

```sh
autumn list                     # available stacks, grouped by kind
autumn describe spring          # options, defaults and the dependency catalog
autumn new spring demo          # create ./demo; prompts for the rest on a terminal
```

On a terminal, `autumn new` asks for every option you did not pass as a
flag. Every option is also a flag, so scripts need no terminal:

```sh
autumn new spring demo --no-input \
  --build=maven --language=kotlin --java-version=21 \
  --group=com.acme --package=com.acme.demo \
  --packaging=jar --config-format=yaml \
  --dependencies=web,data-jpa,postgresql,docker-compose,testcontainers
```

- `--dry-run` lists the files that would be generated and writes nothing.
- `--no-input` never prompts; flags and defaults fill everything in.
- `autumn new spring --help` lists the stack's options, generated from its
  schema.
- `autumn completion bash|zsh|fish|powershell` prints shell completion,
  including option values.

The target directory must not exist or must be empty. autumn writes all of
it or nothing.

Program output (`list`, `describe`, the `--dry-run` listing) goes to
stdout. Prompts, the summary and errors go to stderr.

Exit codes: `0` success, `1` runtime error (for example a non-empty target
directory), `2` invalid usage (every invalid value is listed), `130`
interrupted.

## Development

Requirements: Go 1.27+, `make`, `git`.

```sh
make tools   # install pinned golangci-lint into ./bin and the git hooks
make check   # format check, lint, tests (race), govulncheck: same as CI
make build   # build ./bin/autumn
make e2e     # build generated projects with a real JDK (local only)
make help    # list all targets
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the project layout and
conventions, [docs/adding-a-stack.md](docs/adding-a-stack.md) to add a stack
or a dependency, and
[ADR-0001](docs/adr/0001-stack-architecture.md) for the architecture.

## License

[MIT](LICENSE)
