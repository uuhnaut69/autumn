package option_test

import (
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

func selectorSchema() option.Schema {
	return option.Schema{Options: []option.Option{
		{ID: "name", Kind: option.String},
		{ID: "loud", Kind: option.Bool},
		{ID: "language", Kind: option.Enum, Choices: []option.Choice{{ID: "java"}, {ID: "kotlin"}}},
		{ID: "build", Kind: option.Enum, Choices: []option.Choice{{ID: "gradle"}, {ID: "maven"}}},
		{ID: "extras", Kind: option.MultiEnum, Choices: []option.Choice{{ID: "alpha"}, {ID: "beta"}, {ID: "gamma"}}},
	}}
}

func TestSelectorMatches(t *testing.T) {
	t.Parallel()

	values := option.NewValues(map[string]any{
		"name":     "demo",
		"loud":     true,
		"language": "kotlin",
		"build":    "maven",
		"extras":   []string{"alpha", "gamma"},
	})
	tests := []struct {
		name string
		sel  option.Selector
		want bool
	}{
		{"empty selector always matches", nil, true},
		{"enum equal", option.Selector{"language": {"kotlin"}}, true},
		{"enum different", option.Selector{"language": {"java"}}, false},
		{"OR within a key", option.Selector{"language": {"java", "kotlin"}}, true},
		{"AND across keys, both match", option.Selector{"language": {"kotlin"}, "build": {"maven"}}, true},
		{"AND across keys, one fails", option.Selector{"language": {"kotlin"}, "build": {"gradle"}}, false},
		{"multi-enum contains", option.Selector{"extras": {"gamma"}}, true},
		{"multi-enum contains one of", option.Selector{"extras": {"beta", "alpha"}}, true},
		{"multi-enum contains none", option.Selector{"extras": {"beta"}}, false},
		{"bool true", option.Selector{"loud": {"true"}}, true},
		{"bool false", option.Selector{"loud": {"false"}}, false},
		{"string", option.Selector{"name": {"demo"}}, true},
		{"absent option", option.Selector{"missing": {"x"}}, false},
		{"key with no values", option.Selector{"language": {}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.sel.Matches(values); got != tt.want {
				t.Errorf("%v.Matches = %v, want %v", tt.sel, got, tt.want)
			}
		})
	}
}

func TestSelectorMatchesEmptyMultiEnum(t *testing.T) {
	t.Parallel()

	v := option.NewValues(map[string]any{"extras": []string{}})
	if (option.Selector{"extras": {"alpha"}}).Matches(v) {
		t.Error("an empty list matched")
	}
}

func TestSelectorValidate(t *testing.T) {
	t.Parallel()

	schema := selectorSchema()
	valid := []option.Selector{
		nil,
		{"language": {"kotlin"}},
		{"extras": {"alpha", "beta"}, "build": {"maven"}},
		{"loud": {"true"}},
		{"name": {"anything"}},
	}
	for _, sel := range valid {
		if err := sel.Validate(schema); err != nil {
			t.Errorf("%v.Validate: %v", sel, err)
		}
	}

	invalid := map[string]struct {
		sel  option.Selector
		want []string
	}{
		"unknown option":      {option.Selector{"color": {"red"}}, []string{`unknown option "color"`}},
		"unknown enum value":  {option.Selector{"language": {"scala"}}, []string{`language: unknown value "scala"`}},
		"unknown multi value": {option.Selector{"extras": {"delta"}}, []string{`extras: unknown value "delta"`}},
		"bad bool":            {option.Selector{"loud": {"yes"}}, []string{`loud: "yes" is not true or false`}},
		"no values":           {option.Selector{"build": nil}, []string{"build: no values"}},
		"every problem, sorted by option": {
			option.Selector{"language": {"scala"}, "build": {"ant"}},
			[]string{`build: unknown value "ant"`, `language: unknown value "scala"`},
		},
	}
	for name, tt := range invalid {
		err := tt.sel.Validate(schema)
		if err == nil {
			t.Errorf("%s: no error", name)
			continue
		}
		last := -1
		for _, w := range tt.want {
			i := strings.Index(err.Error(), w)
			if i < 0 || i < last {
				t.Errorf("%s: error %q does not contain %q in order", name, err, w)
			}
			last = i
		}
	}
}
