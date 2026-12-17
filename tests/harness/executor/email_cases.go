package main

import (
	cases "github.com/envoyproxy/protoc-gen-validate/tests/harness/cases/go"
)

// emailDisplayNameCases check that text before an angle-bracketed email
// address must be a valid display name.
var emailDisplayNameCases = []TestCase{
	{"email display name - valid (words)", &cases.StringEmail{Val: "John Smith <foo@bar.com>"}, 0},
	{"email display name - valid (empty)", &cases.StringEmail{Val: "<foo@bar.com>"}, 0},
	{"email display name - valid (quoted)", &cases.StringEmail{Val: "\"Smith, John\" <foo@bar.com>"}, 0},
	{"email display name - valid (dots)", &cases.StringEmail{Val: "J. R. R. Tolkien <foo@bar.com>"}, 0},
	{"email display name - valid (spaces and tab)", &cases.StringEmail{Val: "  Name\t<foo@bar.com>"}, 0},
	{"email display name - valid (no space)", &cases.StringEmail{Val: "Name<foo@bar.com>"}, 0},
	{"email display name - valid (non-ascii)", &cases.StringEmail{Val: "Caf\u00e9 <foo@bar.com>"}, 0},

	{"email display name - invalid (crlf header)", &cases.StringEmail{Val: "\r\nBcc: victim@example.com <a@b.com>"}, 1},
	{"email display name - invalid (header)", &cases.StringEmail{Val: "Bcc: victim@example.com <a@b.com>"}, 1},
	{"email display name - invalid (no open bracket)", &cases.StringEmail{Val: "a@b.com>"}, 1},
	{"email display name - invalid (nul)", &cases.StringEmail{Val: "\x00Bcc <a@b.com>"}, 1},
	{"email display name - invalid (crlf)", &cases.StringEmail{Val: "Name\r\n<a@b.com>"}, 1},
	{"email display name - invalid (open bracket)", &cases.StringEmail{Val: "<<a@b.com>"}, 1},
	{"email display name - invalid (two addresses)", &cases.StringEmail{Val: "a <b> <a@b.com>"}, 1},
	{"email display name - invalid (comma)", &cases.StringEmail{Val: "Na,me <a@b.com>"}, 1},
	{"email display name - invalid (semicolon)", &cases.StringEmail{Val: "Na;me <a@b.com>"}, 1},
	{"email display name - invalid (at sign)", &cases.StringEmail{Val: "a@b <a@b.com>"}, 1},
	{"email display name - invalid (unterminated quote)", &cases.StringEmail{Val: "\"unterminated <a@b.com>"}, 1},
	{"email display name - invalid (crlf in quote)", &cases.StringEmail{Val: "\"q\r\n\" <a@b.com>"}, 1},
	{"email display name - invalid (trailing text)", &cases.StringEmail{Val: "junk <a@b.com> trailing"}, 1},
	{"email display name - invalid (wrapped)", &cases.StringEmail{Val: "x<a@b.com>y"}, 1},
}
