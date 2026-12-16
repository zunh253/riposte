package pull

import (
	"strings"
	"time"
)

// Unanswered returns since when each review point waits for the author: open threads where someone else spoke last, and
// remarks outside of threads that came after everything the author did.
func (p PR) Unanswered() []time.Time {
	var out []time.Time
	inThreads := make(map[string]bool)
	for _, thread := range p.OpenThreads() {
		if at, waits := waitsFor(thread, p.Author.Login); waits {
			out = append(out, at)
			inThreads[thread.Opener().Login] = true
		}
	}

	last := p.lastDoneBy(p.Author.Login)
	remark := func(by Person, at time.Time) {
		if by.Login != p.Author.Login && !by.Bot && at.After(last) {
			out = append(out, at)
		}
	}
	for _, review := range p.Reviews {
		asks := review.Verdict == Commented || review.Verdict == ChangesRequested
		// The text of a review usually sums up its threads, so it's no point of its own.
		if asks && strings.TrimSpace(review.Body) != "" && !inThreads[review.Author.Login] {
			remark(review.Author, review.At)
		}
	}
	for _, comment := range p.Comments {
		remark(comment.Author, comment.At)
	}
	return out
}

// waitsFor says since when a thread waits for somebody. It doesn't if they spoke last.
func waitsFor(thread Thread, login string) (since time.Time, waits bool) {
	for _, comment := range thread.Comments {
		switch {
		case comment.Author.Login == login:
			waits = false
		case !waits:
			since, waits = comment.At, true
		}
	}
	return since, waits
}

// LastByAuthor is when the author last pushed, commented or replied. It's the opening if nothing came after that.
func (p PR) LastByAuthor() time.Time { return p.lastDoneBy(p.Author.Login) }

func (p PR) lastDoneBy(login string) time.Time {
	var last time.Time
	see := func(by Person, at time.Time) {
		if by.Login == login && at.After(last) {
			last = at
		}
	}
	see(p.Author, p.Opened)
	for _, at := range p.Commits {
		see(p.Author, at)
	}
	for _, review := range p.Reviews {
		see(review.Author, review.At)
	}
	for _, comment := range p.Comments {
		see(comment.Author, comment.At)
	}
	for _, thread := range p.Threads {
		for _, comment := range thread.Comments {
			see(comment.Author, comment.At)
		}
	}
	return last
}

// MyLastReview returns your latest submitted review.
func (p PR) MyLastReview() (Review, bool) {
	var last Review
	for _, review := range p.Reviews {
		if review.Author.Login == p.Me.Login && review.Verdict != Pending && !review.At.Before(last.At) {
			last = review
		}
	}
	return last, !last.At.IsZero()
}

// News is what the author did since a moment.
type News struct {
	Commits int
	Replies int
	// Since is when the first of it happened.
	Since time.Time
}

// NewsSince counts commits, and what the author wrote in open threads that you take part in. With remarks, comments
// outside of threads count as well.
func (p PR) NewsSince(moment time.Time, remarks bool) News {
	var out News
	see := func(count *int, at time.Time) {
		if !at.After(moment) {
			return
		}
		*count++
		if out.Since.IsZero() || at.Before(out.Since) {
			out.Since = at
		}
	}
	for _, at := range p.Commits {
		see(&out.Commits, at)
	}
	for _, thread := range p.OpenThreads() {
		mine := len(filter(thread.Comments, func(c Comment) bool { return c.Author.Login == p.Me.Login })) > 0
		for _, comment := range thread.Comments {
			if mine && comment.Author.Login == p.Author.Login {
				see(&out.Replies, comment.At)
			}
		}
	}
	if remarks {
		for _, comment := range p.Comments {
			if comment.Author.Login == p.Author.Login {
				see(&out.Replies, comment.At)
			}
		}
	}
	return out
}

// RequestedAt is when one of these was last asked for a review, or when the pull request was opened if GitHub doesn't
// say.
func (p PR) RequestedAt(who func(Person) bool) time.Time {
	at := p.Opened
	for _, request := range p.Requests {
		if who(request.Of) && request.At.After(at) {
			at = request.At
		}
	}
	return at
}
