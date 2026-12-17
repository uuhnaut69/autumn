package jvm_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

func schema() option.Schema {
	return option.Schema{Options: []option.Option{
		scaffold.NameOption(),
		jvm.GroupOption(),
		jvm.ArtifactOption(),
		jvm.PackageOption(),
		jvm.ProjectVersionOption(),
		jvm.BuildOption(jvm.GradleKotlin, jvm.Maven),
		jvm.LanguageOption(jvm.Java, jvm.Kotlin),
		jvm.JavaVersionOption("25", []string{"17", "21", "25"}),
	}}
}

func TestOptionsFormAValidSchema(t *testing.T) {
	t.Parallel()

	if err := schema().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestOptionDefaults(t *testing.T) {
	t.Parallel()

	v, err := option.Resolve(t.Context(), schema(), map[string]any{"name": "demo-app"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		jvm.OptionGroup:          "com.example",
		jvm.OptionArtifact:       "demo-app",
		jvm.OptionPackage:        "com.example.demoapp",
		jvm.OptionProjectVersion: "0.0.1-SNAPSHOT",
		jvm.OptionBuild:          "gradle-kotlin",
		jvm.OptionLanguage:       "java",
		jvm.OptionJavaVersion:    "25",
	}
	for id, w := range want {
		if got := v.String(id); got != w {
			t.Errorf("%s = %q, want %q", id, got, w)
		}
	}
}

func TestOptionsValidateTheirValues(t *testing.T) {
	t.Parallel()

	_, err := option.Resolve(t.Context(), schema(), map[string]any{
		"name":                   "demo",
		jvm.OptionGroup:          "com..acme",
		jvm.OptionArtifact:       "demo app",
		jvm.OptionPackage:        "com.acme.class",
		jvm.OptionProjectVersion: "1 0",
		jvm.OptionBuild:          "ant",
		jvm.OptionJavaVersion:    "8",
	}, nil)
	verr, ok := errors.AsType[*option.ValidationError](err)
	if !ok {
		t.Fatalf("error = %v", err)
	}
	got := map[string]bool{}
	for _, p := range verr.Problems {
		got[p.Option] = true
	}
	for _, id := range []string{jvm.OptionGroup, jvm.OptionArtifact, jvm.OptionPackage, jvm.OptionProjectVersion, jvm.OptionBuild, jvm.OptionJavaVersion} {
		if !got[id] {
			t.Errorf("no problem reported for %s: %v", id, verr)
		}
	}
	if !strings.Contains(verr.Error(), "keyword") {
		t.Errorf("package keyword not explained: %v", verr)
	}
}

func TestBuildSystemNames(t *testing.T) {
	t.Parallel()

	o := jvm.BuildOption(jvm.GradleKotlin, jvm.GradleGroovy, jvm.Maven)
	if o.Default != "gradle-kotlin" || len(o.Choices) != 3 {
		t.Fatalf("BuildOption = %+v", o)
	}
	for _, c := range o.Choices {
		if c.Name == "" || c.Name == c.ID {
			t.Errorf("choice %q has no display name", c.ID)
		}
	}
}

func TestArtifactDefaultIsTheSanitizedName(t *testing.T) {
	t.Parallel()

	v, err := option.Resolve(t.Context(), schema(), map[string]any{"name": "My App"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.String(jvm.OptionArtifact); got != "My-App" {
		t.Errorf("artifact = %q, want %q", got, "My-App")
	}
	if got := v.String(jvm.OptionPackage); got != "com.example.myapp" {
		t.Errorf("package = %q, want %q", got, "com.example.myapp")
	}
}
