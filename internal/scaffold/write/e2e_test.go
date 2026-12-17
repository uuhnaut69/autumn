package write_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
	"github.com/uuhnaut69/autumn/internal/scaffold/write"
)

// TestFakeStackEndToEnd generates with the fake stack and writes the tree,
// proving the engine works end to end for a stack it does not know.
func TestFakeStackEndToEnd(t *testing.T) {
	t.Parallel()

	r, err := scaffold.NewRegistry(scaffoldtest.NewFake())
	if err != nil {
		t.Fatal(err)
	}
	g, err := scaffold.NewGenerator(r)
	if err != nil {
		t.Fatal(err)
	}
	res, err := g.Generate(t.Context(), scaffold.Request{
		Stack:  "fake",
		Values: map[string]any{"name": "demo", "extras": []string{"beta"}},
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	target := filepath.Join(t.TempDir(), "demo")
	if err = write.Write(t.Context(), target, res.Project.Tree); err != nil {
		t.Fatalf("Write: %v", err)
	}
	want := []string{"README.md", "empty/", "extras/", "extras/beta.txt", "src/", "src/demo.txt"}
	if got := entries(t, target); !slices.Equal(got, want) {
		t.Errorf("written = %q, want %q", got, want)
	}
	readme, err := os.ReadFile(filepath.Join(target, "README.md"))
	if err != nil || string(readme) != "# demo\n\nhello\n" {
		t.Errorf("README.md = %q, %v", readme, err)
	}
}
