package spring

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"slices"

	"go.yaml.in/yaml/v3"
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
}

func loadCatalog() (*catalog, error) { return parseCatalog(catalogYAML) }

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
	return errors.Join(errs...)
}
