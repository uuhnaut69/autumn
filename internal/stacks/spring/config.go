package spring

import (
	"strings"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// config is the typed form of the resolved options; templates render
// against it.
type config struct {
	Name, Description        string
	Group, Artifact, Version string
	Package, PackagePath     string
	AppClass                 string
	Language                 jvm.Language
	BuildSystem              jvm.BuildSystemID
	JavaVersion              string
	Packaging                string
	ConfigFormat             string
	BootVersion              string
}

func newConfig(in option.Values, c *catalog) (*config, error) {
	lang, err := jvm.LanguageFor(jvm.LanguageID(in.String(jvm.OptionLanguage)))
	if err != nil {
		return nil, err
	}
	pkg := in.String(jvm.OptionPackage)
	return &config{
		Name:         in.String(scaffold.OptionName),
		Description:  in.String(scaffold.OptionDescription),
		Group:        in.String(jvm.OptionGroup),
		Artifact:     in.String(jvm.OptionArtifact),
		Version:      in.String(jvm.OptionProjectVersion),
		Package:      pkg,
		PackagePath:  strings.ReplaceAll(pkg, ".", "/"),
		AppClass:     jvm.ClassName(in.String(scaffold.OptionName)) + "Application",
		Language:     lang,
		BuildSystem:  jvm.BuildSystemID(in.String(jvm.OptionBuild)),
		JavaVersion:  in.String(jvm.OptionJavaVersion),
		Packaging:    in.String(optionPackaging),
		ConfigFormat: in.String(optionConfigFormat),
		BootVersion:  c.BootVersion,
	}, nil
}
