package week_test

import (
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/week"
)

func TestWeeks(t *testing.T) {
	t.Parallel()
	for text, test := range map[string]struct{ monday, days string }{
		"2026-W51": {"2026-12-14", "14 – 20 December"},
		"2026-W53": {"2026-12-28", "28 December – 3 January"},
		"2025-W01": {"2024-12-30", "30 December – 5 January"},
		"2026W1":   {"2025-12-29", "29 December – 4 January"},
	} {
		w, err := week.Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		if got := w.Start(helsinki(t)); got.Format("2006-01-02 15:04 Mon") != test.monday+" 00:00 Mon" || w.Days() != test.days {
			t.Errorf("%s starts %s: %s", text, got, w.Days())
		}
		if w.Add(1).Add(-1) != w || !w.Contains(w.Start(helsinki(t)), helsinki(t)) || w.Contains(w.End(helsinki(t)), helsinki(t)) || !w.Before(w.Add(1)) {
			t.Errorf("%s doesn't know its neighbours", text)
		}
	}
	for _, text := range []string{"", "51", "2026-51", "2026-W00", "2026-W54", "2025-W53", "2026-W51x"} {
		if w, err := week.Parse(text); err == nil {
			t.Errorf("%q is %s", text, w)
		}
	}
	if got := (week.Week{Year: 2026, Number: 5}).String(); got != "2026-W05" {
		t.Error(got)
	}
}

func TestTimeForTheReport(t *testing.T) {
	t.Parallel()
	usual, short, off := office(t), office(t), office(t)
	short.Off = map[week.Date]bool{{Year: 2026, Month: time.December, Day: 18}: true}
	off.Days = nil
	for name, test := range map[string]struct {
		calendar week.Calendar
		at       string
		want     bool
	}{
		"Friday 14:00":               {usual, "Fri 14:00", true},
		"Friday 13:59":               {usual, "Fri 13:59", false},
		"Thursday afternoon":         {usual, "Thu 16:00", false},
		"Saturday":                   {usual, "Sat 10:00", true},
		"next Monday":                {usual, "Mon 16:00", false},
		"Friday off, so on Thursday": {short, "Thu 14:00", true},
		"nothing to report":          {off, "Fri 16:00", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := test.calendar.ReportDue(on(t, test.at)); got != test.want {
				t.Errorf("got %v", got)
			}
		})
	}
}

func TestWorkingDays(t *testing.T) {
	t.Parallel()
	for d, want := range map[time.Duration]string{
		0: "0 min", 48 * time.Minute: "48 min", time.Hour: "1 h", 95 * time.Minute: "1 h 35 min", 5*time.Hour + 20*time.Minute: "5 h",
		8 * time.Hour: "1 d", 12 * time.Hour: "1 d 4 h", 24*time.Hour + 6*time.Hour: "3 d",
	} {
		if got := office(t).Took(d); got != want {
			t.Errorf("%v: %q, want %q", d, got, want)
		}
	}
}
