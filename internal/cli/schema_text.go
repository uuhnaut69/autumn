package cli

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
)

// writeStack prints a stack's descriptor and options, derived from the
// schema alone. `describe` and `new <stack> --help` share it.
func writeStack(w io.Writer, d *scaffold.Descriptor) error {
	ew := &errWriter{w: w}
	ew.printf("%s (%s)\nKind: %s\n", d.Name, d.ID, d.Kind.Title())
	if d.Description != "" {
		ew.printf("%s\n", d.Description)
	}
	ew.printf("\nUsage:\n  %s new %s [directory] [flags]\n\nOptions:\n", name, d.ID)

	for i := range d.Schema.Options {
		o := &d.Schema.Options[i]
		ew.printf("  --%s\n", o.ID)
		if o.Description != "" {
			ew.printf("      %s\n", o.Description)
		}
		if o.Required && o.Default == nil && o.Derive == nil {
			ew.printf("      required\n")
		}
		if def := describeDefault(o); def != "" {
			ew.printf("      Default: %s\n", def)
		}
		switch o.Kind {
		case option.Enum:
			ids := make([]string, len(o.Choices))
			for i, c := range o.Choices {
				ids[i] = c.ID
			}
			ew.printf("      Choices: %s\n", strings.Join(ids, ", "))
		case option.MultiEnum:
			ew.printf("      Comma-separated; choices are listed below\n")
		case option.String, option.Bool:
		}
	}

	for i := range d.Schema.Options {
		if o := &d.Schema.Options[i]; o.Kind == option.MultiEnum && len(o.Choices) > 0 {
			writeCatalog(ew, o)
		}
	}
	return ew.err
}

func describeDefault(o *option.Option) string {
	switch {
	case o.Derive != nil:
		return "derived from other options"
	case o.Default == nil && o.Kind == option.Bool:
		return "false"
	case o.Default == nil:
		return ""
	}
	switch v := o.Default.(type) {
	case string:
		if v == "" {
			return ""
		}
		return fmt.Sprintf("%q", v)
	case []string:
		if len(v) == 0 {
			return ""
		}
		return strings.Join(v, ",")
	default:
		return fmt.Sprint(v)
	}
}

// writeCatalog lists a multi-enum option's choices grouped by category, in
// the order categories first appear.
func writeCatalog(ew *errWriter, o *option.Option) {
	ew.printf("\n%s (--%s)\n", titleCase(o.Label()), o.ID)
	var order []string
	groups := map[string][]option.Choice{}
	for _, c := range o.Choices {
		if _, seen := groups[c.Category]; !seen {
			order = append(order, c.Category)
		}
		groups[c.Category] = append(groups[c.Category], c)
	}
	// One tabwriter for all categories keeps the columns aligned; category
	// headings have no tab, which ends a column block, so headings are
	// written as cells too, and the padding this leaves after them is
	// trimmed.
	var buf bytes.Buffer
	tw := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)
	for _, cat := range order {
		indent := "  "
		if cat != "" {
			_, _ = fmt.Fprintf(tw, "  %s\t\n", cat)
			indent = "    "
		}
		for _, c := range groups[cat] {
			text := c.Name
			if c.Description != "" {
				text += ": " + c.Description
			}
			_, _ = fmt.Fprintf(tw, "%s%s\t%s\n", indent, c.ID, text)
		}
	}
	_ = tw.Flush()
	for line := range strings.Lines(buf.String()) {
		ew.printf("%s\n", strings.TrimRight(line, " \n"))
	}
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// errWriter keeps the first write error so formatting code stays linear.
type errWriter struct {
	w   io.Writer
	err error
}

func (e *errWriter) Write(p []byte) (int, error) {
	if e.err != nil {
		return 0, e.err
	}
	n, err := e.w.Write(p)
	e.err = err
	return n, err
}

func (e *errWriter) printf(format string, args ...any) {
	_, _ = fmt.Fprintf(e, format, args...)
}
