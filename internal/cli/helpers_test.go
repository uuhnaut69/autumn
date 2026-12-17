package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/cli"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

// result is one in-process CLI run.
type result struct {
	code           int
	stdout, stderr string
}

// fakeGenerator returns a generator over the given stacks (the fake stack
// when none are given) and no facets.
func fakeGenerator(t *testing.T, stacks ...scaffold.Stack) *scaffold.Generator {
	t.Helper()
	if len(stacks) == 0 {
		stacks = []scaffold.Stack{scaffoldtest.NewFake()}
	}
	r, err := scaffold.NewRegistry(stacks...)
	if err != nil {
		t.Fatal(err)
	}
	g, err := scaffold.NewGenerator(r)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func run(t *testing.T, g *scaffold.Generator, args ...string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := cli.RunWith(t.Context(), cli.Env{Generator: g}, args, cli.Streams{
		In: strings.NewReader(""), Out: &stdout, Err: &stderr,
	})
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}
