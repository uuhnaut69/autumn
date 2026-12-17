// Package write materializes a file tree on disk, all or nothing.
//
// A new target is written inside a temporary sibling directory and renamed
// into place. An existing empty target is written in place, and every entry
// created is removed again on failure. A non-empty target is refused. On any
// error or cancellation the filesystem is left as it was found.
package write

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
)

const dirMode fs.FileMode = 0o755

// ErrTargetNotEmpty is returned when the target directory has entries.
var ErrTargetNotEmpty = errors.New("target directory is not empty")

// Write materializes tree into dir. The parent of dir must exist.
func Write(ctx context.Context, dir string, tree *filetree.Tree) error {
	return writeTree(ctx, dir, tree, nil)
}

// Check reports whether dir can be written: it must be absent with an
// existing parent, or an empty directory. Write checks again; Check lets
// callers fail before doing any work.
func Check(dir string) error {
	_, err := target(filepath.Clean(dir))
	return err
}

// target inspects dir and reports whether it already exists (and is empty).
func target(dir string) (exists bool, err error) {
	fi, err := os.Stat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if _, perr := os.Stat(filepath.Dir(dir)); perr != nil {
			return false, fmt.Errorf("parent directory: %w", perr)
		}
		return false, nil
	case err != nil:
		return false, err
	case !fi.IsDir():
		return false, fmt.Errorf("%s: not a directory", dir)
	}
	empty, err := isEmpty(dir)
	if err != nil {
		return false, err
	}
	if !empty {
		return false, fmt.Errorf("%s: %w", dir, ErrTargetNotEmpty)
	}
	return true, nil
}

func writeTree(ctx context.Context, dir string, tree *filetree.Tree, hook func(int) error) error {
	dir = filepath.Clean(dir)
	exists, err := target(dir)
	if err != nil {
		return err
	}
	if exists {
		return writeInPlace(ctx, dir, tree, hook)
	}
	return writeNew(ctx, dir, tree, hook)
}

// writeNew writes the project into a directory made inside a hidden
// temporary sibling, then renames it into place. The project directory is
// made with os.Mkdir, so its permissions honor the umask like the
// directories inside it.
func writeNew(ctx context.Context, dir string, tree *filetree.Tree, hook func(int) error) error {
	staging, err := os.MkdirTemp(filepath.Dir(dir), "."+filepath.Base(dir)+".autumn-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(staging) }()

	tmp := filepath.Join(staging, filepath.Base(dir))
	if err := os.Mkdir(tmp, dirMode); err != nil { //nolint:gosec // generated projects are meant to be shared like any source tree; the umask still applies
		return err
	}
	if err := writeEntries(ctx, tmp, tree, hook, nil); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(tmp, dir)
}

// writeInPlace writes into an existing empty directory and removes every
// top-level entry it created when anything fails.
func writeInPlace(ctx context.Context, dir string, tree *filetree.Tree, hook func(int) error) (err error) {
	created := map[string]bool{}
	defer func() {
		if err != nil {
			for name := range created {
				_ = os.RemoveAll(filepath.Join(dir, name))
			}
		}
	}()
	return writeEntries(ctx, dir, tree, hook, created)
}

// writeEntries writes every entry under dir through an os.Root, so no path
// can escape it. When created is non-nil it records each top-level name it
// is about to create.
func writeEntries(ctx context.Context, dir string, tree *filetree.Tree, hook func(int) error, created map[string]bool) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()

	n := 0
	return tree.Walk(func(e filetree.Entry) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if hook != nil {
			if err := hook(n); err != nil {
				return err
			}
		}
		n++

		if created != nil {
			created[topLevel(e.Path)] = true
		}
		name := filepath.FromSlash(e.Path)
		if e.Dir {
			return root.MkdirAll(name, dirMode)
		}
		if parent := filepath.Dir(name); parent != "." {
			if err := root.MkdirAll(parent, dirMode); err != nil {
				return err
			}
		}
		return writeFile(root, name, e.File)
	})
}

func writeFile(root *os.Root, name string, f filetree.File) error {
	out, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, f.Mode)
	if err != nil {
		return err
	}
	if _, err := out.Write(f.Content); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func topLevel(p string) string {
	for d := path.Dir(p); d != "."; d = path.Dir(d) {
		p = d
	}
	return p
}

func isEmpty(dir string) (bool, error) {
	entries, err := fs.ReadDir(os.DirFS(dir), ".")
	return len(entries) == 0, err
}
