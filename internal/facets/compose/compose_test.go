package compose_test

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/uuhnaut69/autumn/internal/facets/compose"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

func generate(t *testing.T, contribute func(p *scaffold.Project)) (*scaffold.Project, error) {
	t.Helper()
	fake := scaffoldtest.NewFake()
	inner := fake.GenerateFunc
	fake.GenerateFunc = func(ctx context.Context, in option.Values, p *scaffold.Project) error {
		contribute(p)
		return inner(ctx, in, p)
	}
	r, err := scaffold.NewRegistry(fake)
	if err != nil {
		t.Fatal(err)
	}
	g, err := scaffold.NewGenerator(r, compose.New())
	if err != nil {
		t.Fatal(err)
	}
	res, err := g.Generate(t.Context(), scaffold.Request{Stack: "fake", Values: map[string]any{"name": "demo"}})
	if err != nil {
		return nil, err
	}
	return res.Project, nil
}

func mustGenerate(t *testing.T, contribute func(p *scaffold.Project)) *scaffold.Project {
	t.Helper()
	p, err := generate(t, contribute)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

var postgres = compose.Service{
	Name:        "postgres",
	Image:       "postgres:latest",
	Ports:       []string{"5432"},
	Environment: map[string]string{"POSTGRES_USER": "myuser", "POSTGRES_DB": "mydatabase", "POSTGRES_PASSWORD": "secret"},
}

var redis = compose.Service{
	Name:   "redis",
	Image:  "redis:latest",
	Ports:  []string{"6379"},
	Labels: map[string]string{"org.example.role": "cache"},
}

func TestNoServicesNoFile(t *testing.T) {
	t.Parallel()

	p := mustGenerate(t, func(*scaffold.Project) {})
	if _, ok := p.Tree.File("compose.yaml"); ok {
		t.Error("compose.yaml written without services")
	}
}

// composeFile is the subset of the Compose format the facet writes.
type composeFile struct {
	Services map[string]struct {
		Image       string            `yaml:"image"`
		Ports       []string          `yaml:"ports"`
		Environment map[string]string `yaml:"environment"`
		Labels      map[string]string `yaml:"labels"`
	} `yaml:"services"`
}

func TestServicesRenderAsCompose(t *testing.T) {
	t.Parallel()

	p := mustGenerate(t, func(p *scaffold.Project) {
		compose.AddService(p, redis)
		compose.AddService(p, postgres)
	})
	doc := scaffoldtest.Content(t, p.Tree, "compose.yaml")

	var got composeFile
	dec := yaml.NewDecoder(strings.NewReader(doc))
	dec.KnownFields(true)
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("compose.yaml does not parse: %v\n%s", err, doc)
	}
	pg, rd := got.Services["postgres"], got.Services["redis"]
	if len(got.Services) != 2 || pg.Image != "postgres:latest" || rd.Image != "redis:latest" {
		t.Fatalf("services = %+v", got.Services)
	}
	if !slices.Equal(pg.Ports, []string{"5432"}) || !maps.Equal(pg.Environment, postgres.Environment) || pg.Labels != nil {
		t.Errorf("postgres = %+v", pg)
	}
	if !slices.Equal(rd.Ports, []string{"6379"}) || !maps.Equal(rd.Labels, redis.Labels) || rd.Environment != nil {
		t.Errorf("redis = %+v", rd)
	}
	if got := scaffoldtest.YAMLValue(t, doc, "services.postgres.environment.POSTGRES_DB"); got != "mydatabase" {
		t.Errorf("POSTGRES_DB = %q", got)
	}

	// Services are sorted by name, environment variables by key, whatever
	// the order they were added in.
	if i, j := strings.Index(doc, "\n  postgres:\n"), strings.Index(doc, "\n  redis:\n"); i < 0 || j < i {
		t.Errorf("services are not in name order:\n%s", doc)
	}
	if !strings.Contains(doc, `POSTGRES_DB: "mydatabase"`+"\n"+`      POSTGRES_PASSWORD: "secret"`+"\n"+`      POSTGRES_USER: "myuser"`+"\n") {
		t.Errorf("environment is not in key order:\n%s", doc)
	}
	if !strings.HasPrefix(doc, "services:\n") || !strings.HasSuffix(doc, "\n") || strings.HasSuffix(doc, "\n\n") {
		t.Errorf("unexpected framing:\n%q", doc)
	}
}

func TestValuesAreQuoted(t *testing.T) {
	t.Parallel()

	tricky := "p@ss: #not a comment 'quoted' \"double\""
	p := mustGenerate(t, func(p *scaffold.Project) {
		compose.AddService(p, compose.Service{
			Name: "db", Image: "db:1",
			Environment: map[string]string{"PASSWORD": tricky, "EMPTY": ""},
			Labels:      map[string]string{"weird: key": "yes"},
		})
	})
	doc := scaffoldtest.Content(t, p.Tree, "compose.yaml")
	if got := scaffoldtest.YAMLValue(t, doc, "services.db.environment.PASSWORD"); got != tricky {
		t.Errorf("PASSWORD = %q, want %q", got, tricky)
	}
	if got := scaffoldtest.YAMLValue(t, doc, "services.db.environment.EMPTY"); got != "" {
		t.Errorf("EMPTY = %q", got)
	}
	var got composeFile
	if err := yaml.Unmarshal([]byte(doc), &got); err != nil || got.Services["db"].Labels["weird: key"] != "yes" {
		t.Errorf("labels = %+v, %v", got.Services["db"].Labels, err)
	}
}

func TestSameServiceTwiceIsAddedOnce(t *testing.T) {
	t.Parallel()

	p := mustGenerate(t, func(p *scaffold.Project) {
		compose.AddService(p, postgres)
		again := postgres
		again.Environment = maps.Clone(postgres.Environment)
		compose.AddService(p, again)
	})
	if n := strings.Count(scaffoldtest.Content(t, p.Tree, "compose.yaml"), "postgres:\n"); n != 1 {
		t.Errorf("postgres rendered %d times", n)
	}
}

func TestInvalidServices(t *testing.T) {
	t.Parallel()

	conflicting := postgres
	conflicting.Image = "postgres:16"
	tests := map[string]struct {
		services []compose.Service
		want     string
	}{
		"conflicting definitions": {[]compose.Service{postgres, conflicting}, `service "postgres" is added twice with different settings`},
		"bad name":                {[]compose.Service{{Name: "my db", Image: "x"}}, `invalid service name "my db"`},
		"empty name":              {[]compose.Service{{Image: "x"}}, `invalid service name ""`},
		"no image":                {[]compose.Service{{Name: "db"}}, `service "db" has no image`},
		"bad environment key":     {[]compose.Service{{Name: "db", Image: "x", Environment: map[string]string{"A-B": "1"}}}, `service "db": invalid environment variable "A-B"`},
		"empty port":              {[]compose.Service{{Name: "db", Image: "x", Ports: []string{""}}}, `service "db": empty port`},
	}
	for name, tt := range tests {
		_, err := generate(t, func(p *scaffold.Project) {
			for _, s := range tt.services {
				compose.AddService(p, s)
			}
		})
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error = %v, want it to contain %q", name, err, tt.want)
		}
	}
}

func TestAddServiceCopiesItsInput(t *testing.T) {
	t.Parallel()

	p := mustGenerate(t, func(p *scaffold.Project) {
		s := compose.Service{Name: "db", Image: "db:1", Ports: []string{"1"}, Environment: map[string]string{"A": "1"}}
		compose.AddService(p, s)
		s.Ports[0] = "2"
		s.Environment["A"] = "2"
	})
	doc := scaffoldtest.Content(t, p.Tree, "compose.yaml")
	if got := scaffoldtest.YAMLValue(t, doc, "services.db.environment.A"); got != "1" {
		t.Errorf("A = %q; the caller's later change leaked in", got)
	}
	if !strings.Contains(doc, `- "1"`) {
		t.Errorf("ports changed:\n%s", doc)
	}
}

func TestName(t *testing.T) {
	t.Parallel()

	if got := compose.New().Name(); got != "compose" {
		t.Errorf("Name = %q", got)
	}
}
