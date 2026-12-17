package write

import (
	"fmt"
	"io"

	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
)

// List prints the tree's paths for --dry-run: sorted, one per line, with
// directories ending in "/".
func List(w io.Writer, tree *filetree.Tree) error {
	for _, p := range tree.Paths() {
		if _, err := fmt.Fprintln(w, p); err != nil {
			return err
		}
	}
	return nil
}
