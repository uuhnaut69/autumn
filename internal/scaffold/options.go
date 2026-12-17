package scaffold

import (
	"errors"
	"strings"

	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// IDs of the options every stack shares.
const (
	OptionName        = "name"
	OptionDescription = "description"
)

// NameOption is the project name. The CLI fills it from the target
// directory's base name.
func NameOption() option.Option {
	return option.Option{
		ID:          OptionName,
		Title:       "Project name",
		Description: "Project name (defaults to the target directory name)",
		Kind:        option.String,
		Required:    true,
		Validate:    validateName,
	}
}

func validateName(v any) error {
	s, _ := v.(string)
	switch {
	case s == "." || s == "..":
		return errors.New(`must not be "." or ".."`)
	case strings.ContainsAny(s, `/\`):
		return errors.New("must not contain a path separator")
	case strings.TrimSpace(s) != s:
		return errors.New("must not start or end with whitespace")
	}
	return nil
}

// DescriptionOption is free-text project description with a stack-specific
// default. Templates must escape it for their output format.
func DescriptionOption(def string) option.Option {
	return option.Option{
		ID:          OptionDescription,
		Title:       "Description",
		Description: "Project description",
		Kind:        option.String,
		Default:     def,
	}
}
