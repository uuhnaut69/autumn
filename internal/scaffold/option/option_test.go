package option_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

func TestSchemaValidateAcceptsWellFormedSchema(t *testing.T) {
	t.Parallel()

	s := option.Schema{Options: []option.Option{
		{ID: "name", Kind: option.String, Required: true},
		{ID: "dry", Kind: option.Bool, Default: true},
		{ID: "build", Kind: option.Enum, Default: "maven", Choices: choices("maven", "gradle-kotlin")},
		{ID: "java-version", Kind: option.Enum, Default: "25", Choices: choices("17", "25")},
		{ID: "dependencies", Kind: option.MultiEnum, Default: []string{"web"}, Choices: choices("web", "jdbc")},
		{ID: "empty-multi", Kind: option.MultiEnum},
	}}
	if err := s.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

func TestSchemaValidateRejectsMalformedSchema(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opts []option.Option
		want string
	}{
		{
			name: "duplicate id",
			opts: []option.Option{{ID: "a", Kind: option.String}, {ID: "a", Kind: option.Bool}},
			want: `duplicate option "a"`,
		},
		{name: "upper case id", opts: []option.Option{{ID: "Group", Kind: option.String}}, want: `"Group": not kebab-case`},
		{name: "snake case id", opts: []option.Option{{ID: "java_version", Kind: option.String}}, want: "not kebab-case"},
		{name: "empty id", opts: []option.Option{{ID: "", Kind: option.String}}, want: "not kebab-case"},
		{name: "unknown kind", opts: []option.Option{{ID: "a", Kind: option.Kind(99)}}, want: "unknown kind"},
		{
			name: "enum default not among choices",
			opts: []option.Option{{ID: "build", Kind: option.Enum, Default: "ant", Choices: choices("maven")}},
			want: `default "ant" is not a choice`,
		},
		{
			name: "enum without choices",
			opts: []option.Option{{ID: "build", Kind: option.Enum}},
			want: "has no choices",
		},
		{
			name: "multi-enum default not among choices",
			opts: []option.Option{{ID: "deps", Kind: option.MultiEnum, Default: []string{"web", "x"}, Choices: choices("web")}},
			want: `default "x" is not a choice`,
		},
		{
			name: "duplicate choice",
			opts: []option.Option{{ID: "build", Kind: option.Enum, Default: "maven", Choices: choices("maven", "maven")}},
			want: `duplicate choice "maven"`,
		},
		{
			name: "choice with comma",
			opts: []option.Option{{ID: "deps", Kind: option.MultiEnum, Choices: choices("a,b")}},
			want: `invalid choice "a,b"`,
		},
		{
			name: "default of the wrong type",
			opts: []option.Option{{ID: "dry", Kind: option.Bool, Default: "yes"}},
			want: "default has type string, want bool",
		},
		{
			name: "choices on a string option",
			opts: []option.Option{{ID: "name", Kind: option.String, Choices: choices("a")}},
			want: "only enum options have choices",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := option.Schema{Options: tt.opts}.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() = %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestSchemaLookup(t *testing.T) {
	t.Parallel()

	s := option.Schema{Options: []option.Option{{ID: "a", Kind: option.String}}}
	if o, ok := s.Lookup("a"); !ok || o.ID != "a" {
		t.Errorf("Lookup(a) = %v, %v", o, ok)
	}
	if _, ok := s.Lookup("b"); ok {
		t.Error("Lookup(b) found an option")
	}
}

func TestValuesGetters(t *testing.T) {
	t.Parallel()

	list := []string{"web", "jdbc"}
	v := option.NewValues(map[string]any{"name": "demo", "dry": true, "deps": list})
	list[0] = "changed"

	if got := v.String("name"); got != "demo" {
		t.Errorf("String(name) = %q", got)
	}
	if !v.Bool("dry") || v.Bool("missing") {
		t.Error("Bool getters wrong")
	}
	got := v.List("deps")
	if !slices.Equal(got, []string{"web", "jdbc"}) {
		t.Errorf("List(deps) = %q", got)
	}
	got[0] = "mutated"
	if !v.Contains("deps", "web") || v.Contains("deps", "mutated") || v.Contains("name", "demo") {
		t.Error("Contains wrong, or List exposed internal storage")
	}
	if v.String("missing") != "" || v.List("missing") != nil {
		t.Error("missing values must be zero")
	}
	if _, ok := v.Get("missing"); ok {
		t.Error("Get(missing) reported found")
	}
}

func TestKindString(t *testing.T) {
	t.Parallel()

	for k, want := range map[option.Kind]string{
		option.String: "string", option.Bool: "bool", option.Enum: "enum",
		option.MultiEnum: "multi-enum", option.Kind(42): "Kind(42)",
	} {
		if got := k.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", int(k), got, want)
		}
	}
}

func TestValidationErrorListsEveryProblem(t *testing.T) {
	t.Parallel()

	err := error(&option.ValidationError{Problems: []option.Problem{
		{Option: "group", Message: "bad"},
		{Option: "package", Message: "worse"},
	}})
	msg := err.Error()
	for _, want := range []string{"group: bad", "package: worse"} {
		if !strings.Contains(msg, want) {
			t.Errorf("Error() = %q, missing %q", msg, want)
		}
	}
	var verr *option.ValidationError
	if !errors.As(err, &verr) || len(verr.Problems) != 2 {
		t.Error("errors.As failed")
	}
}

func choices(ids ...string) []option.Choice {
	out := make([]option.Choice, len(ids))
	for i, id := range ids {
		out[i] = option.Choice{ID: id}
	}
	return out
}
