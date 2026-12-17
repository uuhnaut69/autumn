// Package filetree holds the in-memory result of generation: files and
// explicit empty directories keyed by slash-separated relative paths.
//
// Nothing here touches the filesystem. Paths are validated on insertion so a
// tree can never describe a location outside its root.
package filetree

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// DefaultMode is the mode given to files added with a zero Mode.
const DefaultMode fs.FileMode = 0o644

// Errors returned when adding entries. They are wrapped with the offending
// path.
var (
	ErrInvalidPath = errors.New("invalid path")
	ErrConflict    = errors.New("path conflict")
)

// File is the content of one generated file.
type File struct {
	Content []byte
	// Mode holds the permission bits. Zero means DefaultMode.
	Mode fs.FileMode
	// Verbatim marks byte-exact assets (such as wrapper jars) that are
	// copied unchanged and exempt from text normalization checks.
	Verbatim bool
}

// Entry is one item visited by Walk: either a file or an empty directory.
type Entry struct {
	Path string
	Dir  bool
	File File // zero for directories
}

// Tree is an in-memory file tree. The zero value is not usable; call New.
type Tree struct {
	files map[string]File
	dirs  map[string]struct{}
}

// New returns an empty tree.
func New() *Tree {
	return &Tree{files: map[string]File{}, dirs: map[string]struct{}{}}
}

// AddFile adds a file at p. The content is copied.
func (t *Tree) AddFile(p string, f File) error {
	if err := ValidatePath(p); err != nil {
		return err
	}
	if err := t.checkAncestors(p); err != nil {
		return err
	}
	if t.exists(p) || t.hasDescendant(p) {
		return conflict(p)
	}
	if f.Mode == 0 {
		f.Mode = DefaultMode
	}
	f.Content = bytes.Clone(f.Content)
	t.files[p] = f
	return nil
}

// AddDir records an explicit directory at p, kept even when it is empty.
// Adding a directory already implied by a file is allowed.
func (t *Tree) AddDir(p string) error {
	if err := ValidatePath(p); err != nil {
		return err
	}
	if err := t.checkAncestors(p); err != nil {
		return err
	}
	if t.exists(p) {
		return conflict(p)
	}
	t.dirs[p] = struct{}{}
	return nil
}

// File returns a copy of the file at p.
func (t *Tree) File(p string) (File, bool) {
	f, ok := t.files[p]
	if !ok {
		return File{}, false
	}
	f.Content = bytes.Clone(f.Content)
	return f, true
}

// Len returns the number of files in the tree.
func (t *Tree) Len() int { return len(t.files) }

// Walk calls fn for every file and every empty explicit directory in sorted
// path order, stopping at the first error. Directories that contain other
// entries are implied and not visited. File content is copied.
func (t *Tree) Walk(fn func(Entry) error) error {
	for _, p := range t.sortedKeys() {
		e := Entry{Path: p}
		if f, ok := t.files[p]; ok {
			f.Content = bytes.Clone(f.Content)
			e.File = f
		} else {
			e.Dir = true
		}
		if err := fn(e); err != nil {
			return err
		}
	}
	return nil
}

// Paths returns every visited entry's path in sorted order. Directory paths
// end in "/".
func (t *Tree) Paths() []string {
	keys := t.sortedKeys()
	for i, p := range keys {
		if _, ok := t.dirs[p]; ok {
			keys[i] = p + "/"
		}
	}
	return keys
}

func (t *Tree) sortedKeys() []string {
	keys := make([]string, 0, len(t.files)+len(t.dirs))
	for p := range t.files {
		keys = append(keys, p)
	}
	for p := range t.dirs {
		if !t.hasDescendant(p) {
			keys = append(keys, p)
		}
	}
	slices.Sort(keys)
	return keys
}

func (t *Tree) exists(p string) bool {
	_, isFile := t.files[p]
	_, isDir := t.dirs[p]
	return isFile || isDir
}

// checkAncestors reports a conflict when any parent of p is a file.
func (t *Tree) checkAncestors(p string) error {
	for dir := path.Dir(p); dir != "."; dir = path.Dir(dir) {
		if _, ok := t.files[dir]; ok {
			return fmt.Errorf("%q: parent %q is a file: %w", p, dir, ErrConflict)
		}
	}
	return nil
}

func (t *Tree) hasDescendant(p string) bool {
	prefix := p + "/"
	for q := range t.files {
		if strings.HasPrefix(q, prefix) {
			return true
		}
	}
	for q := range t.dirs {
		if strings.HasPrefix(q, prefix) {
			return true
		}
	}
	return false
}

func conflict(p string) error {
	return fmt.Errorf("%q: already present: %w", p, ErrConflict)
}

// ValidatePath reports whether p is a clean, relative, slash-separated path
// that stays inside the tree root.
func ValidatePath(p string) error {
	switch {
	case p == "":
		return invalid(p, "empty")
	case strings.ContainsAny(p, "\\\x00"):
		return invalid(p, "contains a backslash or NUL")
	case path.IsAbs(p):
		return invalid(p, "absolute")
	case path.Clean(p) != p:
		return invalid(p, "not clean")
	case p == ".." || strings.HasPrefix(p, "../") || p == ".":
		return invalid(p, "escapes the root")
	}
	return nil
}

func invalid(p, why string) error {
	return fmt.Errorf("%q: %s: %w", p, why, ErrInvalidPath)
}
