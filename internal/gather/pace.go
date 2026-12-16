package gather

import (
	"time"

	"github.com/zunh253/riposte/internal/pull"
)

const (
	watched   = time.Minute
	unwatched = 5 * time.Minute
	// scarce is the budget below which your other tools need what's left more than the list does.
	scarce = 500
	slow   = 10 * time.Minute
	// spare is what's left for the skills when nearly everything is used up.
	spare = 50
)

// Pace says how long to wait until the next refresh, and whether that's slower than usual to save budget.
func Pace(budget pull.Budget, focused bool, now time.Time) (pause time.Duration, saving bool) {
	known := !budget.Until.IsZero() && now.Before(budget.Until)
	switch {
	case known && budget.Left < spare:
		return budget.Until.Sub(now), true
	case known && budget.Left < scarce:
		return slow, true
	case focused:
		return watched, false
	}
	return unwatched, false
}
