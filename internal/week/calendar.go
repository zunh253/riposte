// Package week holds the rules about time: working hours, and how long things took in them.
package week

import (
	"fmt"
	"time"
)

// Clock is a time of day, counted from midnight.
type Clock time.Duration

// ParseClock reads a time such as 09:00.
func ParseClock(text string) (Clock, error) {
	at, err := time.Parse("15:04", text)
	if err != nil {
		return 0, fmt.Errorf("%q is no time of day, such as 09:00", text)
	}
	return clockOf(at), nil
}

func clockOf(at time.Time) Clock {
	return Clock(time.Duration(at.Hour())*time.Hour + time.Duration(at.Minute())*time.Minute)
}

// on returns this time of day on the given day. It goes by the clock on the wall, so it's right when clocks change.
func (c Clock) on(day time.Time) time.Time {
	minutes := int(time.Duration(c).Minutes())
	return time.Date(day.Year(), day.Month(), day.Day(), minutes/60, minutes%60, 0, 0, day.Location())
}

// Span is a part of the day. It may go past midnight.
type Span struct {
	From Clock
	To   Clock
}

// ParseSpan reads a span such as 09:00-17:00.
func ParseSpan(text string) (Span, error) {
	var from, to string
	if len(text) == len("09:00-17:00") && text[5] == '-' {
		from, to = text[:5], text[6:]
	}
	start, err1 := ParseClock(from)
	end, err2 := ParseClock(to)
	if err1 != nil || err2 != nil || start == end {
		return Span{}, fmt.Errorf("%q is no span of time, such as 09:00-17:00", text)
	}
	return Span{From: start, To: end}, nil
}

// PastMidnight reports whether the span ends on the next day.
func (s Span) PastMidnight() bool { return s.To < s.From }

// Contains reports whether the moment is inside the span. An empty span contains nothing.
func (s Span) Contains(moment time.Time) bool {
	now := clockOf(moment)
	if s.PastMidnight() {
		return now >= s.From || now < s.To
	}
	return now >= s.From && now < s.To
}

// Date is a day without a time or a time zone.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// DateOf returns the day of a moment in the moment's own time zone.
func DateOf(moment time.Time) Date {
	year, month, day := moment.Date()
	return Date{year, month, day}
}

// Calendar knows when you work.
type Calendar struct {
	Days  map[time.Weekday]bool
	Hours Span
	Off   map[Date]bool
	Zone  *time.Location
}

// Between returns the working time from one moment to another.
func (c Calendar) Between(from, to time.Time) time.Duration {
	from, to = from.In(c.Zone), to.In(c.Zone)
	var total time.Duration
	// Noon exists on every day, also when clocks change at midnight.
	day := time.Date(from.Year(), from.Month(), from.Day(), 12, 0, 0, 0, c.Zone)
	for ; !c.Hours.From.on(day).After(to); day = day.AddDate(0, 0, 1) {
		if !c.Days[day.Weekday()] || c.Off[DateOf(day)] {
			continue
		}
		start, end := c.Hours.From.on(day), c.Hours.To.on(day)
		if start.Before(from) {
			start = from
		}
		if end.After(to) {
			end = to
		}
		total += max(0, end.Sub(start))
	}
	return total
}
