package jvm

import (
	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// IDs of the options shared by JVM stacks.
const (
	OptionGroup          = "group"
	OptionArtifact       = "artifact"
	OptionPackage        = "package"
	OptionProjectVersion = "project-version"
	OptionBuild          = "build"
	OptionLanguage       = "language"
	OptionJavaVersion    = "java-version"
)

func stringRule(check func(string) error) func(any) error {
	return func(v any) error {
		s, _ := v.(string)
		return check(s)
	}
}

// GroupOption is the Maven group ID.
func GroupOption() option.Option {
	return option.Option{
		ID: OptionGroup, Title: "Group", Description: "Group ID, such as com.example",
		Kind: option.String, Default: "com.example", Required: true,
		Validate: stringRule(ValidateCoordinate),
	}
}

// ArtifactOption is the Maven artifact ID, derived from the project name.
// A value given by the user is validated as it is, never rewritten.
func ArtifactOption() option.Option {
	return option.Option{
		ID: OptionArtifact, Title: "Artifact", Description: "Artifact ID (defaults to the project name, sanitized)",
		Kind: option.String, Required: true,
		Derive:   func(v option.Values) any { return DeriveArtifact(v.String(scaffold.OptionName)) },
		Validate: stringRule(ValidateCoordinate),
	}
}

// PackageOption is the base package, derived from the group and artifact.
func PackageOption() option.Option {
	return option.Option{
		ID: OptionPackage, Title: "Package name", Description: "Base package (defaults to <group>.<artifact>, sanitized)",
		Kind: option.String, Required: true,
		Derive: func(v option.Values) any {
			return DerivePackage(v.String(OptionGroup), v.String(OptionArtifact))
		},
		Validate: stringRule(ValidatePackage),
	}
}

// ProjectVersionOption is the project's own version.
func ProjectVersionOption() option.Option {
	return option.Option{
		ID: OptionProjectVersion, Title: "Version", Description: "Project version",
		Kind: option.String, Default: "0.0.1-SNAPSHOT", Required: true,
		Validate: stringRule(ValidateVersion),
	}
}

// BuildOption offers the given build systems; the first is the default.
func BuildOption(systems ...BuildSystemID) option.Option {
	choices := make([]option.Choice, len(systems))
	for i, s := range systems {
		choices[i] = option.Choice{ID: string(s), Name: s.title()}
	}
	return option.Option{
		ID: OptionBuild, Title: "Build tool", Description: "Build tool",
		Kind: option.Enum, Default: string(systems[0]), Choices: choices,
	}
}

// LanguageOption offers the given languages; the first is the default.
func LanguageOption(langs ...LanguageID) option.Option {
	choices := make([]option.Choice, len(langs))
	for i, id := range langs {
		l, _ := LanguageFor(id)
		choices[i] = option.Choice{ID: string(id), Name: l.Name}
	}
	return option.Option{
		ID: OptionLanguage, Title: "Language", Description: "Programming language",
		Kind: option.Enum, Default: string(langs[0]), Choices: choices,
	}
}

// JavaVersionOption offers the Java versions a stack supports.
func JavaVersionOption(def string, versions []string) option.Option {
	choices := make([]option.Choice, len(versions))
	for i, v := range versions {
		choices[i] = option.Choice{ID: v, Name: "Java " + v}
	}
	return option.Option{
		ID: OptionJavaVersion, Title: "Java version", Description: "Java version",
		Kind: option.Enum, Default: def, Choices: choices,
	}
}
