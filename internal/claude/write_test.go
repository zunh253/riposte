package claude_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/zunh253/riposte/internal/claude"
)

func TestPen(t *testing.T) {
	t.Parallel()
	var folder, input string
	var ran []string
	pen := func(answer string, err error) claude.Pen {
		return claude.Pen{Folder: "/reports", Feed: func(_ context.Context, in, read, name string, args ...string) ([]byte, error) {
			folder, input, ran = in, read, append([]string{name}, args...)
			return []byte(answer), err
		}}
	}
	text, err := pen("\n## Shipped\n\nFaster\x1b[2J.\n", nil).Write(t.Context(), "Write.", "the facts")
	if err != nil || text != "## Shipped\n\nFaster." {
		t.Errorf("%q, %v", text, err)
	}
	if folder != "/reports" || input != "the facts" || slices.Contains(ran, "the facts") {
		t.Errorf("in %s, read %q, ran %q", folder, input, ran)
	}
	if i := slices.Index(ran, "--tools"); i < 0 || ran[i+1] != "" {
		t.Errorf("Claude may have tools: %q", ran)
	}
	for _, want := range []string{"--strict-mcp-config", "--no-session-persistence", "--setting-sources", "--disable-slash-commands"} {
		if !slices.Contains(ran, want) {
			t.Errorf("%s is missing in %q", want, ran)
		}
	}
	if _, err := pen("", errors.New("no connection")).Write(t.Context(), "", ""); err == nil || !strings.Contains(err.Error(), "no connection") {
		t.Errorf("got %v", err)
	}
	if _, err := pen(" \n", nil).Write(t.Context(), "", ""); err == nil {
		t.Error("an empty answer counts as a report")
	}
}
