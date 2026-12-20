package board_test

import (
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
)

// only is the single row of a list with one pull request.
func only(t *testing.T, item board.Item, work board.Work) board.Row {
	t.Helper()
	list := rules().Arrange([]board.Item{item}, map[string]board.Work{item.PR.Ref.Key(): work}, noon)
	if len(list.Rows) != 1 {
		t.Fatalf("got %d rows", len(list.Rows))
	}
	return list.Rows[0]
}

func TestReasons(t *testing.T) {
	t.Parallel()
	const hour = time.Hour
	for name, test := range map[string]struct {
		item     board.Item
		group    board.Group
		sentence string
		age      time.Duration
	}{
		// Yours
		"unanswered threads, the oldest counts": {
			plain(1, you, thread(false, comment(mina, ago(3*hour))), thread(false, comment(mina, ago(5*hour)), comment(mina, ago(hour)))),
			board.NeedsYou, "2 points to answer", 5 * hour,
		},
		"one thread answered, one reopened": {
			plain(1, you, thread(false, comment(mina, ago(5*hour)), comment(you, ago(4*hour))),
				thread(false, comment(mina, ago(5*hour)), comment(you, ago(4*hour)), comment(mina, ago(2*hour)))),
			board.NeedsYou, "1 point to answer", 2 * hour,
		},
		"a remark outside of threads": {
			plain(1, you, remark(mina, ago(2*hour)), remark(robot, ago(hour))), board.NeedsYou, "1 point to answer", 2 * hour,
		},
		"a remark that you answered": {
			plain(1, you, asked(mina, ago(9*hour)), remark(mina, ago(2*hour)), remark(you, ago(hour))),
			board.Waiting, "Waiting for a review from Mina", 9 * hour,
		},
		"a summary isn't one more point": {
			plain(1, you, reviewed(mina, pull.ChangesRequested, "Two things", ago(hour)), thread(false, comment(mina, ago(hour)))),
			board.NeedsYou, "1 point to answer", hour,
		},
		"a review that only has a summary": {
			plain(1, you, reviewed(mina, pull.ChangesRequested, "Please split this", ago(hour))), board.NeedsYou, "1 point to answer", hour,
		},
		"fixed, but nobody told the reviewer": {
			plain(1, you, reviewed(mina, pull.ChangesRequested, "", ago(5*hour)), pushed(ago(2*hour))),
			board.NeedsYou, "Ask Mina for another look", 2 * hour,
		},
		"fixed and asked again": {
			plain(1, you, reviewed(mina, pull.ChangesRequested, "", ago(5*hour)), pushed(ago(2*hour)), asked(mina, ago(hour))),
			board.Waiting, "Waiting for Mina to look again", hour,
		},
		"answered, waiting for the reviewer": {
			plain(1, you, thread(false, comment(mina, ago(5*hour)), comment(you, ago(4*hour)))), board.Waiting, "Waiting for Mina to answer", 4 * hour,
		},
		"a thread of your own": {
			plain(1, you, thread(false, comment(you, ago(4*hour)))), board.Waiting, "1 thread of your own still open", 4 * hour,
		},
		"a failed check": {
			plain(1, you, pushed(ago(hour)), check("Lint", pull.Failed, true), check("Types", pull.Failed, true), check("Beta", pull.Failed, false)),
			board.NeedsYou, "CI failed: Lint and 1 more", hour,
		},
		"a failed check that isn't required": {
			plain(1, you, asked(mina, ago(hour)), check("Beta", pull.Failed, false)), board.Waiting, "Waiting for a review from Mina", hour,
		},
		"a conflict, since it was noticed": {
			plain(1, you, conflicting, func(i *board.Item) { i.Conflict = ago(3 * hour) }), board.NeedsYou, "Conflicts with main", 3 * hour,
		},
		"a conflict, when nobody knows since when": {plain(1, you, conflicting), board.NeedsYou, "Conflicts with main", 47 * hour},
		"approved and green": {
			plain(1, you, reviewed(mina, pull.Approved, "", ago(hour)), status(pull.StatusClean)), board.NeedsYou, "Ready to merge", hour,
		},
		"approved, then pushed": {
			plain(1, you, reviewed(mina, pull.Approved, "", ago(5*hour)), pushed(ago(hour)), status(pull.StatusClean)), board.NeedsYou, "Ready to merge", hour,
		},
		"approved, but behind": {
			plain(1, you, reviewed(mina, pull.Approved, "", ago(hour)), status(pull.StatusBehind)),
			board.NeedsYou, "Approved, and only behind main", hour,
		},
		"approved, but blocked by something else": {
			plain(1, you, reviewed(mina, pull.Approved, "", ago(hour))), board.NeedsYou, "Approved and green, but GitHub blocks the merge", hour,
		},
		"approved, checks still running": {
			plain(1, you, reviewed(mina, pull.Approved, "", ago(hour)), check("E2E", pull.Running, true)), board.Waiting, "Approved, waiting for CI", 47 * hour,
		},
		"approved a moment after the push": {
			plain(1, you, pushed(ago(5*time.Minute)), reviewed(mina, pull.Approved, "", ago(time.Minute))),
			board.Waiting, "Approved, waiting for GitHub", time.Minute,
		},
		"one approval isn't enough": {
			plain(1, you, reviewed(mina, pull.Approved, "", ago(hour)), func(i *board.Item) { i.PR.Decision = pull.DecisionReviewRequired }),
			board.Waiting, "Waiting for another approval", hour,
		},
		"two reviewers": {
			plain(1, you, asked(mina, ago(3*hour)), asked(jonas, ago(2*hour))), board.Waiting, "Waiting for a review from Mina and Jonas", 2 * hour,
		},
		"many reviewers": {
			plain(1, you, asked(mina, ago(3*hour)), asked(jonas, ago(2*hour)), asked(robot, ago(hour)), asked(pull.Person{Login: "web"}, ago(hour))),
			board.Waiting, "Waiting for a review from Mina, Jonas and 2 others", hour,
		},
		"nobody asked":         {plain(1, you), board.Waiting, "Nobody is asked for a review yet", 48 * hour},
		"a draft":              {plain(1, you, draft, conflicting), board.Waiting, "Draft", 48 * hour},
		"a draft with remarks": {plain(1, you, draft, remark(mina, ago(hour))), board.NeedsYou, "1 point to answer", hour},

		// Somebody else's
		"your review is requested": {plain(1, jonas, asked(you, ago(hour))), board.NeedsYou, "Jonas asks for a review", hour},
		"requested from your group": {
			plain(1, jonas, asked(pull.Person{Login: "web"}, ago(hour)), func(i *board.Item) { i.Requested = true }),
			board.NeedsYou, "Jonas asks for a review", hour,
		},
		"requested again": {
			plain(1, jonas, asked(you, ago(9*hour)), reviewed(you, pull.ChangesRequested, "", ago(5*hour)), asked(you, ago(hour))),
			board.NeedsYou, "Jonas asks for another look", hour,
		},
		"somebody else's draft": {plain(1, jonas, draft, asked(you, ago(hour))), board.Waiting, "Draft", 48 * hour},
		"fixes to check": {
			plain(1, jonas, reviewed(you, pull.ChangesRequested, "", ago(5*hour)), pushed(ago(3*hour)), pushed(ago(2*hour)),
				thread(false, comment(you, ago(5*hour)), comment(jonas, ago(2*hour)))),
			board.NeedsYou, "2 commits and 1 reply to check", 3 * hour,
		},
		"a reply outside of threads": {
			plain(1, jonas, reviewed(you, pull.ChangesRequested, "", ago(5*hour)), remark(jonas, ago(2*hour)), remark(jonas, ago(hour)), remark(mina, ago(hour))),
			board.NeedsYou, "2 replies to check", 2 * hour,
		},
		"pushed after your approval": {
			plain(1, jonas, reviewed(you, pull.Approved, "", ago(5*hour)), pushed(ago(hour))), board.NeedsYou, "1 commit since your approval", hour,
		},
		"a thank you after your approval": {
			plain(1, jonas, reviewed(you, pull.Approved, "", ago(5*hour)), remark(jonas, ago(hour))),
			board.Waiting, "Approved by you, waiting for Jonas to merge", 5 * hour,
		},
		"a conversation between others": {
			plain(1, jonas, reviewed(you, pull.Commented, "Looks fine", ago(5*hour)), thread(false, comment(mina, ago(2*hour)), comment(jonas, ago(hour)))),
			board.Waiting, "Waiting for Jonas to answer", 5 * hour,
		},
		"the approval was taken back": {
			plain(1, jonas, reviewed(you, pull.Dismissed, "", ago(5*hour)), pushed(ago(hour))), board.NeedsYou, "Your approval was reset", hour,
		},
		"nothing new": {
			plain(1, jonas, reviewed(you, pull.ChangesRequested, "", ago(5*hour))), board.Waiting, "Waiting for Jonas to fix your points", 5 * hour,
		},
		// An update by a bot
		"an approved update that's ready": {
			plain(1, renovate, reviewed(you, pull.Approved, "", ago(hour)), status(pull.StatusClean)), board.NeedsYou, "Ready to merge", hour,
		},
		"an approved update that GitHub merges": {
			plain(1, renovate, reviewed(you, pull.Approved, "", ago(hour)), status(pull.StatusClean), func(i *board.Item) { i.PR.AutoMerge = true }),
			board.Waiting, "Approved by you, GitHub merges it when it's ready", hour,
		},
		"an approved update that conflicts": {
			plain(1, renovate, reviewed(you, pull.Approved, "", ago(hour)), conflicting),
			board.Waiting, "Approved by you, but conflicts with main", hour,
		},
		"an approved update that's only behind": {
			plain(1, renovate, reviewed(you, pull.Approved, "", ago(hour)), status(pull.StatusBehind)),
			board.NeedsYou, "Approved, and only behind main", hour,
		},
		"an update that asks for a review": {plain(1, renovate, asked(you, ago(hour))), board.NeedsYou, "renovate asks for a review", hour},
		"a review that isn't sent yet": {
			plain(1, jonas, func(i *board.Item) { i.PR.Reviews = []pull.Review{{Author: you, Verdict: pull.Pending}} }),
			board.Waiting, "Waiting for Jonas", 48 * hour,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			row := only(t, test.item, board.Work{})
			if row.Group != test.group || row.Sentence != test.sentence {
				t.Errorf("got %s %q", row.Group, row.Sentence)
			}
			if age := noon.Sub(row.Since); age != test.age {
				t.Errorf("waits for %s, want %s", age, test.age)
			}
		})
	}
}

func TestReasonsWithClaude(t *testing.T) {
	t.Parallel()
	const hour = time.Hour
	points := plain(1, you, thread(false, comment(mina, ago(5*hour))))
	fixes := plain(1, jonas, reviewed(you, pull.ChangesRequested, "", ago(5*hour)), thread(false, comment(you, ago(5*hour))), pushed(ago(hour)))
	question := board.Question{Text: "Round up, or leave them out?", Asked: ago(2 * hour)}
	doing := func(what board.Doing) board.Work { return board.Work{Doing: what, Since: ago(hour)} }
	for name, test := range map[string]struct {
		item     board.Item
		work     board.Work
		reason   board.Reason
		sentence string
	}{
		"a question": {
			points,
			board.Work{Doing: board.Working, Since: ago(hour), Questions: []board.Question{question}},
			board.ForAnswer, "Claude asks: Round up, or leave them out?",
		},
		"a question that outlived its session": {
			points,
			board.Work{Questions: []board.Question{question, question, question}},
			board.ForAnswer, "Claude asks: Round up, or leave them out? (and 2 more)",
		},
		"holding a merge":     {points, doing(board.Holding), board.ForGoAhead, "Ready to merge"},
		"holding an approval": {fixes, doing(board.Holding), board.ForGoAhead, "Ready to approve"},
		"holding an update": {
			plain(1, renovate, asked(you, ago(hour))),
			board.Work{Doing: board.Holding, Since: ago(hour), Prepared: "approve and merge"},
			board.ForGoAhead, "Ready to approve and merge",
		},
		"asking for permission":   {points, board.Work{Doing: board.Asking, Needs: "Claude asks for permission"}, board.ForHelp, "Claude asks for permission"},
		"stopped":                 {points, doing(board.Halted), board.ForHalt, "Claude stopped"},
		"starting":                {points, doing(board.Starting), board.ForClaude, "Claude is starting"},
		"fixing points":           {points, doing(board.Working), board.ForClaude, "Working on 1 point"},
		"fixing checks":           {plain(1, you, check("Lint", pull.Failed, true)), doing(board.Working), board.ForClaude, "Working on the failed checks"},
		"fixing a conflict":       {plain(1, you, conflicting), doing(board.Working), board.ForClaude, "Resolving the conflict with main"},
		"something else":          {plain(1, you), doing(board.Working), board.ForClaude, "Working"},
		"reviewing":               {plain(1, jonas, asked(you, ago(hour))), doing(board.Working), board.ForClaude, "Reviewing"},
		"reviewing again":         {fixes, doing(board.Working), board.ForClaude, "Reviewing the fixes, round 2"},
		"waiting for a review":    {plain(1, you, asked(mina, ago(hour))), doing(board.Watching), board.ForClaude, "Watching · Waiting for a review from Mina"},
		"the session is over":     {points, doing(board.Ended), board.ForPoints, "1 point to answer"},
		"there was no session":    {points, board.Work{}, board.ForPoints, "1 point to answer"},
		"claude works on a draft": {plain(1, you, draft), doing(board.Working), board.ForClaude, "Working"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			row := only(t, test.item, test.work)
			if row.Reason != test.reason || row.Sentence != test.sentence {
				t.Errorf("got %s %q", row.Reason, row.Sentence)
			}
		})
	}
}
