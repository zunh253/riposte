package week_test

import (
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/week"
)

func helsinki(t *testing.T) *time.Location {
	t.Helper()
	zone, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		t.Fatal(err)
	}
	return zone
}

func span(t *testing.T, text string) week.Span {
	t.Helper()
	got, err := week.ParseSpan(text)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestWorkingTime(t *testing.T) {
	t.Parallel()
	zone := helsinki(t)
	calendar := week.Calendar{
		Days:  map[time.Weekday]bool{time.Monday: true, time.Tuesday: true, time.Wednesday: true, time.Thursday: true, time.Friday: true},
		Hours: span(t, "09:00-17:00"), Zone: zone,
		Off: map[week.Date]bool{{Year: 2026, Month: time.December, Day: 24}: true},
	}
	for name, test := range map[string]struct {
		from, to string
		want     time.Duration
	}{
		"within a day":           {"2026-12-14 10:00", "2026-12-14 11:30", 90 * time.Minute},
		"over the weekend":       {"2026-12-11 16:00", "2026-12-14 10:00", 2 * time.Hour},
		"over a night":           {"2026-12-14 16:30", "2026-12-15 09:15", 45 * time.Minute},
		"only in the evening":    {"2026-12-14 18:00", "2026-12-14 23:00", 0},
		"only on a weekend":      {"2026-12-12 10:00", "2026-12-13 15:00", 0},
		"over a day off":         {"2026-12-23 16:00", "2026-12-25 10:00", 2 * time.Hour},
		"a whole week":           {"2026-12-14 00:00", "2026-12-21 00:00", 40 * time.Hour},
		"over the spring change": {"2026-03-27 16:00", "2026-03-30 10:00", 2 * time.Hour},
		"over the autumn change": {"2026-10-23 16:00", "2026-10-26 10:00", 2 * time.Hour},
		"nothing":                {"2026-12-14 10:00", "2026-12-14 10:00", 0},
		"backwards":              {"2026-12-15 10:00", "2026-12-14 10:00", 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			at := func(text string) time.Time {
				moment, err := time.ParseInLocation("2006-01-02 15:04", text, zone)
				if err != nil {
					t.Fatal(err)
				}
				return moment.UTC() // GitHub's times are in UTC
			}
			if got := calendar.Between(at(test.from), at(test.to)); got != test.want {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}

// Clocks change at night, so it only shows with working hours at night.
func TestWorkingTimeWhileClocksChange(t *testing.T) {
	t.Parallel()
	zone := helsinki(t)
	calendar := week.Calendar{Days: map[time.Weekday]bool{time.Sunday: true}, Hours: span(t, "01:00-06:00"), Zone: zone}
	for day, want := range map[time.Time]time.Duration{
		time.Date(2026, time.March, 29, 0, 0, 0, 0, zone):   4 * time.Hour,
		time.Date(2026, time.October, 25, 0, 0, 0, 0, zone): 6 * time.Hour,
	} {
		if got := calendar.Between(day, day.AddDate(0, 0, 1)); got != want {
			t.Errorf("%s: got %v, want %v", day.Format(time.DateOnly), got, want)
		}
	}
}

func TestSpan(t *testing.T) {
	t.Parallel()
	at := func(hour, minute int) time.Time { return time.Date(2026, 12, 14, hour, minute, 0, 0, time.UTC) }
	day, night := span(t, "09:00-17:00"), span(t, "18:00-08:00")
	for _, test := range []struct {
		span week.Span
		at   time.Time
		want bool
	}{
		{day, at(8, 59), false},
		{day, at(9, 0), true},
		{day, at(16, 59), true},
		{day, at(17, 0), false},
		{night, at(17, 59), false},
		{night, at(18, 0), true},
		{night, at(3, 0), true},
		{night, at(8, 0), false},
		{week.Span{}, at(0, 0), false},
	} {
		if got := test.span.Contains(test.at); got != test.want {
			t.Errorf("%v at %v: got %v", test.span, test.at, got)
		}
	}
	for _, text := range []string{"", "9-17", "09:00", "09:00-25:00", "09:00-09:00", "09:00 17:00", "ab:cd-ef:gh"} {
		if got, err := week.ParseSpan(text); err == nil {
			t.Errorf("%q: got %v", text, got)
		}
	}
}
