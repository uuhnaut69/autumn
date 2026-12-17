package spring

import (
	"strings"
	"testing"
)

func TestEmbeddedCatalogLoads(t *testing.T) {
	t.Parallel()

	c, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if c.BootVersion == "" || len(c.Java.Versions) == 0 {
		t.Errorf("catalog = %+v", c)
	}
}

func TestCatalogIsDecodedStrictly(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"unknown field":       "boot-version: 4.2.0\ndependency-management-plugin: 1.1.7\njava: {default: \"25\", versions: [\"25\"]}\nbogus: 1\n",
		"no boot version":     "java: {default: \"25\", versions: [\"25\"]}\n",
		"default not offered": "boot-version: 4.2.0\ndependency-management-plugin: 1.1.7\njava: {default: \"21\", versions: [\"25\"]}\n",
		"not yaml":            "{",
	}
	for name, doc := range tests {
		if _, err := parseCatalog([]byte(doc)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := parseCatalog([]byte("boot-version: 4.2.0\ndependency-management-plugin: 1.1.7\njava: {default: \"25\", versions: [\"17\", \"25\"]}\nkotlin: {version: 2.4.21, java-versions: [\"17\"]}\n")); err != nil {
		t.Errorf("valid catalog rejected: %v", err)
	}
}

func TestOptionsComeFromTheCatalog(t *testing.T) {
	t.Parallel()

	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	o, ok := s.Descriptor().Schema.Lookup("java-version")
	if !ok || o.Default != s.catalog.Java.Default || len(o.Choices) != len(s.catalog.Java.Versions) {
		t.Errorf("java-version option = %+v", o)
	}
	if !strings.Contains(s.Descriptor().Description, s.catalog.BootVersion) {
		t.Errorf("description %q does not name the Boot version", s.Descriptor().Description)
	}
}
