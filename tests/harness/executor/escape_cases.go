package main

import (
	cases "github.com/envoyproxy/protoc-gen-validate/tests/harness/cases/go"
	"google.golang.org/protobuf/types/known/anypb"
)

// escapeCases check that rule values holding quotes, backslashes, escape-like
// text, line breaks, and non-ASCII characters reach the generated validators
// unchanged.
var escapeCases = []TestCase{
	{"escape - string const - valid", &cases.StringConstEscapes{Val: "a\"b\\c\\u0022d\\u000ae\nf\u00e9\U0001F600"}, 0},
	{"escape - string const - invalid (decoded escapes)", &cases.StringConstEscapes{Val: "a\"b\\c\"d\ne\nf\u00e9\U0001F600"}, 1},
	{"escape - string const - invalid (truncated)", &cases.StringConstEscapes{Val: "a\"b\\c\\u0022d\\u000ae\nf"}, 1},
	{"escape - string const - invalid (empty)", &cases.StringConstEscapes{Val: ""}, 1},

	{"escape - string in - valid (quote)", &cases.StringInEscapes{Val: "a\"b"}, 0},
	{"escape - string in - valid (backslash)", &cases.StringInEscapes{Val: "c\\d"}, 0},
	{"escape - string in - valid (escape text)", &cases.StringInEscapes{Val: "\\u0022"}, 0},
	{"escape - string in - valid (newline)", &cases.StringInEscapes{Val: "e\nf"}, 0},
	{"escape - string in - invalid (decoded escape)", &cases.StringInEscapes{Val: "\""}, 1},
	{"escape - string in - invalid (prefix)", &cases.StringInEscapes{Val: "a"}, 1},
	{"escape - string in - invalid (doubled backslash)", &cases.StringInEscapes{Val: "c\\\\d"}, 1},
	{"escape - string in - invalid (escape text for newline)", &cases.StringInEscapes{Val: "e\\nf"}, 1},

	{"escape - string not in - invalid (quote)", &cases.StringNotInEscapes{Val: "a\"b"}, 1},
	{"escape - string not in - invalid (escape text)", &cases.StringNotInEscapes{Val: "\\u000a"}, 1},
	{"escape - string not in - valid (decoded escape)", &cases.StringNotInEscapes{Val: "\n"}, 0},
	{"escape - string not in - valid (escaped quote)", &cases.StringNotInEscapes{Val: "a\\\"b"}, 0},
	{"escape - string not in - valid (empty)", &cases.StringNotInEscapes{Val: ""}, 0},

	{"escape - string prefix - valid (only)", &cases.StringPrefixEscapes{Val: "\"); x\\"}, 0},
	{"escape - string prefix - valid", &cases.StringPrefixEscapes{Val: "\"); x\\tail"}, 0},
	{"escape - string prefix - invalid", &cases.StringPrefixEscapes{Val: "x"}, 1},
	{"escape - string prefix - invalid (truncated)", &cases.StringPrefixEscapes{Val: "\"); x"}, 1},

	{"escape - string contains - valid", &cases.StringContainsEscapes{Val: "a\\\"\nb"}, 0},
	{"escape - string contains - invalid (no backslash)", &cases.StringContainsEscapes{Val: "a\"\nb"}, 1},
	{"escape - string contains - invalid (escape text for newline)", &cases.StringContainsEscapes{Val: "a\\\"\\nb"}, 1},

	{"escape - string not contains - invalid", &cases.StringNotContainsEscapes{Val: "x\"\\y"}, 1},
	{"escape - string not contains - valid (split)", &cases.StringNotContainsEscapes{Val: "x\"y\\"}, 0},
	{"escape - string not contains - valid (reversed)", &cases.StringNotContainsEscapes{Val: "x\\\"y"}, 0},

	{"escape - string suffix - valid", &cases.StringSuffixEscapes{Val: "abc\\u0022\""}, 0},
	{"escape - string suffix - invalid (decoded escape)", &cases.StringSuffixEscapes{Val: "abc\"\""}, 1},
	{"escape - string suffix - invalid (truncated)", &cases.StringSuffixEscapes{Val: "abc\\u0022"}, 1},

	{"escape - string pattern - valid", &cases.StringPatternQuote{Val: "a\"b\\c"}, 0},
	{"escape - string pattern - invalid (no backslash)", &cases.StringPatternQuote{Val: "a\"bc"}, 1},
	{"escape - string pattern - invalid (no quote)", &cases.StringPatternQuote{Val: "ab\\c"}, 1},

	{"escape - bytes contains - valid", &cases.BytesContainsEscapes{Val: []byte("x\"'\\y")}, 0},
	{"escape - bytes contains - invalid (no backslash)", &cases.BytesContainsEscapes{Val: []byte("x\"'y")}, 1},
	{"escape - bytes contains - invalid (reordered)", &cases.BytesContainsEscapes{Val: []byte("x'\"\\y")}, 1},

	{"escape - bytes prefix - valid", &cases.BytesPrefixEscapes{Val: []byte("\"); \\tail")}, 0},
	{"escape - bytes prefix - invalid", &cases.BytesPrefixEscapes{Val: []byte("tail")}, 1},
	{"escape - bytes prefix - invalid (truncated)", &cases.BytesPrefixEscapes{Val: []byte("\"); ")}, 1},

	{"escape - bytes suffix - valid", &cases.BytesSuffixEscapes{Val: []byte("head\\x41\"")}, 0},
	{"escape - bytes suffix - invalid (decoded escape)", &cases.BytesSuffixEscapes{Val: []byte("headA\"")}, 1},
	{"escape - bytes suffix - invalid (no quote)", &cases.BytesSuffixEscapes{Val: []byte("head\\x41")}, 1},

	{"escape - bytes prefix ignore - valid (empty)", &cases.BytesPrefixEscapesIgnore{}, 0},
	{"escape - bytes prefix ignore - valid", &cases.BytesPrefixEscapesIgnore{Val: []byte("'\"tail")}, 0},
	{"escape - bytes prefix ignore - invalid", &cases.BytesPrefixEscapesIgnore{Val: []byte("\"'tail")}, 1},

	{"escape - any in - valid (quote)", &cases.AnyInEscapes{Val: &anypb.Any{TypeUrl: "type.googleapis.com/a\"b"}}, 0},
	{"escape - any in - valid (backslash)", &cases.AnyInEscapes{Val: &anypb.Any{TypeUrl: "type.googleapis.com/c\\d"}}, 0},
	{"escape - any in - valid (empty)", &cases.AnyInEscapes{}, 0},
	{"escape - any in - invalid (prefix)", &cases.AnyInEscapes{Val: &anypb.Any{TypeUrl: "type.googleapis.com/a"}}, 1},
	{"escape - any in - invalid (doubled backslash)", &cases.AnyInEscapes{Val: &anypb.Any{TypeUrl: "type.googleapis.com/c\\\\d"}}, 1},

	{"escape - any not in - invalid", &cases.AnyNotInEscapes{Val: &anypb.Any{TypeUrl: "type.googleapis.com/a\"b\\u0022"}}, 1},
	{"escape - any not in - valid (decoded escape)", &cases.AnyNotInEscapes{Val: &anypb.Any{TypeUrl: "type.googleapis.com/a\"b\""}}, 0},
	{"escape - any not in - valid (other)", &cases.AnyNotInEscapes{Val: &anypb.Any{TypeUrl: "type.googleapis.com/google.protobuf.Duration"}}, 0},

	{"escape - bytes in low byte - valid", &cases.BytesInLowByte{Val: []byte{0x05, 'a'}}, 0},
	{"escape - bytes in low byte - valid (single)", &cases.BytesInLowByte{Val: []byte{0x0f}}, 0},
	{"escape - bytes in low byte - invalid (truncated)", &cases.BytesInLowByte{Val: []byte{0x05}}, 1},
	{"escape - bytes in low byte - invalid (other)", &cases.BytesInLowByte{Val: []byte{0x5a}}, 1},

	{"escape - string const nul - valid", &cases.StringConstNul{Val: "a\x00b"}, 0},
	{"escape - string const nul - invalid (truncated)", &cases.StringConstNul{Val: "a"}, 1},
	{"escape - string const nul - invalid (empty)", &cases.StringConstNul{Val: ""}, 1},

	{"escape - string in nul - valid", &cases.StringInNul{Val: "ok\x00X"}, 0},
	{"escape - string in nul - valid (lowercase)", &cases.StringInNul{Val: "A\x00a"}, 0},
	{"escape - string in nul - invalid (truncated)", &cases.StringInNul{Val: "ok"}, 1},
	{"escape - string in nul - invalid (hex escape read)", &cases.StringInNul{Val: "A\n"}, 1},
	{"escape - string in nul - invalid (truncated lowercase)", &cases.StringInNul{Val: "A"}, 1},

	{"escape - string not in nul - invalid", &cases.StringNotInNul{Val: "bad\x00x"}, 1},
	{"escape - string not in nul - valid (truncated)", &cases.StringNotInNul{Val: "bad"}, 0},

	{"escape - string prefix nul - valid", &cases.StringPrefixNul{Val: "ab\x00cdXX"}, 0},
	{"escape - string prefix nul - invalid (truncated)", &cases.StringPrefixNul{Val: "abXX"}, 1},

	{"escape - string suffix nul - valid", &cases.StringSuffixNul{Val: "x\x00z"}, 0},
	{"escape - string suffix nul - invalid", &cases.StringSuffixNul{Val: "anything"}, 1},
	{"escape - string suffix nul - invalid (no nul)", &cases.StringSuffixNul{Val: "xz"}, 1},

	{"escape - string contains nul - valid", &cases.StringContainsNul{Val: "xa\x00bx"}, 0},
	{"escape - string contains nul - invalid (truncated)", &cases.StringContainsNul{Val: "xax"}, 1},

	{"escape - string not contains nul - invalid", &cases.StringNotContainsNul{Val: "x\x00evil"}, 1},
	{"escape - string not contains nul - valid (no nul)", &cases.StringNotContainsNul{Val: "evil"}, 0},
	{"escape - string not contains nul - valid (nul only)", &cases.StringNotContainsNul{Val: "x\x00"}, 0},

	{"escape - string in control - valid (delete)", &cases.StringInControl{Val: "\x7fA"}, 0},
	{"escape - string in control - valid (control)", &cases.StringInControl{Val: "\x01F"}, 0},
	{"escape - string in control - invalid (hex escape read)", &cases.StringInControl{Val: "\x1f"}, 1},
	{"escape - string in control - invalid (truncated)", &cases.StringInControl{Val: "\x7f"}, 1},

	{"escape - string const trigraph - valid", &cases.StringConstTrigraph{Val: "a??/b"}, 0},
	{"escape - string const trigraph - invalid (trigraph read)", &cases.StringConstTrigraph{Val: "a\\b"}, 1},

	{"escape - string pattern nul - valid", &cases.StringPatternNul{Val: "a\x00b"}, 0},
	{"escape - string pattern nul - invalid (hex escape read)", &cases.StringPatternNul{Val: "a\x0b"}, 1},
	{"escape - string pattern nul - invalid (no nul)", &cases.StringPatternNul{Val: "ab"}, 1},

	{"escape - bytes const nul - valid", &cases.BytesConstNul{Val: []byte{0x00, 0x01}}, 0},
	{"escape - bytes const nul - invalid (empty)", &cases.BytesConstNul{Val: []byte{}}, 1},
	{"escape - bytes const nul - invalid (nul only)", &cases.BytesConstNul{Val: []byte{0x00}}, 1},

	{"escape - bytes in nul - valid", &cases.BytesInNul{Val: []byte{0x00, 0x02}}, 0},
	{"escape - bytes in nul - invalid (empty)", &cases.BytesInNul{Val: []byte{}}, 1},
	{"escape - bytes in nul - invalid (other)", &cases.BytesInNul{Val: []byte{0x00, 0x03}}, 1},

	{"escape - bytes not in nul - invalid", &cases.BytesNotInNul{Val: []byte{0x00, 0x01}}, 1},
	{"escape - bytes not in nul - valid (empty)", &cases.BytesNotInNul{Val: []byte{}}, 0},
	{"escape - bytes not in nul - valid (other)", &cases.BytesNotInNul{Val: []byte{0x00, 0x03}}, 0},

	{"escape - bytes prefix nul - valid", &cases.BytesPrefixNul{Val: []byte("\x00\x01\x02rest")}, 0},
	{"escape - bytes prefix nul - invalid", &cases.BytesPrefixNul{Val: []byte("anything")}, 1},

	{"escape - bytes suffix nul - valid", &cases.BytesSuffixNul{Val: []byte("x\x00\xff")}, 0},
	{"escape - bytes suffix nul - invalid", &cases.BytesSuffixNul{Val: []byte("anything")}, 1},

	{"escape - bytes contains nul - valid", &cases.BytesContainsNul{Val: []byte("x\x00\x01x")}, 0},
	{"escape - bytes contains nul - invalid", &cases.BytesContainsNul{Val: []byte("anything")}, 1},

	{"escape - repeated string in nul - valid", &cases.RepeatedStringInNul{Val: []string{"y", "ok\x00X"}}, 0},
	{"escape - repeated string in nul - invalid (truncated)", &cases.RepeatedStringInNul{Val: []string{"y", "ok"}}, 1},

	{"escape - map keys in nul - valid", &cases.MapKeysInNul{Val: map[string]string{"ok\x00X": "a", "y": "b"}}, 0},
	{"escape - map keys in nul - invalid (truncated)", &cases.MapKeysInNul{Val: map[string]string{"ok": "a", "y": "b"}}, 1},

	{"escape - ipv4 - invalid (nul suffix)", &cases.StringIPv4{Val: "127.0.0.1\x00attacker"}, 1},
	{"escape - ipv4 - invalid (trailing nul)", &cases.StringIPv4{Val: "127.0.0.1\x00"}, 1},
	{"escape - ipv6 - invalid (nul suffix)", &cases.StringIPv6{Val: "::1\x00attacker"}, 1},
	{"escape - ip - invalid (ipv4 nul suffix)", &cases.StringIP{Val: "10.0.0.1\x00x"}, 1},
	{"escape - ip - invalid (ipv6 nul suffix)", &cases.StringIP{Val: "::1\x00x"}, 1},
	{"escape - address - invalid (ipv4 nul suffix)", &cases.StringAddress{Val: "127.0.0.1\x00attacker"}, 1},
	{"escape - address - invalid (ipv6 nul suffix)", &cases.StringAddress{Val: "::1\x00x"}, 1},
	{"escape - address - invalid (hostname nul suffix)", &cases.StringAddress{Val: "example.com\x00x"}, 1},
	{"escape - address - valid (ipv4)", &cases.StringAddress{Val: "10.0.0.1"}, 0},
}
