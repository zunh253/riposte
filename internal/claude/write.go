package claude

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/program"
)

// Pen lets Claude write sentences.
type Pen struct {
	Feed program.Feeder
	// Folder is where Claude runs. It should have nothing that could influence it.
	Folder string
}

// Write asks Claude once. It gets no tools and none of your settings, so a text by somebody else can't make it do
// anything but write. The conversation isn't kept.
func (p Pen) Write(ctx context.Context, instructions, facts string) (string, error) {
	out, err := p.Feed(ctx, p.Folder, facts, "claude", "--print", "--model", "sonnet", "--tools", "", "--strict-mcp-config",
		"--setting-sources", "", "--disable-slash-commands", "--no-session-persistence", "--system-prompt", instructions)
	if err != nil {
		return "", fmt.Errorf("ask Claude for the sentences: %w", err)
	}
	text := strings.TrimSpace(clean.Text(string(out)))
	if text == "" {
		return "", errors.New("ask Claude for the sentences: it said nothing")
	}
	return text, nil
}
