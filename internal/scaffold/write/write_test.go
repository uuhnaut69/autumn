package write_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/write"
)

func sampleTree(t *testing.T) *filetree.Tree {
	t.Helper()
	tree := filetree.New()
	add := func(p, content string, mode os.FileMode) {
		if err := tree.AddFile(p, filetree.File{Content: []byte(content), Mode: mode}); err != nil {
			t.Fatal(err)
		}
	}
	add("README.md", "# demo\n", 0)
	add("mvnw", "#!/bin/sh\n", 0o755)
	add("src/main/java/App.java", "class App {}\n", 0)
	add("src/test/java/AppTest.java", "class AppTest {}\n", 0)
	if err := tree.AddDir("src/main/resources/static"); err != nil {
		t.Fatal(err)
	}
	return tree
}

// entries lists everything under dir as slash paths, directories with "/".
func entries(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == dir {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			rel += "/"
		}
		out = append(out, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func assertWritten(t *testing.T, dir string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(dir, "src", "main", "java", "App.java"))
	if err != nil || string(got) != "class App {}\n" {
		t.Errorf("App.java = %q, %v", got, err)
	}
	if fi, err := os.Stat(filepath.Join(dir, "src", "main", "resources", "static")); err != nil || !fi.IsDir() {
		t.Errorf("empty directory missing: %v", err)
	}
	if runtime.GOOS != "windows" {
		fi, err := os.Stat(filepath.Join(dir, "mvnw"))
		if err != nil || fi.Mode().Perm() != 0o755 {
			t.Errorf("mvnw mode = %v, %v; want 0755", fi.Mode().Perm(), err)
		}
		fi, err = os.Stat(filepath.Join(dir, "README.md"))
		if err != nil || fi.Mode().Perm() != 0o644 {
			t.Errorf("README.md mode = %v, %v; want 0644", fi.Mode().Perm(), err)
		}
		fi, err = os.Stat(dir)
		if err != nil || fi.Mode().Perm() != 0o755 {
			t.Errorf("target mode = %v, %v; want 0755", fi.Mode().Perm(), err)
		}
	}
}

func TestWriteCreatesNewTarget(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()
	target := filepath.Join(parent, "demo")
	if err := write.Write(t.Context(), target, sampleTree(t)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	assertWritten(t, target)
	if got := entries(t, parent)[0]; got != "demo/" || len(entries(t, parent)) != len(entries(t, target))+1 {
		t.Errorf("parent holds leftovers: %q", entries(t, parent))
	}
}

func TestWriteIntoExistingEmptyTarget(t *testing.T) {
	t.Parallel()

	target := t.TempDir()
	if err := write.Write(t.Context(), target, sampleTree(t)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	assertWritten(t, target)
}

func TestWriteRefusesNonEmptyTarget(t *testing.T) {
	t.Parallel()

	target := t.TempDir()
	keep := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(keep, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := write.Write(t.Context(), target, sampleTree(t))
	if !errors.Is(err, write.ErrTargetNotEmpty) {
		t.Fatalf("error = %v, want ErrTargetNotEmpty", err)
	}
	if got := entries(t, target); !slices.Equal(got, []string{"keep.txt"}) {
		t.Errorf("target changed: %q", got)
	}
}

func TestWriteRefusesFileTarget(t *testing.T) {
	t.Parallel()

	target := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := write.Write(t.Context(), target, sampleTree(t)); err == nil {
		t.Error("writing over a file succeeded")
	}
}

func TestWriteRequiresExistingParent(t *testing.T) {
	t.Parallel()

	target := filepath.Join(t.TempDir(), "missing", "demo")
	if err := write.Write(t.Context(), target, sampleTree(t)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("error = %v, want ErrNotExist", err)
	}
}

func TestWriteRollsBackOnFailure(t *testing.T) {
	t.Parallel()

	boom := errors.New("disk full")
	for _, tt := range []struct {
		name     string
		existing bool
		after    int
	}{
		{"new target, first file", false, 0},
		{"new target, midway", false, 3},
		{"existing empty target, first file", true, 0},
		{"existing empty target, midway", true, 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			parent := t.TempDir()
			target := filepath.Join(parent, "demo")
			if tt.existing {
				if err := os.Mkdir(target, 0o750); err != nil {
					t.Fatal(err)
				}
			}
			hook := func(n int) error {
				if n == tt.after {
					return boom
				}
				return nil
			}
			err := write.WriteWithHook(t.Context(), target, sampleTree(t), hook)
			if !errors.Is(err, boom) {
				t.Fatalf("error = %v, want %v", err, boom)
			}
			if tt.existing {
				if got := entries(t, parent); !slices.Equal(got, []string{"demo/"}) {
					t.Errorf("leftovers after rollback: %q", got)
				}
			} else if got := entries(t, parent); len(got) != 0 {
				t.Errorf("leftovers after rollback: %q", got)
			}
		})
	}
}

func TestWriteStopsAndCleansUpOnCancel(t *testing.T) {
	t.Parallel()

	for _, existing := range []bool{false, true} {
		parent := t.TempDir()
		target := filepath.Join(parent, "demo")
		if existing {
			if err := os.Mkdir(target, 0o750); err != nil {
				t.Fatal(err)
			}
		}
		ctx, cancel := context.WithCancel(t.Context())
		hook := func(n int) error {
			if n == 2 {
				cancel()
			}
			return nil
		}
		err := write.WriteWithHook(ctx, target, sampleTree(t), hook)
		cancel()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("existing=%v: error = %v, want context.Canceled", existing, err)
		}
		want := 0
		if existing {
			want = 1
		}
		if got := entries(t, parent); len(got) != want {
			t.Errorf("existing=%v: leftovers %q", existing, got)
		}
	}
}

func TestList(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	if err := write.List(&buf, sampleTree(t)); err != nil {
		t.Fatal(err)
	}
	want := "README.md\nmvnw\nsrc/main/java/App.java\nsrc/main/resources/static/\nsrc/test/java/AppTest.java\n"
	if buf.String() != want {
		t.Errorf("List =\n%s\nwant\n%s", buf.String(), want)
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()
	if err := write.Check(filepath.Join(parent, "new")); err != nil {
		t.Errorf("new target: %v", err)
	}
	if err := write.Check(parent); err != nil {
		t.Errorf("empty target: %v", err)
	}
	if err := os.WriteFile(filepath.Join(parent, "f"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := write.Check(parent); !errors.Is(err, write.ErrTargetNotEmpty) {
		t.Errorf("non-empty target: %v", err)
	}
	if err := write.Check(filepath.Join(parent, "f")); err == nil {
		t.Error("file target accepted")
	}
	if err := write.Check(filepath.Join(parent, "missing", "x")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing parent: %v", err)
	}
}
