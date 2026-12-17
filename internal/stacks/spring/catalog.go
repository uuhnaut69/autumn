package spring

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

//go:embed catalog.yaml
var catalogYAML []byte

// catalog is the Spring stack's bundled metadata.
type catalog struct {
	BootVersion                string `yaml:"boot-version"`
	DependencyManagementPlugin string `yaml:"dependency-management-plugin"`
	Java                       struct {
		Default  string   `yaml:"default"`
		Versions []string `yaml:"versions"`
	} `yaml:"java"`
	Kotlin struct {
		Version      string   `yaml:"version"`
		JavaVersions []string `yaml:"java-versions"`
	} `yaml:"kotlin"`
	Dependencies []*dependency `yaml:"dependencies"`
	Services     []*service    `yaml:"services"`
}

// parseCatalog decodes a catalog strictly and validates it.
func parseCatalog(doc []byte) (*catalog, error) {
	dec := yaml.NewDecoder(bytes.NewReader(doc))
	dec.KnownFields(true)
	var c catalog
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("spring catalog: %w", err)
	}
	if err := c.validate(); err != nil {
		return nil, fmt.Errorf("spring catalog: %w", err)
	}
	return &c, nil
}

func (c *catalog) validate() error {
	var errs []error
	if c.BootVersion == "" {
		errs = append(errs, errors.New("boot-version is required"))
	}
	if c.DependencyManagementPlugin == "" {
		errs = append(errs, errors.New("dependency-management-plugin is required"))
	}
	if !slices.Contains(c.Java.Versions, c.Java.Default) {
		errs = append(errs, fmt.Errorf("java default %q is not among the versions %q", c.Java.Default, c.Java.Versions))
	}
	if c.Kotlin.Version == "" {
		errs = append(errs, errors.New("kotlin.version is required"))
	}
	for _, v := range c.Kotlin.JavaVersions {
		if !slices.Contains(c.Java.Versions, v) {
			errs = append(errs, fmt.Errorf("kotlin java-version %q is not among the java versions", v))
		}
	}
	services := map[string]bool{}
	for _, s := range c.Services {
		if services[s.ID] {
			errs = append(errs, fmt.Errorf("duplicate service %q", s.ID))
		}
		services[s.ID] = true
		if err := s.validate(); err != nil {
			errs = append(errs, fmt.Errorf("service %q: %w", s.ID, err))
		}
	}
	seen := map[string]bool{}
	for _, d := range c.Dependencies {
		if seen[d.ID] {
			errs = append(errs, fmt.Errorf("duplicate dependency %q", d.ID))
		}
		seen[d.ID] = true
		if err := d.validate(); err != nil {
			errs = append(errs, fmt.Errorf("dependency %q: %w", d.ID, err))
		}
		if d.Service != "" && !services[d.Service] {
			errs = append(errs, fmt.Errorf("dependency %q: unknown service %q", d.ID, d.Service))
		}
	}
	return errors.Join(errs...)
}

// validateAgainst checks what needs the finished stack: selectors against
// the option schema, and layers against the embedded templates.
func (c *catalog) validateAgainst(schema option.Schema, fsys fs.FS) error {
	var errs []error
	for _, d := range c.Dependencies {
		for _, a := range d.Artifacts {
			if err := a.when.Validate(schema); err != nil {
				errs = append(errs, fmt.Errorf("dependency %q: artifact %s:%s: %w", d.ID, a.Group, a.Artifact, err))
			}
		}
		for _, l := range d.Layers {
			if info, err := fs.Stat(fsys, dependencyLayer(l)); err != nil || !info.IsDir() {
				errs = append(errs, fmt.Errorf("dependency %q: unknown layer %q", d.ID, l))
			}
		}
	}
	return errors.Join(errs...)
}
