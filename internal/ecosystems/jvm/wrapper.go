package jvm

import "embed"

// Wrapper versions shipped in generated projects. They live only here: the
// vendored wrapper properties files are templates that read them. Refresh
// the vendored files with scripts/update-wrappers.sh when bumping.
const (
	GradleVersion       = "9.9.4"
	MavenWrapperVersion = "3.3.4"
	MavenVersion        = "3.10.3"
)

// templates holds the ecosystem's template layers: build files, vendored
// wrappers and shared dotfiles.
//
//go:embed templates
var templates embed.FS

// wrapperData is what the wrapper templates render against.
type wrapperData struct {
	GradleVersion       string
	MavenWrapperVersion string
	MavenVersion        string
}

func newWrapperData() wrapperData {
	return wrapperData{
		GradleVersion:       GradleVersion,
		MavenWrapperVersion: MavenWrapperVersion,
		MavenVersion:        MavenVersion,
	}
}
