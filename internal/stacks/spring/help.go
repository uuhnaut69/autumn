package spring

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

// helpLinks adds the Boot reference and build plugin documentation to
// HELP.md, plus build-specific notes rendered from templates/help. URLs
// follow docs.spring.io's versioned layout, verified for the pinned Boot
// version.
type helpLinks struct{ r *render.Renderer }

func (h helpLinks) Contribute(_ context.Context, cfg *config, p *scaffold.Project) error {
	docs := "https://docs.spring.io/spring-boot/" + cfg.BootVersion
	helpdoc.AddLink(p, helpdoc.Reference, "Spring Boot "+cfg.BootVersion+" reference", docs+"/index.html")
	switch cfg.BuildSystem {
	case jvm.GradleKotlin, jvm.GradleGroovy:
		helpdoc.AddLink(p, helpdoc.Reference, "Spring Boot Gradle plugin", docs+"/gradle-plugin/index.html")
		helpdoc.AddLink(p, helpdoc.Reference, "Create an OCI image", docs+"/gradle-plugin/packaging-oci-image.html")
	case jvm.Maven:
		helpdoc.AddLink(p, helpdoc.Reference, "Spring Boot Maven plugin", docs+"/maven-plugin/index.html")
		helpdoc.AddLink(p, helpdoc.Reference, "Create an OCI image", docs+"/maven-plugin/build-image.html")
		return h.section(p, "Maven parent overrides", "maven-parent.md.tmpl", cfg)
	}
	return nil
}

// section adds a HELP.md section whose body is a help template.
func (h helpLinks) section(p *scaffold.Project, title, name string, data any) error {
	body, err := h.r.String(templates, "templates/help/"+name, data)
	if err != nil {
		return err
	}
	helpdoc.AddSection(p, helpdoc.Section{Title: title, Body: body})
	return nil
}
