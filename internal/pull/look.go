package pull

import (
	"slices"
	"strings"
	"time"
)

// Look is what one look at a pull request shows.
type Look struct {
	PR   PR
	Role Role
	// All says that this shows everything still open, not only what's new.
	All     bool
	News    []Signal
	Remarks []Remark
	Threads []Thread
}

// Remark is a review with a text or a top-level comment.
type Remark struct {
	// Verdict is empty for a comment.
	Verdict Verdict
	Author  Person
	Body    string
	At      time.Time
	URL     string
}

// Look compares the pull request with what was already reported. With all, it shows everything still open.
func (p PR) Look(role Role, seen Seen, all bool, now time.Time) Look {
	news := seen.Unseen(p.Signals(role, now, true))
	isNew := make(map[string]bool, len(news))
	for _, signal := range news {
		isNew[signal.Key] = true
	}

	look := Look{PR: p, Role: role, All: all, News: news}
	remark := func(key string, r Remark) {
		if strings.TrimSpace(r.Body) != "" && (all || isNew[key]) {
			look.Remarks = append(look.Remarks, r)
		}
	}
	for _, r := range p.Reviews {
		if r.Verdict != Pending {
			remark(reviewKey(r), Remark{Verdict: r.Verdict, Author: r.Author, Body: r.Body, At: r.At, URL: r.URL})
		}
	}
	for _, c := range p.Comments {
		if !c.Author.Bot {
			remark(topLevelKey(c.ID), Remark{Author: c.Author, Body: c.Body, At: c.At, URL: c.URL})
		}
	}
	slices.SortStableFunc(look.Remarks, func(a, b Remark) int { return a.At.Compare(b.At) })

	look.Threads = filter(p.Threads, func(t Thread) bool {
		hasNews := slices.ContainsFunc(t.Comments, func(c Comment) bool { return isNew[commentKey(c.ID)] })
		return !t.Resolved || (hasNews && !all)
	})
	return look
}
