package spring

import "testing"

func TestPropertiesValue(t *testing.T) {
	t.Parallel()

	tests := []struct{ in, want string }{
		{"demo", "demo"},
		{"a=b: c#d!", "a=b: c#d!"},
		{`back\slash`, `back\\slash`},
		{"line1\nline2\r\ttab", `line1\nline2\r\ttab`},
		{"  leading", `\  leading`},
		{"café", "café"},
	}
	for _, tt := range tests {
		if got := propertiesValue(tt.in); got != tt.want {
			t.Errorf("propertiesValue(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
