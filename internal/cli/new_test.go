package cli_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/cli"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(es))
	for i, e := range es {
		names[i] = e.Name()
	}
	return names
}

func TestNewWritesTheProject(t *testing.T) {
	t.Parallel()

	target := filepath.Join(t.TempDir(), "demo")
	r := run(t, fakeGenerator(t), "new", "fake", target, "--no-input", "--greeting=hi", "--loud", "--extras=one, alpha")
	if r.code != cli.ExitOK {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	if got := readFile(t, filepath.Join(target, "README.md")); got != "# demo\n\nhi!\n" {
		t.Errorf("README.md = %q", got)
	}
	if got := readFile(t, filepath.Join(target, "src", "demo.txt")); got != "A fake project\n" {
		t.Errorf("src/demo.txt = %q", got)
	}
	for _, f := range []string{"extras/alpha.txt", "extras/one.txt"} {
		if _, err := os.Stat(filepath.Join(target, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	if r.stdout != "" {
		t.Errorf("stdout = %q, want empty (summary belongs on stderr)", r.stdout)
	}
	if !strings.Contains(r.stderr, "Created demo") || !strings.Contains(r.stderr, "cd "+target) {
		t.Errorf("stderr summary = %q", r.stderr)
	}
}

func TestNewNameFlagOverridesDirectoryName(t *testing.T) {
	t.Parallel()

	target := filepath.Join(t.TempDir(), "dir")
	r := run(t, fakeGenerator(t), "new", "fake", target, "--name=custom")
	if r.code != cli.ExitOK {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	if got := readFile(t, filepath.Join(target, "README.md")); !strings.HasPrefix(got, "# custom\n") {
		t.Errorf("README.md = %q", got)
	}
}

func TestNewDryRunListsWithoutWriting(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()
	r := run(t, fakeGenerator(t), "new", "fake", filepath.Join(parent, "demo"), "--dry-run", "--extras=beta")
	if r.code != cli.ExitOK {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	want := "README.md\nempty/\nextras/beta.txt\nsrc/demo.txt\n"
	if r.stdout != want {
		t.Errorf("stdout = %q, want %q", r.stdout, want)
	}
	if got := dirEntries(t, parent); len(got) != 0 {
		t.Errorf("dry run wrote %q", got)
	}
}

func TestNewReportsEveryInvalidValue(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()
	r := run(t, fakeGenerator(t), "new", "fake", filepath.Join(parent, "demo"),
		"--name=a/b", "--greeting=howdy", "--extras=alpha,zzz")
	if r.code != cli.ExitUsage {
		t.Fatalf("exit %d, want %d; stderr %q", r.code, cli.ExitUsage, r.stderr)
	}
	for _, want := range []string{"--name", "path separator", "--greeting", `"howdy"`, "--extras", `"zzz"`} {
		if !strings.Contains(r.stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, r.stderr)
		}
	}
	if got := dirEntries(t, parent); len(got) != 0 {
		t.Errorf("invalid run wrote %q", got)
	}
}

func TestNewWithoutNameIsAUsageError(t *testing.T) {
	t.Parallel()

	r := run(t, fakeGenerator(t), "new", "fake", "--no-input")
	if r.code != cli.ExitUsage || !strings.Contains(r.stderr, "--name: required") {
		t.Errorf("got %+v", r)
	}
}

func TestNewRefusesNonEmptyTarget(t *testing.T) {
	t.Parallel()

	target := t.TempDir()
	if err := os.WriteFile(filepath.Join(target, "mine.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := run(t, fakeGenerator(t), "new", "fake", target, "--name=demo")
	if r.code != cli.ExitError || !strings.Contains(r.stderr, "not empty") {
		t.Errorf("got %+v", r)
	}
	if got := dirEntries(t, target); len(got) != 1 {
		t.Errorf("target changed: %q", got)
	}
}

func TestNewCanceledLeavesNothing(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stdout, stderr bytes.Buffer
	code := cli.RunWith(ctx, cli.Env{Generator: fakeGenerator(t)},
		[]string{"new", "fake", filepath.Join(parent, "demo")},
		cli.Streams{In: strings.NewReader(""), Out: &stdout, Err: &stderr})
	if code != cli.ExitInterrupted {
		t.Errorf("exit %d, want %d", code, cli.ExitInterrupted)
	}
	if got := dirEntries(t, parent); len(got) != 0 {
		t.Errorf("canceled run left %q", got)
	}
}

func TestNewUnknownStack(t *testing.T) {
	t.Parallel()

	r := run(t, fakeGenerator(t), "new", "nope", "demo")
	if r.code != cli.ExitUsage || !strings.Contains(r.stderr, `unknown stack "nope"`) || !strings.Contains(r.stderr, "fake") {
		t.Errorf("got %+v", r)
	}
}

func TestNewRejectsExtraArguments(t *testing.T) {
	t.Parallel()

	r := run(t, fakeGenerator(t), "new", "fake", "a", "b")
	if r.code != cli.ExitUsage {
		t.Errorf("exit %d, want %d", r.code, cli.ExitUsage)
	}
}

// TestSchemaDrivesFlagsHelpAndCompletion adds an option to the fake stack and
// expects a working flag, help text and completion with no CLI change.
func TestSchemaDrivesFlagsHelpAndCompletion(t *testing.T) {
	t.Parallel()

	fake := scaffoldtest.NewFake()
	fake.Desc.Schema.Options = append(fake.Desc.Schema.Options, option.Option{
		ID: "color", Kind: option.Enum, Default: "red", Description: "Favorite color",
		Choices: []option.Choice{{ID: "red"}, {ID: "green"}, {ID: "blue"}},
	})
	g := fakeGenerator(t, fake)

	parent := t.TempDir()
	r := run(t, g, "new", "fake", filepath.Join(parent, "demo"), "--color=green", "--dry-run")
	if r.code != cli.ExitOK {
		t.Errorf("flag not accepted: %+v", r)
	}
	r = run(t, g, "new", "fake", filepath.Join(parent, "demo"), "--color=pink", "--dry-run")
	if r.code != cli.ExitUsage || !strings.Contains(r.stderr, `"pink"`) {
		t.Errorf("invalid value accepted: %+v", r)
	}

	help := run(t, g, "new", "fake", "--help")
	for _, want := range []string{"--color", "Favorite color", "red, green, blue"} {
		if !strings.Contains(help.stderr, want) {
			t.Errorf("help missing %q:\n%s", want, help.stderr)
		}
	}

	comp := run(t, g, "__complete", "new", "fake", "--color", "")
	for _, want := range []string{"red", "green", "blue"} {
		if !strings.Contains(comp.stdout, want+"\n") {
			t.Errorf("completion missing %q:\n%s", want, comp.stdout)
		}
	}
}

func TestMultiEnumCompletionCompletesCommaLists(t *testing.T) {
	t.Parallel()

	comp := run(t, fakeGenerator(t), "__complete", "new", "fake", "--extras", "alpha,")
	for _, want := range []string{"alpha,beta\tBeta\n", "alpha,one\tOne\n"} {
		if !strings.Contains(comp.stdout, want) {
			t.Errorf("completion missing %q:\n%s", want, comp.stdout)
		}
	}
	if strings.Contains(comp.stdout, "alpha,alpha") {
		t.Errorf("completion repeats a chosen value:\n%s", comp.stdout)
	}
}

func TestStackCompletionForNew(t *testing.T) {
	t.Parallel()

	comp := run(t, fakeGenerator(t), "__complete", "new", "")
	if !strings.Contains(comp.stdout, "fake") {
		t.Errorf("completion = %q", comp.stdout)
	}
}

func TestNewReportsCrossOptionConstraints(t *testing.T) {
	t.Parallel()

	fake := scaffoldtest.NewFake()
	fake.Desc.Schema.Constraints = []option.Constraint{{
		Options: []string{"greeting", "loud"},
		Check: func(v option.Values) error {
			if v.String("greeting") == "hi" && v.Bool("loud") {
				return errors.New("cannot shout hi")
			}
			return nil
		},
	}}
	r := run(t, fakeGenerator(t, fake), "new", "fake", filepath.Join(t.TempDir(), "demo"), "--greeting=hi", "--loud")
	if r.code != cli.ExitUsage || !strings.Contains(r.stderr, "--greeting, --loud: cannot shout hi") {
		t.Errorf("got %+v", r)
	}
}

// cancelOnWrite cancels a context the first time it is written to.
type cancelOnWrite struct {
	bytes.Buffer
	cancel context.CancelFunc
}

func (w *cancelOnWrite) Write(p []byte) (int, error) {
	w.cancel()
	return w.Buffer.Write(p)
}

// An interrupt that arrives after the project is in place, while the
// summary prints, does not turn the run into a failure.
func TestNewInterruptedAfterWritingSucceeds(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	target := filepath.Join(t.TempDir(), "demo")
	stderr := &cancelOnWrite{cancel: cancel}

	code := cli.RunWith(ctx, cli.Env{Generator: fakeGenerator(t)},
		[]string{"new", "fake", target, "--no-input"},
		cli.Streams{In: strings.NewReader(""), Out: &bytes.Buffer{}, Err: stderr})

	if code != cli.ExitOK {
		t.Errorf("exit code = %d, want %d; stderr:\n%s", code, cli.ExitOK, stderr.String())
	}
	if _, err := os.Stat(target); err != nil {
		t.Errorf("project missing: %v", err)
	}
}

// The summary names the directory only when it differs from the project
// name. Not parallel: it changes the working directory.
func TestNewSummaryNamesTheDirectoryOnlyWhenItDiffers(t *testing.T) {
	t.Chdir(t.TempDir())

	for _, tt := range []struct {
		args      []string
		wantFirst string
	}{
		{[]string{"new", "fake", "--no-input", "--name=demo"}, "Created demo ("},
		{[]string{"new", "fake", "dir", "--no-input", "--name=custom"}, "Created custom in dir ("},
	} {
		r := run(t, fakeGenerator(t), tt.args...)
		if r.code != cli.ExitOK {
			t.Fatalf("%q: exit %d, stderr %q", tt.args, r.code, r.stderr)
		}
		if !strings.HasPrefix(r.stderr, tt.wantFirst) {
			t.Errorf("%q: summary = %q, want it to start with %q", tt.args, r.stderr, tt.wantFirst)
		}
	}
}
