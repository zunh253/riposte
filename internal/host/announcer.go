package host

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/disk"
	"github.com/zunh253/riposte/internal/program"
)

// ErrNoWay says that this computer can't make itself heard, or that you aren't at it.
var ErrNoWay = errors.New("no way to announce it")

// Announcer shows notifications and plays sounds with the tools of the system.
type Announcer struct {
	Run program.Runner
	// System is the operating system, the way Go calls it.
	System string
	// Remote says that you're connected from another computer, so nobody sees or hears what happens here.
	Remote bool
	// Folder is where the sounds are kept, because players want a file.
	Folder string
}

// Notify shows a notification.
func (a Announcer) Notify(ctx context.Context, it alert.Alert) error {
	if a.Remote {
		return ErrNoWay
	}
	name, args := "notify-send", []string{"--app-name=Riposte", "--", it.Title, plainText(it.Text)}
	if a.System == "darwin" {
		// The texts are arguments and not a part of the script, so whatever they say stays text.
		name, args = "osascript", []string{
			"-e", "on run texts", "-e", "display notification (item 2 of texts) with title (item 1 of texts)", "-e", "end run", "--", it.Title, it.Text,
		}
	}
	if _, err := a.Run(ctx, name, args...); err != nil {
		return fmt.Errorf("show a notification: %w", err)
	}
	return nil
}

// plainText keeps desktops on Linux from reading tags in the text.
func plainText(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}

// Play plays the sound of an alert and waits until it's over.
func (a Announcer) Play(ctx context.Context, kind alert.Kind) error {
	if a.Remote {
		return ErrNoWay
	}
	path, sound := filepath.Join(a.Folder, string(kind)+".wav"), Sound(kind)
	if there, err := os.ReadFile(path); err != nil || !bytes.Equal(there, sound) { //nolint:gosec // G304: the path is the program's own
		if err := disk.Write(path, sound); err != nil {
			return err
		}
	}
	players := []string{"pw-play", "paplay", "aplay"}
	if a.System == "darwin" {
		players = []string{"afplay"}
	}
	var problems error
	for _, player := range players {
		_, err := a.Run(ctx, player, path)
		if err == nil {
			return nil
		}
		problems = errors.Join(problems, err)
	}
	return fmt.Errorf("play a sound: %w", problems)
}
