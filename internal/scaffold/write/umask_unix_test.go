//go:build unix

package write_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold/write"
)

// A new target gets the same permissions as the directories inside it:
// 0755 less the umask. Not parallel: the umask belongs to the process, and
// parallel tests only start once the sequential ones have finished.
func TestNewTargetHonorsTheUmask(t *testing.T) {
	old := syscall.Umask(0o027)
	defer syscall.Umask(old)

	target := filepath.Join(t.TempDir(), "demo")
	if err := write.Write(t.Context(), target, sampleTree(t)); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{target, filepath.Join(target, "src")} {
		fi, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got := fi.Mode().Perm(); got != 0o750 {
			t.Errorf("%s mode = %v, want 0750", dir, got)
		}
	}
	if got := entries(t, filepath.Dir(target)); len(got) != len(entries(t, target))+1 {
		t.Errorf("parent holds leftovers: %q", got)
	}
}
