// Package render turns template layers into file-tree entries.
//
// A layer is a directory in an fs.FS. Every file in it maps to the same
// relative path in the output, following these conventions:
//
//   - A ".tmpl" suffix means the file is rendered with text/template against
//     the caller's data and the suffix is dropped. Other files are copied
//     byte-exact and marked Verbatim.
//   - A path segment may contain field references such as
//     "{{.PackagePath}}"; the rendered path is validated by filetree.
//   - "dot_" at the start of a segment becomes "." and "executable_" at the
//     start of a file name sets mode 0755.
//
// Two layers writing the same path is an error: variants are built by
// choosing layers, not by overriding files.
package render

import (
	"bytes"
	"fmt"
	"io/fs"
	"strings"
	"text/template"

	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
)

const (
	tmplSuffix       = ".tmpl"
	dotPrefix        = "dot_"
	executablePrefix = "executable_"
	executableMode   = 0o755
)

// Renderer renders templates with the shared FuncMap plus any extras.
type Renderer struct {
	funcs template.FuncMap
}

// New returns a Renderer. Extra FuncMaps may not redefine a shared function
// or one another's functions.
func New(extra ...template.FuncMap) (*Renderer, error) {
	funcs := Funcs()
	for _, m := range extra {
		for name, fn := range m {
			if _, dup := funcs[name]; dup {
				return nil, fmt.Errorf("render: template function %q is already defined", name)
			}
			funcs[name] = fn
		}
	}
	return &Renderer{funcs: funcs}, nil
}

// Layers renders each layer directory of fsys, in order, into tree.
func (r *Renderer) Layers(fsys fs.FS, layers []string, data any, tree *filetree.Tree) error {
	sources := map[string]string{} // output path → source file
	for _, layer := range layers {
		err := fs.WalkDir(fsys, layer, func(src string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel := strings.TrimPrefix(src, layer+"/")
			return r.renderFile(fsys, src, rel, data, tree, sources)
		})
		if err != nil {
			return fmt.Errorf("render: layer %q: %w", layer, err)
		}
	}
	return nil
}

func (r *Renderer) renderFile(fsys fs.FS, src, rel string, data any, tree *filetree.Tree, sources map[string]string) error {
	out, mode, isTemplate, err := r.outputPath(rel, data)
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	if prev, dup := sources[out]; dup {
		return fmt.Errorf("%s and %s both write %q: %w", prev, src, out, filetree.ErrConflict)
	}

	content, err := fs.ReadFile(fsys, src)
	if err != nil {
		return err
	}
	if isTemplate {
		content, err = r.execute(src, string(content), data)
		if err != nil {
			return err
		}
	}

	if err := tree.AddFile(out, filetree.File{Content: content, Mode: mode, Verbatim: !isTemplate}); err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	sources[out] = src
	return nil
}

// outputPath applies the naming conventions to a layer-relative path.
func (r *Renderer) outputPath(rel string, data any) (out string, mode fs.FileMode, isTemplate bool, err error) {
	segs := strings.Split(rel, "/")
	last := len(segs) - 1
	if name, ok := strings.CutPrefix(segs[last], executablePrefix); ok {
		segs[last] = name
		mode = executableMode
	}
	segs[last], isTemplate = strings.CutSuffix(segs[last], tmplSuffix)
	for i, s := range segs {
		if name, ok := strings.CutPrefix(s, dotPrefix); ok {
			s = "." + name
		}
		if strings.Contains(s, "{{") {
			b, err := r.execute(rel, s, data)
			if err != nil {
				return "", 0, false, err
			}
			s = string(b)
		}
		segs[i] = s
	}
	out = strings.Join(segs, "/")
	if err := filetree.ValidatePath(out); err != nil {
		return "", 0, false, err
	}
	return out, mode, isTemplate, nil
}

// String renders the single template file name from fsys.
func (r *Renderer) String(fsys fs.FS, name string, data any) (string, error) {
	content, err := fs.ReadFile(fsys, name)
	if err != nil {
		return "", fmt.Errorf("render: %w", err)
	}
	out, err := r.execute(name, string(content), data)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (r *Renderer) execute(name, text string, data any) ([]byte, error) {
	t, err := template.New(name).Funcs(r.funcs).Option("missingkey=error").Parse(text)
	if err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}
	return buf.Bytes(), nil
}
