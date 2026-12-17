package cli_test

import (
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/cli"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

func TestListGroupsStacksByKind(t *testing.T) {
	t.Parallel()

	front := scaffoldtest.NewFake()
	front.Desc.ID, front.Desc.Kind, front.Desc.Description = "web-ui", scaffold.Frontend, "A web UI"
	back2 := scaffoldtest.NewFake()
	back2.Desc.ID, back2.Desc.Description = "another", "Another backend"

	r := run(t, fakeGenerator(t, scaffoldtest.NewFake(), front, back2), "list")
	if r.code != cli.ExitOK {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	want := "Backend\n" +
		"  another  Another backend\n" +
		"  fake     A fake stack for tests\n" +
		"\n" +
		"Frontend\n" +
		"  web-ui  A web UI\n"
	if r.stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", r.stdout, want)
	}
}

func TestListWithNoStacks(t *testing.T) {
	t.Parallel()

	empty, err := scaffold.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	g, err := scaffold.NewGenerator(empty)
	if err != nil {
		t.Fatal(err)
	}
	r := run(t, g, "list")
	if r.code != cli.ExitOK || r.stdout != "" || !strings.Contains(r.stderr, "No stacks are available") {
		t.Errorf("got %+v", r)
	}
}

func TestListRejectsArguments(t *testing.T) {
	t.Parallel()

	r := run(t, fakeGenerator(t), "list", "extra")
	if r.code != cli.ExitUsage {
		t.Errorf("exit %d, want %d", r.code, cli.ExitUsage)
	}
}
