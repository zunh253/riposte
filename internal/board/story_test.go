package board_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
)

func TestStory(t *testing.T) {
	t.Parallel()
	bot := pull.Person{Login: "renovate", Bot: true}
	for name, test := range map[string]struct {
		item board.Item
		want []string
	}{
		"just opened": {plain(1, you), []string{"began You opened it"}},
		"the usual way": {
			plain(1, you,
				asked(mina, ago(40*time.Hour)), asked(jonas, ago(40*time.Hour)),
				thread(true, comment(mina, ago(30*time.Hour)), comment(you, ago(20*time.Hour)), comment(mina, ago(5*time.Hour))),
				thread(true, comment(mina, ago(30*time.Hour)), comment(you, ago(20*time.Hour).Add(5*time.Minute))),
				reviewed(mina, pull.ChangesRequested, "", ago(29*time.Hour)),
				pushed(ago(21*time.Hour)), pushed(ago(21*time.Hour).Add(5*time.Minute)), pushed(ago(10*time.Hour)),
				reviewed(jonas, pull.Approved, "", ago(2*time.Hour)), merged(ago(time.Hour)),
			),
			[]string{
				"began You opened it", "asked You asked Mina and Jonas for a review", "objected Mina requested changes, 2 points",
				"changed You pushed 2 commits", "talked You commented 2 times", "changed You pushed 1 commit", "talked Mina commented",
				"agreed Jonas approved", "merged You merged it",
			},
		},
		"someone else's": {
			plain(1, jonas, asked(you, ago(9*time.Hour)), remark(you, ago(3*time.Hour)), reviewed(you, pull.Commented, "Looks good so far", ago(2*time.Hour))),
			[]string{"began Jonas opened it", "asked Jonas asked you for a review", "talked You commented", "looked You reviewed"},
		},
		"bots and wrappers don't count": {
			plain(1, you, remark(bot, ago(3*time.Hour)), reviewed(mina, pull.Commented, "", ago(2*time.Hour)), reviewed(mina, pull.Pending, "Not sent yet", ago(time.Hour))),
			[]string{"began You opened it"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// The first commit is older than the pull request, as it usually is.
			test.item.PR.Opened, test.item.PR.Commits[0] = ago(50*time.Hour), ago(51*time.Hour)
			test.item.PR.MergedBy = you
			var got []string
			var last time.Time
			for _, moment := range board.Story(test.item.PR) {
				got = append(got, strings.Join([]string{string(moment.Mark), moment.Text}, " "))
				if moment.At.Before(last) {
					t.Errorf("%q comes too late", moment.Text)
				}
				last = moment.At
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("another story (-want +got):\n%s", diff)
			}
		})
	}
}

func TestHeadline(t *testing.T) {
	t.Parallel()
	for title, want := range map[string]string{
		"WEB-311 Mark months":    "Mark months",
		"WEB-311: Mark months":   "Mark months",
		"[WEB-311] Mark months":  "Mark months",
		"WEB-311, WEB-312: Mark": "Mark",
		"WEB-311 & API-7 Mark":   "Mark",
		"WEB-311 and more":       "and more",
		"(web-311) - Mark them":  "Mark them",
		"Mark months":            "Mark months",
		"UTF-8 names everywhere": "UTF-8 names everywhere",
		"API-12 Another team":    "API-12 Another team",
		"WEB-311":                "WEB-311",
		"":                       "",
	} {
		if got := board.Headline(title, "WEB"); got != want {
			t.Errorf("%q became %q, want %q", title, got, want)
		}
	}
	if got := board.Headline("WEB-311 Mark months", ""); got != "WEB-311 Mark months" {
		t.Errorf("without a team, it became %q", got)
	}
}
