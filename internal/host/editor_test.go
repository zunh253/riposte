package host_test

import (
	"slices"
	"testing"

	"github.com/zunh253/riposte/internal/host"
)

func TestEditor(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		env    map[string]string
		system string
		remote bool
		want   []string
	}{
		"your own":           {map[string]string{"EDITOR": "vi"}, "darwin", true, []string{"vi", "/r/a b.md"}},
		"with options":       {map[string]string{"EDITOR": "vi", "VISUAL": "code --wait"}, "linux", false, []string{"code", "--wait", "/r/a b.md"}},
		"a Mac's":            {nil, "darwin", false, []string{"open", "-t", "/r/a b.md"}},
		"Linux":              {nil, "linux", false, []string{"xdg-open", "/r/a b.md"}},
		"nowhere to show it": {nil, "darwin", true, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := host.Editor{Env: func(key string) string { return test.env[key] }, System: test.system, Remote: test.remote}.Command("/r/a b.md")
			if !slices.Equal(got, test.want) || (err != nil) != (test.want == nil) {
				t.Errorf("got %q, %v", got, err)
			}
		})
	}
}
