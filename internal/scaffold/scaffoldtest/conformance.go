package scaffoldtest

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// ProjectName is the project name conformance runs generate with.
const ProjectName = "demo"

// Run is the conformance suite every stack must pass. It checks:
//
//   - the descriptor and schema are valid;
//   - the stack generates with defaults;
//   - it generates for every multi-enum choice under every value of each
//     enum option, one axis at a time (combinations rejected as invalid
//     input are skipped as incompatible);
//   - every path is clean and relative;
//   - two runs produce byte-identical output;
//   - every file not marked Verbatim is LF-only text.
//
// facets are rendered after the stack, as the composition root would.
func Run(tb testing.TB, s scaffold.Stack, facets ...scaffold.Facet) {
	tb.Helper()

	r, err := scaffold.NewRegistry(s)
	if err != nil {
		tb.Fatalf("invalid descriptor: %v", err)
		return
	}
	g, err := scaffold.NewGenerator(r, facets...)
	if err != nil {
		tb.Fatalf("invalid facets: %v", err)
		return
	}
	d := s.Descriptor()
	base := baseValues(&d.Schema)

	check(tb, g, d.ID, "defaults", base, false)
	for _, c := range Cases(&d.Schema) {
		check(tb, g, d.ID, c.Name, merge(base, c.Values), c.MayBeInvalid)
	}
}

// Case is one conformance generation input.
type Case struct {
	Name         string
	Values       map[string]any
	MayBeInvalid bool // an incompatible combination may be rejected as invalid input
}

// Cases lists every multi-enum choice alone, then under every value of each
// enum option.
func Cases(s *option.Schema) []Case {
	var out []Case
	for _, m := range s.Options {
		if m.Kind != option.MultiEnum {
			continue
		}
		for _, c := range m.Choices {
			out = append(out, Case{
				Name:   fmt.Sprintf("%s=%s", m.ID, c.ID),
				Values: map[string]any{m.ID: []string{c.ID}},
			})
			for _, e := range s.Options {
				if e.Kind != option.Enum {
					continue
				}
				for _, ev := range e.Choices {
					out = append(out, Case{
						Name:         fmt.Sprintf("%s=%s,%s=%s", m.ID, c.ID, e.ID, ev.ID),
						Values:       map[string]any{m.ID: []string{c.ID}, e.ID: ev.ID},
						MayBeInvalid: true,
					})
				}
			}
		}
	}
	return out
}

// baseValues supplies the project name and a value for every other
// required string option without a default.
func baseValues(s *option.Schema) map[string]any {
	out := map[string]any{}
	for _, o := range s.Options {
		if o.Kind == option.String && o.Required && o.Default == nil && o.Derive == nil {
			out[o.ID] = ProjectName
		}
	}
	return out
}

func merge(a, b map[string]any) map[string]any {
	out := maps.Clone(a)
	maps.Copy(out, b)
	return out
}

func check(tb testing.TB, g *scaffold.Generator, stack, name string, values map[string]any, mayBeInvalid bool) {
	tb.Helper()
	first, err := generate(tb, g, stack, values)
	if err != nil {
		if _, invalid := errors.AsType[*option.ValidationError](err); invalid && mayBeInvalid {
			return
		}
		tb.Errorf("%s: generate: %v", name, err)
		return
	}
	if first.Len() == 0 {
		tb.Errorf("%s: generated no files", name)
	}
	second, err := generate(tb, g, stack, values)
	if err != nil {
		tb.Errorf("%s: second run: %v", name, err)
		return
	}

	for _, p := range first.Paths() {
		if err := filetree.ValidatePath(strings.TrimSuffix(p, "/")); err != nil {
			tb.Errorf("%s: %v", name, err)
		}
	}
	if a, b := first.Paths(), second.Paths(); !slices.Equal(a, b) {
		tb.Errorf("%s: paths differ between runs:\n%q\n%q", name, a, b)
		return
	}
	_ = first.Walk(func(e filetree.Entry) error {
		if e.Dir {
			return nil
		}
		other, _ := second.File(e.Path)
		if !bytes.Equal(e.File.Content, other.Content) || e.File.Mode != other.Mode || e.File.Verbatim != other.Verbatim {
			tb.Errorf("%s: %s differs between runs", name, e.Path)
		}
		if !e.File.Verbatim && bytes.Contains(e.File.Content, []byte("\r")) {
			tb.Errorf("%s: %s contains CR; rendered text must use LF line endings", name, e.Path)
		}
		return nil
	})
}

func generate(tb testing.TB, g *scaffold.Generator, stack string, values map[string]any) (*filetree.Tree, error) {
	res, err := g.Generate(tb.Context(), scaffold.Request{Stack: stack, Values: maps.Clone(values)})
	if err != nil {
		return nil, err
	}
	return res.Project.Tree, nil
}
