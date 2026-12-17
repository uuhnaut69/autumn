// Package helpdoc is the facet that owns HELP.md: grouped documentation
// links followed by free-form markdown sections. It writes the file only
// when some link or section was added.
package helpdoc

import (
	"context"
	"embed"
	"strings"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

//go:embed help.md.tmpl
var templates embed.FS

// Group is a kind of link, rendered as its own list.
type Group int

// Link groups, in output order.
const (
	Reference Group = iota
	Guide
	Additional
)

func (g Group) title() string {
	switch g {
	case Reference:
		return "Reference documentation"
	case Guide:
		return "Guides"
	case Additional:
		return "Additional links"
	default:
		return "Links"
	}
}

// Section is a titled markdown section.
type Section struct {
	Title string
	Body  string // markdown
}

type link struct {
	group       Group
	title, href string
}

// data is the facet's slot.
type data struct {
	links    []link
	sections []Section
}

// AddLink adds a link to a group. A link whose URL was already added is
// ignored, so the first title wins.
func AddLink(p *scaffold.Project, g Group, title, href string) {
	d := scaffold.Slot[data](p)
	for _, l := range d.links {
		if l.href == href {
			return
		}
	}
	d.links = append(d.links, link{group: g, title: title, href: href})
}

// AddSection appends a markdown section.
func AddSection(p *scaffold.Project, s Section) {
	d := scaffold.Slot[data](p)
	d.sections = append(d.sections, s)
}

// Facet renders HELP.md.
type Facet struct {
	r *render.Renderer
}

// New returns the facet.
func New() *Facet {
	r, _ := render.New() // no extra functions: cannot collide
	return &Facet{r: r}
}

// Name implements scaffold.Facet.
func (*Facet) Name() string { return "helpdoc" }

type viewGroup struct {
	Title string
	Links []viewLink
}

type viewLink struct{ Title, Href string }

type view struct {
	Name     string
	Groups   []viewGroup
	Sections []Section
}

// Render implements scaffold.Facet.
func (f *Facet) Render(_ context.Context, p *scaffold.Project) error {
	if !scaffold.HasSlot[data](p) {
		return nil
	}
	d := scaffold.Slot[data](p)
	v := view{Name: p.Name}
	for _, g := range []Group{Reference, Guide, Additional} {
		vg := viewGroup{Title: g.title()}
		for _, l := range d.links {
			if l.group == g {
				vg.Links = append(vg.Links, viewLink{Title: escapeText(l.title), Href: escapeURL(l.href)})
			}
		}
		if len(vg.Links) > 0 {
			v.Groups = append(v.Groups, vg)
		}
	}
	for _, s := range d.sections {
		v.Sections = append(v.Sections, Section{Title: s.Title, Body: strings.TrimRight(s.Body, "\n")})
	}

	content, err := f.r.String(templates, "help.md.tmpl", v)
	if err != nil {
		return err
	}
	return p.Tree.AddFile("HELP.md", filetree.File{Content: []byte(content)})
}

var (
	textEscaper = strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`)
	urlEscaper  = strings.NewReplacer("(", "%28", ")", "%29", " ", "%20")
)

func escapeText(s string) string { return textEscaper.Replace(s) }

func escapeURL(s string) string { return urlEscaper.Replace(s) }
