// Package compose is the facet that owns compose.yaml, the Docker Compose
// file for the services a project needs while developing. It writes the
// file only when some service was added.
package compose

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

//go:embed compose.yaml.tmpl
var templates embed.FS

// Service is one Compose service.
type Service struct {
	Name  string // the service key, such as "postgres"
	Image string // such as "postgres:latest"
	// Ports are Compose port specs. A bare container port, such as "5432",
	// publishes it on a random host port.
	Ports       []string
	Environment map[string]string
	Labels      map[string]string
}

func (s *Service) clone() Service {
	c := *s
	c.Ports = slices.Clone(s.Ports)
	c.Environment = maps.Clone(s.Environment)
	c.Labels = maps.Clone(s.Labels)
	return c
}

func (s *Service) equal(o *Service) bool {
	return s.Name == o.Name && s.Image == o.Image && slices.Equal(s.Ports, o.Ports) &&
		maps.Equal(s.Environment, o.Environment) && maps.Equal(s.Labels, o.Labels)
}

var (
	serviceName = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*$`)
	envName     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

func (s *Service) validate() error {
	if !serviceName.MatchString(s.Name) {
		return fmt.Errorf("invalid service name %q", s.Name)
	}
	var errs []error
	if s.Image == "" {
		errs = append(errs, fmt.Errorf("service %q has no image", s.Name))
	}
	for _, k := range slices.Sorted(maps.Keys(s.Environment)) {
		if !envName.MatchString(k) {
			errs = append(errs, fmt.Errorf("service %q: invalid environment variable %q", s.Name, k))
		}
	}
	if slices.Contains(s.Ports, "") {
		errs = append(errs, fmt.Errorf("service %q: empty port", s.Name))
	}
	return errors.Join(errs...)
}

// data is the facet's slot.
type data struct {
	services []Service
}

// AddService adds a service. Adding the same service again is a no-op;
// a different service under the same name fails at render time.
func AddService(p *scaffold.Project, s Service) {
	d := scaffold.Slot[data](p)
	for i := range d.services {
		if d.services[i].equal(&s) {
			return
		}
	}
	d.services = append(d.services, s.clone())
}

// Facet renders compose.yaml.
type Facet struct {
	r *render.Renderer
}

// New returns the facet.
func New() *Facet {
	r, _ := render.New() // no extra functions: cannot collide
	return &Facet{r: r}
}

// Name implements scaffold.Facet.
func (*Facet) Name() string { return "compose" }

// Render implements scaffold.Facet. Services are written in name order.
func (f *Facet) Render(_ context.Context, p *scaffold.Project) error {
	if !scaffold.HasSlot[data](p) {
		return nil
	}
	services := slices.Clone(scaffold.Slot[data](p).services)
	slices.SortStableFunc(services, func(a, b Service) int { return strings.Compare(a.Name, b.Name) })
	var errs []error
	for i := range services {
		if err := services[i].validate(); err != nil {
			errs = append(errs, err)
		}
		if i > 0 && services[i].Name == services[i-1].Name {
			errs = append(errs, fmt.Errorf("service %q is added twice with different settings", services[i].Name))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("compose: %w", err)
	}

	content, err := f.r.String(templates, "compose.yaml.tmpl", struct{ Services []Service }{services})
	if err != nil {
		return err
	}
	return p.Tree.AddFile("compose.yaml", filetree.File{Content: []byte(content)})
}
