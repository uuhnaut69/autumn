package helpdoc_test

import (
	"context"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

func fakeWith(contribute func(p *scaffold.Project)) *scaffoldtest.FakeStack {
	fake := scaffoldtest.NewFake()
	inner := fake.GenerateFunc
	fake.GenerateFunc = func(ctx context.Context, in option.Values, p *scaffold.Project) error {
		contribute(p)
		return inner(ctx, in, p)
	}
	return fake
}

func generate(t *testing.T, contribute func(p *scaffold.Project)) *scaffold.Project {
	t.Helper()
	r, err := scaffold.NewRegistry(fakeWith(contribute))
	if err != nil {
		t.Fatal(err)
	}
	g, err := scaffold.NewGenerator(r, helpdoc.New())
	if err != nil {
		t.Fatal(err)
	}
	res, err := g.Generate(t.Context(), scaffold.Request{Stack: "fake", Values: map[string]any{"name": "demo"}})
	if err != nil {
		t.Fatal(err)
	}
	return res.Project
}

func TestNoDataNoFile(t *testing.T) {
	t.Parallel()

	p := generate(t, func(*scaffold.Project) {})
	if _, ok := p.Tree.File("HELP.md"); ok {
		t.Error("HELP.md written without data")
	}
}

func TestLinksAreGroupedDeduplicatedAndOrdered(t *testing.T) {
	t.Parallel()

	p := generate(t, func(p *scaffold.Project) {
		helpdoc.AddLink(p, helpdoc.Guide, "Guide B", "https://example.com/b")
		helpdoc.AddLink(p, helpdoc.Reference, "Ref 2", "https://example.com/r2")
		helpdoc.AddLink(p, helpdoc.Reference, "Ref 1", "https://example.com/r1")
		helpdoc.AddLink(p, helpdoc.Reference, "Ref 2 again", "https://example.com/r2")
		helpdoc.AddLink(p, helpdoc.Additional, "More", "https://example.com/more")
	})
	got := scaffoldtest.Content(t, p.Tree, "HELP.md")
	want := "# demo\n" +
		"\n" +
		"Documentation and notes for the technologies this project uses.\n" +
		"\n" +
		"## Reference documentation\n" +
		"\n" +
		"- [Ref 2](https://example.com/r2)\n" +
		"- [Ref 1](https://example.com/r1)\n" +
		"\n" +
		"## Guides\n" +
		"\n" +
		"- [Guide B](https://example.com/b)\n" +
		"\n" +
		"## Additional links\n" +
		"\n" +
		"- [More](https://example.com/more)\n"
	if got != want {
		t.Errorf("HELP.md =\n%s\nwant\n%s", got, want)
	}
}

func TestSectionsFollowTheLinks(t *testing.T) {
	t.Parallel()

	p := generate(t, func(p *scaffold.Project) {
		helpdoc.AddSection(p, helpdoc.Section{Title: "Docker Compose", Body: "Run it.\n\n\n"})
		helpdoc.AddLink(p, helpdoc.Reference, "Ref", "https://example.com/r")
		helpdoc.AddSection(p, helpdoc.Section{Title: "Testing", Body: "Use containers."})
	})
	got := scaffoldtest.Content(t, p.Tree, "HELP.md")
	for _, want := range []string{
		"- [Ref](https://example.com/r)\n\n## Docker Compose\n\nRun it.\n\n## Testing\n\nUse containers.\n",
	} {
		if !strings.HasSuffix(got, want) {
			t.Errorf("HELP.md =\n%s\nwant suffix\n%s", got, want)
		}
	}
	if strings.Contains(got, "## Guides") {
		t.Error("empty link group rendered")
	}
}

func TestLinkTitlesAreEscapedForMarkdown(t *testing.T) {
	t.Parallel()

	p := generate(t, func(p *scaffold.Project) {
		helpdoc.AddLink(p, helpdoc.Reference, "a [b] c", "https://example.com/(x)")
	})
	scaffoldtest.AssertContains(t, p.Tree, "HELP.md", `- [a \[b\] c](https://example.com/%28x%29)`)
}

func TestFakeStackWithFacetPassesConformance(t *testing.T) {
	t.Parallel()

	fake := fakeWith(func(p *scaffold.Project) {
		helpdoc.AddLink(p, helpdoc.Reference, "Ref", "https://example.com/r")
	})
	scaffoldtest.Run(t, fake, helpdoc.New())
}
