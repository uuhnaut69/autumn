package spring

import (
	"slices"
	"strings"
	"testing"
)

func TestEmbeddedCatalogLoads(t *testing.T) {
	t.Parallel()

	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if c := s.catalog; c.BootVersion == "" || len(c.Java.Versions) == 0 || len(c.Dependencies) == 0 {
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

// catalogWith returns a minimal valid catalog followed by a dependencies
// section.
func catalogWith(deps string) []byte {
	return []byte("boot-version: 4.2.0\ndependency-management-plugin: 1.1.7\n" +
		"java: {default: \"25\", versions: [\"17\", \"25\"]}\n" +
		"kotlin: {version: 2.4.21, java-versions: [\"17\", \"25\"]}\n" +
		"dependencies:\n" + deps)
}

func TestCatalogDependencies(t *testing.T) {
	t.Parallel()

	s, err := newStack(catalogWith(`
  - id: one
    name: One
    category: First
    description: The first
    artifacts:
      - {group: g, artifact: a}
      - {group: g, artifact: a-test, scope: test}
      - {group: g, artifact: a-kotlin, when: {language: kotlin}}
      - {group: g, artifact: a-both, when: {dependencies: [one, two], build: maven}}
    directories: [src/main/resources/static]
    links:
      - {group: reference, title: One docs, docs: reference/one.html}
      - {group: guide, title: One guide, href: "https://example.org/one"}
  - id: two
    name: Two
    category: Second
    artifacts: [{group: g, artifact: b, scope: development-only}]
`))
	if err != nil {
		t.Fatal(err)
	}
	o, ok := s.Descriptor().Schema.Lookup(optionDependencies)
	if !ok || len(o.Choices) != 2 {
		t.Fatalf("dependencies option = %+v", o)
	}
	if c := o.Choices[0]; c.ID != "one" || c.Name != "One" || c.Category != "First" || c.Description != "The first" {
		t.Errorf("first choice = %+v", c)
	}
	one := s.catalog.Dependencies[0]
	if one.Artifacts[1].scope.String() != "test" || one.Artifacts[3].when["build"][0] != "maven" ||
		len(one.Artifacts[3].when["dependencies"]) != 2 {
		t.Errorf("one = %+v", one)
	}
	if got := one.Links[0].url("4.2.0"); got != "https://docs.spring.io/spring-boot/4.2.0/reference/one.html" {
		t.Errorf("docs link = %q", got)
	}
	if got := one.Links[1].url("4.2.0"); got != "https://example.org/one" {
		t.Errorf("href link = %q", got)
	}
}

func TestCatalogDependencyValidation(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ deps, want string }{
		"unknown field": {
			"  - {id: a, name: A, category: C, color: red}\n", "field color not found",
		},
		"duplicate ids": {
			"  - {id: a, name: A, category: C}\n  - {id: a, name: B, category: C}\n", `duplicate dependency "a"`,
		},
		"not kebab-case": {
			"  - {id: A_b, name: A, category: C}\n", `dependency "A_b": id is not kebab-case`,
		},
		"no name": {
			"  - {id: a, category: C}\n", `dependency "a": name is required`,
		},
		"no category": {
			"  - {id: a, name: A}\n", `dependency "a": category is required`,
		},
		"unknown scope": {
			"  - {id: a, name: A, category: C, artifacts: [{group: g, artifact: x, scope: sometimes}]}\n",
			`unknown dependency scope "sometimes"`,
		},
		"artifact without coordinates": {
			"  - {id: a, name: A, category: C, artifacts: [{group: g}]}\n", `dependency "a": artifact 1 needs a group and an artifact`,
		},
		"unknown layer": {
			"  - {id: a, name: A, category: C, layers: [nope]}\n", `dependency "a": unknown layer "nope"`,
		},
		"bad directory": {
			"  - {id: a, name: A, category: C, directories: [/abs]}\n", `dependency "a": directory "/abs"`,
		},
		"unknown link group": {
			"  - {id: a, name: A, category: C, links: [{group: blog, title: T, href: \"https://x\"}]}\n", `dependency "a": link "T": unknown group "blog"`,
		},
		"link with docs and href": {
			"  - {id: a, name: A, category: C, links: [{group: guide, title: T, href: \"https://x\", docs: y.html}]}\n", `link "T": needs exactly one of docs and href`,
		},
		"link with neither": {
			"  - {id: a, name: A, category: C, links: [{group: guide, title: T}]}\n", `link "T": needs exactly one of docs and href`,
		},
		"selector names an unknown option": {
			"  - {id: a, name: A, category: C, artifacts: [{group: g, artifact: x, when: {color: red}}]}\n",
			`dependency "a": artifact g:x: unknown option "color"`,
		},
		"selector names an unknown value": {
			"  - {id: a, name: A, category: C, artifacts: [{group: g, artifact: x, when: {language: scala}}]}\n",
			`dependency "a": artifact g:x: language: unknown value "scala"`,
		},
		"selector names an unknown dependency": {
			"  - {id: a, name: A, category: C, artifacts: [{group: g, artifact: x, when: {dependencies: b}}]}\n",
			`dependencies: unknown value "b"`,
		},
		"selector is not a map": {
			"  - {id: a, name: A, category: C, artifacts: [{group: g, artifact: x, when: [language]}]}\n",
			"when: want a map of option IDs to values",
		},
		"selector value is a map": {
			"  - {id: a, name: A, category: C, artifacts: [{group: g, artifact: x, when: {language: {a: b}}}]}\n",
			"want a value or a list of values",
		},
	}
	for name, tt := range tests {
		_, err := newStack(catalogWith(tt.deps))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error = %v, want it to contain %q", name, err, tt.want)
		}
	}
}

func TestCatalogServices(t *testing.T) {
	t.Parallel()

	doc := catalogWith("  - {id: db, name: DB, category: SQL, service: db}\n") // dependencies
	doc = append(doc, []byte(`services:
  - id: db
    compose: {image: "db:1", ports: ["1234"], environment: {USER: me}}
  - id: queue
    testcontainers: {image: "queue:1", class: org.example.QueueContainer, artifact: testcontainers-queue}
`)...)
	s, err := newStack(doc)
	if err != nil {
		t.Fatal(err)
	}
	if svc := s.catalog.service("db"); svc == nil || svc.Compose.Image != "db:1" || svc.Compose.Environment["USER"] != "me" {
		t.Errorf("service = %+v", svc)
	}
	if svc := s.catalog.service("queue"); svc == nil || svc.Compose != nil || svc.Testcontainers.Class != "org.example.QueueContainer" {
		t.Errorf("testcontainers-only service = %+v", svc)
	}
}

func TestCatalogServiceValidation(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ deps, services, want string }{
		"unknown service": {
			"  - {id: a, name: A, category: C, service: nope}\n", "",
			`dependency "a": unknown service "nope"`,
		},
		"duplicate service": {
			"  - {id: a, name: A, category: C}\n",
			"services:\n  - {id: db, compose: {image: x}}\n  - {id: db, compose: {image: y}}\n",
			`duplicate service "db"`,
		},
		"service with neither compose nor testcontainers": {
			"  - {id: a, name: A, category: C}\n", "services:\n  - {id: db}\n",
			`service "db": needs compose, testcontainers or both`,
		},
		"testcontainers without image": {
			"  - {id: a, name: A, category: C}\n", "services:\n  - {id: db, testcontainers: {class: org.example.DbContainer}}\n",
			`service "db": testcontainers.image is required`,
		},
		"testcontainers with class and ports": {
			"  - {id: a, name: A, category: C}\n", "services:\n  - {id: db, testcontainers: {image: x, class: org.example.DbContainer, ports: [\"1\"]}}\n",
			`service "db": testcontainers needs exactly one of class and ports`,
		},
		"testcontainers with neither class nor ports": {
			"  - {id: a, name: A, category: C}\n", "services:\n  - {id: db, testcontainers: {image: x}}\n",
			`service "db": testcontainers needs exactly one of class and ports`,
		},
		"testcontainers class not qualified": {
			"  - {id: a, name: A, category: C}\n", "services:\n  - {id: db, testcontainers: {image: x, class: DbContainer}}\n",
			`service "db": testcontainers.class "DbContainer" is not a qualified class name`,
		},
		"testcontainers port not a number": {
			"  - {id: a, name: A, category: C}\n", "services:\n  - {id: db, testcontainers: {image: x, ports: [\"http\"]}}\n",
			`service "db": testcontainers port "http" is not a number`,
		},
		"compose without image": {
			"  - {id: a, name: A, category: C}\n", "services:\n  - {id: db, compose: {ports: [\"1\"]}}\n",
			`service "db": compose.image is required`,
		},
		"service id not kebab-case": {
			"  - {id: a, name: A, category: C}\n", "services:\n  - {id: My_DB, compose: {image: x}}\n",
			`service "My_DB": id is not kebab-case`,
		},
	}
	for name, tt := range tests {
		_, err := newStack(append(catalogWith(tt.deps), tt.services...))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error = %v, want it to contain %q", name, err, tt.want)
		}
	}
}

// TestCatalogHoldsTheV1Set pins the dependency set and its grouping to the
// spec, so a change to either is deliberate.
func TestCatalogHoldsTheV1Set(t *testing.T) {
	t.Parallel()

	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"Developer tools":       {"devtools", "configuration-processor", "docker-compose"},
		"Web":                   {"web", "webflux", "validation", "thymeleaf"},
		"Security":              {"security", "oauth2-client", "oauth2-resource-server"},
		"SQL":                   {"jdbc", "data-jdbc", "data-jpa", "flyway", "liquibase", "postgresql", "mysql", "mariadb", "h2"},
		"NoSQL":                 {"data-redis", "data-mongodb"},
		"Messaging":             {"kafka", "rabbitmq"},
		"Ops and observability": {"actuator", "prometheus"},
		"I/O":                   {"cache"},
		"Testing":               {"testcontainers"},
	}
	order := []string{"Developer tools", "Web", "Security", "SQL", "NoSQL", "Messaging", "Ops and observability", "I/O", "Testing"}

	got := map[string][]string{}
	var gotOrder []string
	for _, d := range s.catalog.Dependencies {
		if len(gotOrder) == 0 || gotOrder[len(gotOrder)-1] != d.Category {
			gotOrder = append(gotOrder, d.Category)
		}
		got[d.Category] = append(got[d.Category], d.ID)
	}
	if len(s.catalog.Dependencies) != 27 {
		t.Errorf("catalog has %d dependencies, want 27", len(s.catalog.Dependencies))
	}
	if !slices.Equal(gotOrder, order) {
		t.Errorf("categories = %q, want %q (each category contiguous)", gotOrder, order)
	}
	for _, cat := range order {
		if !slices.Equal(got[cat], want[cat]) {
			t.Errorf("%s = %q, want %q", cat, got[cat], want[cat])
		}
	}
}
