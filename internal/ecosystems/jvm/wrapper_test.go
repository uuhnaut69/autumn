package jvm

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"testing"
)

const wrapperDir = "templates/wrapper"

// TestVendoredWrappersMatchRecordedSums checks every embedded wrapper asset
// against SHA256SUMS, as written by scripts/update-wrappers.sh.
func TestVendoredWrappersMatchRecordedSums(t *testing.T) {
	t.Parallel()

	sums, err := fs.ReadFile(templates, path.Join(wrapperDir, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	recorded := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(string(sums)))
	header := ""
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") {
			header = line
			continue
		}
		sum, name, ok := strings.Cut(line, "  ")
		if !ok {
			t.Fatalf("malformed line %q", line)
		}
		recorded[name] = sum
	}

	want := fmt.Sprintf("# gradle %s, maven-wrapper %s, maven %s", GradleVersion, MavenWrapperVersion, MavenVersion)
	if header != want {
		t.Errorf("SHA256SUMS header = %q, want %q: re-run scripts/update-wrappers.sh with the versions in wrapper.go", header, want)
	}

	seen := 0
	err = fs.WalkDir(templates, wrapperDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Base(p) == "SHA256SUMS" {
			return err
		}
		rel := strings.TrimPrefix(p, wrapperDir+"/")
		b, err := fs.ReadFile(templates, p)
		if err != nil {
			return err
		}
		digest := sha256.Sum256(b)
		if got := hex.EncodeToString(digest[:]); got != recorded[rel] {
			t.Errorf("%s: sha256 %s, recorded %q", rel, got, recorded[rel])
		}
		seen++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen != len(recorded) || seen == 0 {
		t.Errorf("embedded %d assets, SHA256SUMS lists %d", seen, len(recorded))
	}
}

func TestWrapperDataUsesThePinnedVersions(t *testing.T) {
	t.Parallel()

	d := newWrapperData()
	if d.GradleVersion != GradleVersion || d.MavenWrapperVersion != MavenWrapperVersion || d.MavenVersion != MavenVersion {
		t.Errorf("wrapperData = %+v", d)
	}
}
