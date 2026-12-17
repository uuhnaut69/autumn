package render_test

import (
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold/render"
)

func TestCaseFuncs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in                          string
		camel, pascal, kebab, snake string
	}{
		{"demo", "demo", "Demo", "demo", "demo"},
		{"demo-app", "demoApp", "DemoApp", "demo-app", "demo_app"},
		{"my_service v2", "myServiceV2", "MyServiceV2", "my-service-v2", "my_service_v2"},
		{"DemoApplication", "demoApplication", "DemoApplication", "demo-application", "demo_application"},
		{"HTTPServer", "httpServer", "HttpServer", "http-server", "http_server"},
		{"oauth2-client", "oauth2Client", "Oauth2Client", "oauth2-client", "oauth2_client"},
		{"--a--b--", "aB", "AB", "a-b", "a_b"},
		{"café-ölç", "caféÖlç", "CaféÖlç", "café-ölç", "café_ölç"},
		{"", "", "", "", ""},
	}
	fns := render.Funcs()
	call := func(name, in string) string { return fns[name].(func(string) string)(in) }
	for _, tt := range tests {
		for name, want := range map[string]string{"camel": tt.camel, "pascal": tt.pascal, "kebab": tt.kebab, "snake": tt.snake} {
			if got := call(name, tt.in); got != want {
				t.Errorf("%s(%q) = %q, want %q", name, tt.in, got, want)
			}
		}
	}
}

func TestEscapers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		fn, in, want string
	}{
		{"xml", `a<b>&"c"'d'`, "a&lt;b&gt;&amp;&#34;c&#34;&#39;d&#39;"},
		{"xml", "line1\nline2 é ${x}", "line1\nline2 é ${x}"},

		{"javaString", `say "hi"`, `"say \"hi\""`},
		{"javaString", "a\\b\nc\td\r", `"a\\b\nc\td\r"`},
		{"javaString", "$ ${x} é <&>", `"$ ${x} é <&>"`},
		{"javaString", `\u000a`, `"\\u000a"`},
		{"javaString", "bell\x07", `"bell\u0007"`},

		{"kotlinString", `say "hi"`, `"say \"hi\""`},
		{"kotlinString", "price $5 ${x}", `"price \$5 \${x}"`},
		{"kotlinString", "a\\b\nc é", `"a\\b\nc é"`},
		{"kotlinString", "bell\x07", `"bell\u0007"`},

		{"yamlString", `say "hi"`, `"say \"hi\""`},
		{"yamlString", "a: b # c\nd\\e", `"a: b # c\nd\\e"`},
		{"yamlString", "${x} é <&> 'q'", `"${x} é <&> 'q'"`},
		{"yamlString", "tab\tbell\x07", `"tab\tbell\x07"`},
	}
	fns := render.Funcs()
	for _, tt := range tests {
		got := fns[tt.fn].(func(string) string)(tt.in)
		if got != tt.want {
			t.Errorf("%s(%q) = %s, want %s", tt.fn, tt.in, got, tt.want)
		}
	}
}

func TestPathAndListFuncs(t *testing.T) {
	t.Parallel()

	fns := render.Funcs()
	if got := fns["pkgPath"].(func(string) string)("com.example.demo"); got != "com/example/demo" {
		t.Errorf("pkgPath = %q", got)
	}
	if got := fns["join"].(func(string, []string) string)(", ", []string{"a", "b"}); got != "a, b" {
		t.Errorf("join = %q", got)
	}
	indent := fns["indent"].(func(int, string) string)
	if got := indent(4, "a\n\nb\n"); got != "    a\n\n    b\n" {
		t.Errorf("indent = %q", got)
	}
	if got := indent(2, "x"); got != "  x" {
		t.Errorf("indent = %q", got)
	}
}

func TestFuncsReturnsACopy(t *testing.T) {
	t.Parallel()

	fns := render.Funcs()
	delete(fns, "xml")
	if _, ok := render.Funcs()["xml"]; !ok {
		t.Error("Funcs exposes shared state")
	}
}
