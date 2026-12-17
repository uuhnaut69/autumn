package spring

import (
	"strings"
	"text/template"
)

// funcs are the Spring stack's template functions, on top of the shared
// FuncMap.
var funcs = template.FuncMap{
	"propertiesValue": propertiesValue,
}

// propertiesValue escapes s for use as a value in a .properties file.
func propertiesValue(s string) string {
	var b strings.Builder
	for i, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case ' ':
			if i == 0 {
				b.WriteString(`\ `)
			} else {
				b.WriteRune(r)
			}
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
