package jvm_test

import (
	"testing"

	"github.com/uuhnaut69/autumn/internal/ecosystems/jvm"
)

func TestValidatePackage(t *testing.T) {
	t.Parallel()

	valid := []string{"com.example.demo", "demo", "com.example.my_app", "org.acme.v2", "a.B.c", "_x.y"}
	for _, s := range valid {
		if err := jvm.ValidatePackage(s); err != nil {
			t.Errorf("ValidatePackage(%q) = %v, want nil", s, err)
		}
	}
	invalid := []string{
		"", "com..example", ".com", "com.", "com.example.demo-app", "com.2fast",
		"com.class", "com.example.int", "org.null", "com.true", "com.fun", "com.val",
		"café.app", "com example", "com/example", "_",
		"dollar$notkotlin", "$", "com.a$b",
	}
	for _, s := range invalid {
		if err := jvm.ValidatePackage(s); err == nil {
			t.Errorf("ValidatePackage(%q) = nil, want an error", s)
		}
	}
}

func TestValidateCoordinate(t *testing.T) {
	t.Parallel()

	valid := []string{"com.example", "demo", "demo-app", "my_app", "Demo.App2"}
	for _, s := range valid {
		if err := jvm.ValidateCoordinate(s); err != nil {
			t.Errorf("ValidateCoordinate(%q) = %v", s, err)
		}
	}
	invalid := []string{"", "com..example", ".demo", "demo.", "demo app", "démo", "a/b", "a:b", "a${x}"}
	for _, s := range invalid {
		if err := jvm.ValidateCoordinate(s); err == nil {
			t.Errorf("ValidateCoordinate(%q) = nil, want an error", s)
		}
	}
}

func TestValidateVersion(t *testing.T) {
	t.Parallel()

	for _, s := range []string{"0.0.1-SNAPSHOT", "1.0", "2.3.4+build.5", "1.0_rc1"} {
		if err := jvm.ValidateVersion(s); err != nil {
			t.Errorf("ValidateVersion(%q) = %v", s, err)
		}
	}
	for _, s := range []string{"", "1 0", "1/0", "1.0<", "${v}", "ü"} {
		if err := jvm.ValidateVersion(s); err == nil {
			t.Errorf("ValidateVersion(%q) = nil, want an error", s)
		}
	}
}

func TestDerivePackage(t *testing.T) {
	t.Parallel()

	tests := []struct{ group, artifact, want string }{
		{"com.example", "demo", "com.example.demo"},
		{"com.example", "demo-app", "com.example.demoapp"},
		{"com.example", "MyService", "com.example.myservice"},
		{"com.example", "class", "com.example.class_"},
		{"com.example", "2fast", "com.example._2fast"},
		{"org.acme", "demo.app", "org.acme.demo.app"},
		{"com.Example", "my_app", "com.example.my_app"},
		{"com.example", "---", "com.example"},
		{"", "demo", "demo"},
		{"com.example", "café", "com.example.caf"},
	}
	for _, tt := range tests {
		got := jvm.DerivePackage(tt.group, tt.artifact)
		if got != tt.want {
			t.Errorf("DerivePackage(%q, %q) = %q, want %q", tt.group, tt.artifact, got, tt.want)
		}
		if err := jvm.ValidatePackage(got); err != nil {
			t.Errorf("derived package %q is invalid: %v", got, err)
		}
	}
}

func TestLanguages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		id        jvm.LanguageID
		sourceDir string
		ext       string
	}{
		{jvm.Java, "java", ".java"},
		{jvm.Kotlin, "kotlin", ".kt"},
	}
	for _, tt := range tests {
		l, err := jvm.LanguageFor(tt.id)
		if err != nil {
			t.Fatal(err)
		}
		if l.ID != tt.id || l.SourceDir != tt.sourceDir || l.Ext != tt.ext || l.Name == "" {
			t.Errorf("LanguageFor(%q) = %+v", tt.id, l)
		}
	}
	if _, err := jvm.LanguageFor("groovy"); err == nil {
		t.Error("unknown language accepted")
	}
}

func TestClassName(t *testing.T) {
	t.Parallel()

	tests := []struct{ in, want string }{
		{"demo", "Demo"},
		{"demo-app", "DemoApp"},
		{"my_service v2", "MyServiceV2"},
		{"DemoService", "DemoService"},
		{"2fast", "App2fast"},
		{"café", "Caf"},
		{"---", "App"},
		{"class", "Class"},
	}
	for _, tt := range tests {
		if got := jvm.ClassName(tt.in); got != tt.want {
			t.Errorf("ClassName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestDeriveArtifact(t *testing.T) {
	t.Parallel()

	tests := []struct{ name, want string }{
		{"demo", "demo"},
		{"MyApp", "MyApp"},
		{"demo-app.core", "demo-app.core"},
		{"My App", "My-App"},
		{"  hello,   world!  ", "hello-world"},
		{"a..b", "a.b"},
		{".hidden-", "hidden"},
		{"café", "caf"},
		{"日本", "日本"}, // nothing usable: left as is, so validation names it
	}
	for _, tt := range tests {
		got := jvm.DeriveArtifact(tt.name)
		if got != tt.want {
			t.Errorf("DeriveArtifact(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}
