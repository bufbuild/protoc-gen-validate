package cc

import (
	"testing"

	pgsgo "github.com/lyft/protoc-gen-star/v2/lang/go"
)

func TestCStringLit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: `""`},
		{name: "plain", input: "foo bar", want: `"foo bar"`},
		{name: "quote", input: `a"b`, want: `"a\"b"`},
		{name: "backslash", input: `a\b`, want: `"a\\b"`},
		{name: "trigraph", input: "??/", want: `"\?\?/"`},
		{name: "nul before hex digit", input: "ok\x00X", want: `"ok\000X"`},
		{name: "nul before letter", input: "A\x00a", want: `"A\000a"`},
		{name: "nul before digit", input: "\x007", want: `"\0007"`},
		{name: "control before hex digit", input: "\x01F", want: `"\001F"`},
		{name: "delete before hex digit", input: "\x7fA", want: `"\177A"`},
		{name: "newline", input: "a\nb", want: `"a\012b"`},
		{name: "utf8", input: "caf\u00e9", want: `"caf\303\251"`},
		{name: "high byte", input: "\xff", want: `"\377"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := cStringLit(test.input); got != test.want {
				t.Errorf("cStringLit(%q) = %s, want %s", test.input, got, test.want)
			}
		})
	}
}

func TestLitKeepsLength(t *testing.T) {
	t.Parallel()
	fns := CCFuncs{pgsgo.InitContext(nil)}
	tests := []struct {
		name  string
		input interface{}
		want  string
	}{
		{name: "string", input: "ok\x00X", want: `::std::string("ok\000X", 4)`},
		{name: "empty string", input: "", want: `::std::string("", 0)`},
		{name: "bytes", input: []byte{0x00, 0x01, 0xff}, want: `::std::string("\000\001\377", 3)`},
		{name: "int", input: int64(-7), want: "-7"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := fns.lit(test.input); got != test.want {
				t.Errorf("lit(%#v) = %s, want %s", test.input, got, test.want)
			}
		})
	}
}

func TestQuote(t *testing.T) {
	t.Parallel()
	fns := CCFuncs{pgsgo.InitContext(nil)}
	tests := []struct {
		name  string
		input interface{}
		want  string
	}{
		{name: "string", input: "a\x00\"b", want: `"a\x00\"b"`},
		{name: "bytes", input: []byte{0x00, 'A'}, want: `"\x00A"`},
		{name: "int32", input: int32(5), want: "5"},
		{name: "uint32", input: uint32(65), want: "65"},
		{name: "float32", input: float32(1.5), want: "1.500000F"},
		{name: "double", input: 2.25, want: "2.25"},
		{name: "bool", input: true, want: "true"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := fns.quote(test.input); got != test.want {
				t.Errorf("quote(%#v) = %s, want %s", test.input, got, test.want)
			}
		})
	}
}
