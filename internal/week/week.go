package week

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// Week is a calendar week, from Monday to Sunday. Year is the one that the week belongs to, which can differ from the year
// of its first or last days.
type Week struct {
	Year   int
	Number int
}

// Of returns the week of a moment in the moment's own time zone.
func Of(moment time.Time) Week {
	year, number := moment.ISOWeek()
	return Week{year, number}
}

// Parse reads a week such as 2026-W51.
func Parse(text string) (Week, error) {
	parts := regexp.MustCompile(`^(\d{4})-?[Ww](\d{1,2})$`).FindStringSubmatch(text)
	if parts != nil {
		year, _ := strconv.Atoi(parts[1])
		number, _ := strconv.Atoi(parts[2])
		if week := (Week{year, number}); number > 0 && Of(week.Start(time.UTC)) == week {
			return week, nil
		}
	}
	return Week{}, fmt.Errorf("%q is no week, such as 2026-W51", text)
}

// String is how weeks are written in file names: 2026-W51.
func (w Week) String() string { return fmt.Sprintf("%d-W%02d", w.Year, w.Number) }

// Start is the beginning of Monday.
func (w Week) Start(zone *time.Location) time.Time {
	fourth := time.Date(w.Year, time.January, 4, 0, 0, 0, 0, zone) // it's always in the first week
	monday := fourth.Day() - (int(fourth.Weekday())+6)%7
	return time.Date(w.Year, time.January, monday+7*(w.Number-1), 0, 0, 0, 0, zone)
}

// End is the beginning of the next Monday.
func (w Week) End(zone *time.Location) time.Time { return w.Add(1).Start(zone) }

// Add goes some weeks on, or back.
func (w Week) Add(weeks int) Week { return Of(w.Start(time.UTC).AddDate(0, 0, 7*weeks)) }

// Before reports whether this week is earlier than another.
func (w Week) Before(other Week) bool { return w.Start(time.UTC).Before(other.Start(time.UTC)) }

// Days says from when to when it is: 14 – 20 December.
func (w Week) Days() string {
	first, last := w.Start(time.UTC), w.Start(time.UTC).AddDate(0, 0, 6)
	if first.Month() == last.Month() {
		return fmt.Sprintf("%d – %d %s", first.Day(), last.Day(), last.Month())
	}
	return fmt.Sprintf("%d %s – %d %s", first.Day(), first.Month(), last.Day(), last.Month())
}

// Contains reports whether a moment is in the week.
func (w Week) Contains(moment time.Time, zone *time.Location) bool { return Of(moment.In(zone)) == w }

// lastDay returns noon of the week's last working day, and false for a week without one.
func (c Calendar) lastDay(w Week) (time.Time, bool) {
	for i := 6; i >= 0; i-- {
		day := w.Start(c.Zone).AddDate(0, 0, i).Add(12 * time.Hour)
		if c.Days[day.Weekday()] && !c.Off[DateOf(day)] {
			return day, true
		}
	}
	return time.Time{}, false
}

// Over reports whether the week's work is done, so that its counts can be compared with other weeks.
func (c Calendar) Over(w Week, now time.Time) bool {
	last, ok := c.lastDay(w)
	return !ok && !now.Before(w.Start(c.Zone)) || ok && !now.Before(c.Hours.To.on(last))
}

// beforeTheEnd is how long before the week's work is done the report can be written.
const beforeTheEnd = 3 * time.Hour

// ReportDue reports whether it's time for this week's report.
func (c Calendar) ReportDue(now time.Time) bool {
	last, ok := c.lastDay(Of(now.In(c.Zone)))
	return ok && !now.Before(c.Hours.To.on(last).Add(-beforeTheEnd))
}

// Day is how long you work on one day.
func (c Calendar) Day() time.Duration { return time.Duration(c.Hours.To - c.Hours.From) }

// Took says how much working time something took. A day is one of your working days: 1 d 4 h.
func (c Calendar) Took(d time.Duration) string {
	d = d.Round(time.Minute)
	days, rest := d/max(c.Day(), time.Hour), d%max(c.Day(), time.Hour)
	hours, minutes := rest/time.Hour, (rest%time.Hour)/time.Minute
	switch {
	case days >= 3 || days > 0 && hours == 0:
		return fmt.Sprintf("%d d", days)
	case days > 0:
		return fmt.Sprintf("%d d %d h", days, hours)
	case hours >= 3 || hours > 0 && minutes == 0:
		return fmt.Sprintf("%d h", hours)
	case hours > 0:
		return fmt.Sprintf("%d h %d min", hours, minutes)
	}
	return fmt.Sprintf("%d min", minutes)
}
