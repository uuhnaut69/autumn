package app_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const module = "github.com/uuhnaut69/autumn"

// pkgInfo is the subset of `go list -json` the rules need.
type pkgInfo struct {
	ImportPath   string
	Dir          string
	Imports      []string
	TestImports  []string
	XTestImports []string
	Deps         []string
}

// layer classifies a package of this module by its place in the dependency
// rule. name is the facet, ecosystem or stack name where that applies.
func layer(importPath string) (kind, name string) {
	rel, ok := strings.CutPrefix(importPath, module+"/internal/")
	if !ok {
		return "outside", ""
	}
	parts := strings.Split(rel, "/")
	switch parts[0] {
	case "scaffold":
		return "engine", ""
	case "facets", "ecosystems", "stacks":
		if len(parts) < 2 {
			return parts[0], ""
		}
		return parts[0], parts[1]
	default:
		return parts[0], ""
	}
}

// violations checks the spec's dependency rule over direct imports (test
// imports included) and forbids network packages anywhere in the
// transitive dependencies of the engine, facets, ecosystems and stacks.
func violations(pkgs []pkgInfo) []string {
	var out []string
	for i := range pkgs {
		p := &pkgs[i]
		kind, name := layer(p.ImportPath)
		imports := slices.Concat(p.Imports, p.TestImports, p.XTestImports)
		for _, imp := range imports {
			if imp == "net" || strings.HasPrefix(imp, "net/") {
				out = append(out, p.ImportPath+" imports "+imp+": nothing under internal/ may use the network")
			}
			if !strings.HasPrefix(imp, module+"/") {
				continue
			}
			ik, iname := layer(imp)
			if msg := rule(kind, name, ik, iname); msg != "" {
				out = append(out, p.ImportPath+" imports "+imp+": "+msg)
			}
		}
		if kind == "engine" || kind == "facets" || kind == "ecosystems" || kind == "stacks" {
			for _, dep := range p.Deps {
				if dep == "net" || dep == "net/http" {
					out = append(out, p.ImportPath+" depends on "+dep+" (transitively)")
				}
			}
		}
	}
	return out
}

// rule returns why a package of kind/name may not import ik/iname, or "".
func rule(kind, name, ik, iname string) string {
	allowed := map[string][]string{
		"engine":     {"engine"},
		"facets":     {"engine", "facets"},
		"ecosystems": {"engine", "facets", "ecosystems"},
		"stacks":     {"engine", "ecosystems", "facets", "stacks"},
		"cli":        {"engine", "app", "cli", "version"},
	}
	if ik == "cli" && kind != "cli" {
		return "only cmd/autumn may import the CLI"
	}
	ok, constrained := allowed[kind]
	if !constrained {
		return ""
	}
	if !slices.Contains(ok, ik) {
		return kind + " may import only " + strings.Join(ok, ", ")
	}
	if ik == kind && name != iname && (kind == "facets" || kind == "stacks" || kind == "ecosystems") {
		return "a " + strings.TrimSuffix(kind, "s") + " never imports another one"
	}
	return ""
}

func goList(t *testing.T) []pkgInfo {
	t.Helper()
	if testing.Short() {
		t.Skip("runs go list")
	}
	root := moduleRoot(t)
	cmd := exec.CommandContext(t.Context(), "go", "list", "-json", "./internal/...")
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, stderr.String())
	}
	var pkgs []pkgInfo
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p pkgInfo
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func TestDependencyRuleHolds(t *testing.T) {
	t.Parallel()

	pkgs := goList(t)
	if len(pkgs) < 5 {
		t.Fatalf("go list returned only %d packages", len(pkgs))
	}
	for _, v := range violations(pkgs) {
		t.Error(v)
	}
}

func TestDependencyRuleCatchesViolations(t *testing.T) {
	t.Parallel()

	in := func(s string) string { return module + "/internal/" + s }
	tests := []struct {
		name string
		pkg  pkgInfo
	}{
		{"engine imports a stack", pkgInfo{ImportPath: in("scaffold"), Imports: []string{in("stacks/spring")}}},
		{"engine imports a facet", pkgInfo{ImportPath: in("scaffold/render"), Imports: []string{in("facets/compose")}}},
		{"engine test imports the app", pkgInfo{ImportPath: in("scaffold"), XTestImports: []string{in("app")}}},
		{"facet imports a facet", pkgInfo{ImportPath: in("facets/compose"), Imports: []string{in("facets/helpdoc")}}},
		{"facet imports an ecosystem", pkgInfo{ImportPath: in("facets/compose"), Imports: []string{in("ecosystems/jvm")}}},
		{"ecosystem imports a stack", pkgInfo{ImportPath: in("ecosystems/jvm"), Imports: []string{in("stacks/spring")}}},
		{"ecosystem imports another", pkgInfo{ImportPath: in("ecosystems/jvm"), Imports: []string{in("ecosystems/node")}}},
		{"stack imports a stack", pkgInfo{ImportPath: in("stacks/quarkus"), Imports: []string{in("stacks/spring")}}},
		{"stack imports the app", pkgInfo{ImportPath: in("stacks/spring"), Imports: []string{in("app")}}},
		{"cli imports a stack", pkgInfo{ImportPath: in("cli"), Imports: []string{in("stacks/spring")}}},
		{"app imports the cli", pkgInfo{ImportPath: in("app"), Imports: []string{in("cli")}}},
		{"anything imports net/http", pkgInfo{ImportPath: in("cli"), Imports: []string{"net/http"}}},
		{"engine depends on net", pkgInfo{ImportPath: in("scaffold"), Deps: []string{"net"}}},
	}
	for _, tt := range tests {
		if v := violations([]pkgInfo{tt.pkg}); len(v) == 0 {
			t.Errorf("%s: not reported", tt.name)
		}
	}

	allowed := []pkgInfo{
		{ImportPath: in("stacks/spring"), Imports: []string{in("scaffold/option"), in("ecosystems/jvm"), in("facets/compose"), in("stacks/spring/internal")}},
		{ImportPath: in("ecosystems/jvm"), Imports: []string{in("facets/gitignore"), in("scaffold")}},
		{ImportPath: in("cli"), Imports: []string{in("app"), in("scaffold"), in("version")}},
		{ImportPath: in("app"), Imports: []string{in("stacks/spring"), in("facets/compose")}},
	}
	if v := violations(allowed); len(v) != 0 {
		t.Errorf("allowed imports reported: %q", v)
	}
}

// TestEngineCLIAndFacetsNeverNameAStack enforces that the stack-agnostic
// packages contain no stack-specific knowledge.
func TestEngineCLIAndFacetsNeverNameAStack(t *testing.T) {
	t.Parallel()

	root := moduleRoot(t)
	for _, dir := range []string{"internal/scaffold", "internal/cli", "internal/facets"} {
		base := filepath.Join(root, dir)
		if _, err := os.Stat(base); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		err := filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if bytes.Contains(bytes.ToLower(b), []byte("spring")) {
				rel, _ := filepath.Rel(root, p)
				t.Errorf("%s mentions a concrete stack (spring)", filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
