package java

import (
	"testing"

	pgsgo "github.com/lyft/protoc-gen-star/v2/lang/go"
)

func TestJavaStringLit(t *testing.T) {
	t.Parallel()
	fns := javaFuncs{pgsgo.InitContext(nil)}
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: `""`},
		{name: "plain", input: "foo bar", want: `"foo bar"`},
		{name: "quote", input: `a"b`, want: `"a\"b"`},
		{name: "backslash", input: `a\b`, want: `"a\\b"`},
		{name: "backslash before quote", input: `\"`, want: `"\\\""`},
		{name: "unicode escape text", input: `\u0022`, want: `"\\u0022"`},
		{name: "unicode escape after backslash", input: `\\u000a`, want: `"\\\\u000a"`},
		{name: "newline", input: "a\nb", want: `"a\012b"`},
		{name: "carriage return", input: "a\rb", want: `"a\015b"`},
		{name: "nul before digit", input: "a\x007", want: `"a\0007"`},
		{name: "delete", input: "\x7f", want: `"\177"`},
		{name: "latin", input: "caf\u00e9", want: `"caf\u00e9"`},
		{name: "line separator", input: "\u2028", want: `"\u2028"`},
		{name: "astral", input: "\U0001F600", want: `"\ud83d\ude00"`},
		{name: "regex", input: `^\d+\.\w*$`, want: `"^\\d+\\.\\w*$"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := fns.javaStringLit(test.input); got != test.want {
				t.Errorf("javaStringLit(%q) = %s, want %s", test.input, got, test.want)
			}
		})
	}
}
