package cli_test

import (
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/cli"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

// assertInOrder checks that each want appears in s, after the previous one.
func assertInOrder(t *testing.T, s string, wants ...string) {
	t.Helper()
	rest := s
	for _, w := range wants {
		i := strings.Index(rest, w)
		if i < 0 {
			t.Errorf("missing %q (in order) in:\n%s", w, s)
			return
		}
		rest = rest[i+len(w):]
	}
}

func TestDescribePrintsTheSchema(t *testing.T) {
	t.Parallel()

	r := run(t, fakeGenerator(t), "describe", "fake")
	if r.code != cli.ExitOK || r.stderr != "" {
		t.Fatalf("got %+v", r)
	}
	assertInOrder(t, r.stdout,
		"Fake (fake)", "Backend", "A fake stack for tests",
		"autumn new fake [directory]",
		"--name", "required",
		"--description", `Default: "A fake project"`,
		"--greeting", "How the README greets", `Default: "hello"`, "Choices: hello, hi",
		"--extras", "Extra files to add",
		"--loud", "Default: false",
		"Extras (--extras)",
		"Letters", "alpha", "Alpha", "beta", "Beta",
		"Numbers", "one", "One",
	)
	for i, line := range strings.Split(r.stdout, "\n") {
		if strings.TrimRight(line, " \t") != line {
			t.Errorf("line %d has trailing whitespace: %q", i+1, line)
		}
	}
}

func TestDescribeShowsDerivedDefaultsAndChoiceDescriptions(t *testing.T) {
	t.Parallel()

	fake := scaffoldtest.NewFake()
	fake.Desc.Schema.Options = append(fake.Desc.Schema.Options,
		option.Option{ID: "slug", Kind: option.String, Derive: func(v option.Values) any { return v.String("name") }},
		option.Option{ID: "addons", Kind: option.MultiEnum, Choices: []option.Choice{
			{ID: "x", Name: "Ex", Description: "Adds an x"},
		}},
	)
	r := run(t, fakeGenerator(t, fake), "describe", "fake")
	assertInOrder(t, r.stdout, "--slug", "Default: derived from other options",
		"Addons (--addons)", "x", "Ex: Adds an x")
}

func TestDescribeErrors(t *testing.T) {
	t.Parallel()

	r := run(t, fakeGenerator(t), "describe", "nope")
	if r.code != cli.ExitUsage || !strings.Contains(r.stderr, `unknown stack "nope" (available: fake)`) {
		t.Errorf("unknown stack: %+v", r)
	}
	if r := run(t, fakeGenerator(t), "describe"); r.code != cli.ExitUsage {
		t.Errorf("no stack: exit %d", r.code)
	}
	if r := run(t, fakeGenerator(t), "describe", "a", "b"); r.code != cli.ExitUsage {
		t.Errorf("two stacks: exit %d", r.code)
	}
}

func TestStackHelpShowsTheSameSchema(t *testing.T) {
	t.Parallel()

	r := run(t, fakeGenerator(t), "new", "fake", "--help")
	if r.code != cli.ExitOK || r.stdout != "" {
		t.Fatalf("got %+v", r)
	}
	assertInOrder(t, r.stderr,
		"Fake (fake)", "autumn new fake [directory]",
		"--greeting", `Default: "hello"`, "Choices: hello, hi",
		"Extras (--extras)", "Letters", "alpha",
		"--dry-run", "--no-input", "--help",
	)
}
