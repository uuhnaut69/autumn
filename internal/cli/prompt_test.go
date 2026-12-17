package cli_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/cli"
)

// fakePrompter answers questions by title and records them in order.
// Questions without an answer accept the default.
type fakePrompter struct {
	t       *testing.T
	answers map[string]any
	err     error // returned from every question when set
	forbid  bool  // fail the test when asked anything

	asked []string
	// What each question offered, by title.
	defaults  map[string]any
	choices   map[string][]cli.Choice
	validates map[string]func(string) error
	details   map[string]string
}

func newFakePrompter(t *testing.T, answers map[string]any) *fakePrompter {
	return &fakePrompter{
		t: t, answers: answers,
		defaults: map[string]any{}, choices: map[string][]cli.Choice{},
		validates: map[string]func(string) error{}, details: map[string]string{},
	}
}

func (f *fakePrompter) record(q cli.Question, def any) (answer any, answered bool, err error) {
	f.t.Helper()
	if f.forbid {
		f.t.Errorf("prompted for %q in a non-interactive run", q.Title)
	}
	f.asked = append(f.asked, q.Title)
	f.defaults[q.Title] = def
	f.details[q.Title] = q.Description
	if f.err != nil {
		return nil, false, f.err
	}
	a, ok := f.answers[q.Title]
	return a, ok, nil
}

func (f *fakePrompter) Input(_ context.Context, q cli.Question, def string, validate func(string) error) (string, error) {
	f.validates[q.Title] = validate
	a, ok, err := f.record(q, def)
	if !ok || err != nil {
		return def, err
	}
	return a.(string), nil
}

func (f *fakePrompter) Confirm(_ context.Context, q cli.Question, def bool) (bool, error) {
	a, ok, err := f.record(q, def)
	if !ok || err != nil {
		return def, err
	}
	return a.(bool), nil
}

func (f *fakePrompter) Select(_ context.Context, q cli.Question, choices []cli.Choice, def string) (string, error) {
	f.choices[q.Title] = choices
	a, ok, err := f.record(q, def)
	if !ok || err != nil {
		return def, err
	}
	return a.(string), nil
}

func (f *fakePrompter) MultiSelect(_ context.Context, q cli.Question, choices []cli.Choice, def []string) ([]string, error) {
	f.choices[q.Title] = choices
	a, ok, err := f.record(q, def)
	if !ok || err != nil {
		return def, err
	}
	return a.([]string), nil
}

func runInteractive(t *testing.T, p cli.Prompter, interactive bool, args ...string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	env := cli.Env{
		Generator:   fakeGenerator(t),
		Prompter:    p,
		Interactive: func(cli.Streams) bool { return interactive },
	}
	code := cli.RunWith(t.Context(), env, args, cli.Streams{In: strings.NewReader(""), Out: &stdout, Err: &stderr})
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func TestPromptsForEveryOptionNotGivenInSchemaOrder(t *testing.T) {
	t.Parallel()

	p := newFakePrompter(t, map[string]any{
		"Project name": "chosen",
		"greeting":     "hi",
		"extras":       []string{"one", "alpha"},
		"loud":         true,
	})
	r := runInteractive(t, p, true, "new", "fake", "--dry-run", "--description=Given")
	if r.code != cli.ExitOK {
		t.Fatalf("got %+v", r)
	}
	if want := []string{"Project name", "greeting", "extras", "loud"}; !slices.Equal(p.asked, want) {
		t.Errorf("asked %q, want %q (schema order, skipping --description)", p.asked, want)
	}
	// The answers are used: the fake stack names a file after the project
	// and one per extra, in choice order.
	for _, want := range []string{"src/chosen.txt", "extras/alpha.txt", "extras/one.txt"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("dry run lacks %s:\n%s", want, r.stdout)
		}
	}
}

func TestPositionalDirectoryIsNotAskedAgain(t *testing.T) {
	t.Parallel()

	p := newFakePrompter(t, nil)
	r := runInteractive(t, p, true, "new", "fake", "named", "--dry-run")
	if r.code != cli.ExitOK || slices.Contains(p.asked, "Project name") {
		t.Errorf("code %d, asked %q", r.code, p.asked)
	}
}

func TestPrecedenceFlagThenPromptThenDefault(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "demo")
	// greeting comes from a flag; loud from the prompt; extras and the
	// description keep their defaults because the prompter accepts them.
	p := newFakePrompter(t, map[string]any{"loud": true, "greeting": "hello"})
	r := runInteractive(t, p, true, "new", "fake", dir, "--greeting=hi")
	if r.code != cli.ExitOK {
		t.Fatalf("got %+v", r)
	}
	if slices.Contains(p.asked, "greeting") {
		t.Error("asked for a value given as a flag")
	}
	for file, want := range map[string]string{
		"README.md":    "hi!\n",            // flag value, made loud by the prompted answer
		"src/demo.txt": "A fake project\n", // the default description, accepted
	} {
		got, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil || !strings.Contains(string(got), want) {
			t.Errorf("%s = %q, %v; want it to contain %q", file, got, err, want)
		}
	}
	if d := p.defaults["Description"]; d != "A fake project" {
		t.Errorf("description prompt default = %v", d)
	}
}

func TestNeverPromptsWithoutATerminalOrWithNoInput(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct {
		interactive bool
		args        []string
	}{
		"no terminal": {false, []string{"new", "fake", "demo", "--dry-run"}},
		"--no-input":  {true, []string{"new", "fake", "demo", "--dry-run", "--no-input"}},
	} {
		p := newFakePrompter(t, nil)
		p.forbid = true
		if r := runInteractive(t, p, tt.interactive, tt.args...); r.code != cli.ExitOK {
			t.Errorf("%s: got %+v", name, r)
		}
	}
}

func TestNoTerminalStillRequiresTheName(t *testing.T) {
	t.Parallel()

	p := newFakePrompter(t, nil)
	p.forbid = true
	r := runInteractive(t, p, false, "new", "fake", "--dry-run")
	if r.code != cli.ExitUsage || !strings.Contains(r.stderr, "--name") {
		t.Errorf("got %+v", r)
	}
}

func TestInterruptedPromptExits130AndWritesNothing(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "demo")
	p := newFakePrompter(t, nil)
	p.err = cli.ErrInterrupted
	r := runInteractive(t, p, true, "new", "fake", dir)
	if r.code != cli.ExitInterrupted {
		t.Errorf("code = %d, want %d; stderr %q", r.code, cli.ExitInterrupted, r.stderr)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("target exists after an interrupt: %v", err)
	}
}

func TestQuestionsCarryTheSchema(t *testing.T) {
	t.Parallel()

	p := newFakePrompter(t, map[string]any{"Project name": "demo"})
	if r := runInteractive(t, p, true, "new", "fake", "--dry-run"); r.code != cli.ExitOK {
		t.Fatalf("got %+v", r)
	}
	if got := p.details["greeting"]; got != "How the README greets" {
		t.Errorf("greeting description = %q", got)
	}
	if got, want := p.choices["greeting"], []cli.Choice{{Label: "Hello", Value: "hello"}, {Label: "Hi", Value: "hi"}}; !slices.Equal(got, want) {
		t.Errorf("greeting choices = %+v", got)
	}
	if p.defaults["greeting"] != "hello" || p.defaults["loud"] != false {
		t.Errorf("defaults = %+v", p.defaults)
	}
	// Multi-select labels carry their category.
	want := []cli.Choice{
		{Label: "Letters: Alpha", Value: "alpha"},
		{Label: "Letters: Beta", Value: "beta"},
		{Label: "Numbers: One", Value: "one"},
	}
	if got := p.choices["extras"]; !slices.Equal(got, want) {
		t.Errorf("extras choices = %+v", got)
	}
	if d, ok := p.defaults["extras"].([]string); !ok || len(d) != 0 {
		t.Errorf("extras default = %#v", p.defaults["extras"])
	}
}

func TestTextInputsRunTheOptionValidator(t *testing.T) {
	t.Parallel()

	p := newFakePrompter(t, map[string]any{"Project name": "demo"})
	if r := runInteractive(t, p, true, "new", "fake", "--dry-run"); r.code != cli.ExitOK {
		t.Fatalf("got %+v", r)
	}
	validate := p.validates["Project name"]
	if validate == nil {
		t.Fatal("no validator for the project name")
	}
	for _, tt := range []struct {
		in      string
		wantErr bool
	}{{"demo", false}, {"", true}, {"a/b", true}, {" x", true}} {
		if err := validate(tt.in); (err != nil) != tt.wantErr {
			t.Errorf("validate(%q) = %v", tt.in, err)
		}
	}
	// An optional text option accepts an empty answer.
	if err := p.validates["Description"](""); err != nil {
		t.Errorf("description rejected an empty answer: %v", err)
	}
}

// The production environment wires a terminal check that treats buffers
// as non-interactive.
func TestProductionRunDoesNotPromptOnBuffers(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	code := cli.Run(t.Context(), []string{"list"}, cli.Streams{In: strings.NewReader(""), Out: &stdout, Err: &stderr})
	if code != cli.ExitOK {
		t.Fatalf("code %d: %s", code, stderr.String())
	}
	if cli.IsTerminal(&stdout) || cli.IsTerminal(strings.NewReader("")) || cli.IsTerminal(nil) {
		t.Error("a buffer counts as a terminal")
	}
	f, err := os.CreateTemp(t.TempDir(), "plain")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if cli.IsTerminal(f) {
		t.Error("a regular file counts as a terminal")
	}
}

// nonEmptyDirIn makes a non-empty directory named name in dir.
func nonEmptyDirIn(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, name), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name, "mine.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// When the target directory comes from --name, a non-empty one is refused
// before any question is asked. Not parallel: it changes the working
// directory.
func TestNameFlagNamingANonEmptyDirectoryFailsBeforePrompting(t *testing.T) {
	cwd := t.TempDir()
	t.Chdir(cwd)
	nonEmptyDirIn(t, cwd, "taken")

	p := newFakePrompter(t, nil)
	r := runInteractive(t, p, true, "new", "fake", "--name=taken")
	if r.code != cli.ExitError || !strings.Contains(r.stderr, "not empty") {
		t.Errorf("got %+v", r)
	}
	if len(p.asked) != 0 {
		t.Errorf("asked %q before refusing the target", p.asked)
	}
}

// When the target directory comes from the prompted name, the prompt
// refuses a name that points at a non-empty directory, so the user can
// pick another before answering the rest. Not parallel: it changes the
// working directory.
func TestPromptedNameRefusesANonEmptyDirectory(t *testing.T) {
	cwd := t.TempDir()
	t.Chdir(cwd)
	nonEmptyDirIn(t, cwd, "taken")

	for _, tt := range []struct {
		desc     string
		args     []string
		wantFail bool
	}{
		{"name is the target", []string{"new", "fake"}, true},
		{"dry run writes nothing", []string{"new", "fake", "--dry-run"}, false},
	} {
		p := newFakePrompter(t, map[string]any{"Project name": "demo"})
		runInteractive(t, p, true, tt.args...)
		validate := p.validates["Project name"]
		if validate == nil {
			t.Fatalf("%s: the name was not prompted", tt.desc)
		}
		err := validate("taken")
		if (err != nil) != tt.wantFail {
			t.Errorf("%s: validate(\"taken\") = %v, want failure %v", tt.desc, err, tt.wantFail)
		}
		if err := validate("free"); err != nil {
			t.Errorf("%s: validate(\"free\") = %v", tt.desc, err)
		}
	}
}
