package scaffold_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// stubStack is a minimal Stack for registry tests.
type stubStack struct{ d scaffold.Descriptor }

func (s stubStack) Descriptor() scaffold.Descriptor { return s.d }

func (stubStack) Generate(context.Context, option.Values, *scaffold.Project) error { return nil }

func stub(id string, kind scaffold.Kind) stubStack {
	return stubStack{d: scaffold.Descriptor{ID: id, Name: id, Kind: kind}}
}

func ids(stacks []scaffold.Stack) []string {
	out := make([]string, len(stacks))
	for i, s := range stacks {
		out[i] = s.Descriptor().ID
	}
	return out
}

func TestRegistryListsStacksByKindSortedByID(t *testing.T) {
	t.Parallel()

	r, err := scaffold.NewRegistry(
		stub("spring-like", scaffold.Backend),
		stub("react-like", scaffold.Frontend),
		stub("quarkus-like", scaffold.Backend),
	)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	if got := ids(r.List(scaffold.Backend)); !slices.Equal(got, []string{"quarkus-like", "spring-like"}) {
		t.Errorf("List(Backend) = %q", got)
	}
	if got := ids(r.List(scaffold.Fullstack)); len(got) != 0 {
		t.Errorf("List(Fullstack) = %q, want empty", got)
	}
	if got := ids(r.All()); !slices.Equal(got, []string{"quarkus-like", "react-like", "spring-like"}) {
		t.Errorf("All() = %q", got)
	}
}

func TestRegistryLookup(t *testing.T) {
	t.Parallel()

	r, err := scaffold.NewRegistry(stub("b-stack", scaffold.Backend), stub("a-stack", scaffold.Backend))
	if err != nil {
		t.Fatal(err)
	}
	s, err := r.Lookup("a-stack")
	if err != nil || s.Descriptor().ID != "a-stack" {
		t.Fatalf("Lookup(a-stack) = %v, %v", s, err)
	}

	_, err = r.Lookup("nope")
	var unknown *scaffold.UnknownStackError
	if !errors.As(err, &unknown) {
		t.Fatalf("Lookup(nope) error = %v, want *UnknownStackError", err)
	}
	if unknown.ID != "nope" || !slices.Equal(unknown.Available, []string{"a-stack", "b-stack"}) {
		t.Errorf("UnknownStackError = %+v", unknown)
	}
	if !strings.Contains(err.Error(), "a-stack, b-stack") {
		t.Errorf("message %q does not list the available stacks", err)
	}
}

func TestEmptyRegistry(t *testing.T) {
	t.Parallel()

	r, err := scaffold.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if len(r.All()) != 0 {
		t.Error("want no stacks")
	}
	if _, err := r.Lookup("x"); err == nil || !strings.Contains(err.Error(), "no stacks") {
		t.Errorf("Lookup on empty registry: %v", err)
	}
}

func TestNewRegistryRejectsInvalidStacks(t *testing.T) {
	t.Parallel()

	badSchema := stub("bad-schema", scaffold.Backend)
	badSchema.d.Schema = option.Schema{Options: []option.Option{{ID: "Bad", Kind: option.String}}}

	tests := []struct {
		name   string
		stacks []scaffold.Stack
		want   string
	}{
		{"duplicate id", []scaffold.Stack{stub("a", scaffold.Backend), stub("a", scaffold.Frontend)}, `duplicate stack "a"`},
		{"not kebab-case", []scaffold.Stack{stub("Spring_Boot", scaffold.Backend)}, "kebab-case"},
		{"unknown kind", []scaffold.Stack{stub("a", scaffold.Kind("mobile"))}, `unknown kind "mobile"`},
		{"invalid schema", []scaffold.Stack{badSchema}, `"bad-schema"`},
		{"nil stack", []scaffold.Stack{nil}, "nil stack"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := scaffold.NewRegistry(tt.stacks...)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestKinds(t *testing.T) {
	t.Parallel()

	if got := scaffold.Kinds(); !slices.Equal(got, []scaffold.Kind{scaffold.Backend, scaffold.Frontend, scaffold.Fullstack}) {
		t.Errorf("Kinds() = %q", got)
	}
	if got := scaffold.Backend.Title(); got != "Backend" {
		t.Errorf("Title() = %q", got)
	}
}
