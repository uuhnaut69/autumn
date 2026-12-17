package option_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// scriptedAsker answers from a map and records the order it was asked in.
type scriptedAsker struct {
	answers  map[string]any
	asked    []string
	defaults map[string]any
	err      error
}

func (a *scriptedAsker) Ask(_ context.Context, opt option.Option, def any) (any, error) {
	a.asked = append(a.asked, opt.ID)
	if a.defaults == nil {
		a.defaults = map[string]any{}
	}
	a.defaults[opt.ID] = def
	if a.err != nil {
		return nil, a.err
	}
	if v, ok := a.answers[opt.ID]; ok {
		return v, nil
	}
	return def, nil
}

func jvmLikeSchema() option.Schema {
	return option.Schema{Options: []option.Option{
		{ID: "name", Kind: option.String, Required: true},
		{ID: "group", Kind: option.String, Default: "com.example"},
		{
			ID: "artifact", Kind: option.String,
			Derive: func(v option.Values) any { return v.String("name") },
		},
		{
			ID: "package", Kind: option.String,
			Derive: func(v option.Values) any {
				return v.String("group") + "." + strings.ReplaceAll(v.String("artifact"), "-", "")
			},
		},
		{ID: "build", Kind: option.Enum, Default: "gradle-kotlin", Choices: choices("gradle-kotlin", "maven")},
	}}
}

func TestResolvePrecedenceProvidedOverAskedOverDefault(t *testing.T) {
	t.Parallel()

	asker := &scriptedAsker{answers: map[string]any{"group": "org.asked", "build": "maven"}}
	got, err := option.Resolve(t.Context(), jvmLikeSchema(), map[string]any{
		"name":  "demo-app",
		"build": "gradle-kotlin",
	}, asker)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	want := map[string]string{
		"name":     "demo-app",          // provided
		"group":    "org.asked",         // asked
		"artifact": "demo-app",          // derived default, accepted by the asker
		"package":  "org.asked.demoapp", // derived from resolved inputs
		"build":    "gradle-kotlin",     // provided beats the asker's answer
	}
	for id, w := range want {
		if g := got.String(id); g != w {
			t.Errorf("%s = %q, want %q", id, g, w)
		}
	}
	if wantAsked := []string{"group", "artifact", "package"}; !slices.Equal(asker.asked, wantAsked) {
		t.Errorf("asked %q, want %q (only unprovided options, in schema order)", asker.asked, wantAsked)
	}
	if def := asker.defaults["package"]; def != "org.asked.demoapp" {
		t.Errorf("asker saw package default %v, want the derived value", def)
	}
}

func TestResolveWithoutAskerUsesDefaults(t *testing.T) {
	t.Parallel()

	got, err := option.Resolve(t.Context(), jvmLikeSchema(), map[string]any{"name": "demo"}, nil)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got.String("package") != "com.example.demo" || got.String("build") != "gradle-kotlin" {
		t.Errorf("got package=%q build=%q", got.String("package"), got.String("build"))
	}
}

func TestResolveNormalizesMultiEnum(t *testing.T) {
	t.Parallel()

	s := option.Schema{Options: []option.Option{
		{ID: "deps", Kind: option.MultiEnum, Choices: choices("web", "jdbc", "kafka")},
		{ID: "flag", Kind: option.Bool},
	}}
	got, err := option.Resolve(t.Context(), s, map[string]any{"deps": []string{"kafka", "web", "kafka"}}, nil)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if l := got.List("deps"); !slices.Equal(l, []string{"web", "kafka"}) {
		t.Errorf("deps = %q, want choice order without duplicates", l)
	}
	if v, ok := got.Get("flag"); !ok || v != false {
		t.Errorf("flag = %v, %v; want explicit false", v, ok)
	}
}

func TestResolveReportsEveryProblemAtOnce(t *testing.T) {
	t.Parallel()

	errBadPackage := errors.New("not a valid Java package name")
	s := option.Schema{
		Options: []option.Option{
			{ID: "name", Kind: option.String, Required: true},
			{ID: "package", Kind: option.String, Default: "com.example", Validate: func(v any) error {
				if strings.Contains(v.(string), "-") {
					return errBadPackage
				}
				return nil
			}},
			{ID: "build", Kind: option.Enum, Default: "maven", Choices: choices("maven", "gradle-kotlin")},
			{ID: "deps", Kind: option.MultiEnum, Choices: choices("web")},
			{ID: "language", Kind: option.Enum, Default: "java", Choices: choices("java", "kotlin")},
			{ID: "java-version", Kind: option.Enum, Default: "25", Choices: choices("17", "25")},
			{ID: "dry", Kind: option.Bool},
		},
		Constraints: []option.Constraint{{
			Options: []string{"language", "java-version"},
			Check: func(v option.Values) error {
				if v.String("language") == "kotlin" && v.String("java-version") == "25" {
					return errors.New("kotlin cannot target Java 25")
				}
				return nil
			},
		}},
	}
	_, err := option.Resolve(t.Context(), s, map[string]any{
		"package":  "com.my-app",
		"build":    "ant",
		"deps":     []string{"web", "nope"},
		"language": "kotlin",
		"dry":      "yes",
		"bogus":    "x",
	}, nil)

	var verr *option.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("error = %v, want *ValidationError", err)
	}
	wantSubstrings := map[string]string{
		"name":                   "required",
		"package":                "not a valid Java package name",
		"build":                  `unknown value "ant"`,
		"deps":                   `unknown value "nope"`,
		"language, java-version": "kotlin cannot target Java 25",
		"dry":                    "want bool",
		"bogus":                  "unknown option",
	}
	got := map[string]string{}
	for _, p := range verr.Problems {
		got[p.Option] = p.Message
	}
	for opt, sub := range wantSubstrings {
		if !strings.Contains(got[opt], sub) {
			t.Errorf("problem for %q = %q, want it to contain %q", opt, got[opt], sub)
		}
	}
	if len(verr.Problems) != len(wantSubstrings) {
		t.Errorf("got %d problems, want %d: %v", len(verr.Problems), len(wantSubstrings), verr.Problems)
	}
}

func TestResolveSkipsConstraintsOverInvalidOptions(t *testing.T) {
	t.Parallel()

	called := false
	s := option.Schema{
		Options: []option.Option{{ID: "build", Kind: option.Enum, Default: "maven", Choices: choices("maven")}},
		Constraints: []option.Constraint{{
			Options: []string{"build"},
			Check:   func(option.Values) error { called = true; return nil },
		}},
	}
	_, err := option.Resolve(t.Context(), s, map[string]any{"build": "ant"}, nil)
	if err == nil || called {
		t.Errorf("err=%v called=%v; want an error and the constraint skipped", err, called)
	}
}

func TestResolveReturnsAskerErrorsUnwrappedFromValidation(t *testing.T) {
	t.Parallel()

	asker := &scriptedAsker{err: context.Canceled}
	_, err := option.Resolve(t.Context(), jvmLikeSchema(), nil, asker)
	var verr *option.ValidationError
	if !errors.Is(err, context.Canceled) || errors.As(err, &verr) {
		t.Errorf("error = %v, want context.Canceled and not a validation error", err)
	}
}

func TestResolveHonorsCancelledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := option.Resolve(ctx, jvmLikeSchema(), map[string]any{"name": "x"}, nil)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestResolveValidatesAskedValues(t *testing.T) {
	t.Parallel()

	asker := &scriptedAsker{answers: map[string]any{"build": "ant", "name": "x"}}
	_, err := option.Resolve(t.Context(), jvmLikeSchema(), nil, asker)
	var verr *option.ValidationError
	if !errors.As(err, &verr) || !strings.Contains(fmt.Sprint(verr.Problems), "ant") {
		t.Errorf("error = %v, want a problem for the asked value", err)
	}
}
