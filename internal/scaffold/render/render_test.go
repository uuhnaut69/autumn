package render_test

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"text/template"

	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

type appData struct {
	Package     string
	PackagePath string
	AppClass    string
	Description string
}

var demo = appData{
	Package:     "com.example.demo",
	PackagePath: "com/example/demo",
	AppClass:    "DemoApplication",
	Description: `Say "hi" & <bye>`,
}

func newRenderer(t *testing.T, extra ...template.FuncMap) *render.Renderer {
	t.Helper()
	r, err := render.New(extra...)
	if err != nil {
		t.Fatalf("render.New: %v", err)
	}
	return r
}

func file(t *testing.T, tree *filetree.Tree, p string) filetree.File {
	t.Helper()
	f, ok := tree.File(p)
	if !ok {
		t.Fatalf("missing %q; tree has %q", p, tree.Paths())
	}
	return f
}

func TestLayersApplyNamingConventions(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"base/src/main/java/{{.PackagePath}}/{{.AppClass}}.java.tmpl": {
			Data: []byte("package {{ .Package }};\nclass {{ .AppClass }} {}\n"),
		},
		"base/dot_gitattributes":                  {Data: []byte("* text=auto\n")},
		"base/executable_mvnw":                    {Data: []byte("#!/bin/sh\r\n")},
		"base/dot_mvn/wrapper/maven.properties":   {Data: []byte("x=1\n")},
		"base/gradle/wrapper/gradle-wrapper.jar":  {Data: []byte{0xCA, 0xFE, 0x0D, 0x0A}},
		"base/README.md.tmpl":                     {Data: []byte(`{{ .Description | xml }}`)},
		"extra/src/main/resources/app.properties": {Data: []byte("a=b\n")},
	}

	tree := filetree.New()
	if err := newRenderer(t).Layers(fsys, []string{"base", "extra"}, demo, tree); err != nil {
		t.Fatalf("Layers: %v", err)
	}

	app := file(t, tree, "src/main/java/com/example/demo/DemoApplication.java")
	if got, want := string(app.Content), "package com.example.demo;\nclass DemoApplication {}\n"; got != want {
		t.Errorf("app content = %q, want %q", got, want)
	}
	if app.Verbatim {
		t.Error("rendered template marked verbatim")
	}

	mvnw := file(t, tree, "mvnw")
	if mvnw.Mode != 0o755 || !mvnw.Verbatim || string(mvnw.Content) != "#!/bin/sh\r\n" {
		t.Errorf("mvnw = mode %v verbatim %v content %q; want 0755, verbatim, byte-exact", mvnw.Mode, mvnw.Verbatim, mvnw.Content)
	}

	jar := file(t, tree, "gradle/wrapper/gradle-wrapper.jar")
	if string(jar.Content) != "\xCA\xFE\r\n" || !jar.Verbatim || jar.Mode != 0o644 {
		t.Errorf("jar not copied byte-exact: %+v", jar)
	}

	file(t, tree, ".gitattributes")
	file(t, tree, ".mvn/wrapper/maven.properties")
	file(t, tree, "src/main/resources/app.properties")
	if got := string(file(t, tree, "README.md").Content); got != "Say &#34;hi&#34; &amp; &lt;bye&gt;" {
		t.Errorf("README = %q", got)
	}
}

func TestLayersRejectConflictsNamingBothSources(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"lang/java/App.txt":  {Data: []byte("a")},
		"lang/other/App.txt": {Data: []byte("b")},
	}
	err := newRenderer(t).Layers(fsys, []string{"lang/java", "lang/other"}, nil, filetree.New())
	if err == nil {
		t.Fatal("want a conflict error")
	}
	for _, want := range []string{"lang/java/App.txt", "lang/other/App.txt"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err, want)
		}
	}
}

func TestLayersRejectConflictsWithExistingTree(t *testing.T) {
	t.Parallel()

	tree := filetree.New()
	if err := tree.AddFile("App.txt", filetree.File{}); err != nil {
		t.Fatal(err)
	}
	err := newRenderer(t).Layers(fstest.MapFS{"l/App.txt": {}}, []string{"l"}, nil, tree)
	if !errors.Is(err, filetree.ErrConflict) {
		t.Errorf("error = %v, want ErrConflict", err)
	}
}

func TestLayersRejectUnsafeRenderedPaths(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{"l/{{.PackagePath}}/x.txt": {}}
	err := newRenderer(t).Layers(fsys, []string{"l"}, appData{PackagePath: "../../etc"}, filetree.New())
	if !errors.Is(err, filetree.ErrInvalidPath) {
		t.Errorf("error = %v, want ErrInvalidPath", err)
	}
}

func TestLayersFailOnMissingKeysAndBadTemplates(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		fsys fstest.MapFS
		data any
		want string
	}{
		"missing map key": {
			fsys: fstest.MapFS{"l/a.txt.tmpl": {Data: []byte("{{ .Nope }}")}},
			data: map[string]string{},
			want: "a.txt.tmpl",
		},
		"missing struct field": {
			fsys: fstest.MapFS{"l/a.txt.tmpl": {Data: []byte("{{ .Nope }}")}},
			data: demo,
			want: "Nope",
		},
		"parse error": {
			fsys: fstest.MapFS{"l/a.txt.tmpl": {Data: []byte("{{ if }")}},
			data: demo,
			want: "a.txt.tmpl",
		},
		"bad path template": {
			fsys: fstest.MapFS{"l/{{.Nope}}/a.txt": {}},
			data: demo,
			want: "Nope",
		},
		"missing layer": {
			fsys: fstest.MapFS{"l/a.txt": {}},
			data: demo,
			want: "missing",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			layers := []string{"l"}
			if name == "missing layer" {
				layers = []string{"missing"}
			}
			err := newRenderer(t).Layers(tt.fsys, layers, tt.data, filetree.New())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestLayerSkipsTemplateComments(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{"l/a.txt.tmpl": {Data: []byte("{{/* comment */ -}}\nbody\n")}}
	tree := filetree.New()
	if err := newRenderer(t).Layers(fsys, []string{"l"}, nil, tree); err != nil {
		t.Fatal(err)
	}
	if got := string(file(t, tree, "a.txt").Content); got != "body\n" {
		t.Errorf("content = %q", got)
	}
}

func TestString(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{"help/x.md.tmpl": {Data: []byte("# {{ .AppClass | kebab }}\n")}}
	got, err := newRenderer(t).String(fsys, "help/x.md.tmpl", demo)
	if err != nil || got != "# demo-application\n" {
		t.Errorf("String = %q, %v", got, err)
	}
	if _, err := newRenderer(t).String(fsys, "nope.tmpl", demo); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing template error = %v, want fs.ErrNotExist", err)
	}
}

func TestExtraFuncMaps(t *testing.T) {
	t.Parallel()

	shout := template.FuncMap{"shout": strings.ToUpper}
	fsys := fstest.MapFS{"t.tmpl": {Data: []byte(`{{ "hi" | shout }}`)}}
	got, err := newRenderer(t, shout).String(fsys, "t.tmpl", nil)
	if err != nil || got != "HI" {
		t.Errorf("String = %q, %v", got, err)
	}

	if _, err := render.New(template.FuncMap{"kebab": strings.ToLower}); err == nil || !strings.Contains(err.Error(), "kebab") {
		t.Errorf("collision with a shared function: error = %v", err)
	}
	if _, err := render.New(shout, shout); err == nil || !strings.Contains(err.Error(), "shout") {
		t.Errorf("collision between extra maps: error = %v", err)
	}
}
