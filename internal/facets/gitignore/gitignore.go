// Package gitignore is the facet that owns .gitignore. Stacks and
// ecosystems add titled sections; the facet appends sections for common
// IDEs and writes the file only when some section was added.
package gitignore

import (
	"context"
	"embed"
	"slices"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

//go:embed gitignore.tmpl
var templates embed.FS

// Section is a titled group of ignore patterns.
type Section struct {
	Title    string
	Patterns []string
}

// data is the facet's slot.
type data struct {
	sections []Section
}

// Add appends a section. A section whose title was already added extends
// the earlier one.
func Add(p *scaffold.Project, s Section) {
	d := scaffold.Slot[data](p)
	for i := range d.sections {
		if d.sections[i].Title == s.Title {
			d.sections[i].Patterns = append(d.sections[i].Patterns, s.Patterns...)
			return
		}
	}
	d.sections = append(d.sections, Section{Title: s.Title, Patterns: slices.Clone(s.Patterns)})
}

// ideSections ignore the project files of common IDEs.
var ideSections = []Section{
	{Title: "IntelliJ IDEA", Patterns: []string{".idea", "*.iws", "*.iml", "*.ipr", "out/", "!**/src/main/**/out/", "!**/src/test/**/out/"}},
	{Title: "Eclipse", Patterns: []string{".apt_generated", ".classpath", ".factorypath", ".project", ".settings", ".sts4-cache", "bin/", "!**/src/main/**/bin/", "!**/src/test/**/bin/"}},
	{Title: "NetBeans", Patterns: []string{"/nbproject/private/", "/nbbuild/", "/dist/", "/nbdist/", "/.nb-gradle/"}},
	{Title: "VS Code", Patterns: []string{".vscode/"}},
}

// Facet renders .gitignore.
type Facet struct {
	r *render.Renderer
}

// New returns the facet.
func New() *Facet {
	r, _ := render.New() // no extra functions: cannot collide
	return &Facet{r: r}
}

// Name implements scaffold.Facet.
func (*Facet) Name() string { return "gitignore" }

// Render implements scaffold.Facet.
func (f *Facet) Render(_ context.Context, p *scaffold.Project) error {
	if !scaffold.HasSlot[data](p) {
		return nil
	}
	sections := slices.Concat(scaffold.Slot[data](p).sections, ideSections)

	// Drop patterns seen in an earlier section, then empty sections.
	seen := map[string]bool{}
	var out []Section
	for _, s := range sections {
		var patterns []string
		for _, pat := range s.Patterns {
			if !seen[pat] {
				seen[pat] = true
				patterns = append(patterns, pat)
			}
		}
		if len(patterns) > 0 {
			out = append(out, Section{Title: s.Title, Patterns: patterns})
		}
	}

	content, err := f.r.String(templates, "gitignore.tmpl", out)
	if err != nil {
		return err
	}
	return p.Tree.AddFile(".gitignore", filetree.File{Content: []byte(content)})
}
