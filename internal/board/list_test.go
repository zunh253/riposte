package board_test

import (
	"slices"
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
)

func numbers(rows []board.Row) []int {
	out := make([]int, len(rows))
	for i, row := range rows {
		out[i] = row.PR.Ref.Number
	}
	return out
}

func TestOrder(t *testing.T) {
	t.Parallel()
	items := []board.Item{
		plain(1, you, draft),
		plain(2, you, asked(mina, ago(time.Hour))),
		plain(3, you, asked(mina, ago(5*time.Hour))),
		plain(4, you), // Claude works on it
		plain(5, jonas, asked(you, ago(10*time.Minute))),
		plain(6, jonas, asked(you, ago(3*time.Hour))),
		plain(7, you), // Claude holds
		plain(8, jonas, asked(you, ago(3*time.Hour))),
	}
	work := map[string]board.Work{
		items[3].PR.Ref.Key(): {Doing: board.Working, Since: ago(time.Minute)},
		items[6].PR.Ref.Key(): {Doing: board.Holding, Since: ago(time.Minute)},
	}
	list := rules().Arrange(items, work, noon)
	if got, want := numbers(list.Rows), []int{7, 6, 8, 5, 4, 3, 2, 1}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := numbers(list.In(board.NeedsYou)); !slices.Equal(got, []int{7, 6, 8, 5}) {
		t.Errorf("needs you: %v", got)
	}
}

func TestOverdue(t *testing.T) {
	t.Parallel()
	friday := time.Date(2026, 12, 11, 16, 0, 0, 0, time.UTC)
	for name, test := range map[string]struct {
		item board.Item
		now  time.Time
		want bool
	}{
		"nine working hours":         {plain(1, jonas, asked(you, noon.Add(-25*time.Hour))), noon, true},
		"exactly eight":              {plain(1, jonas, asked(you, noon.Add(-24*time.Hour))), noon, false},
		"over the weekend":           {plain(1, jonas, asked(you, friday)), friday.Add(66 * time.Hour), false},
		"others can take their time": {plain(1, you, asked(mina, noon.Add(-25*time.Hour))), noon, false},
	} {
		item := test.item
		item.PR.Opened = item.PR.Requests[0].At
		list := rules().Arrange([]board.Item{item}, nil, test.now)
		if got := list.Rows[0].Overdue; got != test.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestStuck(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		item board.Item
		ago  time.Duration
		want bool
	}{
		"more than two working days": {plain(1, you, asked(mina, noon)), 49 * time.Hour, true},
		"exactly two":                {plain(1, you, asked(mina, noon)), 48 * time.Hour, false},
		"waiting for you":            {plain(1, jonas, asked(you, noon)), 49 * time.Hour, true},
		"a draft can take its time":  {plain(1, you, draft), 500 * time.Hour, false},
	} {
		pr := &test.item.PR
		pr.Opened, pr.PushedAt, pr.Commits = ago(test.ago), ago(test.ago), nil
		for i := range pr.Requests {
			pr.Requests[i].At = pr.Opened
		}
		if got := rules().Arrange([]board.Item{test.item}, nil, noon).Rows[0].Stuck; got != test.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestDoneToday(t *testing.T) {
	t.Parallel()
	rounds := thread(true, comment(mina, ago(30*time.Hour)))
	items := []board.Item{
		plain(1, you, rounds, merged(ago(3*time.Hour))),
		plain(2, jonas, merged(ago(time.Hour)), titled("API-9 Add limits")),
		plain(3, you, merged(ago(13*time.Hour))), // yesterday
		plain(4, you, func(i *board.Item) { i.PR.State = pull.Closed }),
	}
	list := rules().Arrange(items, nil, noon)
	if len(list.Rows) != 0 || len(list.Done) != 2 {
		t.Fatalf("got %d rows and %d done", len(list.Rows), len(list.Done))
	}
	if first := list.Done[0]; first.PR.Ref.Number != 2 || first.Team != "API" {
		t.Errorf("the latest is %s of %s", first.PR.Ref, first.Team)
	}
	if second := list.Done[1]; second.Rounds != 1 || second.Took != 45*time.Hour {
		t.Errorf("got %d rounds in %s", second.Rounds, second.Took)
	}

	helsinki := rules()
	helsinki.Calendar.Zone = time.FixedZone("EET", 2*60*60)
	if list := helsinki.Arrange(items, nil, noon); len(list.Done) != 3 {
		t.Errorf("in another zone the day began earlier, but got %d", len(list.Done))
	}
}

func TestOneTeam(t *testing.T) {
	t.Parallel()
	list := rules().Arrange([]board.Item{
		plain(1, you), plain(2, you, titled("API-9 Add limits")), plain(3, you, titled("API-8 Done"), merged(ago(time.Hour))), plain(4, you, titled("No key")),
	}, nil, noon)
	api := list.Of("API")
	if got := numbers(api.Rows); !slices.Equal(got, []int{2}) || len(api.Done) != 1 {
		t.Errorf("got %v and %d done", got, len(api.Done))
	}
	if len(list.Rows) != 3 {
		t.Errorf("the whole list changed to %d", len(list.Rows))
	}
}

func TestAge(t *testing.T) {
	t.Parallel()
	for age, want := range map[time.Duration]string{
		-time.Minute: "now", 59 * time.Second: "now", time.Minute: "1 min", 59*time.Minute + 59*time.Second: "59 min",
		time.Hour: "1 h", 23*time.Hour + 59*time.Minute: "23 h", 24 * time.Hour: "1 d", 28 * time.Hour: "1 d 4 h", 71 * time.Hour: "2 d 23 h",
		72 * time.Hour: "3 d", 100 * time.Hour: "4 d",
	} {
		if got := board.Age(age); got != want {
			t.Errorf("%s: got %q, want %q", age, got, want)
		}
	}
}
