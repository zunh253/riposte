package clean_test

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/zunh253/riposte/internal/clean"
)

func TestText(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ in, want string }{
		"plain":                  {"Mark months – ok? 日本語 🎉", "Mark months – ok? 日本語 🎉"},
		"line breaks and tabs":   {"a\r\nb\rc\n\td\u2028e", "a\nb\nc\n\td\ne"},
		"clear the screen":       {"before\x1b[2J\x1b[Hafter", "beforeafter"},
		"colours":                {"\x1b[1;31mred\x1b[0m", "red"},
		"window title":           {"a\x1b]0;hacked\x07b", "ab"},
		"link":                   {"\x1b]8;;https://evil.example\x1b\\click\x1b]8;;\x1b\\", "click"},
		"clipboard":              {"\x1b]52;c;cm0gLXJm\x07done", "done"},
		"one-character codes":    {"a\u009b31mb\u009d0;x\u009cc", "abc"},
		"character set":          {"\x1b(0lqk", "lqk"},
		"unfinished code":        {"a\x1b]0;the rest stays visible", "a]0;the rest stays visible"},
		"code in a code":         {"a\x1b[\x1b[31m31mb", "a[31mb"},
		"bell and backspace":     {"a\a\b\x00\x7fb", "ab"},
		"reversed direction":     {"invoice\u202egpj.exe", "invoicegpj.exe"},
		"isolated direction":     {"\u2067abc\u2069\u200f", "abc"},
		"invisible characters":   {"ad\u200bm\u2060in\u00ad\ufeff", "admin"},
		"hidden tag characters":  {"hi\U000e0041\U000e0042", "hi"},
		"hidden variation marks": {"hi\ufe0f\U000e0101", "hi"},
		"filler letters":         {"a\u3164\u115fb", "ab"},
		"broken encoding":        {"a\xffb", "a�b"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := clean.Text(test.in); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestLine(t *testing.T) {
	t.Parallel()
	if got := clean.Line("  two\r\nlines\t and\u2029more  "); got != "two lines and more" {
		t.Errorf("got %q", got)
	}
}

func TestURL(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"https://github.com/acme/web-app/runs/1?a=b#c": "https://github.com/acme/web-app/runs/1?a=b#c",
		"http://ci.acme.example/1":                     "http://ci.acme.example/1",
		"":                                             "",
		"javascript:alert(1)":                          "",
		"file:///etc/passwd":                           "",
		"https://github.com@evil.example/":             "",
		"https://acme.example/\x1b[2J":                 "",
		"not a link":                                   "",
	} {
		if got := clean.URL(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func FuzzText(f *testing.F) {
	for _, seed := range []string{"a\x1b[2Jb", "\x1b]8;;x\x1b\\", "\x1b\x1b[[mm", "\u202e\u009b", "\xff\x1b(", "a\r\nb"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, in string) {
		got := clean.Text(in)
		if !utf8.ValidString(got) {
			t.Errorf("%q became the invalid %q", in, got)
		}
		for _, r := range got {
			if (unicode.IsControl(r) && r != '\n' && r != '\t') || unicode.Is(unicode.Bidi_Control, r) {
				t.Errorf("%q still has %U in %q", in, r, got)
			}
		}
		if again := clean.Text(got); again != got {
			t.Errorf("%q changes again from %q to %q", in, got, again)
		}
		if line := clean.Line(in); strings.ContainsAny(line, "\n\t") {
			t.Errorf("%q became the several lines %q", in, line)
		}
	})
}
