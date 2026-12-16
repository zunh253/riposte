package week

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/zunh253/riposte/internal/pull"
)

// Span of the trend, the week itself included.
const trendWeeks = 8

// enough is how many pull requests it takes to say something about a week.
const enough = 3

// Story is everything that happened on a pull request, and the team that it belongs to.
type Story struct {
	pull.Timeline

	Team string
}

// Shift is a time in which a Claude session worked on a pull request.
type Shift struct {
	Ref  pull.Ref
	Role pull.Role
	From time.Time
	// To is zero while it's still running.
	To time.Time
}

func (s Shift) covers(ref pull.Ref, role pull.Role, moment time.Time) bool {
	return s.Role == role && s.Ref.Same(ref) && !moment.Before(s.From) && (s.To.IsZero() || !moment.After(s.To))
}

// Past is what the numbers are made from.
type Past struct {
	Stories []Story
	Shifts  []Shift
	// Questions and GoAheads are when Claude needed you.
	Questions []time.Time
	GoAheads  []time.Time
}

// Value is one number of one week.
type Value struct {
	Number float64
	// Of is how many pull requests or reviews it's made from. Without any, there's no number.
	Of int
}

// Verdict says whether a development is good.
type Verdict string

// The verdicts. No verdict means that there's too little to say something, or that more isn't better or worse.
const (
	Better    Verdict = "better"
	Worse     Verdict = "worse"
	NoVerdict Verdict = ""
)

// Figure is a number and how it developed.
type Figure struct {
	// Values are eight weeks, the oldest first. The last one is the week itself.
	Values []Value
	// Word says how it compares. It's empty when there's too little to compare.
	Word    string
	Verdict Verdict
}

// Now is the week's own value.
func (f Figure) Now() Value { return f.Values[len(f.Values)-1] }

// Took is the week's own value for a figure that's a time.
func (f Figure) Took() time.Duration { return time.Duration(f.Now().Number * float64(time.Minute)) }

// Count is how many of something there were in a team.
type Count struct {
	Team string
	N    int
}

// Numbers is everything that the week's screen shows, apart from what's stuck.
type Numbers struct {
	Week Week
	// Over says that the week's work is done. Until then, its counts can't be compared.
	Over bool

	Merged  Figure
	PerTeam []Count
	// ToMerge and ToReview are medians in working minutes: from being ready to the merge, and to the first review.
	ToMerge  Figure
	ToReview Figure
	// Rounds is the median number of rounds of points until the merge.
	Rounds Figure

	Given Figure
	// Response is the median in working minutes from a request for your review to the review.
	Response Figure

	// Handled counts the rounds and reviews that were done while a session was on the pull request.
	Handled   Figure
	Questions int
	GoAheads  int
	// NoClaude says that the week was before the first session, so nobody counted.
	NoClaude bool
}

// Numbers counts everything for a week and the seven before it.
func (c Calendar) Numbers(past Past, w Week, now time.Time) Numbers {
	out := Numbers{Week: w, Over: c.Over(w, now)}
	var merged, toMerge, toReview, rounds, given, response, handled Figure
	for i := range trendWeeks {
		s := c.samples(past, w.Add(i+1-trendWeeks))
		merged.Values = append(merged.Values, total(len(s.toMerge)))
		toMerge.Values = append(toMerge.Values, median(s.toMerge))
		toReview.Values = append(toReview.Values, median(s.toReview))
		rounds.Values = append(rounds.Values, median(s.rounds))
		given.Values = append(given.Values, total(s.given))
		response.Values = append(response.Values, median(s.response))
		handled.Values = append(handled.Values, total(s.handled))
		if i == trendWeeks-1 {
			out.PerTeam = s.teams
		}
	}
	out.Merged = merged.counted(out.Over, Better, Worse)
	out.ToMerge, out.ToReview = toMerge.judged("faster", "slower"), toReview.judged("faster", "slower")
	out.Rounds = rounds.judged("fewer", "more")
	out.Given = given.counted(out.Over, NoVerdict, NoVerdict)
	out.Response = response.judged("faster", "slower")
	out.Handled = handled

	in := func(moments []time.Time) (n int) {
		for _, at := range moments {
			if w.Contains(at, c.Zone) {
				n++
			}
		}
		return n
	}
	out.Questions, out.GoAheads = in(past.Questions), in(past.GoAheads)
	out.NoClaude = !slices.ContainsFunc(past.Shifts, func(s Shift) bool { return s.From.Before(w.End(c.Zone)) })
	return out
}

// samples are the single values of one week.
type samples struct {
	toMerge, toReview, rounds, response []float64
	given, handled                      int
	teams                               []Count
}

func (c Calendar) samples(past Past, w Week) samples {
	var out samples
	for _, story := range past.Stories {
		if story.Mine() {
			c.mine(&out, past, story, w)
		} else {
			c.theirs(&out, past, story, w)
		}
	}
	slices.SortFunc(out.teams, func(a, b Count) int { return cmp.Or(cmp.Compare(b.N, a.N), cmp.Compare(a.Team, b.Team)) })
	return out
}

// mine counts your own pull request. Its time belongs to the week in which it ended.
func (c Calendar) mine(out *samples, past Past, story Story, w Week) {
	if merged := story.MergedAt(); w.Contains(merged, c.Zone) {
		out.toMerge = append(out.toMerge, c.reviewable(story, merged).Minutes())
		out.rounds = append(out.rounds, float64(len(story.Turns())))
		i := slices.IndexFunc(out.teams, func(t Count) bool { return t.Team == story.Team })
		if i < 0 {
			i, out.teams = len(out.teams), append(out.teams, Count{Team: story.Team})
		}
		out.teams[i].N++
	}
	if looks := story.Looks(anybody); len(looks) > 0 && w.Contains(looks[0].At, c.Zone) {
		// Somebody who looks at a draft didn't let anyone wait.
		if len(story.Reviewable(looks[0].At)) > 0 {
			out.toReview = append(out.toReview, c.reviewable(story, looks[0].At).Minutes())
		}
	}
	for _, turn := range story.Turns() {
		if w.Contains(turn.Answered, c.Zone) && past.worked(story.Ref, pull.Author, turn.Answered) {
			out.handled++
		}
	}
}

// theirs counts your reviews of a pull request by somebody else.
func (c Calendar) theirs(out *samples, past Past, story Story, w Week) {
	var previous time.Time
	for _, look := range story.Looks(func(who pull.Person) bool { return who.Login == story.Me.Login }) {
		if w.Contains(look.At, c.Zone) {
			out.given++
			if past.worked(story.Ref, pull.Reviewer, look.At) {
				out.handled++
			}
			for _, asked := range story.Asked(story.Me) {
				if asked.After(previous) && asked.Before(look.At) {
					out.response = append(out.response, c.Between(asked, look.At).Minutes())
					break
				}
			}
		}
		previous = look.At
	}
}

func anybody(pull.Person) bool { return true }

// reviewable is how much working time it was ready for a review, until some moment.
func (c Calendar) reviewable(story Story, until time.Time) time.Duration {
	var out time.Duration
	for _, stretch := range story.Reviewable(until) {
		out += c.Between(stretch.From, stretch.To)
	}
	return out
}

func (p Past) worked(ref pull.Ref, role pull.Role, moment time.Time) bool {
	return slices.ContainsFunc(p.Shifts, func(s Shift) bool { return s.covers(ref, role, moment) })
}

func total(n int) Value { return Value{Number: float64(n), Of: n} }

func median(values []float64) Value {
	n := len(values)
	if n == 0 {
		return Value{}
	}
	slices.Sort(values)
	return Value{Number: (values[(n-1)/2] + values[n/2]) / 2, Of: n}
}

// noticeable is by how much a number has to differ from what's usual.
const noticeable = 1.2

// judged compares a figure for which less is better with the weeks before.
func (f Figure) judged(less, more string) Figure {
	var before []float64
	for _, value := range f.Values[:len(f.Values)-1] {
		if value.Of >= enough {
			before = append(before, value.Number)
		}
	}
	now := f.Now()
	if now.Of < enough || len(before) < enough {
		return f
	}
	switch usual := median(before).Number; {
	case now.Number*noticeable <= usual && now.Number < usual:
		f.Word, f.Verdict = less, Better
	case now.Number >= usual*noticeable && now.Number > usual:
		f.Word, f.Verdict = more, Worse
	default:
		f.Word = "about the same"
	}
	return f
}

// counted compares a count with the weeks before. A week that's still going has no chance yet.
func (f Figure) counted(over bool, more, less Verdict) Figure {
	if !over {
		f.Word = "so far"
		return f
	}
	var before []float64
	for _, value := range f.Values[:len(f.Values)-1] {
		before = append(before, value.Number)
	}
	now, usual := f.Now(), median(before).Number
	if now.Of < enough {
		return f
	}
	switch {
	case now.Number > slices.Max(before):
		f.Word, f.Verdict = fmt.Sprintf("most in %d weeks", trendWeeks), more
	case now.Number >= usual*noticeable:
		f.Word, f.Verdict = "more than usual", more
	case now.Number*noticeable <= usual:
		f.Word, f.Verdict = "fewer than usual", less
	default:
		f.Word = "as usual"
	}
	return f
}

// Heights says how tall the bar of each week is, from 1 to 8. It's 0 where there's no number.
func (f Figure) Heights() []int {
	const tallest = 8
	most := 0.0
	for _, value := range f.Values {
		most = max(most, value.Number)
	}
	out := make([]int, len(f.Values))
	for i, value := range f.Values {
		if value.Of > 0 {
			out[i] = 1
		}
		if value.Of > 0 && most > 0 {
			out[i] = max(1, int(math.Ceil(value.Number/most*tallest)))
		}
	}
	return out
}
