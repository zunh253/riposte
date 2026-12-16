// Package clean makes text that other people wrote safe to show in a terminal and to store.
package clean

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

// Text cleans text of several lines. Line breaks and tabs stay.
func Text(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case r == '\r' || r == '\u2028' || r == '\u2029':
			return '\n'
		case isUnsafe(r):
			return -1
		}
		return r
	}, withoutCodes(s))
}

// Line cleans text that belongs on one line. Everything that would break the line becomes one space.
func Line(s string) string {
	return strings.Join(strings.Fields(Text(s)), " ")
}

// URL returns the address if it's a plain web address, and nothing otherwise.
func URL(s string) string {
	parsed, err := url.Parse(s)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.User != nil {
		return ""
	}
	return Line(parsed.String())
}

// withoutCodes removes complete terminal codes. An incomplete one loses only its control characters afterwards: taking
// the rest of the text with it would let someone hide what follows.
func withoutCodes(s string) string {
	if !strings.ContainsAny(s, "\x1b\u0090\u0098\u009b\u009d\u009e\u009f") {
		return s
	}
	codes := regexp.MustCompile(
		`(?:\x1b\[|\x{9b})[0-?]*[ -/]*[@-~]` + // colours, cursor movement, clearing
			`|(?:\x1b[\]PX^_]|[\x{90}\x{98}\x{9d}-\x{9f}])[^\x07\x1b\x{9c}\n]*(?:\x07|\x1b\\|\x{9c})` + // titles, links, clipboard
			`|\x1b[ -/]+[0-~]`) // character sets
	return codes.ReplaceAllString(s, "")
}

// isUnsafe finds characters that control the terminal, change the direction of text, or can't be seen.
func isUnsafe(r rune) bool {
	return unicode.Is(unicode.Cc, r) ||
		(unicode.Is(unicode.Cf, r) && !unicode.Is(unicode.Prepended_Concatenation_Mark, r)) ||
		unicode.In(r, unicode.Variation_Selector, unicode.Other_Default_Ignorable_Code_Point)
}
