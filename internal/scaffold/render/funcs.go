package render

import (
	"fmt"
	"maps"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"
)

// shared is the FuncMap every template gets. It stays small; ecosystems add
// their own functions through New.
var shared = template.FuncMap{
	"camel":        camel,
	"pascal":       pascal,
	"kebab":        kebab,
	"snake":        snake,
	"pkgPath":      pkgPath,
	"join":         join,
	"indent":       indent,
	"xml":          xmlEscape,
	"javaString":   javaString,
	"kotlinString": kotlinString,
	"yamlString":   yamlString,
}

// Funcs returns a copy of the shared FuncMap.
func Funcs() template.FuncMap { return maps.Clone(shared) }

// words splits s into words at separators (anything but letters and digits)
// and at case boundaries: "HTTPServer v2" gives HTTP, Server, v2.
func words(s string) []string {
	var (
		out []string
		cur []rune
	)
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = cur[:0]
		}
	}
	rs := []rune(s)
	for i, r := range rs {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if unicode.IsUpper(r) && len(cur) > 0 {
			prev := cur[len(cur)-1]
			nextLower := i+1 < len(rs) && unicode.IsLower(rs[i+1])
			if !unicode.IsUpper(prev) || nextLower {
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return out
}

func capitalize(w string) string {
	r, size := utf8.DecodeRuneInString(w)
	return string(unicode.ToUpper(r)) + w[size:]
}

func camel(s string) string {
	ws := words(s)
	for i, w := range ws {
		w = strings.ToLower(w)
		if i > 0 {
			w = capitalize(w)
		}
		ws[i] = w
	}
	return strings.Join(ws, "")
}

func pascal(s string) string {
	ws := words(s)
	for i, w := range ws {
		ws[i] = capitalize(strings.ToLower(w))
	}
	return strings.Join(ws, "")
}

func kebab(s string) string { return strings.ToLower(strings.Join(words(s), "-")) }

func snake(s string) string { return strings.ToLower(strings.Join(words(s), "_")) }

// pkgPath turns a dotted package name into a slash path.
func pkgPath(pkg string) string { return strings.ReplaceAll(pkg, ".", "/") }

// join takes the list last so it works in pipelines: {{ .L | join ", " }}.
func join(sep string, list []string) string { return strings.Join(list, sep) }

// indent prefixes every non-empty line of s with n spaces.
func indent(n int, s string) string {
	pad := strings.Repeat(" ", n)
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = pad + l
		}
	}
	return strings.Join(lines, "\n")
}

var xmlReplacer = strings.NewReplacer(
	"&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;", "'", "&#39;",
)

// xmlEscape escapes text for XML element content and attribute values.
func xmlEscape(s string) string { return xmlReplacer.Replace(s) }

// javaString returns s as a quoted Java string literal. Escaping every
// backslash also neutralizes \u sequences, which Java would otherwise
// process before lexing.
func javaString(s string) string { return quote(s, nil) }

// kotlinString returns s as a quoted Kotlin string literal; "$" is escaped
// so it never starts a string template.
func kotlinString(s string) string {
	return quote(s, map[rune]string{'$': `\$`})
}

// quote writes a C-family double-quoted literal with \uXXXX for control
// characters, plus extra per-language escapes.
func quote(s string, extra map[rune]string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		if e, ok := extra[r]; ok {
			b.WriteString(e)
			continue
		}
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if unicode.IsControl(r) {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// yamlString returns s as a double-quoted YAML scalar.
func yamlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if unicode.IsControl(r) {
				if r <= 0xff {
					fmt.Fprintf(&b, `\x%02x`, r)
				} else {
					fmt.Fprintf(&b, `\u%04x`, r)
				}
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
