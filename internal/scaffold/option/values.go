package option

import (
	"maps"
	"slices"
)

// Values holds resolved option values keyed by option ID. Values is
// immutable: constructors and getters copy list values.
type Values struct {
	m map[string]any
}

// NewValues returns Values holding a copy of m. Lists must be []string.
func NewValues(m map[string]any) Values {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = cloneValue(v)
	}
	return Values{m: out}
}

// Get returns the raw value of id.
func (v Values) Get(id string) (any, bool) {
	x, ok := v.m[id]
	return cloneValue(x), ok
}

// String returns the string value of id, or "" when absent or not a string.
func (v Values) String(id string) string {
	s, _ := v.m[id].(string)
	return s
}

// Bool returns the bool value of id, or false when absent or not a bool.
func (v Values) Bool(id string) bool {
	b, _ := v.m[id].(bool)
	return b
}

// List returns a copy of the list value of id, or nil.
func (v Values) List(id string) []string {
	l, _ := v.m[id].([]string)
	return slices.Clone(l)
}

// Contains reports whether the list value of id contains choice.
func (v Values) Contains(id, choice string) bool {
	l, _ := v.m[id].([]string)
	return slices.Contains(l, choice)
}

// IDs returns the IDs that have values, sorted.
func (v Values) IDs() []string {
	return slices.Sorted(maps.Keys(v.m))
}

func (v Values) with(id string, x any) Values {
	if v.m == nil {
		v.m = map[string]any{}
	}
	v.m[id] = x
	return v
}

func cloneValue(x any) any {
	if l, ok := x.([]string); ok {
		return slices.Clone(l)
	}
	return x
}
