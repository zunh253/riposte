package pull

import (
	"strings"
	"time"
)

// Glance is what an overview tells about a pull request: just enough to know whether it's time to read the details.
type Glance struct {
	Ref Ref
	// Mark is different after a change that shows in the overview.
	Mark string
	// Requested says that your review is requested, from you or from a group that you belong to.
	Requested bool
}

// Overview is every pull request in your list, at one moment.
type Overview struct {
	Glances []Glance
	Budget  Budget
}

// Budget is what's left of the questions that GitHub allows per hour. All your tools share it.
type Budget struct {
	Left int
	// Until is when it starts again.
	Until time.Time
}

// WithoutTexts leaves out what people wrote, and keeps whether they wrote something. The list needs no more than that,
// so there's no reason to store it.
func (p PR) WithoutTexts() PR {
	const something = "…"
	short := func(body string) string {
		if strings.TrimSpace(body) == "" {
			return ""
		}
		return something
	}
	comments := func(all []Comment) []Comment {
		out := make([]Comment, len(all))
		for i, c := range all {
			c.Body = short(c.Body)
			out[i] = c
		}
		return out
	}
	p.Comments = comments(p.Comments)
	reviews := make([]Review, len(p.Reviews))
	for i, r := range p.Reviews {
		r.Body = short(r.Body)
		reviews[i] = r
	}
	p.Reviews = reviews
	threads := make([]Thread, len(p.Threads))
	for i, t := range p.Threads {
		t.Comments = comments(t.Comments)
		threads[i] = t
	}
	p.Threads = threads
	return p
}
