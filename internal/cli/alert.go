package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/tui"
)

// alert shows and plays at the same time. One of both is enough to get your attention.
func (w World) alert(ctx context.Context, it alert.Alert, notify, sound bool) error {
	played := make(chan error, 1)
	if sound {
		go func() { played <- w.Announcer.Play(ctx, it.Kind) }()
	}
	var err1, err2 error
	if notify {
		err1 = w.Announcer.Notify(ctx, it)
	}
	if sound {
		err2 = <-played
	}
	if notify && err1 == nil || sound && err2 == nil {
		return nil
	}
	return errors.Join(err1, err2)
}

type alertCommand struct {
	Kind alert.Kind `arg:"" optional:"" default:"needed" enum:"needed,new,merged" help:"needed, new or merged."`
}

const (
	// timeToLeave is for going to another window, because you don't get alerts about what you're looking at.
	timeToLeave = 5 * time.Second
	// timeToNotice is how long a report stays in the terminal.
	timeToNotice = 10 * time.Second
)

// Run announces something that isn't true, in the same way as the dashboard does.
func (c alertCommand) Run(ctx context.Context, world World) error {
	settings, err := world.settings()
	if errors.Is(err, config.ErrMissing) {
		settings.Alerts = config.Alerts{Notify: true, Sound: true}
	} else if err != nil {
		return err
	}
	wish := settings.Alerts
	if !wish.Notify && !wish.Sound {
		return world.print("Notifications and sounds are switched off in the configuration.\n")
	}
	it := map[alert.Kind]alert.Alert{
		alert.Needed: {Kind: alert.Needed, Title: "Claude asks about web-app#95", Text: "Round months up, or leave them out? (only a test)"},
		alert.New:    {Kind: alert.New, Title: "New from Mina", Text: "api#121 Rate limit the export endpoint (only a test)"},
		alert.Merged: {Kind: alert.Merged, Title: "Merged: design-kit#166", Text: "Tooltips for touch screens (only a test)"},
	}[c.Kind]
	if err := world.print("Go to another window. The alert comes in 5 seconds.\n"); err != nil {
		return err
	}
	if err := pause(ctx, timeToLeave); err != nil {
		return err
	}
	if !world.Parts.InRex || !world.Terminal {
		if err := world.alert(ctx, it, wish.Notify, wish.Sound); err != nil {
			return world.print("\aNothing but the terminal's bell works here: " + err.Error() + ".\n")
		}
		return nil
	}
	if !wish.Notify {
		return world.print("Rex plays the sounds, so there are none while notifications are switched off.\n")
	}
	const id = "test"
	if err := world.print(tui.Report(id, it)); err != nil {
		return err
	}
	return errors.Join(pause(ctx, timeToNotice), world.print(tui.Withdraw(id)+"Rex decides how it looks and sounds: Settings > Notifications > Program Activity.\n"))
}

func pause(ctx context.Context, how time.Duration) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("wait: %w", ctx.Err())
	case <-time.After(how):
		return nil
	}
}
