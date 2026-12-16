package pull

import (
	"slices"
	"time"
)

// Progress says how far a review got. A point is a thread that someone other than the author started.
type Progress struct {
	Resolved int
	Points   int
	Round    int
}

// Started reports whether anybody raised a point. Without one there's no progress, which isn't the same as all done.
func (p Progress) Started() bool { return p.Points > 0 }

// Progress counts the points and the rounds. A round starts with the first point after the author last reacted.
func (p PR) Progress() Progress {
	var out Progress
	var raised, reactions []time.Time
	reactions = append(reactions, p.Commits...)
	for _, comment := range p.Comments {
		if comment.Author.Login == p.Author.Login {
			reactions = append(reactions, comment.At)
		}
	}
	for _, thread := range p.Threads {
		for _, reply := range thread.Comments[1:] {
			if reply.Author.Login == p.Author.Login {
				reactions = append(reactions, reply.At)
			}
		}
		if thread.Opener().Login == p.Author.Login {
			continue
		}
		out.Points++
		if thread.Resolved {
			out.Resolved++
		}
		raised = append(raised, thread.Comments[0].At)
	}

	slices.SortFunc(raised, time.Time.Compare)
	var previous time.Time
	for _, at := range raised {
		reacted := slices.ContainsFunc(reactions, func(reaction time.Time) bool {
			return reaction.After(previous) && reaction.Before(at)
		})
		if out.Round == 0 || reacted {
			out.Round++
		}
		previous = at
	}
	return out
}
