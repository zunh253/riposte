package rex_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/host/rex"
)

func TestSessions(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		answer string
		err    error
		want   []string
		fails  bool
	}{
		"two":      {`{"sessions":[{"session_id":"session:1","label":"web-app"},{"session_id":"session:2","label":"a\u001b[2Jpi"}]}`, nil, []string{"web-app", "api"}, false},
		"none":     {`{"sessions":[]}`, nil, nil, false},
		"no Rex":   {"", errors.New("rex isn't installed"), nil, true},
		"odd text": {"nothing", nil, nil, true},
	} {
		run := func(_ context.Context, name string, args ...string) ([]byte, error) {
			if command := name + " " + strings.Join(args, " "); command != "rex session ls --json --autostart=false" {
				t.Errorf("ran %s", command)
			}
			return []byte(test.answer), test.err
		}
		got, err := rex.Rex{Run: run}.Sessions(t.Context())
		if diff := cmp.Diff(test.want, got); diff != "" || (err != nil) != test.fails {
			t.Errorf("%s: %s, %v", name, diff, err)
		}
	}
}
