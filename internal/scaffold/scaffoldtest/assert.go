package scaffoldtest

import (
	"bytes"
	"encoding/xml"
	"slices"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
)

// AssertPaths fails unless every required path is in the tree and no
// forbidden path is. Directory paths end in "/" as in Tree.Paths; a
// required directory is also satisfied by files under it.
func AssertPaths(tb testing.TB, tree *filetree.Tree, required, forbidden []string) {
	tb.Helper()
	paths := tree.Paths()
	present := func(p string) bool {
		if slices.Contains(paths, p) {
			return true
		}
		prefix := strings.TrimSuffix(p, "/") + "/"
		return strings.HasSuffix(p, "/") && slices.ContainsFunc(paths, func(q string) bool {
			return strings.HasPrefix(q, prefix)
		})
	}
	for _, p := range required {
		if !present(p) {
			tb.Errorf("missing %q; tree has:\n  %s", p, strings.Join(paths, "\n  "))
		}
	}
	for _, p := range forbidden {
		if present(p) {
			tb.Errorf("unexpected %q", p)
		}
	}
}

// Content returns the file at p, failing the test when it is missing.
func Content(tb testing.TB, tree *filetree.Tree, p string) string {
	tb.Helper()
	f, ok := tree.File(p)
	if !ok {
		tb.Fatalf("missing %q; tree has %q", p, tree.Paths())
		return ""
	}
	return string(f.Content)
}

// AssertContains fails unless the file at p contains every substring.
func AssertContains(tb testing.TB, tree *filetree.Tree, p string, substrings ...string) {
	tb.Helper()
	content := Content(tb, tree, p)
	for _, s := range substrings {
		if !strings.Contains(content, s) {
			tb.Errorf("%s does not contain %q:\n%s", p, s, content)
		}
	}
}

// AssertNotContains fails if the file at p contains any substring.
func AssertNotContains(tb testing.TB, tree *filetree.Tree, p string, substrings ...string) {
	tb.Helper()
	content := Content(tb, tree, p)
	for _, s := range substrings {
		if strings.Contains(content, s) {
			tb.Errorf("%s unexpectedly contains %q:\n%s", p, s, content)
		}
	}
}

// xmlNode is a generic element used to query documents.
type xmlNode struct {
	XMLName  xml.Name
	Text     string    `xml:",chardata"`
	Children []xmlNode `xml:",any"`
}

// XMLTexts returns the trimmed text of every element at a slash path of
// local names starting at the root, such as
// "project/dependencies/dependency/artifactId". Namespaces are ignored.
func XMLTexts(tb testing.TB, content, path string) []string {
	tb.Helper()
	var root xmlNode
	if err := xml.NewDecoder(bytes.NewReader([]byte(content))).Decode(&root); err != nil {
		tb.Fatalf("parsing XML: %v", err)
		return nil
	}
	segs := strings.Split(path, "/")
	if root.XMLName.Local != segs[0] {
		return nil
	}
	level := []xmlNode{root}
	for _, seg := range segs[1:] {
		var next []xmlNode
		for _, n := range level {
			for _, c := range n.Children {
				if c.XMLName.Local == seg {
					next = append(next, c)
				}
			}
		}
		level = next
	}
	out := make([]string, len(level))
	for i, n := range level {
		out[i] = strings.TrimSpace(n.Text)
	}
	return out
}

// XMLText returns the text of the single element at path, failing the test
// unless exactly one matches.
func XMLText(tb testing.TB, content, path string) string {
	tb.Helper()
	texts := XMLTexts(tb, content, path)
	if len(texts) != 1 {
		tb.Fatalf("XML path %q matched %d elements, want 1", path, len(texts))
		return ""
	}
	return texts[0]
}
