package board

import (
	"fmt"
	"time"
)

// Age says how long something took or waits, in one or two units: 12 min, 3 h, 1 d 4 h.
func Age(d time.Duration) string {
	minutes, hours := int(d.Minutes()), int(d.Hours())
	switch {
	case minutes < 1:
		return "now"
	case hours < 1:
		return fmt.Sprintf("%d min", minutes)
	case hours < 24:
		return fmt.Sprintf("%d h", hours)
	case hours < 72 && hours%24 > 0:
		return fmt.Sprintf("%d d %d h", hours/24, hours%24)
	}
	return fmt.Sprintf("%d d", hours/24)
}
