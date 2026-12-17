// Package spring is the Spring Boot stack.
package spring

import (
	"context"
	"embed"
	"fmt"
	"slices"
	"strings"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

// Option IDs specific to Spring.
const (
	optionPackaging    = "packaging"
	optionConfigFormat = "config-format"
)

//go:embed all:templates
var templates embed.FS

// Stack is the Spring Boot stack.
type Stack struct {
	catalog  *catalog
	renderer *render.Renderer
}

// New returns the Spring stack over its bundled catalog.
func New() (*Stack, error) { return newStack(catalogYAML) }

// newStack builds the stack over a catalog document and validates the
// parts of the catalog that refer to the stack's options and templates.
func newStack(doc []byte) (*Stack, error) {
	c, err := parseCatalog(doc)
	if err != nil {
		return nil, err
	}
	r, err := render.New(funcs)
	if err != nil {
		return nil, err
	}
	s := &Stack{catalog: c, renderer: r}
	if err := c.validateAgainst(s.Descriptor().Schema, templates); err != nil {
		return nil, fmt.Errorf("spring catalog: %w", err)
	}
	return s, nil
}

// Descriptor implements scaffold.Stack.
func (s *Stack) Descriptor() scaffold.Descriptor {
	return scaffold.Descriptor{
		ID:          "spring",
		Name:        "Spring Boot",
		Kind:        scaffold.Backend,
		Description: fmt.Sprintf("Spring Boot %s application", s.catalog.BootVersion),
		Schema: option.Schema{Options: []option.Option{
			scaffold.NameOption(),
			scaffold.DescriptionOption("Demo project for Spring Boot"),
			jvm.GroupOption(),
			jvm.ArtifactOption(),
			jvm.PackageOption(),
			jvm.ProjectVersionOption(),
			jvm.BuildOption(jvm.GradleKotlin, jvm.GradleGroovy, jvm.Maven),
			jvm.LanguageOption(jvm.Java, jvm.Kotlin),
			jvm.JavaVersionOption(s.catalog.Java.Default, s.catalog.Java.Versions),
			{
				ID: optionPackaging, Title: "Packaging", Description: "Packaging",
				Kind: option.Enum, Default: "jar",
				Choices: []option.Choice{{ID: "jar", Name: "Jar"}, {ID: "war", Name: "War"}},
			},
			{
				ID: optionConfigFormat, Title: "Configuration", Description: "Configuration file format",
				Kind: option.Enum, Default: "properties",
				Choices: []option.Choice{{ID: "properties", Name: "Properties"}, {ID: "yaml", Name: "YAML"}},
			},
			s.catalog.dependenciesOption(),
		}, Constraints: []option.Constraint{s.kotlinJavaVersions()}},
	}
}

// kotlinJavaVersions rejects Java versions the pinned Kotlin cannot target.
func (s *Stack) kotlinJavaVersions() option.Constraint {
	k := s.catalog.Kotlin
	return option.Constraint{
		Options: []string{jvm.OptionLanguage, jvm.OptionJavaVersion},
		Check: func(v option.Values) error {
			java := v.String(jvm.OptionJavaVersion)
			if v.String(jvm.OptionLanguage) == string(jvm.Kotlin) && !slices.Contains(k.JavaVersions, java) {
				return fmt.Errorf("the pinned Kotlin %s cannot target Java %s (choose one of %s)",
					k.Version, java, strings.Join(k.JavaVersions, ", "))
			}
			return nil
		},
	}
}

// Generate implements scaffold.Stack.
func (s *Stack) Generate(ctx context.Context, in option.Values, p *scaffold.Project) error {
	cfg, err := newConfig(in, s.catalog)
	if err != nil {
		return fmt.Errorf("spring: resolving config: %w", err)
	}
	return scaffold.Contribute(ctx, cfg, p, s.contributors()...)
}
