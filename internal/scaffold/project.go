package scaffold

import (
	"reflect"

	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
)

// Project is what generation fills: the file tree plus typed data slots that
// facets read. A Project is not safe for concurrent use.
type Project struct {
	Name  string
	Tree  *filetree.Tree
	slots map[reflect.Type]any
}

// NewProject returns an empty project.
func NewProject(name string) *Project {
	return &Project{Name: name, Tree: filetree.New(), slots: map[reflect.Type]any{}}
}

// Slot returns the project's single value of type T, creating it on first
// use. Each facet keeps its data in a slot of its own unexported type, so
// adding a facet never changes Project.
func Slot[T any](p *Project) *T {
	key := reflect.TypeFor[T]()
	if v, ok := p.slots[key]; ok {
		return v.(*T)
	}
	v := new(T)
	p.slots[key] = v
	return v
}

// HasSlot reports whether a slot of type T has been used.
func HasSlot[T any](p *Project) bool {
	_, ok := p.slots[reflect.TypeFor[T]()]
	return ok
}
