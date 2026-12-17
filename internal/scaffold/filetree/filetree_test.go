package filetree_test

import (
	"errors"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
)

func TestAddFileRejectsUnsafePaths(t *testing.T) {
	t.Parallel()

	bad := []string{
		"",
		"/etc/passwd",
		"../escape",
		"a/../b",
		"a/./b",
		"./a",
		"a//b",
		"a/",
		`a\b`,
		".",
		"..",
		"a/\x00b",
	}
	for _, p := range bad {
		t.Run(p, func(t *testing.T) {
			t.Parallel()
			tree := filetree.New()
			err := tree.AddFile(p, filetree.File{Content: []byte("x")})
			if !errors.Is(err, filetree.ErrInvalidPath) {
				t.Fatalf("AddFile(%q) error = %v, want ErrInvalidPath", p, err)
			}
			if !strings.Contains(err.Error(), strconv.Quote(p)) {
				t.Errorf("error %q does not name the path %q", err, p)
			}
			if err := tree.AddDir(p); !errors.Is(err, filetree.ErrInvalidPath) {
				t.Errorf("AddDir(%q) error = %v, want ErrInvalidPath", p, err)
			}
		})
	}
}

func TestAddRejectsConflicts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		setup func(*filetree.Tree) error
		add   func(*filetree.Tree) error
		path  string
	}{
		{
			name:  "duplicate file",
			setup: func(tr *filetree.Tree) error { return tr.AddFile("a/b.txt", filetree.File{}) },
			add:   func(tr *filetree.Tree) error { return tr.AddFile("a/b.txt", filetree.File{}) },
			path:  "a/b.txt",
		},
		{
			name:  "file under a file",
			setup: func(tr *filetree.Tree) error { return tr.AddFile("a", filetree.File{}) },
			add:   func(tr *filetree.Tree) error { return tr.AddFile("a/b", filetree.File{}) },
			path:  "a/b",
		},
		{
			name:  "file over an implied directory",
			setup: func(tr *filetree.Tree) error { return tr.AddFile("a/b", filetree.File{}) },
			add:   func(tr *filetree.Tree) error { return tr.AddFile("a", filetree.File{}) },
			path:  "a",
		},
		{
			name:  "file over an explicit directory",
			setup: func(tr *filetree.Tree) error { return tr.AddDir("a") },
			add:   func(tr *filetree.Tree) error { return tr.AddFile("a", filetree.File{}) },
			path:  "a",
		},
		{
			name:  "directory over a file",
			setup: func(tr *filetree.Tree) error { return tr.AddFile("a", filetree.File{}) },
			add:   func(tr *filetree.Tree) error { return tr.AddDir("a") },
			path:  "a",
		},
		{
			name:  "directory under a file",
			setup: func(tr *filetree.Tree) error { return tr.AddFile("a", filetree.File{}) },
			add:   func(tr *filetree.Tree) error { return tr.AddDir("a/b") },
			path:  "a/b",
		},
		{
			name:  "duplicate directory",
			setup: func(tr *filetree.Tree) error { return tr.AddDir("a") },
			add:   func(tr *filetree.Tree) error { return tr.AddDir("a") },
			path:  "a",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tree := filetree.New()
			if err := tt.setup(tree); err != nil {
				t.Fatalf("setup: %v", err)
			}
			err := tt.add(tree)
			if !errors.Is(err, filetree.ErrConflict) {
				t.Fatalf("error = %v, want ErrConflict", err)
			}
			if !strings.Contains(err.Error(), `"`+tt.path+`"`) {
				t.Errorf("error %q does not name %q", err, tt.path)
			}
		})
	}
}

func TestWalkVisitsEntriesInSortedOrder(t *testing.T) {
	t.Parallel()

	tree := filetree.New()
	mustFile(t, tree, "src/main/App.java", "class App {}\n")
	mustFile(t, tree, "build.gradle.kts", "plugins {}\n")
	mustDir(t, tree, "src/main/resources/static")
	mustDir(t, tree, "src/main") // implied by App.java: must not be listed
	mustFile(t, tree, "a.txt", "a")

	want := []string{
		"a.txt",
		"build.gradle.kts",
		"src/main/App.java",
		"src/main/resources/static/",
	}
	if got := tree.Paths(); !slices.Equal(got, want) {
		t.Errorf("Paths() = %q, want %q", got, want)
	}

	var walked []string
	err := tree.Walk(func(e filetree.Entry) error {
		name := e.Path
		if e.Dir {
			name += "/"
		}
		walked = append(walked, name)
		return nil
	})
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if !slices.Equal(walked, want) {
		t.Errorf("Walk visited %q, want %q", walked, want)
	}
}

func TestWalkStopsOnError(t *testing.T) {
	t.Parallel()

	tree := filetree.New()
	mustFile(t, tree, "a", "")
	mustFile(t, tree, "b", "")
	stop := errors.New("stop")
	calls := 0
	err := tree.Walk(func(filetree.Entry) error {
		calls++
		return stop
	})
	if !errors.Is(err, stop) || calls != 1 {
		t.Errorf("Walk returned %v after %d calls, want stop after 1", err, calls)
	}
}

func TestFileModeAndVerbatim(t *testing.T) {
	t.Parallel()

	tree := filetree.New()
	if err := tree.AddFile("mvnw", filetree.File{Content: []byte("#!/bin/sh\n"), Mode: 0o755}); err != nil {
		t.Fatal(err)
	}
	if err := tree.AddFile("w.jar", filetree.File{Content: []byte{0, 1}, Verbatim: true}); err != nil {
		t.Fatal(err)
	}
	mustFile(t, tree, "plain.txt", "x")

	tests := []struct {
		path     string
		mode     fs.FileMode
		verbatim bool
	}{
		{"mvnw", 0o755, false},
		{"w.jar", 0o644, true},
		{"plain.txt", 0o644, false},
	}
	for _, tt := range tests {
		f, ok := tree.File(tt.path)
		if !ok {
			t.Fatalf("File(%q) not found", tt.path)
		}
		if f.Mode != tt.mode || f.Verbatim != tt.verbatim {
			t.Errorf("File(%q) mode=%v verbatim=%v, want %v %v", tt.path, f.Mode, f.Verbatim, tt.mode, tt.verbatim)
		}
	}
	if _, ok := tree.File("missing"); ok {
		t.Error("File(missing) reported found")
	}
	if tree.Len() != 3 {
		t.Errorf("Len() = %d, want 3", tree.Len())
	}
}

func TestStoredContentIsIsolated(t *testing.T) {
	t.Parallel()

	tree := filetree.New()
	in := []byte("original")
	if err := tree.AddFile("f", filetree.File{Content: in}); err != nil {
		t.Fatal(err)
	}
	in[0] = 'X'

	got, _ := tree.File("f")
	if string(got.Content) != "original" {
		t.Fatalf("content changed through input slice: %q", got.Content)
	}
	got.Content[0] = 'Y'

	_ = tree.Walk(func(e filetree.Entry) error {
		e.File.Content[0] = 'Z'
		return nil
	})

	again, _ := tree.File("f")
	if string(again.Content) != "original" {
		t.Errorf("content changed through returned slice: %q", again.Content)
	}
}

func mustFile(t *testing.T, tree *filetree.Tree, p, content string) {
	t.Helper()
	if err := tree.AddFile(p, filetree.File{Content: []byte(content)}); err != nil {
		t.Fatalf("AddFile(%q): %v", p, err)
	}
}

func mustDir(t *testing.T, tree *filetree.Tree, p string) {
	t.Helper()
	if err := tree.AddDir(p); err != nil {
		t.Fatalf("AddDir(%q): %v", p, err)
	}
}
