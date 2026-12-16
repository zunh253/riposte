package store_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/store"
)

func TestQuestions(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s, err := store.Open(ctx, filepath.Join(t.TempDir(), "riposte.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	same := func(got []question.Question, err error, want ...question.Question) {
		t.Helper()
		must(err)
		if diff := cmp.Diff(want, got); diff != "" {
			t.Error(diff)
		}
	}
	noon := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	ref, other := pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}, pull.Ref{Owner: "acme", Repo: "api", Number: 7}
	ask := func(ref pull.Ref, role pull.Role, minute int) question.Question {
		t.Helper()
		q := question.Question{Ref: ref, Role: role, Text: "Keep it?", Context: "Mina asks.\nJonas too.", Options: []string{"Yes", "No"}, Asked: noon.Add(time.Duration(minute) * time.Minute)}
		id, err := s.Ask(ctx, q)
		must(err)
		q.ID = id
		return q
	}
	first, second, third, elsewhere := ask(ref, pull.Author, 0), ask(ref, pull.Author, 1), ask(ref, pull.Reviewer, 2), ask(other, pull.Author, 3)
	open, err := s.OpenQuestions(ctx)
	same(open, err, first, second, third, elsewhere)

	end := func(q *question.Question, outcome question.Outcome, answer string) {
		t.Helper()
		must(s.EndQuestion(ctx, q.ID, outcome, answer, noon.Add(time.Hour)))
		q.Outcome, q.Answer, q.Ended = outcome, answer, noon.Add(time.Hour)
	}
	end(&first, question.Answered, "No")
	end(&second, question.Left, "")
	if err := s.EndQuestion(ctx, first.ID, question.Answered, "Yes", noon); !errors.Is(err, question.ErrEnded) {
		t.Errorf("the first answer counts, but got %v", err)
	}
	answers, err := s.NewAnswers(ctx, pull.Ref{Owner: "ACME", Repo: "Web-App", Number: 95}, pull.Author)
	same(answers, err, first, second)
	answers, err = s.NewAnswers(ctx, ref, pull.Reviewer)
	same(answers, err)
	must(s.Told(ctx, []question.Question{first}))
	answers, err = s.NewAnswers(ctx, ref, pull.Author)
	same(answers, err, second)

	// What Claude settled isn't news to Claude, and neither is the end of the pull request.
	must(s.EndQuestionsOf(ctx, ref, noon.Add(2*time.Hour)))
	third.Outcome, third.Ended = question.Over, noon.Add(2*time.Hour)
	end(&elsewhere, question.Settled, "They agreed.")
	for _, r := range []pull.Ref{ref, other} {
		answers, err = s.NewAnswers(ctx, r, pull.Reviewer)
		same(answers, err)
	}
	open, err = s.OpenQuestions(ctx)
	same(open, err)
	all, err := s.QuestionsOf(ctx, ref)
	same(all, err, first, second, third)
}
