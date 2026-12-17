package spring

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

// container is one Testcontainers bean, as the templates render it.
type container struct {
	Service    string // the catalog service ID
	Bean       string // the bean method name
	SimpleName string // the module class's simple name
	Generic    bool
	// ConnectionName names a generic container for @ServiceConnection.
	ConnectionName string
	ExposedPorts   string
	Image          string
	ImageDocs      string
	Docs           string
}

// testcontainers adds a container per selected service when
// testcontainers is selected: their module artifacts, the
// testcontainers/<language> layer (TestcontainersConfiguration and
// Test<App>) and a HELP.md section. With no service there is nothing to
// start, so nothing is added beyond the dependency's own artifacts.
type testcontainers struct{ r *render.Renderer }

func (c testcontainers) Contribute(_ context.Context, cfg *config, p *scaffold.Project) error {
	if !cfg.values.Contains(optionDependencies, "testcontainers") {
		return nil
	}
	imports := []string{"org.testcontainers.utility.DockerImageName"}
	for _, s := range cfg.selectedServices() {
		tc := s.Testcontainers
		if tc == nil {
			continue
		}
		ct := container{
			Service:   s.ID,
			Bean:      camelID(s.ID) + "Container",
			Image:     tc.Image,
			ImageDocs: imageDocs(tc.Image),
			Docs:      tc.Docs,
		}
		if tc.Class != "" {
			ct.SimpleName = tc.Class[strings.LastIndex(tc.Class, ".")+1:]
			imports = append(imports, tc.Class)
		} else {
			repo, _, _ := strings.Cut(tc.Image, ":")
			ct.Generic, ct.ConnectionName, ct.ExposedPorts = true, repo, strings.Join(tc.Ports, ", ")
			imports = append(imports, "org.testcontainers.containers.GenericContainer")
		}
		if tc.Artifact != "" {
			cfg.build.AddDependency(jvm.Dependency{Group: "org.testcontainers", Artifact: tc.Artifact, Scope: jvm.Test})
		}
		cfg.Containers = append(cfg.Containers, ct)
	}
	if len(cfg.Containers) == 0 {
		return nil
	}
	slices.SortFunc(cfg.Containers, func(a, b container) int { return cmp.Compare(a.Service, b.Service) })
	slices.Sort(imports)
	cfg.ContainerImports = slices.Compact(imports)

	run := "./gradlew bootTestRun"
	if cfg.BuildSystem == jvm.Maven {
		run = "./mvnw spring-boot:test-run"
	}
	body, err := c.r.String(templates, "templates/help/testcontainers.md.tmpl", struct {
		*config
		RunCommand string
	}{cfg, run})
	if err != nil {
		return err
	}
	helpdoc.AddSection(p, helpdoc.Section{Title: "Testcontainers", Body: body})
	return nil
}

// camelID turns a kebab-case ID into lower camel case.
func camelID(id string) string {
	parts := strings.Split(id, "-")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}
