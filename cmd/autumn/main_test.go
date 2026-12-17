package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/cli"
)

// TestUnknownSpringDependencyIsAUsageError drives the production CLI: an
// unknown catalog ID is invalid input (exit 2) and nothing is written.
func TestUnknownSpringDependencyIsAUsageError(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "demo")
	var out, errOut bytes.Buffer
	code := cli.Run(t.Context(), []string{"new", "spring", dir, "--no-input", "--dependencies=web,nope"},
		cli.Streams{In: strings.NewReader(""), Out: &out, Err: &errOut})
	if code != cli.ExitUsage {
		t.Fatalf("exit code = %d, want %d; stderr:\n%s", code, cli.ExitUsage, errOut.String())
	}
	if want := `--dependencies: unknown value "nope"`; !strings.Contains(errOut.String(), want) {
		t.Errorf("stderr %q does not contain %q", errOut.String(), want)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("target was created: %v", err)
	}
}
