package spring

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/uuhnaut69/autumn/internal/facets/compose"
	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

// service is a backing service that catalog dependencies refer to.
type service struct {
	ID string `yaml:"id"`
	// Compose is the service in compose.yaml; its name is the service ID.
	Compose *composeService `yaml:"compose"`
	// Testcontainers is the container tests start for the service.
	Testcontainers *testcontainersService `yaml:"testcontainers"`
}

// testcontainersService is a Testcontainers container: a module class, or
// a generic container exposing ports that Spring Boot matches by image
// name.
type testcontainersService struct {
	Image    string   `yaml:"image"`
	Class    string   `yaml:"class"`    // fully qualified module class
	Artifact string   `yaml:"artifact"` // org.testcontainers module, if any
	Ports    []string `yaml:"ports"`    // exposed ports of a generic container
	Docs     string   `yaml:"docs"`
}

type composeService struct {
	Image       string            `yaml:"image"`
	Ports       []string          `yaml:"ports"`
	Environment map[string]string `yaml:"environment"`
}

func (s *service) validate() error {
	var errs []error
	if !option.IsKebab(s.ID) {
		errs = append(errs, errors.New("id is not kebab-case"))
	}
	if s.Compose == nil && s.Testcontainers == nil {
		errs = append(errs, errors.New("needs compose, testcontainers or both"))
	}
	if s.Compose != nil && s.Compose.Image == "" {
		errs = append(errs, errors.New("compose.image is required"))
	}
	if tc := s.Testcontainers; tc != nil {
		if tc.Image == "" {
			errs = append(errs, errors.New("testcontainers.image is required"))
		}
		if (tc.Class == "") == (len(tc.Ports) == 0) {
			errs = append(errs, errors.New("testcontainers needs exactly one of class and ports"))
		}
		if tc.Class != "" && !qualifiedClass.MatchString(tc.Class) {
			errs = append(errs, fmt.Errorf("testcontainers.class %q is not a qualified class name", tc.Class))
		}
		for _, port := range tc.Ports {
			if _, err := strconv.Atoi(port); err != nil {
				errs = append(errs, fmt.Errorf("testcontainers port %q is not a number", port))
			}
		}
	}
	return errors.Join(errs...)
}

var qualifiedClass = regexp.MustCompile(`^([a-z][a-z0-9_]*\.)+[A-Z][A-Za-z0-9_]*$`)

// service returns the catalog service with the ID, or nil.
func (c *catalog) service(id string) *service {
	for _, s := range c.Services {
		if s.ID == id {
			return s
		}
	}
	return nil
}

// selectedServices returns the services the selected dependencies use,
// once each, in catalog order.
func (cfg *config) selectedServices() []*service {
	var out []*service
	for _, d := range cfg.dependencies {
		if s := cfg.catalog.service(d.Service); s != nil && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// dockerCompose adds the selected services to the compose facet when
// docker-compose is selected, and explains the setup in HELP.md.
type dockerCompose struct{ r *render.Renderer }

// composeView is what templates/help/docker-compose.md.tmpl renders.
type composeView struct {
	Services []composeViewService
}

type composeViewService struct {
	Name, Image, ImageDocs string
}

func (c dockerCompose) Contribute(_ context.Context, cfg *config, p *scaffold.Project) error {
	if !cfg.values.Contains(optionDependencies, "docker-compose") {
		return nil
	}
	var view composeView
	for _, s := range cfg.selectedServices() {
		if s.Compose == nil {
			continue
		}
		compose.AddService(p, compose.Service{
			Name:        s.ID,
			Image:       s.Compose.Image,
			Ports:       s.Compose.Ports,
			Environment: s.Compose.Environment,
		})
		view.Services = append(view.Services, composeViewService{Name: s.ID, Image: s.Compose.Image, ImageDocs: imageDocs(s.Compose.Image)})
	}
	body, err := c.r.String(templates, "templates/help/docker-compose.md.tmpl", view)
	if err != nil {
		return err
	}
	helpdoc.AddSection(p, helpdoc.Section{Title: "Docker Compose", Body: body})
	return nil
}

// imageDocs returns the Docker Hub page of an image: official images live
// under /_/, others under /r/.
func imageDocs(image string) string {
	repo, _, _ := strings.Cut(image, ":")
	if strings.Contains(repo, "/") {
		return "https://hub.docker.com/r/" + repo
	}
	return "https://hub.docker.com/_/" + repo
}
