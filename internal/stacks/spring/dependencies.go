package spring

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// optionDependencies is the multi-enum option built from the catalog.
const optionDependencies = "dependencies"

// dependency is one catalog entry a user can select.
type dependency struct {
	ID          string     `yaml:"id"`
	Name        string     `yaml:"name"`
	Description string     `yaml:"description"`
	Category    string     `yaml:"category"`
	Artifacts   []artifact `yaml:"artifacts"`
	// Directories are empty directories the entry adds, such as resource
	// folders; embedded layers cannot carry empty directories.
	Directories []string `yaml:"directories"`
	// Layers are template directories under templates/deps/.
	Layers []string `yaml:"layers"`
	// Service is the ID of the backing service the entry needs, if any.
	Service string `yaml:"service"`
	Links   []link `yaml:"links"`
}

// artifact is a build dependency an entry adds when its selector matches
// the resolved options.
type artifact struct {
	Group    string      `yaml:"group"`
	Artifact string      `yaml:"artifact"`
	Version  string      `yaml:"version"`
	Scope    string      `yaml:"scope"`
	When     selectorDoc `yaml:"when"`

	scope jvm.Scope
	when  option.Selector
}

// link is a HELP.md link. Docs is a path under the pinned Boot version's
// documentation; Href is any other URL.
type link struct {
	Group string `yaml:"group"`
	Title string `yaml:"title"`
	Docs  string `yaml:"docs"`
	Href  string `yaml:"href"`
}

var linkGroups = map[string]helpdoc.Group{
	"reference":  helpdoc.Reference,
	"guide":      helpdoc.Guide,
	"additional": helpdoc.Additional,
}

func (l *link) url(bootVersion string) string {
	if l.Docs != "" {
		return "https://docs.spring.io/spring-boot/" + bootVersion + "/" + l.Docs
	}
	return l.Href
}

func (d *dependency) validate() error {
	var errs []error
	if !option.IsKebab(d.ID) {
		errs = append(errs, errors.New("id is not kebab-case"))
	}
	if d.Name == "" {
		errs = append(errs, errors.New("name is required"))
	}
	if d.Category == "" {
		errs = append(errs, errors.New("category is required"))
	}
	for i := range d.Artifacts {
		a := &d.Artifacts[i]
		if a.Group == "" || a.Artifact == "" {
			errs = append(errs, fmt.Errorf("artifact %d needs a group and an artifact", i+1))
		}
		scope, err := jvm.ParseScope(a.Scope)
		if err != nil {
			errs = append(errs, fmt.Errorf("artifact %s:%s: %w", a.Group, a.Artifact, err))
		}
		a.scope = scope
		a.when = option.Selector(a.When)
	}
	for _, dir := range d.Directories {
		if err := filetree.ValidatePath(dir); err != nil {
			errs = append(errs, fmt.Errorf("directory %q: %w", dir, err))
		}
	}
	for _, l := range d.Links {
		if _, ok := linkGroups[l.Group]; !ok {
			errs = append(errs, fmt.Errorf("link %q: unknown group %q", l.Title, l.Group))
		}
		if (l.Docs == "") == (l.Href == "") {
			errs = append(errs, fmt.Errorf("link %q: needs exactly one of docs and href", l.Title))
		}
	}
	return errors.Join(errs...)
}

func dependencyLayer(name string) string { return "templates/deps/" + name }

// selectorDoc is a `when:` selector as written in the catalog: each value
// is a single value or a list of values.
type selectorDoc map[string][]string

func (s *selectorDoc) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: when: want a map of option IDs to values", n.Line)
	}
	out := selectorDoc{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, v := n.Content[i].Value, n.Content[i+1]
		switch v.Kind {
		case yaml.ScalarNode:
			out[key] = []string{v.Value}
		case yaml.SequenceNode:
			var list []string
			if err := v.Decode(&list); err != nil {
				return err
			}
			out[key] = list
		default:
			return fmt.Errorf("line %d: when.%s: want a value or a list of values", v.Line, key)
		}
	}
	*s = out
	return nil
}

// dependenciesOption is the multi-enum option listing the catalog entries.
func (c *catalog) dependenciesOption() option.Option {
	choices := make([]option.Choice, len(c.Dependencies))
	for i, d := range c.Dependencies {
		choices[i] = option.Choice{ID: d.ID, Name: d.Name, Description: d.Description, Category: d.Category}
	}
	return option.Option{
		ID: optionDependencies, Title: "Dependencies", Description: "Dependencies to add",
		Kind: option.MultiEnum, Choices: choices,
	}
}

// selected returns the chosen entries, in catalog order.
func (c *catalog) selected(v option.Values) []*dependency {
	var out []*dependency
	for _, d := range c.Dependencies {
		if v.Contains(optionDependencies, d.ID) {
			out = append(out, d)
		}
	}
	return out
}

// catalogArtifacts turns the selected entries into build dependencies,
// directories and HELP.md links. Their layers are rendered by sourceLayers.
type catalogArtifacts struct{}

func (catalogArtifacts) Contribute(_ context.Context, cfg *config, p *scaffold.Project) error {
	var dirs []string
	for _, d := range cfg.dependencies {
		for _, a := range d.Artifacts {
			if a.when.Matches(cfg.values) {
				cfg.build.AddDependency(jvm.Dependency{Group: a.Group, Artifact: a.Artifact, Version: a.Version, Scope: a.scope})
			}
		}
		for _, l := range d.Links {
			helpdoc.AddLink(p, linkGroups[l.Group], l.Title, l.url(cfg.BootVersion))
		}
		for _, dir := range d.Directories {
			if !slices.Contains(dirs, dir) {
				dirs = append(dirs, dir)
			}
		}
	}
	for _, dir := range dirs {
		if err := p.Tree.AddDir(dir); err != nil {
			return err
		}
	}
	return nil
}
