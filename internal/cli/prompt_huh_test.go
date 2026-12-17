package cli

import (
	"bytes"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

// accessible returns a huh prompter in line-based accessible mode reading
// the given lines, so the adapter runs without a terminal. Reading one byte
// at a time keeps each prompt's scanner from consuming the next answer.
func accessible(lines ...string) (*huhPrompter, *bytes.Buffer) {
	var out bytes.Buffer
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	return &huhPrompter{in: iotest.OneByteReader(in), out: &out, accessible: true}, &out
}

var letters = []Choice{{Label: "Alpha", Value: "a"}, {Label: "Beta", Value: "b"}, {Label: "Gamma", Value: "c"}}

func TestHuhInput(t *testing.T) {
	t.Parallel()

	p, _ := accessible("chosen")
	if got, err := p.Input(t.Context(), Question{Title: "Name"}, "def", nil); err != nil || got != "chosen" {
		t.Errorf("Input = %q, %v", got, err)
	}

	p, _ = accessible("")
	if got, err := p.Input(t.Context(), Question{Title: "Name"}, "def", nil); err != nil || got != "def" {
		t.Errorf("empty answer: Input = %q, %v; want the default", got, err)
	}

	noSlash := func(s string) error {
		if strings.Contains(s, "/") {
			return errors.New("no slashes")
		}
		return nil
	}
	p, out := accessible("a/b", "ok")
	if got, err := p.Input(t.Context(), Question{Title: "Name"}, "", noSlash); err != nil || got != "ok" {
		t.Errorf("Input = %q, %v", got, err)
	}
	if !strings.Contains(out.String(), "no slashes") {
		t.Errorf("the validation error was not shown:\n%s", out)
	}
}

func TestHuhConfirm(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		line      string
		def, want bool
	}{{"y", false, true}, {"n", true, false}, {"", true, true}, {"", false, false}} {
		p, _ := accessible(tt.line)
		if got, err := p.Confirm(t.Context(), Question{Title: "Loud"}, tt.def); err != nil || got != tt.want {
			t.Errorf("Confirm(%q, default %v) = %v, %v", tt.line, tt.def, got, err)
		}
	}
}

func TestHuhSelect(t *testing.T) {
	t.Parallel()

	p, out := accessible("2")
	if got, err := p.Select(t.Context(), Question{Title: "Letter"}, letters, "a"); err != nil || got != "b" {
		t.Errorf("Select = %q, %v", got, err)
	}
	if !strings.Contains(out.String(), "Letter") || !strings.Contains(out.String(), "3. Gamma") {
		t.Errorf("the question was not shown:\n%s", out)
	}

	p, _ = accessible("")
	if got, err := p.Select(t.Context(), Question{Title: "Letter"}, letters, "c"); err != nil || got != "c" {
		t.Errorf("empty answer: Select = %q, %v; want the default", got, err)
	}
}

func TestHuhMultiSelect(t *testing.T) {
	t.Parallel()

	// Toggle the third and first entries, then finish with 0.
	p, _ := accessible("3", "1", "0")
	got, err := p.MultiSelect(t.Context(), Question{Title: "Letters"}, letters, []string{})
	if err != nil || !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("MultiSelect = %q, %v", got, err)
	}

	p, _ = accessible("0")
	got, err = p.MultiSelect(t.Context(), Question{Title: "Letters"}, letters, []string{"b"})
	if err != nil || !slices.Equal(got, []string{"b"}) {
		t.Errorf("accepting the default: MultiSelect = %q, %v", got, err)
	}
}

func TestHuhLongListsStillWork(t *testing.T) {
	t.Parallel()

	var many []Choice
	for i := range longList + 3 {
		many = append(many, Choice{Label: "Item " + strconv.Itoa(i), Value: strconv.Itoa(i)})
	}
	p, _ := accessible("14")
	if got, err := p.Select(t.Context(), Question{Title: "Pick"}, many, "0"); err != nil || got != "13" {
		t.Errorf("Select = %q, %v", got, err)
	}
	p, _ = accessible("15", "0")
	if got, err := p.MultiSelect(t.Context(), Question{Title: "Pick"}, many, nil); err != nil || !slices.Equal(got, []string{"14"}) {
		t.Errorf("MultiSelect = %q, %v", got, err)
	}
}

func TestNewHuhPrompterRendersOnStderr(t *testing.T) {
	t.Setenv("ACCESSIBLE", "1")

	var stdout, stderr bytes.Buffer
	p := newHuhPrompter(Streams{In: strings.NewReader("y\n"), Out: &stdout, Err: &stderr})
	if !p.accessible {
		t.Error("ACCESSIBLE did not select accessible mode")
	}
	if got, err := p.Confirm(t.Context(), Question{Title: "Loud"}, false); err != nil || !got {
		t.Errorf("Confirm = %v, %v", got, err)
	}
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "Loud") {
		t.Errorf("stdout %q, stderr %q: prompts belong on stderr", stdout.String(), stderr.String())
	}
}
