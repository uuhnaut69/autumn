package scaffoldtest_test

import (
	"slices"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

const pom = `<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0">
	<parent>
		<artifactId>example-parent</artifactId>
	</parent>
	<dependencies>
		<dependency><artifactId>a</artifactId><scope>test</scope></dependency>
		<dependency><artifactId> b </artifactId></dependency>
	</dependencies>
</project>`

func tree(t *testing.T) *filetree.Tree {
	t.Helper()
	tr := filetree.New()
	for p, c := range map[string]string{"pom.xml": pom, "src/App.java": "class App {}"} {
		if err := tr.AddFile(p, filetree.File{Content: []byte(c)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := tr.AddDir("static"); err != nil {
		t.Fatal(err)
	}
	return tr
}

func TestAssertPaths(t *testing.T) {
	t.Parallel()

	ok := record(t, func(tb testing.TB) {
		scaffoldtest.AssertPaths(tb, tree(t), []string{"pom.xml", "src/", "static/"}, []string{"build.gradle", "lib/"})
	})
	if ok.Failed() {
		t.Errorf("passing assertion failed: %q", ok.msgs)
	}
	bad := record(t, func(tb testing.TB) {
		scaffoldtest.AssertPaths(tb, tree(t), []string{"missing.txt"}, []string{"pom.xml", "src/"})
	})
	if len(bad.msgs) != 3 || !bad.contains(`missing "missing.txt"`) || !bad.contains(`unexpected "src/"`) {
		t.Errorf("failures = %q", bad.msgs)
	}
}

func TestAssertContains(t *testing.T) {
	t.Parallel()

	if r := record(t, func(tb testing.TB) { scaffoldtest.AssertContains(tb, tree(t), "src/App.java", "class", "App") }); r.Failed() {
		t.Errorf("passing assertion failed: %q", r.msgs)
	}
	if r := record(t, func(tb testing.TB) { scaffoldtest.AssertContains(tb, tree(t), "src/App.java", "interface") }); !r.contains(`"interface"`) {
		t.Errorf("failures = %q", r.msgs)
	}
	if r := record(t, func(tb testing.TB) { scaffoldtest.AssertNotContains(tb, tree(t), "src/App.java", "class") }); !r.contains(`unexpectedly contains "class"`) {
		t.Errorf("failures = %q", r.msgs)
	}
	if r := record(t, func(tb testing.TB) { scaffoldtest.AssertContains(tb, tree(t), "nope", "x") }); !r.contains(`missing "nope"`) {
		t.Errorf("failures = %q", r.msgs)
	}
}

func TestXMLQueries(t *testing.T) {
	t.Parallel()

	if got := scaffoldtest.XMLText(t, pom, "project/parent/artifactId"); got != "example-parent" {
		t.Errorf("XMLText = %q", got)
	}
	if got := scaffoldtest.XMLTexts(t, pom, "project/dependencies/dependency/artifactId"); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("XMLTexts = %q", got)
	}
	if got := scaffoldtest.XMLTexts(t, pom, "other/parent"); got != nil {
		t.Errorf("wrong root matched: %q", got)
	}
	if r := record(t, func(tb testing.TB) { scaffoldtest.XMLText(tb, pom, "project/dependencies/dependency/artifactId") }); !r.contains("matched 2 elements") {
		t.Errorf("failures = %q", r.msgs)
	}
	if r := record(t, func(tb testing.TB) { scaffoldtest.XMLText(tb, "<a>", "a") }); !r.contains("parsing XML") {
		t.Errorf("failures = %q", r.msgs)
	}
}

func TestYAMLValue(t *testing.T) {
	t.Parallel()

	doc := "app:\n  name: \"demo\"\n  port: 8080\n  tags: [a, b]\nempty: {}\n"
	if got := scaffoldtest.YAMLValue(t, doc, "app.name"); got != "demo" {
		t.Errorf("app.name = %q", got)
	}
	if got := scaffoldtest.YAMLValue(t, doc, "app.port"); got != "8080" {
		t.Errorf("app.port = %q", got)
	}
	for path, want := range map[string]string{
		"app.missing":   `"app.missing" not found`,
		"app.name.deep": `"app.name.deep" not found`,
		"app":           "is not a scalar",
	} {
		if r := record(t, func(tb testing.TB) { scaffoldtest.YAMLValue(tb, doc, path) }); !r.contains(want) {
			t.Errorf("%s: failures = %q", path, r.msgs)
		}
	}
	if r := record(t, func(tb testing.TB) { scaffoldtest.YAMLValue(tb, "a: [", "a") }); !r.contains("parsing YAML") {
		t.Errorf("failures = %q", r.msgs)
	}
}
