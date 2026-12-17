package jvm

import (
	"fmt"
	"strings"
	"text/template"
	"unicode"
)

// funcs are the JVM ecosystem's template functions, on top of the shared
// FuncMap.
var funcs = template.FuncMap{
	"groovyString": groovyString,
}

// groovyString returns s as a single-quoted Groovy string literal, which
// never interpolates "$".
func groovyString(s string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for _, r := range s {
		switch r {
		case '\'':
			b.WriteString(`\'`)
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
	b.WriteByte('\'')
	return b.String()
}
