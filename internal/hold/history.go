package hold

import (
	"fmt"
	"time"

	"github.com/zunh253/riposte/internal/pull"
)

// Lines puts holds and your decisions into words, for the history of a pull request. You're called by the name that
// GitHub has for you.
func Lines(holds []Hold, you pull.Person) []pull.Line {
	var out []pull.Line
	add := func(at time.Time, who, format string, args ...any) {
		out = append(out, pull.Line{At: at, Who: who, Text: fmt.Sprintf(format, args...)})
	}
	for _, h := range holds {
		add(h.Started, "Claude", "asked for the go-ahead to %s %s", h.Kind, short(h.Head))
		switch h.Decision {
		case Go:
			add(h.Decided, you.String(), "gave the go-ahead")
		case NotYet:
			add(h.Decided, you.String(), "said not yet: %s", h.Note)
		case Undecided:
		}
	}
	return out
}
