// Package host knows the computer that Riposte runs on.
package host

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/zunh253/riposte/internal/program"
)

// ErrElsewhere says that you're looking at another device, so a page that opens on this computer is of no use to you.
var ErrElsewhere = errors.New("the device that you're using doesn't let Riposte open pages. Tap the link in the details, or turn on Remote Control in its Rex settings")

// Browser opens web pages.
type Browser struct {
	Run program.Runner
	// Device opens a page on the device that shows this terminal, such as your phone. It's nil outside of Rex.
	Device func(ctx context.Context, page string) error
	// System is the operating system, the way Go calls it.
	System string
	// Remote says that you're connected from another computer, so a browser here is of no use to you.
	Remote bool
}

// Open shows a page of GitHub. Other addresses are refused, because they'd come from somewhere else.
func (b Browser) Open(ctx context.Context, page string) error {
	if address, err := url.Parse(page); err != nil || address.Scheme != "https" || address.Host != "github.com" {
		return errors.New("only pages on GitHub can be opened")
	}
	if b.Device != nil {
		if err := b.Device(ctx, page); err == nil || errors.Is(err, ErrElsewhere) {
			return err
		}
	}
	opener := "xdg-open"
	if b.System == "darwin" {
		opener = "open"
	}
	if b.Remote {
		return fmt.Errorf("the browser isn't on this computer. The link in the details works, or open %s", page)
	}
	if _, err := b.Run(ctx, opener, page); err != nil {
		return fmt.Errorf("open %s in the browser: %w", page, err)
	}
	return nil
}
