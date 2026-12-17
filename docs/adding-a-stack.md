# Adding a stack

This guide builds a small stack end to end: `go-cli`, which generates a Go
command-line application. Then it shows the shorter recipes for other
extensions (a Spring dependency, a JVM language or build tool, a facet).
[ADR-0001](adr/0001-stack-architecture.md) explains why the pieces fit
together this way.

A stack touches only its own package and one line in `internal/app`. If you
find yourself editing the engine, the CLI or another stack, stop and ask:
the change probably belongs in a facet, an ecosystem or the stack itself.

## The pieces

| Piece | Where | What it does |
|---|---|---|
| Descriptor | `stack.go` | ID, display name, kind, description and the option schema. The CLI builds flags, help, prompts and completion from it. |
| Config | `config.go` | The typed form of the resolved option values. Templates render against it. |
| Contributors | `contributors.go` | The ordered steps that fill the project: render layers, feed facets. |
| Templates | `templates/` | Overlay layers, embedded with `go:embed`. |
| Tests | `*_test.go` | The conformance suite plus inline-asserting scenarios. |
| Registration | `internal/app/app.go` | One line that adds the stack to the registry. |

## Worked example: `go-cli`

### 1. The descriptor and options

Create `internal/stacks/gocli/stack.go`:

```go
// Package gocli is the Go command-line application stack.
package gocli

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"regexp"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

const optionModule = "module"

//go:embed all:templates
var templates embed.FS

// Stack is the Go CLI stack.
type Stack struct {
	renderer *render.Renderer
}

// New returns the stack.
func New() (*Stack, error) {
	r, err := render.New()
	if err != nil {
		return nil, err
	}
	return &Stack{renderer: r}, nil
}

// Descriptor implements scaffold.Stack.
func (s *Stack) Descriptor() scaffold.Descriptor {
	return scaffold.Descriptor{
		ID:          "go-cli",
		Name:        "Go CLI",
		Kind:        scaffold.Backend,
		Description: "Go command-line application",
		Schema: option.Schema{Options: []option.Option{
			scaffold.NameOption(),
			scaffold.DescriptionOption("A command-line application"),
			{
				ID: optionModule, Title: "Module path",
				Description: "Go module path, such as example.com/demo",
				Kind:        option.String,
				// Derived from the name when not given; options resolve
				// in schema order, so name is already known here.
				Derive:   func(v option.Values) any { return "example.com/" + v.String(scaffold.OptionName) },
				Validate: validateModule,
			},
		}},
	}
}

var modulePath = regexp.MustCompile(`^[a-z0-9.-]+(/[A-Za-z0-9._~-]+)+$`)

func validateModule(v any) error {
	if s, _ := v.(string); !modulePath.MatchString(s) {
		return errors.New("must look like example.com/name")
	}
	return nil
}

// Generate implements scaffold.Stack.
func (s *Stack) Generate(ctx context.Context, in option.Values, p *scaffold.Project) error {
	cfg := newConfig(in)
	if err := scaffold.Contribute(ctx, cfg, p, s.contributors()...); err != nil {
		return fmt.Errorf("go-cli: %w", err)
	}
	return nil
}
```

Option IDs are kebab-case and double as flag names: `--module`. Reuse the
shared options (`scaffold.NameOption`, `scaffold.DescriptionOption`, and
for JVM stacks the `jvm` constructors) instead of redefining them. Every
default lives in the schema. Choices, defaults and validation errors
surface in `autumn describe`, `--help`, prompts and exit-2 errors with no
CLI change.

### 2. The config

Create `internal/stacks/gocli/config.go`. Templates see only this struct,
never raw option values:

```go
package gocli

import (
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// config is the typed form of the resolved options.
type config struct {
	Name, Description, Module string
}

func newConfig(in option.Values) *config {
	return &config{
		Name:        in.String(scaffold.OptionName),
		Description: in.String(scaffold.OptionDescription),
		Module:      in.String(optionModule),
	}
}
```

### 3. The contributors

Create `internal/stacks/gocli/contributors.go`. This list is the one place
that says what the stack generates:

```go
package gocli

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/facets/gitignore"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

func (s *Stack) contributors() []scaffold.Contributor[*config] {
	return []scaffold.Contributor[*config]{
		ignoreRules{},            // Go build output → gitignore facet
		sourceLayers{s.renderer}, // templates/base
	}
}

// ignoreRules feeds the gitignore facet; the facet writes .gitignore.
type ignoreRules struct{}

func (ignoreRules) Contribute(_ context.Context, cfg *config, p *scaffold.Project) error {
	gitignore.Add(p, gitignore.Section{Title: "Go", Patterns: []string{"/" + cfg.Name, "*.test", "*.out"}})
	return nil
}

// sourceLayers renders the template layers.
type sourceLayers struct{ r *render.Renderer }

func (c sourceLayers) Contribute(_ context.Context, cfg *config, p *scaffold.Project) error {
	return c.r.Layers(templates, []string{"templates/base"}, cfg, p.Tree)
}
```

Stacks never touch the file system: they add files to `p.Tree` (usually by
rendering layers) and data to facets through their helpers. When a variant
needs different files, add a layer directory (`templates/lang/<x>`) and
choose it in `sourceLayers`. Don't branch inside one template.

### 4. The templates

Create these files under `internal/stacks/gocli/templates/base/`:

`go.mod.tmpl`

```
module {{ .Module }}

go 1.26
```

`main.go.tmpl`

```
// Command {{ .Name }} is a command-line application.
package main

import "fmt"

func main() {
	fmt.Println({{ printf "%q" .Name }})
}
```

`README.md.tmpl`

```
# {{ .Name }}

{{ .Description }}
```

The conventions, which apply to every stack:

- `.tmpl` files render with `text/template` and lose the suffix. Other files
  are copied byte-exact.
- `missingkey=error` is on, so a typo in a field name fails the build of
  the project, not silently.
- Escape user text for the target format with the shared functions:
  `javaString`, `kotlinString`, `yamlString`, `xml` (or `printf "%q"` for
  Go strings).
- Path segments may reference fields, as in `src/{{.PackagePath}}/`.
  `dot_gitignore` becomes `.gitignore`, and `executable_run.sh` becomes
  `run.sh` with mode 0755.
- Embedded directories cannot be empty. Add empty directories with
  `p.Tree.AddDir`.

### 5. Register the stack

In `internal/app/app.go`, construct the stack and pass it to the registry:

```go
	goCLI, err := gocli.New()
	if err != nil {
		return nil, err
	}
	registry, err := scaffold.NewRegistry(springStack, goCLI)
```

That is the only change outside the package. `autumn list` now shows the
stack, and `autumn new go-cli demo` works, with prompts on a terminal.

### 6. Tests

Every stack passes the conformance suite. Create
`internal/stacks/gocli/conformance_test.go`:

```go
package gocli_test

import (
	"testing"

	"github.com/uuhnaut69/autumn/internal/facets/gitignore"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
	"github.com/uuhnaut69/autumn/internal/stacks/gocli"
)

func TestConformance(t *testing.T) {
	t.Parallel()

	s, err := gocli.New()
	if err != nil {
		t.Fatal(err)
	}
	scaffoldtest.Run(t, s, gitignore.New())
}
```

Then assert what each option changes, inline, in
`internal/stacks/gocli/scenarios_test.go`. Don't compare against stored
output files: the repository has no golden files.

```go
package gocli_test

import (
	"testing"

	"github.com/uuhnaut69/autumn/internal/facets/gitignore"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
	"github.com/uuhnaut69/autumn/internal/stacks/gocli"
)

func generate(t *testing.T, values map[string]any) *scaffold.Project {
	t.Helper()
	s, err := gocli.New()
	if err != nil {
		t.Fatal(err)
	}
	r, err := scaffold.NewRegistry(s)
	if err != nil {
		t.Fatal(err)
	}
	g, err := scaffold.NewGenerator(r, gitignore.New())
	if err != nil {
		t.Fatal(err)
	}
	res, err := g.Generate(t.Context(), scaffold.Request{Stack: "go-cli", Values: values})
	if err != nil {
		t.Fatal(err)
	}
	return res.Project
}

func TestModuleIsDerivedFromTheName(t *testing.T) {
	t.Parallel()

	p := generate(t, map[string]any{"name": "demo"})
	scaffoldtest.AssertPaths(t, p.Tree, []string{"go.mod", "main.go", "README.md", ".gitignore"}, nil)
	scaffoldtest.AssertContains(t, p.Tree, "go.mod", "module example.com/demo\n")
	scaffoldtest.AssertContains(t, p.Tree, ".gitignore", "### Go ###\n/demo\n")
}

func TestModuleFlag(t *testing.T) {
	t.Parallel()

	p := generate(t, map[string]any{"name": "demo", "module": "github.com/acme/demo"})
	scaffoldtest.AssertContains(t, p.Tree, "go.mod", "module github.com/acme/demo\n")
}
```

Run them:

```sh
go test -race ./internal/stacks/gocli/... ./internal/app/...
```

The architecture test in `internal/app` checks the new package's imports.
A stack may import the engine, ecosystems and facets, never another stack.

If the stack's output must build with a real toolchain, add rows to the
`cases` table in `test/e2e/e2e_test.go` and run `make e2e`.

## Other extensions

### A Spring dependency

Add an entry to `internal/stacks/spring/catalog.yaml`, in its category:

```yaml
  - id: my-starter
    name: My Starter
    category: Web
    description: One line for describe, help and prompts.
    artifacts:
      - {group: org.springframework.boot, artifact: spring-boot-starter-my}
      - {group: org.springframework.boot, artifact: spring-boot-starter-my-test, scope: test}
      - {group: org.example, artifact: my-kotlin-extras, when: {language: kotlin}}
    links:
      - {group: reference, title: My starter, docs: "reference/my/index.html"}
```

- `scope` is one of `compile` (the default), `compile-only`,
  `development-only`, `runtime`, `annotation-processor`, `provided-runtime`,
  `test` and `test-runtime`. Each build system maps it to its own
  configuration or scope.
- `when:` is an `option.Selector`: AND across keys, any listed value within
  a key, "contains" for `dependencies`. The catalog is validated against
  the schema when the stack is built, so an unknown option or value fails
  every test.
- `service:` names an entry under `services:` (a Compose service and a
  Testcontainers container). `directories:` adds empty directories, and
  `layers:` adds files from `templates/deps/<name>/`.
- Verify every coordinate on Maven Central for the pinned Boot version, and
  every link.

Then add a row for it to `dependencyArtifacts` in `scenarios_test.go`, and
update `TestCatalogHoldsTheV1Set`, which pins the set.

### A JVM language or build tool

- Language: extend `jvm.LanguageID` and `jvm.LanguageFor`, then give each
  stack that opts in a `templates/lang/<x>/` layer and add the value to its
  `jvm.LanguageOption(...)`.
- Build tool: add a strategy that implements `jvm.BuildSystem` (it renders
  the neutral `jvm.Build` model), wire it into `jvm.BuildSystemFor`, and add
  it to the stacks' `jvm.BuildOption(...)`. Vendored wrappers come from
  `scripts/update-wrappers.sh`.

### A facet

Create `internal/facets/<name>/`: a data type kept in a slot
(`scaffold.Slot[data](p)`), helpers that stacks call (`compose.AddService`
is the model), and a `Render` that writes its file only when it holds data.
Register it in `internal/app`. Facets import only the engine and never each
other; they are tested with `scaffoldtest.NewFake`.
