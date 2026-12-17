// Package scaffoldtest holds test support for the engine and for stacks: a
// configurable fake stack, the conformance suite every stack must pass and
// inline assertion helpers.
package scaffoldtest

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// FakeStack is a configurable stack for engine and CLI tests. It proves the
// engine works for a stack it has never heard of.
type FakeStack struct {
	Desc         scaffold.Descriptor
	GenerateFunc func(ctx context.Context, in option.Values, p *scaffold.Project) error
}

// NewFake returns a backend stack "fake" with options name, description,
// greeting (enum), extras (multi-enum) and loud (bool). By default it writes
// README.md, src/<name>.txt, one extras/<id>.txt per selected extra and an
// empty directory empty/.
func NewFake() *FakeStack {
	return &FakeStack{
		Desc: scaffold.Descriptor{
			ID:          "fake",
			Name:        "Fake",
			Kind:        scaffold.Backend,
			Description: "A fake stack for tests",
			Schema: option.Schema{Options: []option.Option{
				scaffold.NameOption(),
				scaffold.DescriptionOption("A fake project"),
				{
					ID: "greeting", Kind: option.Enum, Default: "hello",
					Description: "How the README greets",
					Choices: []option.Choice{
						{ID: "hello", Name: "Hello"},
						{ID: "hi", Name: "Hi"},
					},
				},
				{
					ID: "extras", Kind: option.MultiEnum,
					Description: "Extra files to add",
					Choices: []option.Choice{
						{ID: "alpha", Name: "Alpha", Category: "Letters"},
						{ID: "beta", Name: "Beta", Category: "Letters"},
						{ID: "one", Name: "One", Category: "Numbers"},
					},
				},
				{ID: "loud", Kind: option.Bool, Description: "Shout the greeting"},
			}},
		},
		GenerateFunc: generateFake,
	}
}

// Descriptor implements scaffold.Stack.
func (f *FakeStack) Descriptor() scaffold.Descriptor { return f.Desc }

// Generate implements scaffold.Stack.
func (f *FakeStack) Generate(ctx context.Context, in option.Values, p *scaffold.Project) error {
	return f.GenerateFunc(ctx, in, p)
}

func generateFake(_ context.Context, in option.Values, p *scaffold.Project) error {
	greeting := in.String("greeting")
	if in.Bool("loud") {
		greeting += "!"
	}
	files := map[string]string{
		"README.md":                         "# " + p.Name + "\n\n" + greeting + "\n",
		"src/" + in.String("name") + ".txt": in.String("description") + "\n",
	}
	for _, id := range in.List("extras") {
		files["extras/"+id+".txt"] = id + "\n"
	}
	for path, content := range files {
		if err := p.Tree.AddFile(path, filetree.File{Content: []byte(content)}); err != nil {
			return err
		}
	}
	return p.Tree.AddDir("empty")
}
