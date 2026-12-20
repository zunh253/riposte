package gather

import (
	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
)

// Work puts together what Claude does on each pull request, by the key of the pull request.
func Work(sessions []session.Session, holds []hold.Hold, questions []question.Question) map[string]board.Work {
	out := make(map[string]board.Work)
	for _, s := range sessions {
		out[s.Ref.Key()] = board.Work{Doing: s.Doing, Since: s.Since, Needs: s.Asks()}
	}
	// A hold counts without a session too, because it can also come from a terminal.
	for _, h := range holds {
		out[h.Ref.Key()] = board.Work{Doing: board.Holding, Since: h.Started, Prepared: prepared(h.Kind)}
	}
	for _, q := range questions {
		work := out[q.Ref.Key()]
		work.Questions = append(work.Questions, board.Question{Text: q.Text, Asked: q.Asked})
		out[q.Ref.Key()] = work
	}
	return out
}

// prepared says what happens after the go-ahead, as the list says it.
func prepared(kind hold.Kind) string {
	switch kind {
	case hold.Approve:
		return "approve"
	case hold.ApproveToMerge:
		return "approve and merge"
	case hold.Merge:
	}
	return "merge"
}
