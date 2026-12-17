package write

import (
	"context"

	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
)

// WriteWithHook is Write with a hook called before the n-th entry (from 0)
// is written; a hook error aborts the write.
func WriteWithHook(ctx context.Context, dir string, tree *filetree.Tree, hook func(n int) error) error {
	return writeTree(ctx, dir, tree, hook)
}
