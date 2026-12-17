package spring

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/facets/helpdoc"
	"github.com/uuhnaut69/autumn/internal/scaffold"
)

// helpLinks adds the Boot reference and build plugin documentation to
// HELP.md. URLs follow docs.spring.io's versioned layout, verified for the
// pinned Boot version.
type helpLinks struct{}

func (helpLinks) Contribute(_ context.Context, cfg *config, p *scaffold.Project) error {
	docs := "https://docs.spring.io/spring-boot/" + cfg.BootVersion
	helpdoc.AddLink(p, helpdoc.Reference, "Spring Boot "+cfg.BootVersion+" reference", docs+"/index.html")
	switch cfg.BuildSystem {
	case jvm.GradleKotlin, jvm.GradleGroovy:
		helpdoc.AddLink(p, helpdoc.Reference, "Spring Boot Gradle plugin", docs+"/gradle-plugin/index.html")
		helpdoc.AddLink(p, helpdoc.Reference, "Create an OCI image", docs+"/gradle-plugin/packaging-oci-image.html")
	case jvm.Maven:
		helpdoc.AddLink(p, helpdoc.Reference, "Spring Boot Maven plugin", docs+"/maven-plugin/index.html")
		helpdoc.AddLink(p, helpdoc.Reference, "Create an OCI image", docs+"/maven-plugin/build-image.html")
	}
	return nil
}
