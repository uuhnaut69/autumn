package gitignore_test

import (
	"context"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/facets/gitignore"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

// generate runs the fake stack, letting contribute add gitignore data.
func generate(t *testing.T, contribute func(p *scaffold.Project)) *scaffold.Project {
	t.Helper()
	fake := scaffoldtest.NewFake()
	inner := fake.GenerateFunc
	fake.GenerateFunc = func(ctx context.Context, in option.Values, p *scaffold.Project) error {
		contribute(p)
		return inner(ctx, in, p)
	}
	r, err := scaffold.NewRegistry(fake)
	if err != nil {
		t.Fatal(err)
	}
	g, err := scaffold.NewGenerator(r, gitignore.New())
	if err != nil {
		t.Fatal(err)
	}
	res, err := g.Generate(t.Context(), scaffold.Request{Stack: "fake", Values: map[string]any{"name": "demo"}})
	if err != nil {
		t.Fatal(err)
	}
	return res.Project
}

func TestNoSectionsNoFile(t *testing.T) {
	t.Parallel()

	p := generate(t, func(*scaffold.Project) {})
	if _, ok := p.Tree.File(".gitignore"); ok {
		t.Error(".gitignore written without data")
	}
}

func TestSectionsRenderInOrderWithIDESectionsLast(t *testing.T) {
	t.Parallel()

	p := generate(t, func(p *scaffold.Project) {
		gitignore.Add(p, gitignore.Section{Title: "Build", Patterns: []string{"build/", "!keep/build/"}})
		gitignore.Add(p, gitignore.Section{Title: "Logs", Patterns: []string{"*.log", "build/"}})
		gitignore.Add(p, gitignore.Section{Title: "Build", Patterns: []string{"out-extra/"}})
	})
	got := scaffoldtest.Content(t, p.Tree, ".gitignore")

	wantPrefix := "### Build ###\nbuild/\n!keep/build/\nout-extra/\n\n### Logs ###\n*.log\n\n"
	if !strings.HasPrefix(got, wantPrefix) {
		t.Errorf(".gitignore starts with\n%s\nwant\n%s", got, wantPrefix)
	}
	for _, ide := range []string{"### IntelliJ IDEA ###\n.idea\n", "### Eclipse ###\n", "### VS Code ###\n.vscode/\n", "### NetBeans ###\n"} {
		if !strings.Contains(got, ide) {
			t.Errorf(".gitignore missing %q:\n%s", ide, got)
		}
	}
	if strings.Count(got, "\nbuild/\n") != 1 {
		t.Errorf("duplicate pattern kept:\n%s", got)
	}
	if !strings.HasSuffix(got, "\n") || strings.HasSuffix(got, "\n\n") {
		t.Errorf(".gitignore must end with exactly one newline: %q", got[len(got)-10:])
	}
}

func TestFakeStackWithFacetPassesConformance(t *testing.T) {
	t.Parallel()

	fake := scaffoldtest.NewFake()
	inner := fake.GenerateFunc
	fake.GenerateFunc = func(ctx context.Context, in option.Values, p *scaffold.Project) error {
		gitignore.Add(p, gitignore.Section{Title: "Fake", Patterns: []string{"tmp/"}})
		return inner(ctx, in, p)
	}
	scaffoldtest.Run(t, fake, gitignore.New())
}
