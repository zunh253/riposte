package cli

import (
	"context"
	"errors"
	"fmt"
)

// Shortcut is the file that adds what needs you to Rex's command palette.
type Shortcut interface {
	Path() string
	// Current reports whether the file is there and up to date.
	Current() (bool, error)
	// Loaded reports whether Rex's configuration loads it.
	Loaded() bool
	Save() error
}

// offerShortcut writes a file for Rex after a yes. Loading it is up to you, because that's your configuration.
func (w World) offerShortcut(ctx context.Context, yes bool) error {
	if w.Shortcut == nil {
		return nil
	}
	current, err := w.Shortcut.Current()
	if err != nil { // the shortcut is an extra, so this doesn't stop the setup
		return w.print(fmt.Sprintf("💡 No shortcut for Rex: %v\n", err))
	}
	loaded := w.Shortcut.Loaded()
	if current && loaded {
		return nil
	}
	if !current {
		question := "Add a shortcut for Rex that lists what needs you from any tab?"
		if loaded {
			question = "Update the shortcut for Rex?"
		}
		if !yes {
			yes, _ = w.confirm(ctx, question)
		}
		if !yes {
			return errors.Join(ctx.Err(), w.print("You can do it later with `riposte setup`.\n"))
		}
		if err := w.Shortcut.Save(); err != nil {
			return err
		}
		if err := w.print("✅ Saved as " + w.Shortcut.Path() + "\n"); err != nil {
			return err
		}
	}
	if loaded {
		return w.print("   `rex config reload` makes Rex use it.\n")
	}
	return w.print(fmt.Sprintf(`
Your Rex configuration is yours, so two steps are left to do:

1. Add this to %s, with any key you like:

   require("riposte")
   rex.bind("shift+cmd+r", "riposte")

2. Run `+"`rex config reload`"+`. From then on the key works in every tab. On a phone, look for
   "Pull requests that need you" in the command palette.
`, w.Place.Rex()))
}
