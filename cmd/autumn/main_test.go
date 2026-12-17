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

// TestInvalidSpringInputListsEveryProblem drives the production CLI:
// invalid values are reported together (exit 2) and nothing is written.
func TestInvalidSpringInputListsEveryProblem(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "demo")
	var out, errOut bytes.Buffer
	code := cli.Run(t.Context(), []string{
		"new", "spring", dir, "--no-input",
		"--dependencies=web,nope", "--package=com.Bad..pkg", "--artifact=Bad Artifact", "--build=ant",
	},
		cli.Streams{In: strings.NewReader(""), Out: &out, Err: &errOut})
	if code != cli.ExitUsage {
		t.Fatalf("exit code = %d, want %d; stderr:\n%s", code, cli.ExitUsage, errOut.String())
	}
	for _, want := range []string{
		`--dependencies: unknown value "nope"`,
		`--package: "com.Bad..pkg"`,
		`--artifact: "Bad Artifact"`,
		`--build: unknown value "ant"`,
	} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("stderr %q does not contain %q", errOut.String(), want)
		}
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("target was created: %v", err)
	}
}
