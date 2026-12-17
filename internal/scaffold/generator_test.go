package scaffold_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

// noteData is the test facet's slot type.
type noteData struct{ Lines []string }

// noteFacet renders NOTES.txt from its slot, only when it holds data.
type noteFacet struct {
	name  string
	order *[]string
	err   error
}

func (f noteFacet) Name() string { return f.name }

func (f noteFacet) Render(_ context.Context, p *scaffold.Project) error {
	if f.order != nil {
		*f.order = append(*f.order, f.name)
	}
	if f.err != nil {
		return f.err
	}
	if !scaffold.HasSlot[noteData](p) {
		return nil
	}
	d := scaffold.Slot[noteData](p)
	return p.Tree.AddFile("NOTES.txt", filetree.File{Content: []byte(strings.Join(d.Lines, "\n") + "\n")})
}

func newGenerator(t *testing.T, stack scaffold.Stack, facets ...scaffold.Facet) *scaffold.Generator {
	t.Helper()
	r, err := scaffold.NewRegistry(stack)
	if err != nil {
		t.Fatal(err)
	}
	g, err := scaffold.NewGenerator(r, facets...)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestGenerateRunsStackThenFacets(t *testing.T) {
	t.Parallel()

	fake := scaffoldtest.NewFake()
	inner := fake.GenerateFunc
	fake.GenerateFunc = func(ctx context.Context, in option.Values, p *scaffold.Project) error {
		scaffold.Slot[noteData](p).Lines = append(scaffold.Slot[noteData](p).Lines, "from "+in.String("greeting"))
		return inner(ctx, in, p)
	}

	g := newGenerator(t, fake, noteFacet{name: "notes"})

	res, err := g.Generate(t.Context(), scaffold.Request{
		Stack:  "fake",
		Values: map[string]any{"name": "demo", "greeting": "hello"},
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if res.Project.Name != "demo" || res.Values.String("greeting") != "hello" {
		t.Errorf("result = %+v", res)
	}
	notes, ok := res.Project.Tree.File("NOTES.txt")
	if !ok || string(notes.Content) != "from hello\n" {
		t.Errorf("NOTES.txt = %q, %v", notes.Content, ok)
	}
	if _, ok := res.Project.Tree.File("README.md"); !ok {
		t.Errorf("fake stack output missing: %q", res.Project.Tree.Paths())
	}
}

func TestFacetsRunInRegistrationOrder(t *testing.T) {
	t.Parallel()

	var order []string
	g := newGenerator(t, scaffoldtest.NewFake(),
		noteFacet{name: "b", order: &order},
		noteFacet{name: "a", order: &order},
		noteFacet{name: "c", order: &order},
	)
	if _, err := g.Generate(t.Context(), scaffold.Request{Stack: "fake", Values: map[string]any{"name": "x"}}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(order, []string{"b", "a", "c"}) {
		t.Errorf("facet order = %q", order)
	}
}

func TestFacetWithoutDataWritesNothing(t *testing.T) {
	t.Parallel()

	g := newGenerator(t, scaffoldtest.NewFake(), noteFacet{name: "notes"})
	res, err := g.Generate(t.Context(), scaffold.Request{Stack: "fake", Values: map[string]any{"name": "x"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.Project.Tree.File("NOTES.txt"); ok {
		t.Error("facet wrote a file without data")
	}
}

func TestGenerateErrors(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")
	failing := scaffoldtest.NewFake()
	failing.GenerateFunc = func(context.Context, option.Values, *scaffold.Project) error { return boom }

	t.Run("validation error is a usage-class error", func(t *testing.T) {
		t.Parallel()
		g := newGenerator(t, scaffoldtest.NewFake())
		_, err := g.Generate(t.Context(), scaffold.Request{Stack: "fake", Values: map[string]any{"greeting": "nope"}})
		var verr *option.ValidationError
		if !errors.As(err, &verr) || len(verr.Problems) != 2 { // name missing, greeting unknown
			t.Errorf("error = %v, want a ValidationError with 2 problems", err)
		}
	})

	t.Run("unknown stack", func(t *testing.T) {
		t.Parallel()
		g := newGenerator(t, scaffoldtest.NewFake())
		_, err := g.Generate(t.Context(), scaffold.Request{Stack: "nope"})
		if _, ok := errors.AsType[*scaffold.UnknownStackError](err); !ok {
			t.Errorf("error = %v, want UnknownStackError", err)
		}
	})

	t.Run("stack error is wrapped with the stack ID", func(t *testing.T) {
		t.Parallel()
		g := newGenerator(t, failing)
		_, err := g.Generate(t.Context(), scaffold.Request{Stack: "fake", Values: map[string]any{"name": "x"}})
		if !errors.Is(err, boom) || !strings.Contains(err.Error(), `stack "fake"`) {
			t.Errorf("error = %v", err)
		}
	})

	t.Run("facet error is wrapped with the facet name", func(t *testing.T) {
		t.Parallel()
		g := newGenerator(t, scaffoldtest.NewFake(), noteFacet{name: "notes", err: boom})
		_, err := g.Generate(t.Context(), scaffold.Request{Stack: "fake", Values: map[string]any{"name": "x"}})
		if !errors.Is(err, boom) || !strings.Contains(err.Error(), `facet "notes"`) {
			t.Errorf("error = %v", err)
		}
	})

	t.Run("canceled context", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		g := newGenerator(t, scaffoldtest.NewFake())
		_, err := g.Generate(ctx, scaffold.Request{Stack: "fake", Values: map[string]any{"name": "x"}})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want context.Canceled", err)
		}
	})
}

func TestNewGeneratorRejectsDuplicateFacets(t *testing.T) {
	t.Parallel()

	r, _ := scaffold.NewRegistry()
	_, err := scaffold.NewGenerator(r, noteFacet{name: "x"}, noteFacet{name: "x"})
	if err == nil || !strings.Contains(err.Error(), `duplicate facet "x"`) {
		t.Errorf("error = %v", err)
	}
	if _, err := scaffold.NewGenerator(nil); err == nil {
		t.Error("nil registry accepted")
	}
}

func TestNameOption(t *testing.T) {
	t.Parallel()

	s := option.Schema{Options: []option.Option{scaffold.NameOption(), scaffold.DescriptionOption("A demo")}}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", ".", "..", "a/b", `a\b`, " demo"} {
		_, err := option.Resolve(t.Context(), s, map[string]any{"name": bad}, nil)
		if err == nil {
			t.Errorf("name %q accepted", bad)
		}
	}
	v, err := option.Resolve(t.Context(), s, map[string]any{"name": "my-service"}, nil)
	if err != nil || v.String("description") != "A demo" {
		t.Errorf("got %v, %v", v.String("description"), err)
	}
}
