package host_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zunh253/riposte/internal/host"
)

const page = "https://github.com/acme/api/pull/121"

func TestOpen(t *testing.T) {
	t.Parallel()
	works := func(context.Context, string) error { return nil }
	fails := func(context.Context, string) error { return errors.New("no Remote Control") }
	phone := func(context.Context, string) error { return host.ErrElsewhere }
	for name, test := range map[string]struct {
		browser host.Browser
		page    string
		ran     string
		wrong   string
	}{
		"on a Mac":              {host.Browser{System: "darwin"}, page, "open " + page, ""},
		"on Linux":              {host.Browser{System: "linux"}, page, "xdg-open " + page, ""},
		"on your device":        {host.Browser{System: "darwin", Device: works}, page, "", ""},
		"device can't":          {host.Browser{System: "darwin", Device: fails}, page, "open " + page, ""},
		"a phone can't":         {host.Browser{System: "darwin", Device: phone}, page, "", "Tap the link"},
		"from another computer": {host.Browser{System: "linux", Remote: true}, page, "", "isn't on this computer"},
		"another site":          {host.Browser{System: "darwin"}, "https://example.com", "", "only pages on GitHub"},
		"a file":                {host.Browser{System: "darwin"}, "file:///etc/passwd", "", "only pages on GitHub"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ran := ""
			test.browser.Run = func(_ context.Context, name string, args ...string) ([]byte, error) {
				ran = strings.Join(append([]string{name}, args...), " ")
				return nil, nil
			}
			err := test.browser.Open(t.Context(), test.page)
			if (err == nil) != (test.wrong == "") || (err != nil && !strings.Contains(err.Error(), test.wrong)) {
				t.Errorf("said %v", err)
			}
			if ran != test.ran {
				t.Errorf("ran %q", ran)
			}
		})
	}
}
